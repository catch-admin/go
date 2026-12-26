package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminHasRoles(ctx context.Context) error {
	return schema.Create(ctx, "admin_has_roles", func(t *schema.Blueprint) {
		t.BigInteger("admin_id").Unsigned()
		t.BigInteger("role_id").Unsigned()
		t.Primary("admin_id", "role_id")
		t.Index("role_id")
	})
}
