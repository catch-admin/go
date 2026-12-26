package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminRoles(ctx context.Context) error {
	return schema.Create(ctx, "admin_roles", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_bin")
		table.ID()
		table.BigInteger("parent_id").Default(0).Index()
		table.String("code").Length(128).Unique()
		table.String("name").Length(128).Default("")
		table.Timestamps()
		table.SoftDeletes()
		table.TinyInteger("data_range").Default(0)
	})
}
