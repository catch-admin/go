package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorAuditActions(ctx context.Context) error {
	return schema.Create(ctx, "monitor_audit_actions", func(t *schema.Blueprint) {
		t.ID()
		t.BigInteger("event_id")
		t.String("from_status").Length(20)
		t.String("to_status").Length(20)
		t.String("action").Length(20)
		t.BigInteger("operator_id")
		t.String("operator_name")
		t.String("remark").Length(500).Nullable()
		t.Timestamp("created_at")
		t.Index("event_id", "created_at", "id")
		t.Index("created_at", "event_id")
	})
}
