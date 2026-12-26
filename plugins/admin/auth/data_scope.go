package auth

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/enums"
	"plugins/admin/models"
)

type AdminScope struct {
	ActorID      int64
	IsSuperAdmin bool
	All          bool
	self         bool
	departments  []int64
}

// ScopedQuery limits ownerColumn to admins visible for the current route name.
// For routes that reuse another action, pass its key to VisibleAdmins instead.
func ScopedQuery[T any](r *web.Request, ownerColumn string) (*model.Builder[T], error) {
	scope, err := VisibleAdmins(r, r.Route().Name)
	if err != nil {
		return nil, err
	}
	return scope.Apply(model.Query[T](), ownerColumn), nil
}

// VisibleAdmins combines only roles that grant this action.
func VisibleAdmins(ctx context.Context, key string) (AdminScope, error) {
	account, err := Current(ctx)
	if err != nil {
		return AdminScope{}, err
	}
	grants, err := grantsFor(ctx, actionKey{account.ID, key, account.IsSuperAdmin})
	if err != nil {
		return AdminScope{}, err
	}

	scope := AdminScope{ActorID: account.ID, IsSuperAdmin: account.IsSuperAdmin}
	var customRoles []int64
	var subtree bool
	for _, g := range grants {
		switch g.DataRange {
		case enums.DataRangeAll:
			scope.All = true
			return scope, nil
		case enums.DataRangeSelf:
			scope.self = true
		case enums.DataRangeCustom:
			customRoles = append(customRoles, g.ID)
		case enums.DataRangeDepartment:
			if account.DepartmentID > 0 {
				scope.departments = append(scope.departments, account.DepartmentID)
			}
		case enums.DataRangeDepartmentAndDescendants:
			subtree = account.DepartmentID > 0
		}
	}
	if len(customRoles) > 0 {
		ids, err := model.Query[models.Department]().HasWhere("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
			return q.WhereIn("id", customRoles)
		}).Pluck[int64](db.Writer(ctx), "id")
		if err != nil {
			return AdminScope{}, err
		}
		scope.departments = append(scope.departments, ids...)
	}
	if subtree {
		ids, err := models.SubtreeIDs[models.Department](ctx, account.DepartmentID)
		if err != nil {
			return AdminScope{}, err
		}
		scope.departments = append(scope.departments, ids...)
	}
	slices.Sort(scope.departments)
	scope.departments = slices.Compact(scope.departments)
	return scope, nil
}

func (s AdminScope) Query() *model.Builder[models.Admin] {
	q := model.Query[models.Admin]()
	if s.All {
		return q
	}
	return q.WhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
		q = q.WhereIn("department_id", s.departments)
		if s.self {
			q = q.OrWhereEq("id", s.ActorID)
		}
		return q
	})
}

func (s AdminScope) AllowsDepartment(id int64) bool {
	return s.All || slices.Contains(s.departments, id)
}

// Apply constrains all existing filters, including top-level OR branches.
func (s AdminScope) Apply[T any](q *model.Builder[T], ownerColumn string) *model.Builder[T] {
	if s.All {
		return q
	}
	return q.Scope(func(q *model.Builder[T]) *model.Builder[T] {
		return q.WhereIn(ownerColumn, s.Query().Select("id"))
	})
}
