package monitor

import (
	"context"
	"fmt"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"plugins/monitor/internal/audit"
	"plugins/monitor/internal/cache"
	"plugins/monitor/internal/clock"
	"plugins/monitor/internal/options"
	"plugins/monitor/internal/queue"
	"plugins/monitor/internal/server"
	"plugins/monitor/models"
)

func scheduledCalls() []plugin.ScheduledCall {
	everyMinute := func(t *schedule.Task) {
		t.EveryMinute().OnOneRunner().WithoutOverlappingFor(5 * time.Minute)
	}
	return []plugin.ScheduledCall{
		{Name: "cache.sample", Run: bounded(sampleCache), Configure: everyMinute},
		{Name: "queue.sample", Run: bounded(queue.Sample), Configure: everyMinute},
		{Name: "online.sample", Run: bounded(models.SampleOnline), Configure: everyMinute},
		{Name: "audit.scan", Run: bounded(audit.Scan), Configure: everyMinute},
		{Name: "history.prune", Run: bounded(prune), Configure: everyMinute},
	}
}

func bounded(run func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		return run(ctx)
	}
}

func sampleServer(ctx context.Context) error {
	cfg, err := options.Current(ctx)
	if err != nil || !cfg.SampleServer {
		return err
	}
	s, err := server.Read(ctx, cfg)
	if err != nil {
		return fmt.Errorf("sample server metrics: %w", err)
	}
	row := models.ServerSample{
		InstanceID: s.InstanceID, SampledAt: s.SampledAt.Truncate(time.Minute), Status: s.Health.Status,
		CPUPercent: s.CPU.UsagePercent, MemoryPercent: s.Memory.UsagePercent, DiskPercent: s.Disk.UsagePercent,
		RSSBytes: s.Process.RSSBytes, HeapBytes: s.Process.HeapAllocBytes,
		RxBytes: s.Network.RxBytes, TxBytes: s.Network.TxBytes,
	}
	_, err = model.Upsert(ctx, []models.ServerSample{row}, []string{"instance_id", "sampled_at"})
	if err != nil {
		return fmt.Errorf("save server sample: %w", err)
	}
	return nil
}

func sampleCache(ctx context.Context) error {
	cfg, err := options.Current(ctx)
	if err != nil || !cfg.SampleCache {
		return err
	}
	s, err := cache.Read(ctx, cfg)
	if err != nil {
		return fmt.Errorf("sample cache metrics: %w", err)
	}
	row := models.CacheSample{
		SampledAt: s.SampledAt.Truncate(time.Minute), Store: s.Store, Status: s.Status,
		KeyCount: s.KeyCount, HitRate: s.HitRate, UsedMemoryBytes: s.UsedMemoryBytes,
		OpsPerSecond: s.OpsPerSecond, ConnectedClients: s.ConnectedClients,
	}
	_, err = model.Upsert(ctx, []models.CacheSample{row}, []string{"sampled_at"})
	if err != nil {
		return fmt.Errorf("save %s cache sample: %w", s.Store, err)
	}
	return nil
}

func prune(ctx context.Context) error {
	cfg, err := options.Current(ctx)
	if err != nil || clock.Now(ctx).Format("15:04") != cfg.PruneAt {
		return err
	}
	if err := models.PruneHistory(ctx, cfg); err != nil {
		return err
	}
	return models.PruneClosedAudits(ctx, cfg)
}
