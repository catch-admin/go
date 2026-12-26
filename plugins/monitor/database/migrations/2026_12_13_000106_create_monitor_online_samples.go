package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorOnlineSamples(ctx context.Context) error {
	return schema.Create(ctx, "monitor_online_samples", func(t *schema.Blueprint) {
		t.ID()
		t.Timestamp("sampled_at").Unique()
		t.Integer("total")
		t.Integer("active")
		t.Integer("idle")
		t.Integer("unknown")
	})
}
