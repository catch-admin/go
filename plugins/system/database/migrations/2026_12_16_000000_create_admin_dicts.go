package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminDicts(ctx context.Context) error {
	return schema.Create(ctx, "admin_dicts", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_bin")
		table.ID()
		table.String("name").Length(128)
		table.String("code").Length(64).Unique()
		table.SmallInteger("status").Default(int(enums.StatusEnabled))
		table.String("description").Length(1000).Nullable()
		table.BigInteger("creator_id").Unsigned()
		table.Timestamps()
	})
}
