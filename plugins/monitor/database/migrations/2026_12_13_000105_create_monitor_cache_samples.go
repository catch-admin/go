package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorCacheSamples(ctx context.Context) error {
	return schema.Create(ctx, "monitor_cache_samples", func(t *schema.Blueprint) {
		t.ID()
		t.Timestamp("sampled_at").Unique()
		t.String("store").Length(64)
		t.String("status").Length(20)
		t.BigInteger("key_count").Nullable()
		t.Double("hit_rate").Nullable()
		t.BigInteger("used_memory_bytes").Nullable()
		t.BigInteger("ops_per_second").Nullable()
		t.BigInteger("connected_clients").Nullable()
		t.Index("store", "sampled_at")
	})
}
