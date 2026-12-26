package handlers

import (
	"context"
	"fmt"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type Role struct{}

type RoleDetail struct {
	models.Role
	PermissionIDs []int64 `json:"permission_ids"`
}

func (Role) Index(r *web.Request) *web.Response {
	tree, err := models.RoleTree(r)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(tree)
}

func (Role) Show(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	ids, err := role.PermissionIDs(r)
	if err != nil {
		return api.Fail(err)
	}
	role.DepartmentIDs, err = model.Related[models.Department](&role, "departments").OrderBy("id").Pluck[int64](db.Writer(r), "id")
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(RoleDetail{Role: role, PermissionIDs: ids})
}

func (Role) Store(r *web.Request) *web.Response {
	in, err := requests.ValidateRole(r, models.Role{})
	if err != nil {
		return api.Fail(err)
	}

	role := models.Role{Code: in.Code, Name: in.Name, ParentID: *in.ParentID}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		return syncRolePermissions(ctx, &role, in.PermissionIDs.Value)
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(role)
}

func (Role) Update(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	in, err := requests.ValidateRole(r, role)
	if err != nil {
		return api.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &role, db.Values{
			"code":      in.Code,
			"name":      in.Name,
			"parent_id": *in.ParentID,
		}); err != nil {
			return err
		}
		return syncRolePermissions(ctx, &role, in.PermissionIDs.Value)
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(role)
}

func syncRolePermissions(ctx context.Context, role *models.Role, ids []int64) error {
	if ids == nil {
		return nil
	}
	changes, err := model.Sync(ctx, role, "permissions", ids)
	if err != nil {
		return fmt.Errorf("failed to sync role permissions: %w", err)
	}
	return role.RevokeDescendantPermissions(ctx, changes.Detached)
}

func (Role) Destroy(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}

	hasChildren, err := models.HasChildren[models.Role](r, role.ID)
	if err != nil {
		return api.Fail(err)
	}
	if hasChildren {
		return api.Fail(adminerr.RoleHasChildren)
	}

	if err := model.Delete(r, &role); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
