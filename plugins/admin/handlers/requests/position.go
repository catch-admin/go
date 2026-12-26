package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
)

type PositionFilters struct {
	api.PageParams
	PositionOptionFilters
}

type PositionOptionFilters struct {
	Name   string       `json:"name,omitzero" description:"岗位名称关键词"`
	Status enums.Status `json:"status,omitzero" description:"1 启用，2 禁用"`
}

func (f PositionOptionFilters) Apply(q *model.Builder[models.Position]) *model.Builder[models.Position] {
	if f.Name != "" {
		q = q.WhereLike("name", "%"+f.Name+"%", false)
	}
	return q.WhereEqIf(f.Status != 0, "status", f.Status)
}

type UpdatePosition struct {
	id          int64
	Name        string                        `json:"name" description:"岗位名称"`
	Code        validation.Sometimes[*string] `json:"code,omitzero" description:"岗位编码"`
	Description validation.Sometimes[*string] `json:"description,omitzero" description:"岗位说明"`
	Sort        validation.Sometimes[int32]   `json:"sort,omitzero" description:"岗位排序值"`
}

type StorePosition struct {
	UpdatePosition
	Status validation.Sometimes[enums.Status] `json:"status,omitzero" description:"1 启用，2 禁用"`
}

func ValidatePositionUpdate(r *web.Request, id int64) (UpdatePosition, error) {
	form := UpdatePosition{id: id}
	err := r.WithContext(db.Writer(r)).ValidateInto(&form)
	return form, err
}

func (in *UpdatePosition) Rules() validation.Rules {
	unique := model.Unique[models.Position]().Ignore(in.id)
	return validation.For(in,
		rule.Field(&in.Name, rule.Bail, rule.Required, rule.Max(128)).Label("admin.position.name"),
		rule.Field(&in.Code, rule.Bail, rule.Max(128),
			unique.Message(adminerr.PositionCodeTaken),
		).Label("admin.position.code"),
		rule.Field(&in.Description, rule.Max(1000)).Label("admin.position.description"),
		rule.Field(&in.Sort, rule.Min(0)).Label("admin.position.sort"),
	)
}

func (in *StorePosition) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.Status, rule.In(enums.StatusEnabled, enums.StatusDisabled).Message("admin.position.status")),
	)
}
