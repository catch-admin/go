package requests

import (
	"context"
	"slices"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type AuditRuleQuery struct {
	PageQuery
	Name    string           `json:"name" description:"规则名称关键词"`
	Source  enums.RuleSource `json:"source" description:"builtin 内置，custom 自定义"`
	Enabled string           `json:"enabled" description:"1 启用，0 停用"`
}

func (f *AuditRuleQuery) Check(ctx context.Context) error {
	var invalid validation.Errors
	f.validatePage(ctx, &invalid)
	if f.Source != "" && f.Source != enums.RuleBuiltin && f.Source != enums.RuleCustom {
		invalid.Add("source", lang.Get(ctx, monitorerr.InvalidRuleSource))
	}
	if f.Enabled != "" && f.Enabled != "0" && f.Enabled != "1" {
		invalid.Add("enabled", lang.Get(ctx, monitorerr.InvalidRuleEnabled))
	}
	return monitorerr.InvalidFields(invalid)
}

func (f AuditRuleQuery) Apply(q *model.Builder[models.AuditRule]) *model.Builder[models.AuditRule] {
	q = q.WhereContainsIf(f.Name != "", "name", f.Name).
		WhereEqIf(f.Enabled != "", "enabled", f.Enabled == "1")
	switch f.Source {
	case enums.RuleBuiltin:
		return q.WhereIn("type", enums.BuiltinAuditTypes())
	case enums.RuleCustom:
		return q.WhereEq("type", enums.AuditOperation)
	}
	return q
}

type RulePreviewQuery struct {
	Hours int `json:"hours" description:"预览最近的小时数，可选 1、24、168"`
}

func PreviewDuration(r *web.Request) (time.Duration, error) {
	f, err := r.Query[RulePreviewQuery]()
	if err != nil {
		return 0, err
	}
	if !slices.Contains(options.PreviewHours(), f.Hours) {
		return 0, api.FieldError("hours", monitorerr.InvalidPreviewHours)
	}
	return time.Duration(f.Hours) * time.Hour, nil
}

type RuleStatus struct {
	Enabled bool `json:"enabled" description:"是否启用规则"`
}

func (f *RuleStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled, rule.Required.Message(monitorerr.RuleEnabledRequired)).Invalid(monitorerr.InvalidRuleEnabled),
	)
}
