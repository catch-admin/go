package migrations

import (
	"context"

	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminDictItems(ctx context.Context) error {
	return schema.Create(ctx, "admin_dict_items", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_bin")
		table.ID()
		table.BigInteger("dict_id").Unsigned()
		table.String("label").Length(128)
		table.String("value").Length(128)
		table.String("tag_type").Length(12).Nullable()
		table.Integer("sort").Default(1)
		table.SmallInteger("status").Default(int(enums.StatusEnabled))
		table.String("description").Length(1000).Nullable()
		table.BigInteger("creator_id").Unsigned()
		table.Timestamps()
		table.Unique("dict_id", "value")
		table.Index("dict_id", "sort", "id")
	})
}
