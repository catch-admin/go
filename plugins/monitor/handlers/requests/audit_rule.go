package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/middleware"
	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type RuleForm struct {
	Name          string                    `json:"name" description:"规则名称"`
	Type          enums.AuditType           `json:"type" description:"brute_force 登录失败，new_ip 新 IP，access_denied 拒绝访问，operation 自定义操作"`
	Level         enums.AuditLevel          `json:"level" description:"风险等级：low、medium、high、critical"`
	PluginID      string                    `json:"plugin_id,omitempty" description:"被审计的插件标识"`
	Action        string                    `json:"action,omitempty" description:"要匹配的操作标识"`
	Result        enums.AuditResult         `json:"result,omitempty" description:"操作结果：all、success、failure、denied"`
	GroupBy       enums.AuditGroup          `json:"group_by,omitempty" description:"分组方式：admin 按管理员，ip 按地址，admin_ip 按两者组合"`
	Threshold     validation.Sometimes[int] `json:"threshold" description:"触发规则的次数阈值"`
	WindowMinutes int                       `json:"window_minutes,omitempty" description:"统计窗口分钟数"`
	HistoryDays   int                       `json:"history_days,omitempty" description:"判断新 IP 的历史回溯天数"`
}

func (f *RuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(options.MaxRuleNameLength)),
		rule.Field(&f.Level, rule.Bail, rule.Required, rule.In(enums.AuditLevels()...).Message(monitorerr.InvalidRuleLevel)),
		rule.Field(&f.PluginID, rule.Max(64)),
		rule.Field(&f.Action, rule.Max(191)),
	)
}

func ValidateAuditRule(r *web.Request, kind enums.AuditType) (models.AuditRule, error) {
	f, err := r.Validate[RuleForm]()
	if err != nil {
		return models.AuditRule{}, err
	}
	row := models.AuditRule{
		Type: f.Type, Name: f.Name, Level: f.Level, Enabled: true,
		PluginID: f.PluginID, Action: f.Action, Result: f.Result, GroupBy: f.GroupBy,
		Threshold: f.Threshold.Value, WindowMinutes: f.WindowMinutes, HistoryDays: f.HistoryDays,
	}
	if kind != "" && kind != f.Type {
		return row, api.FieldError("type", monitorerr.InvalidRuleType)
	}
	if f.Type == enums.AuditNewIP && !f.Threshold.Present {
		row.Threshold = 1
	}
	return row, ValidateRuleConditions(r, row)
}

func ValidateRuleConditions(r *web.Request, row models.AuditRule) error {
	if err := row.ValidateConditions(r); err != nil || row.Type != enums.AuditOperation {
		return err
	}
	logged, err := middleware.LogActionsByPlugin(r)
	if err != nil {
		return err
	}
	actions := logged[row.PluginID]
	if len(actions) == 0 {
		return api.FieldError("plugin_id", monitorerr.UnsupportedOperationScope)
	}
	if _, ok := actions[row.Action]; row.Action != "" && !ok {
		return api.FieldError("action", monitorerr.UnsupportedOperationScope)
	}
	return nil
}
