package admin_test

import (
	"context"
	"sync"
	"testing"

	"go.laravel.com/model"

	"plugins/admin/auth"
	"plugins/admin/models"
	"plugins/internal/plugintest"
)

func TestConcurrentLoginsKeepOneSession(t *testing.T) {
	ctx := plugintest.CommittedContext(t)
	account := models.Admin{Username: "concurrent_login", Password: plugintest.Password}
	if err := models.CreateAdmin(ctx, &account); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := model.Delete(context.WithoutCancel(ctx), &account); err != nil {
			t.Error(err)
		}
	})

	start := make(chan struct{})
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() {
			<-start
			admin, err := auth.Validate(ctx, account.Username, plugintest.Password)
			if err != nil {
				t.Error(err)
				return
			}
			if _, err := auth.CreateToken(ctx, admin, "192.0.2.1", false); err != nil {
				t.Error(err)
			}
		})
	}
	close(start)
	workers.Wait()
	count, err := model.Query[models.AdminSession]().WhereEq("admin_id", account.ID).Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("concurrent logins left %d sessions, err = %v", count, err)
	}
}
