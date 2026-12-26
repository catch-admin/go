package handlers

import (
	"cmp"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"plugins/admin/enums"
	"plugins/system/handlers/requests"
	"plugins/system/models"
)

type Schedule struct{}
type ScheduleHandler struct{}
type ScheduleStatus struct{}

func (ScheduleHandler) Index(r *web.Request) *web.Response {
	runtime := catchadmin.From(r)
	ids, err := runtime.ActiveIDs(r)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(runtime.Catalog().TaskHandlers(ids))
}

func (Schedule) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.ScheduleFilters]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(); err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.Schedule]().Scope(f.Apply).OrderByDesc("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}

func (Schedule) Store(r *web.Request) *web.Response {
	in, err := r.Validate[requests.ScheduleForm]()
	if err != nil {
		return api.Fail(err)
	}
	item := models.Schedule{Name: in.Name, Handler: in.Handler, Cron: in.Cron, Params: *cmp.Or(in.Params.Value, new(string)), Status: enums.StatusDisabled}
	if in.Options != nil {
		item.Options = db.NewJSON(*in.Options)
	}
	if err := model.Create(r, &item); err != nil {
		return api.Fail(err)
	}
	return api.OK(item)
}

func (Schedule) Update(r *web.Request) *web.Response {
	in, err := r.Validate[requests.ScheduleForm]()
	if err != nil {
		return api.Fail(err)
	}
	item, err := model.FromRoute[models.Schedule](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	values := db.Values{
		"name": in.Name, "handler": in.Handler, "cron": in.Cron,
	}
	if in.Params.Present {
		values["params"] = *cmp.Or(in.Params.Value, new(string))
	}
	if in.Options != nil {
		values["options"] = db.NewJSON(*in.Options)
	}
	if err := model.Update(r, &item, values); err != nil {
		return api.Fail(err)
	}
	return api.OK(item)
}

func (ScheduleStatus) Update(r *web.Request) *web.Response {
	in, err := r.Validate[requests.StatusForm]()
	if err != nil {
		return api.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	values := db.Values{"status": in.Status}
	if in.Status == enums.StatusDisabled {
		n, err := model.Query[models.Schedule]().WhereEq("id", id).Update(r, values)
		if err != nil {
			return api.Fail(err)
		}
		if n == 0 {
			return api.Fail(&db.NotFoundError{Table: "admin_schedules"})
		}
		return api.OK(nil)
	}
	item, err := model.Find[models.Schedule](db.Writer(r), id)
	if err != nil {
		return api.Fail(err)
	}
	form := requests.ScheduleForm{
		Name: item.Name, Handler: item.Handler, Cron: item.Cron,
		Params:  validation.Sometimes[*string]{Value: &item.Params, Present: true},
		Options: &item.Options.V,
	}
	invalid, err := validation.Validate(r, &form)
	if err != nil {
		return api.Fail(err)
	}
	if len(invalid) > 0 {
		return api.Fail(&web.InputError{Fields: invalid})
	}
	if err := model.Update(r, &item, values); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func (Schedule) Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Schedule](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	if err := model.Delete(r, &item); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
