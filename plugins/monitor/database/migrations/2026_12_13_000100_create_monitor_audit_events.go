package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorAuditEvents(ctx context.Context) error {
	return schema.Create(ctx, "monitor_audit_events", func(t *schema.Blueprint) {
		t.ID()
		t.String("event_no").Length(38).Unique()
		t.String("type").Length(40)
		t.String("title")
		t.String("level").Length(12)
		t.Integer("score")
		t.String("status").Length(20)
		t.BigInteger("admin_id").Nullable()
		t.String("username").Nullable()
		t.String("ip").Length(45).Nullable()
		t.String("module").Nullable()
		t.String("method").Length(10).Nullable()
		t.String("path").Length(512).Nullable()
		t.String("description").Default("")
		t.String("open_key").Length(64).Nullable().Unique()
		t.String("group_key").Length(64)
		t.Integer("trigger_count")
		t.Timestamp("first_at")
		t.Timestamp("last_at")
		t.Integer("version")
		t.Timestamps()
		t.Index("status", "level", "last_at", "id")
		t.Index("type", "last_at", "id")
		t.Index("last_at", "id")
		t.Index("first_at")
		t.Index("ip", "last_at")
	})
}
