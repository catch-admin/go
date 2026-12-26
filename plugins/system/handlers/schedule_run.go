package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	admin "plugins/admin/models"
	"plugins/system/handlers/requests"
	"plugins/system/internal/schedules"
	"plugins/system/models"
)

type ScheduleRun struct{}

func (ScheduleRun) Store(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Schedule](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	run, err := schedules.Run(r, row, admin.CurrentAdmin(r).ID)
	if err != nil {
		return api.Fail(err)
	}
	if run.Status == "failed" {
		return api.Fail(run.Error)
	}
	return api.OK(nil)
}

func (ScheduleRun) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.ScheduleRunFilters]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(); err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.ScheduleRun]().Scope(f.Apply).OrderByDesc("started_at").OrderByDesc("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}
