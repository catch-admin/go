package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/admin/models"
	"plugins/internal/settings"
	"plugins/system/handlers/requests"
)

type OperationLog struct{}

type OperationLogRow struct {
	models.OperationLog
	Slow bool `json:"slow"`
}

func (OperationLog) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.OperationLogFilters]()
	if err != nil {
		return api.Fail(err)
	}
	q, err := auth.ScopedQuery[models.OperationLog](r, "admin_id")
	if err != nil {
		return api.Fail(err)
	}
	q = q.WhereEqIf(f.Scope != "all", "admin_id", models.CurrentAdmin(r).ID).
		Scope(f.Apply).
		OrderByDesc("id")
	logs, err := settings.LogOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	page, err := q.Paginate(db.Writer(r), f.Page())
	if err != nil {
		return api.Fail(err)
	}
	return api.Page(page.Map(func(row models.OperationLog) OperationLogRow {
		return OperationLogRow{row, logs.SlowMS > 0 && row.Duration >= logs.SlowMS}
	}), nil)
}
