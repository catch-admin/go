package cache

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/redis"

	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
)

type Summary struct {
	options.Sampling
	SampledAt         time.Time         `json:"sampled_at"`
	Store             string            `json:"store"`
	Status            enums.CacheStatus `json:"status"`
	AddressConfigured bool              `json:"address_configured"`
	DB                *int              `json:"db"`
	HitRate           *float64          `json:"hit_rate"`
	KeyCount          *int64            `json:"key_count"`
	Diagnosis         string            `json:"diagnosis"`
}

type Snapshot struct {
	Summary
	Prefix           string              `json:"prefix"`
	ProbeTimeoutMS   int                 `json:"probe_timeout_ms"`
	KeyScope         enums.CacheKeyScope `json:"key_scope"`
	UsedMemoryBytes  *int64              `json:"used_memory_bytes"`
	OpsPerSecond     *int64              `json:"ops_per_second"`
	ConnectedClients *int64              `json:"connected_clients"`
	Issues           []enums.CacheIssue  `json:"issues"`
	Diagnostics      []string            `json:"diagnostics"`
	FailoverStores   []string            `json:"failover_stores,omitempty"`
}

func Read(ctx context.Context, policy options.Settings) (Snapshot, error) {
	probeTimeout := time.Duration(policy.ProbeTimeoutMS) * time.Millisecond
	cfg := config.From(ctx)
	s := Snapshot{
		Summary: Summary{Store: cfg.Cache.Store, Sampling: policy.Sampling(policy.SampleCache)},
		Prefix:  cfg.Cache.Prefix, ProbeTimeoutMS: int(probeTimeout.Milliseconds()),
		Issues: []enums.CacheIssue{}, Diagnostics: []string{},
	}
	probe, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	switch cfg.Cache.Store {
	case "database":
		database(probe, &s, cfg)
	case "redis":
		redisSnapshot(probe, &s, cfg.Cache.RedisConnection, policy)
	case "memory":
		s.Status = enums.CacheLocal
		s.Diagnosis = "当前进程的内存缓存，指标仅反映本实例"
	case "failover":
		s.Status = enums.CachePartial
		s.FailoverStores = append([]string{}, cfg.Cache.FailoverStores...)
		s.Diagnosis = "缓存可能使用不同后端，无法汇总指标"
	case "discard":
		s.Status = enums.CacheDisabled
		s.Diagnosis = "缓存已关闭"
	default:
		s.Status = enums.CacheUnsupported
		s.Diagnosis = "当前缓存驱动尚未接入监控"
	}
	s.SampledAt = date.Now(ctx).UTC()
	if ctx.Err() != nil {
		return Snapshot{}, ctx.Err()
	}
	return s, nil
}

func (s *Snapshot) diagnose(status enums.CacheStatus, message string, code enums.CacheIssue) {
	s.Status, s.Diagnosis = status, message
	issue(s, code)
}

func issue(s *Snapshot, code enums.CacheIssue) {
	if !slices.Contains(s.Issues, code) {
		s.Issues = append(s.Issues, code)
	}
}

func failure(ctx context.Context, fallback enums.CacheIssue) enums.CacheIssue {
	if ctx.Err() == context.DeadlineExceeded {
		return enums.CacheTimeout
	}
	return fallback
}

func database(ctx context.Context, s *Snapshot, cfg *config.Config) {
	conn := cfg.Database.Connection
	if name := cfg.Cache.Connection; name != "" {
		conn = cfg.Database.Connections[name]
		ctx = db.Connection(ctx, name)
	}
	s.AddressConfigured = conn.URL != "" || conn.WriteURL != ""
	if !s.AddressConfigured || cfg.Cache.Table == "" {
		s.diagnose(enums.CacheUnconfigured, "缓存数据库或表未配置", enums.CacheConfigMissing)
		return
	}
	if err := models.CacheAvailable(ctx, cfg.Cache.Table); err != nil {
		s.diagnose(enums.CacheUnavailable, "缓存数据表不可用", failure(ctx, enums.CacheConnectionFailed))
		return
	}
	s.Status = enums.CacheConnected
	s.Diagnosis = "缓存数据表可用"
	s.KeyScope = enums.CacheKeyPrefix
	if cfg.Cache.Prefix == "" {
		s.KeyScope = enums.CacheKeyTable
	}
	count, err := models.CacheCount(ctx, cfg.Cache.Table, cfg.Cache.Prefix, date.Now(ctx))
	if err != nil {
		s.diagnose(enums.CachePartial, "缓存可用，键数量暂不可用", failure(ctx, enums.CacheConnectionFailed))
		return
	}
	s.KeyCount = new(int64(count))
	s.Diagnostics = append(s.Diagnostics, fmt.Sprintf("当前范围内 %d 个有效键", count))
}

func redisSnapshot(ctx context.Context, s *Snapshot, name string, policy options.Settings) {
	client, err := redis.Manager(ctx).Client(name)
	if err != nil {
		s.diagnose(enums.CacheUnconfigured, "Redis 配置无效", enums.CacheConfigMissing)
		return
	}
	s.AddressConfigured = true
	standalone, ok := client.(*goredis.Client)
	if ok {
		s.DB = new(standalone.Options().DB)
	}
	if err := client.Ping(ctx).Err(); err != nil {
		s.diagnose(enums.CacheUnavailable, "Redis 连接不可用", failure(ctx, enums.CacheConnectionFailed))
		return
	}
	if !ok {
		s.diagnose(enums.CachePartial, "Redis 集群已连接，汇总指标暂未接入", enums.CacheClusterScope)
		return
	}
	s.Status = enums.CacheConnected
	s.Diagnosis = "Redis 连接正常"
	s.KeyScope = enums.CacheKeyDB
	redisMetrics(ctx, s, standalone, policy)
}

func redisMetrics(ctx context.Context, s *Snapshot, client *goredis.Client, policy options.Settings) {
	var hits, misses *int64
	for _, section := range []string{"Stats", "Memory", "Clients"} {
		info := client.InfoMap(ctx, section)
		if info.Err() != nil {
			s.Status = enums.CachePartial
			issue(s, failure(ctx, enums.CacheMetricsDenied))
			continue
		}
		get := func(key string) *int64 {
			n, err := strconv.ParseInt(info.Item(section, key), 10, 64)
			if err != nil || n < 0 {
				s.Status = enums.CachePartial
				issue(s, enums.CacheInvalidMetric)
				return nil
			}
			return &n
		}
		switch section {
		case "Stats":
			hits = get("keyspace_hits")
			misses = get("keyspace_misses")
			s.OpsPerSecond = get("instantaneous_ops_per_sec")
		case "Memory":
			s.UsedMemoryBytes = get("used_memory")
		case "Clients":
			s.ConnectedClients = get("connected_clients")
		}
	}
	if n, err := client.DBSize(ctx).Result(); err == nil && n >= 0 {
		s.KeyCount = &n
	} else {
		s.Status = enums.CachePartial
		issue(s, failure(ctx, enums.CacheMetricsDenied))
	}
	if hits != nil && misses != nil {
		sum := float64(*hits) + float64(*misses)
		if sum > 0 {
			s.HitRate = new(math.Round(float64(*hits)*1000/sum) / 10)
		}
		if sum < float64(policy.MinLookups) {
			s.Diagnosis = "命中样本较少，继续观察"
		} else if *s.HitRate < float64(policy.HitRateWarning) {
			s.Diagnosis = "命中率偏低，检查过期策略"
		}
		s.Diagnostics = append(s.Diagnostics, fmt.Sprintf("累计 %.0f 次查找，命中 %d 次", sum, *hits))
	}
	if s.KeyCount != nil {
		s.Diagnostics = append(s.Diagnostics, fmt.Sprintf("当前逻辑库共 %d 个键", *s.KeyCount))
	}
	if s.ConnectedClients != nil {
		s.Diagnostics = append(s.Diagnostics, fmt.Sprintf("当前连接客户端 %d 个", *s.ConnectedClients))
	}
}
