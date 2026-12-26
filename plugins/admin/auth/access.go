package auth

import (
	"context"
	"slices"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/access"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
)

func Current(ctx context.Context) (models.Admin, error) {
	subject := access.Current(ctx)
	if subject == nil {
		return models.Admin{}, auth.ErrUnauthenticated
	}
	return models.ForSubject(ctx, subject.ID)
}

func RequireSuperAdmin(ctx context.Context) error {
	account, err := Current(ctx)
	if err != nil {
		return err
	}
	if !account.IsSuperAdmin {
		return adminerr.SuperAdminRequired
	}
	return nil
}

func Authorize(ctx context.Context, key string) error {
	subject := access.Current(ctx)
	if subject == nil {
		return auth.ErrUnauthenticated
	}
	allowed, err := Allows(ctx, *subject, key)
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}

// Allows checks the active permission key without loading the menu tree.
func Allows(ctx context.Context, subject access.Subject, key string) (bool, error) {
	account, err := models.ForSubject(ctx, subject.ID)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	grants, err := grantsFor(ctx, actionKey{account.ID, key, account.IsSuperAdmin})
	return len(grants) > 0, err
}

type actionKey struct {
	adminID int64
	action  string
	super   bool
}

type grant struct {
	ID        int64
	DataRange enums.DataRange
}

// A grant authorizes the action even when its data range is unset.
var grantsFor = laravel.OnceFor(func(ctx context.Context, key actionKey) ([]grant, error) {
	runtime := catchadmin.From(ctx)
	active, err := runtime.ActiveIDs(ctx)
	if err != nil || !slices.Contains(active, runtime.Catalog().PermissionOwner(key.action)) {
		return nil, err
	}
	if key.super {
		return []grant{{DataRange: enums.DataRangeAll}}, nil
	}

	// Include local permission nodes with no plugin owner.
	owners := append(active, "")
	roles := model.Related[models.Role](&models.Admin{ID: key.adminID}, "roles")
	return roles.HasWhere("permissions", func(q *model.Builder[models.Permission]) *model.Builder[models.Permission] {
		return q.WhereIn("plugin_id", owners).WhereEq("status", enums.StatusEnabled).
			WhereEq("type", enums.PermissionAction).WhereEq("permission_key", key.action)
	}).Select("id", "data_range").Get[grant](db.Writer(ctx))
})
