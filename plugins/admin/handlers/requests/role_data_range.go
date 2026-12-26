package requests

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
)

type RoleDataRange struct {
	DataRange     enums.DataRange               `json:"data_range" description:"数据范围：0 未设置，1 全部，2 自定义，3 本人，4 本部门，5 本部门及下级"`
	DepartmentIDs validation.Sometimes[[]int64] `json:"department_ids" description:"自定义范围必填，仅包含选中的部门"`
}

func (in *RoleDataRange) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.DataRange, rule.Bail, rule.Required, rule.In(enums.DataRangeUnset, enums.DataRangeAll, enums.DataRangeCustom,
			enums.DataRangeSelf, enums.DataRangeDepartment, enums.DataRangeDepartmentAndDescendants)).Label("admin.role.scope_options"),
		rule.Field(&in.DepartmentIDs, rule.When(in.DepartmentIDs.Value == nil, rule.Required), rule.Each(rule.Required, rule.Min(1))).Label("admin.role.choose"),
	)
}

func ValidateRoleDataRange(r *web.Request) (RoleDataRange, error) {
	in, err := r.Validate[RoleDataRange]()
	if err != nil {
		return in, err
	}
	if in.DataRange != enums.DataRangeCustom {
		if len(in.DepartmentIDs.Value) > 0 {
			return in, adminerr.UnexpectedDepartments
		}
		return in, nil
	}
	if len(in.DepartmentIDs.Value) == 0 {
		return in, adminerr.CustomDepartmentsRequired
	}
	err = validateIDs(r, &in.DepartmentIDs, model.Query[models.Department](), adminerr.DepartmentNotFound)
	return in, err
}
