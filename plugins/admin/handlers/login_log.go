package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type MyLoginLog struct{}

func (MyLoginLog) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.LoginLogFilters]()
	if err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.LoginLog]().
		WhereEq("admin_id", models.CurrentAdmin(r).ID).
		Scope(f.Apply).
		OrderByDesc("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}
