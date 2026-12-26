package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type Department struct{}

func (Department) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.DepartmentFilters]()
	if err != nil {
		return api.Fail(err)
	}
	tree, err := models.DepartmentTree(r, f.Name, f.Status)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(tree)
}

func (Department) Show(r *web.Request) *web.Response {
	department, err := model.FromRoute[models.Department](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(department)
}

func (Department) Store(r *web.Request) *web.Response {
	in, err := requests.ValidateDepartment(r, models.Department{})
	if err != nil {
		return api.Fail(err)
	}
	department := models.Department{
		ParentID: *in.ParentID, Name: in.Name, Sort: in.Sort.Value,
		Principal: in.Principal.Value, Mobile: in.Mobile.Value, Email: in.Email.Value,
		CreatorID: models.CurrentAdmin(r).ID,
	}
	if err := model.Create(r, &department); err != nil {
		return api.Fail(err)
	}
	return api.OK(department)
}

func (Department) Update(r *web.Request) *web.Response {
	current, err := model.FromRoute[models.Department](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	in, err := requests.ValidateDepartment(r, current)
	if err != nil {
		return api.Fail(err)
	}
	if err := model.Update(r, &current, db.Values{
		"parent_id": *in.ParentID, "name": in.Name, "sort": in.Sort,
		"principal": in.Principal, "mobile": in.Mobile, "email": in.Email,
	}); err != nil {
		return api.Fail(err)
	}
	return api.OK(current)
}

func (Department) Destroy(r *web.Request) *web.Response {
	department, err := model.FromRoute[models.Department](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	hasChildren, err := models.HasChildren[models.Department](r, department.ID)
	if err != nil {
		return api.Fail(err)
	}
	if hasChildren {
		return api.Fail(adminerr.DepartmentHasChildren)
	}
	inUse, err := model.Query[models.Department]().WhereEq("id", department.ID).
		WhereGroup(func(q *model.Builder[models.Department]) *model.Builder[models.Department] {
			return q.Has("admins").OrHas("roles")
		}).Exists(db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	if inUse {
		return api.Fail(adminerr.DepartmentInUse)
	}
	if err := model.Delete(r, &department); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func (Department) Enable(r *web.Request) *web.Response {
	department, err := model.FromRoute[models.Department](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	ids, err := models.SubtreeIDs[models.Department](r, department.ID)
	if err != nil {
		return api.Fail(err)
	}
	status := department.Status.Toggle()
	if _, err := model.Query[models.Department]().WhereIn("id", ids).Update(r, db.Values{"status": status}); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
