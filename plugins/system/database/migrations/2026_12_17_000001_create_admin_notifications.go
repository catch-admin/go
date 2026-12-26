package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminNotifications(ctx context.Context) error {
	return schema.Create(ctx, "admin_notifications", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("admin_id").Unsigned()
		table.String("event_key").Length(128).Nullable()
		table.String("type").Length(96)
		table.String("title").Length(128)
		table.Text("content")
		table.JSON("data")
		table.Timestamp("read_at").Nullable()
		table.Timestamp("created_at")
		table.Unique("admin_id", "event_key")
		table.Index("admin_id", "id")
		table.Index("admin_id", "read_at", "id")
	})
}
