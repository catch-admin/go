package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorAuditCursors(ctx context.Context) error {
	return schema.Create(ctx, "monitor_audit_cursors", func(t *schema.Blueprint) {
		t.String("stream").Length(32).Primary()
		t.Timestamp("processed_until")
		t.Timestamp("updated_at")
	})
}
