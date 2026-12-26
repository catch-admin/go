package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/audit"
)

type AuditRulePreview struct{}

func (AuditRulePreview) Store(r *web.Request) *web.Response {
	span, err := requests.PreviewDuration(r)
	if err != nil {
		return api.Fail(err)
	}
	rule, err := requests.ValidateAuditRule(r, "")
	if err != nil {
		return api.Fail(err)
	}
	now := date.Now(r).UTC()
	result, err := audit.Preview(r, rule, now.Add(-span), now)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(result)
}
