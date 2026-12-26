package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminHasPositions(ctx context.Context) error {
	return schema.Create(ctx, "admin_has_positions", func(table *schema.Blueprint) {
		table.BigInteger("admin_id").Unsigned()
		table.BigInteger("position_id").Unsigned()
		table.Primary("admin_id", "position_id")
	})
}
