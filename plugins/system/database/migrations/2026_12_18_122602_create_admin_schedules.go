package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminSchedules(ctx context.Context) error {
	return schema.Create(ctx, "admin_schedules", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(128)
		table.String("handler")
		table.String("cron")
		table.Text("params")
		table.JSON("options")
		table.SmallInteger("status").Default(int(enums.StatusDisabled))
		table.Timestamps()
		table.Index("status", "id")
	})
}
