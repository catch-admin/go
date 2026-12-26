package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorServerSamples(ctx context.Context) error {
	return schema.Create(ctx, "monitor_server_samples", func(t *schema.Blueprint) {
		t.ID()
		t.String("instance_id").Length(36)
		t.Timestamp("sampled_at").Index()
		t.String("status").Length(20)
		t.Double("cpu_percent").Nullable()
		t.Double("memory_percent").Nullable()
		t.Double("disk_percent").Nullable()
		t.BigInteger("rss_bytes").Nullable()
		t.BigInteger("heap_bytes").Nullable()
		t.String("rx_bytes").Length(20).Nullable()
		t.String("tx_bytes").Length(20).Nullable()
		t.Unique("instance_id", "sampled_at")
	})
}
