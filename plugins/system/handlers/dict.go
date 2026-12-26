package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/enums"
	admin "plugins/admin/models"
	"plugins/system/handlers/requests"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type Dict struct{}

func (Dict) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.DictFilters]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(); err != nil {
		return api.Fail(err)
	}
	q := model.Query[models.Dict]().Scope(f.Apply).OrderByDesc("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}

func (Dict) Store(r *web.Request) *web.Response {
	in, err := r.Validate[requests.StoreDict]()
	if err != nil {
		return api.Fail(err)
	}
	dict := models.Dict{Name: in.Name, Code: in.Code, Description: in.Description.Value,
		Status: enums.StatusEnabled, CreatorID: admin.CurrentAdmin(r).ID}
	err = model.Create(r, &dict)
	if db.IsUniqueViolation(err) {
		return api.Fail(systemerr.DictCodeTaken)
	}
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(dict)
}

func (Dict) Update(r *web.Request) *web.Response {
	in, err := r.Validate[requests.DictForm]()
	if err != nil {
		return api.Fail(err)
	}
	dict, err := updateDict(r, in)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(dict)
}

type DictStatus struct{}

func (DictStatus) Update(r *web.Request) *web.Response {
	in, err := r.Validate[requests.StatusForm]()
	if err != nil {
		return api.Fail(err)
	}
	dict, err := model.FromRoute[models.Dict](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	if err := model.Update(r, &dict, db.Values{"status": in.Status}); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func updateDict(r *web.Request, in requests.DictForm) (models.Dict, error) {
	dict, err := model.FromRoute[models.Dict](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return models.Dict{}, err
	}
	if in.Code.Present {
		return models.Dict{}, systemerr.DictCodeLocked
	}
	err = model.Update(r, &dict, db.Values{
		"name": in.Name, "description": in.Description,
	})
	return dict, err
}

func (Dict) Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	err = models.DeleteEmptyDict(r, id)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
