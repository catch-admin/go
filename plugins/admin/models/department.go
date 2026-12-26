package models

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.catchadmin.com/catchadmin/tree"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
)

type Department struct {
	model.Model

	ID        int64        `json:"id"`
	ParentID  int64        `json:"parent_id" db:",default"`
	Name      string       `json:"name"`
	Principal *string      `json:"principal"`
	Mobile    *string      `json:"mobile"`
	Email     *string      `json:"email"`
	Status    enums.Status `json:"status" db:",default"`
	Sort      int32        `json:"sort" db:",default"`
	CreatorID int64        `json:"creator_id" db:",default"`
	CreatedAt *time.Time   `json:"created_at"`
	UpdatedAt *time.Time   `json:"updated_at"`
	DeletedAt *time.Time   `json:"-"`

	Parent   *Department  `json:"-" model:"belongs_to"`
	Children []Department `json:"-" model:"has_many,foreign_key=parent_id"`
	Creator  *Admin       `json:"-" model:"belongs_to"`
	Admins   []Admin      `json:"-" model:"has_many"`
	Roles    []Role       `json:"-" model:"belongs_to_many,table=admin_role_has_departments"`
}

func (*Department) TableName() string { return "admin_departments" }

func DepartmentTree(ctx context.Context, name string, status enums.Status) ([]*tree.Node[Department], error) {
	rows, err := model.Query[Department]().OrderBy("sort").OrderBy("id").Get(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	roots, err := tree.Build(rows, int64(0), func(d Department) int64 { return d.ID }, func(d Department) int64 { return d.ParentID })
	if err != nil || name == "" && status == 0 {
		return roots, err
	}
	return filterDepartments(roots, strings.ToLower(name), status), nil
}

func filterDepartments(nodes []*tree.Node[Department], name string, status enums.Status) []*tree.Node[Department] {
	return slices.DeleteFunc(nodes, func(node *tree.Node[Department]) bool {
		node.Children = filterDepartments(node.Children, name, status)
		d := node.Value
		matches := (status == 0 || d.Status == status) &&
			(name == "" || strings.Contains(strings.ToLower(d.Name), name))
		return !matches && len(node.Children) == 0
	})
}

func (d *Department) CheckParent(ctx context.Context, parentID int64) error {
	if d.ParentID == parentID {
		return nil
	}
	return tree.CheckAncestors[Department](db.Writer(ctx), d.ID, parentID, adminerr.ParentNotFound, adminerr.ParentCycle)
}
