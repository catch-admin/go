// Package options holds the runtime policies shared by Monitor's HTTP and scheduled work.
package options

import (
	"context"
	"time"

	laravel "go.laravel.com"

	"plugins/internal/settings"
)

type Settings struct {
	ActiveMinutes  int    `json:"active_minutes" description:"会话活跃窗口分钟数"`
	SampleOnline   bool   `json:"sample_online" description:"采集在线会话"`
	SampleServer   bool   `json:"sample_server" description:"采集服务器指标"`
	SampleCache    bool   `json:"sample_cache" description:"采集缓存指标"`
	DelayMinutes   int    `json:"delay_minutes" description:"采样延迟阈值，分钟"`
	PruneSamples   bool   `json:"prune_samples" description:"定期清理采样数据"`
	RetentionDays  int    `json:"retention_days" description:"采样保留天数"`
	PruneAt        string `json:"prune_at" description:"每日清理时间 HH:mm"`
	CPUWarning     int    `json:"cpu_warning" description:"CPU 使用率警告阈值，百分比"`
	CPUCritical    int    `json:"cpu_critical" description:"CPU 使用率严重阈值，百分比"`
	MemoryWarning  int    `json:"memory_warning" description:"内存使用率警告阈值，百分比"`
	MemoryCritical int    `json:"memory_critical" description:"内存使用率严重阈值，百分比"`
	DiskWarning    int    `json:"disk_warning" description:"磁盘使用率警告阈值，百分比"`
	DiskCritical   int    `json:"disk_critical" description:"磁盘使用率严重阈值，百分比"`
	HitRateWarning int    `json:"hit_rate_warning" description:"缓存命中率警告阈值，百分比"`
	MinLookups     int    `json:"min_lookups" description:"判断命中率所需最少查询次数"`
	ProbeTimeoutMS int    `json:"probe_timeout_ms" description:"探测超时毫秒数"`
	AutoAudit      bool   `json:"auto_audit" description:"是否自动审计"`
	BacklogMinutes int    `json:"backlog_minutes" description:"审计积压阈值，分钟"`
	InitialHours   int    `json:"initial_hours" description:"初次审计回溯小时数"`
	AnalysisHours  int    `json:"analysis_hours" description:"手动分析回溯小时数"`
	EventDays      int    `json:"event_days" description:"审计事件保留天数"`
	EvidenceDays   int    `json:"evidence_days" description:"审计证据保留天数"`
}

func Defaults() Settings {
	return Settings{
		ActiveMinutes: 5, SampleOnline: true, SampleServer: true, SampleCache: true,
		DelayMinutes: 3, PruneSamples: true, RetentionDays: 30, PruneAt: "03:00",
		CPUWarning: 75, CPUCritical: 90, MemoryWarning: 80, MemoryCritical: 95,
		DiskWarning: 80, DiskCritical: 90,
		HitRateWarning: 60, MinLookups: 100, ProbeTimeoutMS: 1000,
		AutoAudit: true, BacklogMinutes: 10, InitialHours: 24, AnalysisHours: 24,
	}
}

var Current = laravel.Once(func(ctx context.Context) (Settings, error) {
	return settings.Read(ctx, "monitor", Defaults())
})

func (s Settings) ActiveWindow() time.Duration {
	return time.Duration(s.ActiveMinutes) * time.Minute
}

func (s Settings) Sampling(enabled bool) Sampling {
	return Sampling{SamplingEnabled: enabled, DelayMinutes: s.DelayMinutes}
}

// Sampling is the public subset each trend needs to distinguish delayed and paused collection.
type Sampling struct {
	SamplingEnabled bool `json:"sampling_enabled"`
	DelayMinutes    int  `json:"delay_minutes"`
}
