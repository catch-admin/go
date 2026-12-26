package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminRoleHasDepartments(ctx context.Context) error {
	return schema.Create(ctx, "admin_role_has_departments", func(table *schema.Blueprint) {
		table.BigInteger("role_id").Unsigned()
		table.BigInteger("department_id").Unsigned()
		table.Primary("role_id", "department_id")
	})
}
