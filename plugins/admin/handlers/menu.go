package handlers

import (
	"context"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/tree"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type Menu struct{}

type MenuList struct {
	Menus []*tree.Node[models.Permission] `json:"menus"`
	Keys  []string                        `json:"keys"`
}

func (Menu) Index(r *web.Request) *web.Response {
	menus, err := models.PermissionTree(r)
	if err != nil {
		return api.Fail(err)
	}

	keys := catchadmin.From(r).Catalog().PermissionKeys()
	return api.OK(MenuList{Menus: menus, Keys: keys})
}

func (Menu) Show(r *web.Request) *web.Response {
	node, err := model.FromRoute[models.Permission](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(node)
}

func (Menu) Store(r *web.Request) *web.Response {
	in, err := r.Validate[requests.Menu]()
	if err != nil {
		return api.Fail(err)
	}
	node, err := in.Permission(r, models.Permission{})
	if err != nil {
		return api.Fail(err)
	}
	err = model.Create(r, &node)
	if db.IsUniqueViolation(err) {
		return api.Fail(adminerr.RouteAlreadyExists)
	}
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(node)
}

func (Menu) Update(r *web.Request) *web.Response {
	node, err := model.FromRoute[models.Permission](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	in, err := r.Validate[requests.Menu]()
	if err != nil {
		return api.Fail(err)
	}
	next, err := in.Permission(r, node)
	if err != nil {
		return api.Fail(err)
	}
	values := db.Values{
		"parent_id": in.ParentID, "title": next.Title, "name": next.Name,
		"path": next.Path, "component": next.Component, "plugin_id": next.PluginID,
		"icon": next.Icon, "sort": in.Sort, "hidden": in.Hidden,
		"status": in.Status, "meta": next.Meta,
	}
	previousStatus := node.Status
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &node, values); err != nil || node.Status == previousStatus {
			return err
		}
		ids, err := models.SubtreeIDs[models.Permission](ctx, node.ID)
		if err != nil || len(ids) == 1 {
			return err
		}
		_, err = model.Query[models.Permission]().WhereIn("id", ids[1:]).Update(ctx, db.Values{"status": node.Status})
		return err
	})
	if db.IsUniqueViolation(err) {
		return api.Fail(adminerr.RouteAlreadyExists)
	}
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(node)
}

func (Menu) Destroy(r *web.Request) *web.Response {
	node, err := model.FromRoute[models.Permission](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}

	hasChildren, err := models.HasChildren[models.Permission](r, node.ID)
	if err != nil {
		return api.Fail(err)
	}
	if hasChildren {
		return api.Fail(adminerr.MenuHasChildren)
	}

	if err := model.Delete(r, &node); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
