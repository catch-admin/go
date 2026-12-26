package handlers

import (
	"context"
	"fmt"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/auth"
	"plugins/admin/enums"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type Admin struct{}

type UserInfo struct {
	AccountInfo
	auth.Navigation
}

func (Admin) Profile(r *web.Request) *web.Response {
	adminUser := models.CurrentAdmin(r)
	navigation, err := auth.NavigationFor(r, *adminUser)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(UserInfo{
		AccountInfo: accountInfo(r, adminUser), Navigation: navigation,
	}).WithHeader("Cache-Control", "no-store")
}

func (Admin) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.AdminFilters]()
	if err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.Admin]().Scope(f.Apply)
	if f.DepartmentID != 0 {
		ids, err := models.SubtreeIDs[models.Department](r, f.DepartmentID)
		if err != nil {
			return api.Fail(err)
		}
		q = q.WhereIn("department_id", ids)
	}
	q = q.WithWhere("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
		return q.OrderBy("id")
	}).WithWhere("positions", func(q *model.Builder[models.Position]) *model.Builder[models.Position] {
		return q.OrderBy("sort").OrderBy("id")
	})
	page, err := q.OrderBy("id").Paginate(db.Writer(r), f.Page())
	if err != nil {
		return api.Fail(err)
	}
	accounts := page.Items()
	for i := range accounts {
		account := &accounts[i]
		account.RoleIDs = make([]int64, len(account.Roles))
		for j, role := range account.Roles {
			account.RoleIDs[j] = role.ID
		}
		account.PositionIDs = make([]int64, len(account.Positions))
		for j, position := range account.Positions {
			account.PositionIDs[j] = position.ID
		}
	}
	return api.Page(page, nil)
}

func (Admin) Store(r *web.Request) *web.Response {
	form, err := requests.ValidateAdminStore(r)
	if err != nil {
		return api.Fail(err)
	}
	account := form.Admin()
	account.CreatorID = models.CurrentAdmin(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := models.CreateAdmin(ctx, &account); err != nil {
			return err
		}
		return syncAssignments(ctx, &account, form.RoleIDs.Value, form.PositionIDs.Value)
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(account)
}

func syncAssignments(ctx context.Context, account *models.Admin, roleIDs, positionIDs []int64) error {
	if roleIDs != nil {
		if _, err := model.Sync(ctx, account, "roles", roleIDs); err != nil {
			return fmt.Errorf("failed to sync administrator roles: %w", err)
		}
	}
	if positionIDs != nil {
		if _, err := model.Sync(ctx, account, "positions", positionIDs); err != nil {
			return fmt.Errorf("failed to sync administrator positions: %w", err)
		}
	}
	return nil
}

func (Admin) Update(r *web.Request) *web.Response {
	actor := models.CurrentAdmin(r)
	accounts := model.Query[models.Admin]()
	adminUser, err := accounts.FromRoute(r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	if adminUser.IsSuperAdmin && !actor.IsSuperAdmin {
		return api.Fail(adminerr.SuperAdminRequired)
	}
	form, err := requests.ValidateAdminUpdate(r, adminUser.ID)
	if err != nil {
		return api.Fail(err)
	}
	self := actor.ID == adminUser.ID
	if self && form.Status == enums.StatusDisabled {
		return api.Fail(adminerr.CannotDisableSelf)
	}
	if self && !actor.IsSuperAdmin {
		if id, sent := form.DepartmentID.Get(); sent && id != adminUser.DepartmentID {
			return api.Fail(adminerr.DepartmentOutsideScope)
		}
	}

	values := db.Values{
		"username":      form.Username,
		"email":         form.Email,
		"department_id": form.DepartmentID,
		"mobile":        form.Mobile,
		"status":        form.Status,
	}
	if form.Password != "" {
		password, err := hash.Make(r, form.Password)
		if err != nil {
			return api.Fail(err)
		}
		values["password"] = password
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		n, err := accounts.WhereEq("id", adminUser.ID).
			WhereEqIf(!actor.IsSuperAdmin, "is_super_admin", false).
			WhereEqIf(form.DepartmentID.Present, "department_id", adminUser.DepartmentID).
			Update(ctx, values)
		if err != nil {
			return err
		}
		if n == 0 {
			return &db.NotFoundError{Table: "admin"}
		}
		if err := model.Refresh(ctx, &adminUser); err != nil {
			return err
		}
		if err := form.CheckLogin(ctx, adminUser); err != nil {
			return err
		}
		if form.Password != "" || form.Status == enums.StatusDisabled {
			if err := revokeAfterAccountChange(r.WithContext(ctx), adminUser.ID, form.Password != ""); err != nil {
				return err
			}
		}
		return syncAssignments(ctx, &adminUser, form.RoleIDs.Value, form.PositionIDs.Value)
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(adminUser)
}

func (Admin) Destroy(r *web.Request) *web.Response {
	err := db.Transaction(r, func(ctx context.Context) error {
		adminUser, err := model.Query[models.Admin]().LockForUpdate().FromRoute(r.WithContext(ctx), "id")
		if err != nil {
			return err
		}
		if adminUser.IsSuperAdmin {
			return adminerr.CannotDeleteSuperAdmin
		}
		if err := syncAssignments(ctx, &adminUser, []int64{}, []int64{}); err != nil {
			return err
		}
		return model.Delete(ctx, &adminUser)
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
