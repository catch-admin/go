package handlers

import (
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	admin "plugins/admin/models"
	"plugins/monitor/enums"
	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/audit"
	"plugins/monitor/internal/ipmask"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
)

type AuditEvent struct{}
type AuditSummary struct{}
type AuditAction struct{}
type AuditAnalysis struct{}

type AnalysisResult struct {
	Hours int       `json:"hours"`
	AsOf  time.Time `json:"as_of"`
}

type ActionResult struct {
	Status  enums.AuditStatus `json:"status"`
	Version int               `json:"version"`
}

func (AuditAnalysis) Store(r *web.Request) *web.Response {
	now := date.Now(r).UTC()
	cfg, err := options.Current(r)
	if err != nil {
		return api.Fail(err)
	}
	if err := audit.ReplayRange(r, now.Add(-time.Duration(cfg.AnalysisHours)*time.Hour), now); err != nil {
		return api.Fail(err)
	}
	return api.OK(AnalysisResult{AsOf: now, Hours: cfg.AnalysisHours})
}

func mask(v *string) *string {
	if v == nil {
		return nil
	}
	chars := []rune(*v)
	if len(chars) < 2 {
		return new("***")
	}
	return new(string(chars[0]) + "***")
}

func summaryRow(e models.AuditEvent) models.AuditEvent {
	e.Username = mask(e.Username)
	if e.IP != nil {
		e.IP = new(ipmask.Audit(*e.IP))
	}
	e.AdminID = nil
	e.Path = nil
	e.Module = nil
	e.Method = nil
	return e
}

func (AuditEvent) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.AuditQuery]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(r); err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.AuditEvent]().Scope(f.Apply).OrderByDesc("last_at").OrderByDesc("id")
	page, err := q.Paginate(db.Writer(r), f.Page)
	if err != nil {
		return api.Fail(err)
	}
	return api.Page(page.Map(summaryRow), nil)
}

func (AuditEvent) Show(r *web.Request) *web.Response {
	before, err := requests.BeforeActionID(r)
	if err != nil {
		return api.Fail(err)
	}
	detail, err := models.GetAuditDetail(r, r.PathValue("no"), before, *admin.CurrentAdmin(r))
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(detail)
}

func (AuditAction) Store(r *web.Request) *web.Response {
	f, err := r.Validate[requests.AuditAction]()
	if err != nil {
		return api.Fail(err)
	}

	actor := admin.CurrentAdmin(r)
	entry := models.AuditAction{
		Action: f.Action, OperatorID: actor.ID, OperatorName: actor.Username,
	}
	if f.Remark != "" {
		entry.Remark = &f.Remark
	}

	e, err := audit.ApplyAction(r, r.PathValue("no"), f.Version, entry)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(ActionResult{Status: e.Status, Version: e.Version})
}

func (AuditSummary) Show(r *web.Request) *web.Response {
	summary, err := models.GetAuditSummary(r, date.Now(r).UTC())
	if err != nil {
		return api.Fail(err)
	}
	for i, event := range summary.Recent {
		summary.Recent[i] = summaryRow(event)
	}
	for i, source := range summary.TopIPs {
		summary.TopIPs[i].IP = ipmask.Audit(source.IP)
	}
	return api.OK(summary)
}
