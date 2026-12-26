package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"plugins/monitor/enums"
	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type AuditRule struct{}
type AuditRuleStatus struct{}

type RuleRow struct {
	models.AuditRule
	CriticalMultiplier int `json:"critical_multiplier,omitzero"`
}

func summarizeRule(row models.AuditRule) RuleRow {
	result := RuleRow{AuditRule: row}
	if row.Type == enums.AuditBruteForce {
		result.CriticalMultiplier = options.BruteForceCriticalMultiplier
	}
	return result
}

type RuleEditor struct {
	RuleRow
	Policy options.RulePolicy `json:"policy"`
}

func editRule(row models.AuditRule) RuleEditor {
	return RuleEditor{summarizeRule(row), options.RuleMetadata()}
}

func (AuditRule) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.AuditRuleQuery]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(r); err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.AuditRule]().Scope(f.Apply).OrderByDesc("id")
	page, err := q.Paginate(db.Writer(r), f.Page)
	if err != nil {
		return api.Fail(err)
	}
	return api.Page(page.Map(summarizeRule), nil)
}

func currentRule(r *web.Request) (models.AuditRule, error) {
	return model.FromRouteBy[models.AuditRule](r.WithContext(db.Writer(r)), "id", "rule_key")
}

func (AuditRule) Show(r *web.Request) *web.Response {
	row, err := currentRule(r)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(editRule(row))
}

func (AuditRule) Store(r *web.Request) *web.Response {
	row, err := requests.ValidateAuditRule(r, enums.AuditOperation)
	if err != nil {
		return api.Fail(err)
	}
	row.RuleKey = str.UUID()
	if err := model.Create(r, &row); err != nil {
		return api.Fail(err)
	}
	return api.OK(row)
}

func (AuditRule) Update(r *web.Request) *web.Response {
	current, err := currentRule(r)
	if err != nil {
		return api.Fail(err)
	}
	next, err := requests.ValidateAuditRule(r, current.Type)
	if err != nil {
		return api.Fail(err)
	}
	if current.Type.IsBuiltin() {
		next.Name = current.Name
	}
	if err := model.Update(r, &current, db.Values{
		"name": next.Name, "level": next.Level, "threshold": next.Threshold,
		"window_minutes": next.WindowMinutes, "history_days": next.HistoryDays,
		"plugin_id": next.PluginID, "action": next.Action, "result": next.Result, "group_by": next.GroupBy,
	}); err != nil {
		return api.Fail(err)
	}
	return api.OK(summarizeRule(current))
}

func (AuditRule) Destroy(r *web.Request) *web.Response {
	current, err := currentRule(r)
	if err != nil {
		return api.Fail(err)
	}
	if current.Type != enums.AuditOperation {
		return api.Fail(monitorerr.CannotDeleteBuiltinRule)
	}
	if err := model.Delete(r, &current); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func (AuditRuleStatus) Update(r *web.Request) *web.Response {
	f, err := r.Validate[requests.RuleStatus]()
	if err != nil {
		return api.Fail(err)
	}
	current, err := currentRule(r)
	if err != nil {
		return api.Fail(err)
	}
	if current.Enabled == f.Enabled {
		return api.OK(summarizeRule(current))
	}
	if f.Enabled {
		if !current.Level.Valid() {
			return api.Fail(api.FieldError("level", monitorerr.InvalidRuleLevel))
		}
		if err := requests.ValidateRuleConditions(r, current); err != nil {
			return api.Fail(err)
		}
	}
	if err := model.Update(r, &current, db.Values{"enabled": f.Enabled}); err != nil {
		return api.Fail(err)
	}
	return api.OK(summarizeRule(current))
}
