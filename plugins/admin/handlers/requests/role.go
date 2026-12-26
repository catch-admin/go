package requests

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/models"
)

type Role struct {
	id            int64
	ParentID      *int64                        `json:"parent_id,omitempty" description:"上级角色 ID，0 表示顶级"`
	Code          string                        `json:"code" description:"角色编码"`
	Name          string                        `json:"name" description:"角色名称"`
	PermissionIDs validation.Sometimes[[]int64] `json:"permission_ids" description:"授权的菜单及操作权限 ID 列表"`
}

func ValidateRole(r *web.Request, current models.Role) (Role, error) {
	in := Role{id: current.ID}
	if err := r.WithContext(db.Writer(r)).ValidateInto(&in); err != nil {
		return in, err
	}
	if in.ParentID == nil {
		in.ParentID = &current.ParentID
	}
	if err := current.CheckParent(r, *in.ParentID); err != nil {
		return in, err
	}
	permissions := model.Query[models.Permission]()
	missing := adminerr.PermissionNotFound
	if *in.ParentID != 0 {
		permissions = permissions.WhereRelationEq("roles", "id", *in.ParentID)
		missing = adminerr.PermissionOutsideParent
	}
	if err := validateIDs(r, &in.PermissionIDs, permissions, missing); err != nil {
		return in, err
	}
	return in, nil
}

func (in *Role) Rules() validation.Rules {
	unique := model.Unique[models.Role]()
	if in.id != 0 {
		unique = unique.Ignore(in.id)
	}
	return validation.For(in,
		rule.Field(&in.Code, rule.Bail, rule.Required, rule.Max(128), unique.Message(adminerr.RoleCodeTaken)),
		rule.Field(&in.Name, rule.Bail, rule.Required, rule.Max(128)),
		rule.Field(&in.PermissionIDs, rule.When(in.PermissionIDs.Value == nil, rule.Required), rule.Each(rule.Required, rule.Min(1))),
	)
}
