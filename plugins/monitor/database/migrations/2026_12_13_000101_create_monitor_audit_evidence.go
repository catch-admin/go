package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorAuditEvidence(ctx context.Context) error {
	return schema.Create(ctx, "monitor_audit_evidence", func(t *schema.Blueprint) {
		t.ID()
		t.BigInteger("event_id")
		t.String("source").Length(32)
		t.BigInteger("source_id")
		t.String("rule").Length(40)
		t.Integer("score")
		t.String("ip").Length(45).Nullable()
		t.Timestamp("occurred_at")
		t.JSON("payload").Nullable()
		t.Unique("source", "source_id", "rule")
		t.Index("event_id", "occurred_at", "id")
		t.Index("occurred_at", "ip")
	})
}
