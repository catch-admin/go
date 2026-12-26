package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdminSessions(ctx context.Context) error {
	return schema.Create(ctx, "admin_sessions", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("admin_id").References("admin").CascadeOnDelete()
		t.String("token_hash").Length(64).Unique()
		t.Timestamp("token_expires_at")
		t.Timestamp("login_at").Nullable()
		t.String("login_ip").Length(45).Nullable()
		t.Index("admin_id", "token_expires_at")
	})
}
