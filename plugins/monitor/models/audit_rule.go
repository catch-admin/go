package models

import (
	"context"
	"math"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
	"plugins/monitor/monitorerr"
)

type AuditRule struct {
	model.Model

	ID            int64             `json:"-"`
	RuleKey       string            `json:"id"`
	Name          string            `json:"name"`
	Type          enums.AuditType   `json:"type"`
	PluginID      string            `json:"plugin_id"`
	Action        string            `json:"action"`
	Result        enums.AuditResult `json:"result"`
	GroupBy       enums.AuditGroup  `json:"group_by"`
	WindowMinutes int               `json:"window_minutes"`
	HistoryDays   int               `json:"history_days"`
	Threshold     int               `json:"threshold"`
	Level         enums.AuditLevel  `json:"level"`
	Enabled       bool              `json:"enabled"`
}

func (*AuditRule) TableName() string { return "monitor_audit_rules" }

// ValidateConditions checks the saved configuration without requiring the source plugin to still be active.
func (r AuditRule) ValidateConditions(ctx context.Context) error {
	operation := r.Type == enums.AuditOperation
	single := operation && r.Threshold == 1
	history := rule.Size(0).Message(monitorerr.UnexpectedHistoryDays)
	threshold := rule.Between(1, math.MaxInt32)
	window := rule.In(options.RuleWindows()...)
	if r.Type == enums.AuditNewIP {
		history = rule.Between(1, options.MaxHistoryDays).Message(monitorerr.InvalidHistoryDays)
		threshold = rule.Size(1)
	}
	if single || r.Type == enums.AuditNewIP {
		window = rule.Size(0)
	}
	invalid, err := validation.Validate(ctx, &r,
		rule.Field(&r.Name, rule.Required.Message(monitorerr.InvalidRuleName)),
		rule.Field(&r.Type, rule.Bail, rule.Required.Message(monitorerr.InvalidRuleType),
			rule.In(enums.AuditTypes()...).Message(monitorerr.InvalidRuleType)),
		rule.Field(&r.HistoryDays, history),
		rule.Field(&r.Threshold, threshold.Message(monitorerr.InvalidWindowOrThreshold)),
		rule.Field(&r.WindowMinutes, window.Message(monitorerr.InvalidWindowOrThreshold)),
		rule.Field(&r.PluginID, rule.When(operation, rule.Required.Message(monitorerr.OperationScopeRequired))),
		rule.Field(&r.Result, rule.Bail, rule.Message(
			rule.When(operation, rule.Required, rule.In(enums.AuditResults()...)), monitorerr.OperationResultRequired)),
		rule.Field(&r.GroupBy, rule.Bail, rule.Message(
			rule.When(operation && !single, rule.Required, rule.In(enums.AuditGroups()...)), monitorerr.GroupByRequired)),
	)
	if err != nil {
		return err
	}
	if r.Type.IsBuiltin() && (r.Result != "" || r.GroupBy != "" || r.PluginID != "" || r.Action != "") {
		invalid.Add("type", lang.Get(ctx, monitorerr.UnsupportedOperationScope))
	}
	if single && r.GroupBy != "" {
		invalid.Add("group_by", lang.Get(ctx, monitorerr.UnexpectedGroupBy))
	}
	return monitorerr.InvalidFields(invalid)
}

func EnabledAuditRules(ctx context.Context) ([]AuditRule, error) {
	return model.Query[AuditRule]().WhereEq("enabled", true).OrderBy("id").Get(db.Writer(ctx))
}
