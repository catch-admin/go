package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminScheduleRuns(ctx context.Context) error {
	return schema.Create(ctx, "admin_schedule_runs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("schedule_id").Unsigned()
		table.String("name").Length(128)
		table.String("handler")
		table.String("trigger").Length(16)
		table.String("status").Length(16)
		table.BigInteger("admin_id").Unsigned().Nullable()
		table.Timestamp("started_at")
		table.Timestamp("finished_at").Nullable()
		table.BigInteger("duration").Default(0)
		table.String("error").Length(1024).Default("")
		table.Timestamps()
		table.Index("started_at", "id")
		table.Index("schedule_id", "started_at")
		table.Index("status", "started_at")
	})
}
