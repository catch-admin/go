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

type DictItem struct{}

func (DictItem) Index(r *web.Request) *web.Response {
	dict, err := model.FromRoute[models.Dict](r.WithContext(db.Writer(r)), "dict")
	if err != nil {
		return api.Fail(err)
	}
	f, err := r.Query[requests.DictItemFilters]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(); err != nil {
		return api.Fail(err)
	}
	q := models.DictItems(dict.ID).Scope(f.Apply).OrderBy("sort").OrderBy("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}

func (DictItem) Store(r *web.Request) *web.Response {
	dictID, err := r.PathInt("dict")
	if err != nil {
		return api.Fail(err)
	}
	in, err := r.Validate[requests.StoreDictItem]()
	if err != nil {
		return api.Fail(err)
	}
	if in.DictID.Present {
		return api.Fail(systemerr.DictOwnerInPath)
	}
	item := models.DictItem{
		DictID:      dictID,
		Label:       in.Label,
		Value:       in.Value,
		TagType:     in.TagType.Value,
		Sort:        1,
		Status:      enums.StatusEnabled,
		Description: in.Description.Value,
		CreatorID:   admin.CurrentAdmin(r).ID,
	}
	if in.Sort.Present {
		item.Sort = in.Sort.Value
	}
	err = models.CreateDictItem(r, &item)
	if db.IsUniqueViolation(err) {
		return api.Fail(systemerr.DictValueTaken)
	}
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(item)
}

func (DictItem) Update(r *web.Request) *web.Response {
	in, err := r.Validate[requests.DictItemForm]()
	if err != nil {
		return api.Fail(err)
	}
	item, err := updateDictItem(r, in)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(item)
}

type DictItemStatus struct{}

func (DictItemStatus) Update(r *web.Request) *web.Response {
	in, err := r.Validate[requests.StatusForm]()
	if err != nil {
		return api.Fail(err)
	}
	dictID, err := r.PathInt("dict")
	if err != nil {
		return api.Fail(err)
	}
	item, err := models.DictItems(dictID).FromRoute(r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	if err := model.Update(r, &item, db.Values{"status": in.Status}); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func updateDictItem(r *web.Request, in requests.DictItemForm) (models.DictItem, error) {
	dictID, err := r.PathInt("dict")
	if err != nil {
		return models.DictItem{}, err
	}
	item, err := models.DictItems(dictID).FromRoute(r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return models.DictItem{}, err
	}
	if in.DictID.Present {
		return models.DictItem{}, systemerr.DictOwnerLocked
	}
	if in.Value.Present {
		return models.DictItem{}, systemerr.DictValueLocked
	}
	err = model.Update(r, &item, db.Values{
		"label": in.Label, "tag_type": in.TagType, "sort": in.Sort,
		"description": in.Description,
	})
	return item, err
}

func (DictItem) Destroy(r *web.Request) *web.Response {
	dictID, err := r.PathInt("dict")
	if err != nil {
		return api.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	deleted, err := models.DictItems(dictID).WhereEq("id", id).Delete(r)
	if err != nil {
		return api.Fail(err)
	}
	if deleted == 0 {
		return api.Fail(&db.NotFoundError{Table: "admin_dict_items"})
	}
	return api.OK(nil)
}
