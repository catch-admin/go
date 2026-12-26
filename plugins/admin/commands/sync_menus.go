package commands

import (
	"cmp"
	"context"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
)

type syncMenusCommand struct{}

func (syncMenusCommand) Name() string        { return "permission:sync:menus" }
func (syncMenusCommand) Description() string { return "Import new nodes from all registered plugins" }

func (syncMenusCommand) Run(ctx context.Context, _ *console.Console) error {
	return Sync(ctx)
}

// Sync imports missing defaults and preserves edits to existing nodes.
func Sync(ctx context.Context) error {
	return db.Transaction(ctx, syncMenus)
}

// SyncEnablingPlugin runs in the activation transaction.
func SyncEnablingPlugin(ctx context.Context, event plugin.Enabling) error {
	entry, ok := catchadmin.From(ctx).Catalog().Lookup(event.ID)
	if !ok {
		return plugin.ErrUnknown
	}
	return syncManifest(ctx, entry.Manifest)
}

func syncMenus(ctx context.Context) error {
	for _, entry := range catchadmin.From(ctx).Catalog().Entries() {
		if err := syncManifest(ctx, entry.Manifest); err != nil {
			return err
		}
	}
	return nil
}

func syncManifest(ctx context.Context, m plugin.Manifest) error {
	// A menu in another plugin can disappear when that plugin is disabled.
	represented := make(map[string]bool)
	if err := importMenus(ctx, m.ID, 0, "/", m.Menus, represented); err != nil {
		return err
	}
	parents := map[string]models.Permission{"": {Status: enums.StatusEnabled}}
	for _, key := range m.Permissions {
		if represented[key] {
			continue
		}
		name := m.PermissionMenus[key]
		parent, ok := parents[name]
		if !ok {
			page, err := model.Query[models.Permission]().WhereEq("name", name).WhereEq("type", enums.PermissionPage).First(ctx)
			if err != nil {
				return &commandError{kind: adminerr.MenuSyncFailed, cause: err}
			}
			parent = page
			parents[name] = parent
		}
		title := cmp.Or(m.PermissionTitles[key], key)
		if err := importAction(ctx, m.ID, parent, key, title, 0); err != nil {
			return err
		}
	}
	return nil
}

func importMenus(ctx context.Context, pluginID string, parentID int64, parentPath string, menus []plugin.Menu, represented map[string]bool) error {
	for index, menu := range menus {
		fullPath := menu.FullPath(parentPath)
		kind := enums.PermissionPage
		switch {
		case menu.IsIframe:
			kind = enums.PermissionIframe
		case menu.Meta.Link != "":
			kind = enums.PermissionExternal
		case menu.Component == "":
			kind = enums.PermissionDirectory
		}
		node, _, err := model.FirstOrCreate[models.Permission](ctx,
			db.Values{"plugin_id": pluginID, "name": menu.Name},
			db.Values{
				"parent_id": parentID, "type": kind, "title": menu.Title, "path": fullPath,
				"component": menu.Component, "sort": int32(index),
				"icon": menu.Icon, "hidden": menu.Hidden, "meta": db.NewJSON(menu.Meta),
			})
		if err != nil {
			laravel.Report(ctx, err)
			return &commandError{kind: adminerr.MenuSyncFailed, cause: err}
		}
		for i, a := range menu.Actions {
			represented[a.Permission] = true
			if err := importAction(ctx, pluginID, node, a.Permission, a.Title, int32(i)); err != nil {
				return err
			}
		}
		if err := importMenus(ctx, pluginID, node.ID, fullPath, menu.Children, represented); err != nil {
			return err
		}
	}
	return nil
}

func importAction(ctx context.Context, pluginID string, parent models.Permission, key, title string, sort int32) error {
	_, _, err := model.FirstOrCreate[models.Permission](ctx,
		db.Values{"plugin_id": pluginID, "parent_id": parent.ID, "type": enums.PermissionAction, "permission_key": key},
		db.Values{"title": title, "sort": sort, "status": parent.Status})
	if err != nil {
		laravel.Report(ctx, err)
		return &commandError{kind: adminerr.ActionSyncFailed, cause: err}
	}
	return nil
}
