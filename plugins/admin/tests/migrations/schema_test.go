package migrations_test

import (
	"testing"

	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/schema"

	"plugins/admin/database/migrations"
)

func TestFreshAdminSchema(t *testing.T) {
	client := testapp.New(t, laravel.Options{Migrations: migrations.All})
	ctx := client.Context()
	client.AssertDatabaseCount("admin", 0)
	client.AssertDatabaseCount("admin_sessions", 0)
	for _, column := range []string{"token_hash", "token_expires_at"} {
		if exists, err := schema.HasColumn(ctx, "admin", column); err != nil || exists {
			t.Fatalf("unexpected admin.%s: exists=%t err=%v", column, exists, err)
		}
		if exists, err := schema.HasColumn(ctx, "admin_sessions", column); err != nil || !exists {
			t.Fatalf("missing admin_sessions.%s: exists=%t err=%v", column, exists, err)
		}
	}
	client.AssertDatabaseCount("admin_permissions", 0)
	client.AssertDatabaseCount("admin_settings", 0)

	const departmentID int64 = 1 << 32
	if err := db.Table("admin").Insert(ctx, db.Values{
		"username": "operator", "password": "hash", "department_id": departmentID,
	}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin", db.Values{
		"department_id": departmentID, "is_super_admin": false, "deleted_at": nil,
	})

	if err := db.Table("admin_roles").Insert(ctx, db.Values{"code": "editor"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_roles", db.Values{
		"code": "editor", "parent_id": 0, "data_range": 0, "deleted_at": nil,
	})

	menus := db.Table("admin_permissions")
	if err := menus.Insert(ctx, db.Values{"type": 1, "title": "System"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_permissions", db.Values{"title": "System", "status": 1, "deleted_at": nil})
	meta, err := menus.Value[db.JSON[map[string]any]](ctx, "meta")
	if err != nil {
		t.Fatal(err)
	}
	if meta.V == nil || len(meta.V) != 0 {
		t.Fatalf("menu meta = %#v, want an empty object", meta.V)
	}
}
