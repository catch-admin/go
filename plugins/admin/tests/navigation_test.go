package admin_test

import (
	"testing"

	"go.laravel.com/db"
	"plugins/internal/plugintest"
)

func TestAdminMenuAndActionsAreGrantedIndependently(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	plugintest.GrantMemberPermissions(t, manager,
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Access")),
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Admins")),
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.index")),
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.update")),
	)

	member.GetJSON("/admin/user/info").AssertOK().
		AssertJSONCount("data.menus", 1).
		AssertJSONPath("data.menus.0.name", "Access").
		AssertJSONPath("data.menus.0.path", "/access").
		AssertJSONPath("data.menus.0.meta.title", "权限管理").
		AssertJSONCount("data.menus.0.children", 1).
		AssertJSONPath("data.menus.0.children.0.id", plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Admins"))).
		AssertJSONPath("data.menus.0.children.0.type", 2).
		AssertJSONPath("data.menus.0.children.0.name", "Admins").
		AssertJSONPath("data.menus.0.children.0.path", "/system/admins").
		AssertJSONPath("data.menus.0.children.0.component", "/plugins/admin/admin").
		AssertJSONMissingPath("data.menus.0.children.0.children").
		AssertJSONPath("data.actions", []string{"permission.admins.index", "permission.admins.update"})
	member.GetJSON("/admin/admins?keyword=member").AssertOK().AssertJSONCount("data.0.role_ids", 1)
}

func TestActionAloneDoesNotGrantItsPageOrListAccess(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	const key = "permission.admins.store"
	plugintest.GrantMemberPermissions(t, manager, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", key)))
	member.GetJSON("/admin/user/info").AssertOK().
		AssertJSONCount("data.menus", 0).
		AssertJSONPath("data.actions", []string{key})
	member.GetJSON("/admin/admins").AssertForbidden()
}

func TestPageIDDoesNotGrantItsActions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	page := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Admins"))
	plugintest.GrantMemberPermissions(t, manager, page)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.actions", 0).
		AssertJSONCount("data.menus", 1).AssertJSONPath("data.menus.0.id", page)
	member.GetJSON("/admin/admins").AssertForbidden()
}
