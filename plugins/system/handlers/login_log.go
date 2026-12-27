package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type LoginLog struct{}

func (LoginLog) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.LoginLogFilters]()
	if err != nil {
		return api.Fail(err)
	}
	q := models.VisibleLoginLogs(*models.CurrentAdmin(r)).Scope(f.Apply).OrderByDesc("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}
