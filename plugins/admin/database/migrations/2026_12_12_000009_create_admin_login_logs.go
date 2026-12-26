package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminLoginLogs(ctx context.Context) error {
	return schema.Create(ctx, "admin_login_logs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("admin_id").Unsigned().Nullable()
		table.String("account")
		table.String("ip").Length(45)
		table.String("location").Nullable()
		table.String("browser").Length(64).Nullable()
		table.String("platform").Length(64).Nullable()
		table.TinyInteger("status")
		table.String("message").Nullable()
		table.Timestamp("login_at")
		table.Index("login_at", "id")
		table.Index("admin_id", "login_at", "id")
	})
}
