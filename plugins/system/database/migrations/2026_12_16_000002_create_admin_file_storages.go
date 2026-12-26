package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"plugins/admin/enums"
)

func createAdminFileStorages(ctx context.Context) error {
	if err := schema.Create(ctx, "admin_file_storages", func(t *schema.Blueprint) {
		t.ID()
		t.BigInteger("creator_id").Unsigned()
		t.String("code").Length(64).Unique()
		t.String("name").Length(64).Unique()
		t.String("provider").Length(16)
		t.String("region").Length(64).Nullable()
		t.String("bucket").Length(128).Nullable()
		t.Text("access_key").Nullable()
		t.Text("secret_key").Nullable()
		t.SmallInteger("status").Default(int(enums.StatusEnabled))
		t.SmallInteger("default_slot").Nullable().Unique()
		t.Boolean("direct_enabled").Default(false)
		t.Boolean("is_public").Default(false)
		t.Timestamp("checked_at").Nullable()
		t.String("check_result").Length(32).Nullable()
		t.BigInteger("version").Default(1)
		t.Timestamps()
		t.Unique("provider", "region", "bucket")
	}); err != nil {
		return err
	}
	now := db.Raw("CURRENT_TIMESTAMP")
	return db.Table("admin_file_storages").Insert(ctx, db.Values{"creator_id": 0, "code": "local", "name": "本地磁盘", "provider": "local", "default_slot": 1, "created_at": now, "updated_at": now})
}
