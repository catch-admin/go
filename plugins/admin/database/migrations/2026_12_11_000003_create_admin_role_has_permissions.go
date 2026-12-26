package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoleHasPermissions(ctx context.Context) error {
	return schema.Create(ctx, "admin_role_has_permissions", func(t *schema.Blueprint) {
		t.BigInteger("role_id").Unsigned()
		t.BigInteger("permission_id").Unsigned()
		t.Primary("role_id", "permission_id")
		t.Index("permission_id")
	})
}
