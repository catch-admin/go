package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminTable(ctx context.Context) error {
	return schema.Create(ctx, "admin", func(table *schema.Blueprint) {
		table.ID()
		table.String("username").Unique()
		table.String("password")
		table.String("email").Nullable().Unique()
		table.String("mobile").Nullable().Unique()
		table.String("avatar").Nullable()
		table.BigInteger("department_id").Unsigned().Default(0)
		table.Integer("creator_id").Default(0)
		table.TinyInteger("status").Default(int(enums.StatusEnabled))
		table.Boolean("is_super_admin").Default(false)
		table.String("login_ip").Length(45).Nullable()
		table.Timestamp("login_at").Nullable()
		table.Timestamps()
		table.SoftDeletes()
	})
}
