package models

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/tree"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
)

type Role struct {
	model.Model

	ID          int64           `json:"id"`
	ParentID    int64           `json:"parent_id"`
	Code        string          `json:"code"`
	Name        string          `json:"name"`
	DataRange   enums.DataRange `json:"data_range,omitzero" db:",default"`
	CreatedAt   *time.Time      `json:"created_at"`
	UpdatedAt   *time.Time      `json:"updated_at"`
	Permissions []Permission    `json:"-" model:"belongs_to_many,table=admin_role_has_permissions"`
	Departments []Department    `json:"-" model:"belongs_to_many,table=admin_role_has_departments"`
	Admins      []Admin         `json:"-" model:"belongs_to_many,table=admin_has_roles"`

	DepartmentIDs []int64 `json:"department_ids,omitzero" db:"-"`
}

func (*Role) TableName() string { return "admin_roles" }

func (role *Role) Deleting(ctx context.Context) error {
	for _, relation := range []string{"permissions", "admins", "departments"} {
		if _, err := model.Sync(ctx, role, relation, []int64{}); err != nil {
			return err
		}
	}
	return nil
}

func RoleTree(ctx context.Context) ([]*tree.Node[Role], error) {
	rows, err := model.Query[Role]().WithWhere("departments", func(q *model.Builder[Department]) *model.Builder[Department] {
		return q.OrderBy("id")
	}).OrderBy("id").Get(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	for i := range rows {
		for _, dept := range rows[i].Departments {
			rows[i].DepartmentIDs = append(rows[i].DepartmentIDs, dept.ID)
		}
	}
	return tree.Build(rows, int64(0),
		func(r Role) int64 { return r.ID },
		func(r Role) int64 { return r.ParentID },
	)
}

func (role *Role) PermissionIDs(ctx context.Context) ([]int64, error) {
	return model.Related[Permission](role, "permissions").OrderBy("id").Pluck[int64](db.Writer(ctx), "id")
}

func (role *Role) RevokeDescendantPermissions(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	roles, err := SubtreeIDs[Role](ctx, role.ID)
	if err != nil || len(roles) == 1 {
		return err
	}
	descendants := roles[1:]
	_, err = db.Table("admin_role_has_permissions").
		WhereIn("role_id", descendants).WhereIn("permission_id", ids).Delete(ctx)
	return err
}

func (role *Role) CheckParent(ctx context.Context, parentID int64) error {
	if role.ParentID == parentID {
		return nil
	}
	return tree.CheckAncestors[Role](db.Writer(ctx), role.ID, parentID, adminerr.UnknownParentRole, adminerr.RoleCycle)
}
