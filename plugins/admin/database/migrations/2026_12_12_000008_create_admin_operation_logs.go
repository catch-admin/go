package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminOperationLogs(ctx context.Context) error {
	return schema.Create(ctx, "admin_operation_logs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("admin_id").Unsigned()
		table.String("username")
		table.String("plugin_id").Length(64)
		table.String("action").Length(191)
		table.String("path").Length(512)
		table.String("method").Length(10)
		table.JSON("params").Nullable()
		table.String("ip").Length(45)
		table.SmallInteger("http_code").Unsigned()
		table.Integer("code").Nullable()
		table.Integer("duration").Unsigned().Default(0)
		table.Timestamp("created_at").Index()
		table.Index("admin_id", "created_at")
	})
}
