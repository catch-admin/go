package requests

import (
	"go.catchadmin.com/catchadmin/resource"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/system/models"
)

type StoreDict = dictForm[string]
type DictForm = dictForm[validation.Sometimes[string]]

type dictForm[T any] struct {
	Name        T                             `json:"name" description:"字典名称"`
	Code        T                             `json:"code" description:"字典编码，仅创建时填写"`
	Description validation.Sometimes[*string] `json:"description" description:"字典说明"`
}

func (f *dictForm[T]) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required.Message("system.dict.name_required"), rule.Max(128)),
		rule.Field(&f.Code, rule.Bail, rule.Required.Message("system.dict.code_required"), rule.Max(64)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

type StoreDictItem = dictItemForm[string]
type DictItemForm = dictItemForm[validation.Sometimes[string]]

type dictItemForm[T any] struct {
	DictItemFields[T]
	DictID validation.Sometimes[int64] `json:"dict_id" description:"所属字典不可修改，更新时省略"`
}

type DictItemFields[T any] struct {
	Label       T                             `json:"label" description:"选项显示文字"`
	Value       T                             `json:"value" description:"选项值，仅创建时填写"`
	TagType     validation.Sometimes[*string] `json:"tag_type" description:"标签样式"`
	Sort        validation.Sometimes[int32]   `json:"sort" description:"排序值"`
	Description validation.Sometimes[*string] `json:"description" description:"字典项说明"`
}

func (f *dictItemForm[T]) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Bail, rule.Required.Message("system.dict.label_required"), rule.Max(128)),
		rule.Field(&f.Value, rule.Bail, rule.Required.Message("system.dict.value_required"), rule.Max(128),
			rule.Regex(`^[^\p{Cc}]+$`).Message("system.dict.invalid_value")),
		rule.Field(&f.TagType, rule.Max(12)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

type DictFilters struct {
	StatusFilters
	Keyword string `json:"keyword" description:"字典名称或编码关键词"`
}

func (f DictFilters) Apply(q *model.Builder[models.Dict]) *model.Builder[models.Dict] {
	if f.Keyword != "" {
		pattern := resource.Contains.LikePattern(f.Keyword)
		q = q.WhereGroup(func(q *model.Builder[models.Dict]) *model.Builder[models.Dict] {
			return q.WhereLike("name", pattern, false).OrWhereLike("code", pattern, false)
		})
	}
	return q.WhereEqIf(f.Status != "", "status", f.status())
}

type DictItemFilters struct {
	StatusFilters
	Label string `json:"label" description:"标签关键词"`
	Value string `json:"value" description:"精确匹配的选项值"`
}

func (f DictItemFilters) Apply(q *model.Builder[models.DictItem]) *model.Builder[models.DictItem] {
	return q.WhereContainsIf(f.Label != "", "label", f.Label).
		WhereEqIf(f.Value != "", "value", f.Value).
		WhereEqIf(f.Status != "", "status", f.status())
}

type DictOptionFilters struct {
	Value  string   `json:"current_value" description:"单选回显值"`
	Values []string `json:"current_values" description:"多选回显值列表"`
}
