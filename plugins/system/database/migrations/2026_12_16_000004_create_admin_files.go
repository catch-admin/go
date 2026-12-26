package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminFiles(ctx context.Context) error {
	return schema.Create(ctx, "admin_files", func(table *schema.Blueprint) {
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_bin")
		table.ID()
		table.BigInteger("folder_id").Unsigned().Default(0)
		table.BigInteger("creator_id").Unsigned()
		table.String("original_name").Length(255)
		table.String("display_name").Length(255)
		table.String("disk").Length(64)
		table.String("object_key").Length(255)
		table.String("kind").Length(16)
		table.String("mime_type").Length(127)
		table.BigInteger("size_bytes").Unsigned()
		table.Timestamps()
		table.SoftDeletes()
		table.Unique("disk", "object_key")
		table.Index("creator_id", "deleted_at", "id")
		table.Index("folder_id", "deleted_at", "id")
		table.Index("deleted_at", "id")
	})
}
