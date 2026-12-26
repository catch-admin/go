package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminFileFolders(ctx context.Context) error {
	return schema.Create(ctx, "admin_file_folders", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_bin")
		table.ID()
		table.BigInteger("parent_id").Unsigned().Default(0)
		table.String("name").Length(128)
		table.BigInteger("creator_id").Unsigned()
		table.Timestamps()
		table.Unique("parent_id", "name")
	})
}
