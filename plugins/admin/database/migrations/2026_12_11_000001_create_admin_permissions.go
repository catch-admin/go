package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createPermissionNodes(ctx context.Context) error {
	return schema.Create(ctx, "admin_permissions", func(t *schema.Blueprint) {
		t.Charset("utf8mb4")
		t.Collation("utf8mb4_bin")
		t.ID()
		t.BigInteger("parent_id").Default(0).Index()
		t.SmallInteger("type")
		t.String("title").Length(128)
		t.String("plugin_id").Length(64).Default("")
		t.String("name").Length(128).Default("")
		t.String("path").Default("")
		t.String("component").Default("")
		t.String("permission_key").Length(191).Default("").Index()
		t.String("icon").Length(128).Default("")
		t.Integer("sort").Default(0)
		t.Boolean("hidden").Default(false)
		t.Timestamps()
		t.SoftDeletes()

		// Only non-empty routes and plugin-provided actions have unique identities.
		t.String("route_name").Length(128).Nullable().StoredAs("NULLIF(name, '')").Unique()
		t.String("route_path").Nullable().StoredAs("NULLIF(path, '')").Unique()
		t.String("imported_action").Length(191).Nullable().StoredAs(
			fmt.Sprintf("CASE WHEN type = %d AND plugin_id <> '' THEN permission_key END", enums.PermissionAction))
		t.Unique("plugin_id", "parent_id", "imported_action")

		t.SmallInteger("status").Default(int(enums.StatusEnabled))
		t.JSON("meta").Default(db.Raw("('{}')"))
	})
}
