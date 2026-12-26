package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminDepartments(ctx context.Context) error {
	return schema.Create(ctx, "admin_departments", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("parent_id").Unsigned().Default(0)
		table.String("name").Length(128)
		table.String("principal").Length(64).Nullable()
		table.String("mobile").Length(30).Nullable()
		table.String("email").Nullable()
		table.TinyInteger("status").Default(int(enums.StatusEnabled))
		table.Integer("sort").Default(0)
		table.BigInteger("creator_id").Unsigned().Default(0)
		table.Timestamps()
		table.SoftDeletes()
	})
}
