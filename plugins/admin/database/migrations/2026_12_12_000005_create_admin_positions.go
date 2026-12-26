package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminPositions(ctx context.Context) error {
	return schema.Create(ctx, "admin_positions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(128)
		table.String("code").Length(128).Nullable()
		table.String("description").Length(1000).Nullable()
		table.TinyInteger("status").Default(int(enums.StatusEnabled))
		table.Integer("sort").Default(0)
		table.BigInteger("creator_id").Unsigned().Default(0)
		table.Timestamps()
		table.SoftDeletes()
	})
}
