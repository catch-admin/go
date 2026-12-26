package handlers

import (
	"context"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type RoleDataRange struct{}

func (RoleDataRange) Update(r *web.Request) *web.Response {
	in, err := requests.ValidateRoleDataRange(r)
	if err != nil {
		return api.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		role, err := model.Query[models.Role]().LockForUpdate().FromRoute(r.WithContext(ctx), "id")
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &role, db.Values{"data_range": in.DataRange}); err != nil {
			return err
		}
		_, err = model.Sync(ctx, &role, "departments", in.DepartmentIDs.Value)
		return err
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
