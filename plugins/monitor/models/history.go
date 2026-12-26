package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
)

type ServerSample struct {
	model.Model

	ID            int64                    `json:"-"`
	InstanceID    string                   `json:"-"`
	SampledAt     time.Time                `json:"sampled_at"`
	Status        enums.ServerHealthStatus `json:"status"`
	CPUPercent    *float64                 `json:"cpu_percent"`
	MemoryPercent *float64                 `json:"memory_percent"`
	DiskPercent   *float64                 `json:"disk_percent"`
	RSSBytes      *uint64                  `json:"rss_bytes"`
	HeapBytes     *uint64                  `json:"heap_bytes"`
	RxBytes       *string                  `json:"rx_bytes"`
	TxBytes       *string                  `json:"tx_bytes"`
}

func (ServerSample) TableName() string { return "monitor_server_samples" }

type CacheSample struct {
	model.Model

	ID               int64             `json:"-"`
	SampledAt        time.Time         `json:"sampled_at"`
	Store            string            `json:"store"`
	Status           enums.CacheStatus `json:"status"`
	KeyCount         *int64            `json:"key_count"`
	HitRate          *float64          `json:"hit_rate"`
	UsedMemoryBytes  *int64            `json:"used_memory_bytes"`
	OpsPerSecond     *int64            `json:"ops_per_second"`
	ConnectedClients *int64            `json:"connected_clients"`
}

func (CacheSample) TableName() string { return "monitor_cache_samples" }

type OnlinePoint struct {
	model.Model

	ID        int64     `json:"-"`
	SampledAt time.Time `json:"sampled_at"`
	SessionCounts
}

func (OnlinePoint) TableName() string { return "monitor_online_samples" }

type sample interface {
	ServerSample | CacheSample | OnlinePoint
	TableName() string
}

func sampleWindow[T sample](asOf time.Time, span time.Duration) *model.Builder[T] {
	end := asOf.UTC().Truncate(time.Minute)
	return model.Query[T]().WhereGt("sampled_at", end.Add(-span)).WhereLe("sampled_at", end).OrderBy("sampled_at")
}

func ServerHistory(ctx context.Context, instance string, asOf time.Time, span time.Duration) ([]ServerSample, error) {
	return sampleWindow[ServerSample](asOf, span).WhereEq("instance_id", instance).Get(ctx)
}

func CacheHistory(ctx context.Context, store string, asOf time.Time, span time.Duration) ([]CacheSample, error) {
	return sampleWindow[CacheSample](asOf, span).WhereEq("store", store).Get(ctx)
}

func OnlineHistory(ctx context.Context, asOf time.Time, span time.Duration) ([]OnlinePoint, error) {
	return sampleWindow[OnlinePoint](asOf, span).Get(ctx)
}

// PruneHistory deletes only expired metric samples, leaving audit evidence and progress intact.
func PruneHistory(ctx context.Context, cfg options.Settings) error {
	if !cfg.PruneSamples {
		return nil
	}
	if cfg.RetentionDays < 1 {
		return fmt.Errorf("invalid monitor sample retention %d", cfg.RetentionDays)
	}
	cutoff := date.Now(ctx).UTC().AddDate(0, 0, -cfg.RetentionDays)
	if err := pruneSamples[ServerSample](ctx, cutoff); err != nil {
		return err
	}
	if err := pruneSamples[CacheSample](ctx, cutoff); err != nil {
		return err
	}
	return pruneSamples[OnlinePoint](ctx, cutoff)
}

func pruneSamples[T sample](ctx context.Context, cutoff time.Time) error {
	var row T
	expired := model.Query[T]().WhereLt("sampled_at", cutoff)
	for {
		ids, err := expired.OrderBy("sampled_at").OrderBy("id").Limit(500).Pluck[int64](db.Writer(ctx), "id")
		if err != nil {
			return fmt.Errorf("list expired samples in %s: %w", row.TableName(), err)
		}
		if len(ids) == 0 {
			return nil
		}
		if _, err := expired.WhereIn("id", ids).Delete(ctx); err != nil {
			return fmt.Errorf("prune expired samples in %s: %w", row.TableName(), err)
		}
	}
}
