package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminSettings(ctx context.Context) error {
	return schema.Create(ctx, "admin_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("group").Length(64)
		table.String("key").Length(128)
		table.JSON("value")
		table.Timestamps()
		table.Unique("group", "key")
	})
}
