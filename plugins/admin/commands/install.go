package commands

import (
	"context"
	"errors"
	"os"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"

	"plugins/admin/models"
)

const defaultAdminUsername = "admin"

func Install(ctx context.Context, installing plugin.Installing) error {
	cli := installing.Console
	accounts := model.Query[models.Admin]()
	exists, err := accounts.Exists(db.Writer(ctx))
	if err != nil {
		return err
	}
	if exists {
		assigned, err := accounts.WhereEq("is_super_admin", true).Exists(db.Writer(ctx))
		if err != nil {
			return err
		}
		if !assigned {
			return errors.New(lang.Get(ctx, "admin.install.super_admin_required"))
		}
		cli.Info(lang.Get(ctx, "admin.install.kept"))
		return nil
	}

	username := defaultAdminUsername
	password := os.Getenv("CATCHADMIN_ADMIN_PASSWORD")
	if cli.Input != nil {
		username, password, err = askAdminCredentials(ctx, cli, password, true)
		if err != nil {
			return err
		}
	} else if password == "" {
		return errors.New(lang.Get(ctx, "admin.install.missing_password"))
	}
	// Creating the first account and assigning its initial identity must succeed together.
	err = db.Transaction(ctx, func(ctx context.Context) error {
		return (&createAdminCommand{superAdmin: true}).create(ctx, username, password)
	})
	if err == nil {
		cli.Success(lang.Get(ctx, "admin.install.created", "username", username))
	}
	return err
}
