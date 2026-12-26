package requests

import (
	"cmp"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
)

type DepartmentFilters struct {
	Name   string       `json:"name" description:"部门名称关键词"`
	Status enums.Status `json:"status" description:"1 启用，2 禁用"`
}

type DepartmentForm struct {
	id               int64
	originalParentID int64

	ParentID  *int64                        `json:"parent_id,omitempty" description:"上级部门 ID，0 表示顶级部门"`
	Name      string                        `json:"name" description:"部门名称，同级唯一"`
	Principal validation.Sometimes[*string] `json:"principal,omitzero" description:"负责人姓名"`
	Mobile    validation.Sometimes[*string] `json:"mobile,omitzero" description:"联系电话"`
	Email     validation.Sometimes[*string] `json:"email,omitzero" description:"联系邮箱"`
	Sort      validation.Sometimes[int32]   `json:"sort,omitzero" description:"排序值，较小的排在前面"`
}

func ValidateDepartment(r *web.Request, current models.Department) (DepartmentForm, error) {
	in := DepartmentForm{id: current.ID, originalParentID: current.ParentID}
	if err := r.WithContext(db.Writer(r)).ValidateInto(&in); err != nil {
		return in, err
	}
	in.ParentID = cmp.Or(in.ParentID, &current.ParentID)
	return in, current.CheckParent(r, *in.ParentID)
}

func (in *DepartmentForm) Rules() validation.Rules {
	parentID := cmp.Or(in.ParentID, &in.originalParentID)
	unique := model.Unique[models.Department]().Where("parent_id", *parentID).Ignore(in.id)
	return validation.For(in,
		rule.Field(&in.ParentID, rule.Min(0)),
		rule.Field(&in.Name, rule.Bail, rule.Required, rule.Max(128), unique.Message(adminerr.DepartmentNameTaken)),
		rule.Field(&in.Principal, rule.Max(64)),
		rule.Field(&in.Mobile, rule.Max(30)),
		rule.Field(&in.Email, rule.Bail, rule.Email, rule.Max(255)),
		rule.Field(&in.Sort, rule.Min(0)),
	)
}
