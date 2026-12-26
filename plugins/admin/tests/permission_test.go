package admin_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"

	"plugins/admin/adminerr"
	"plugins/admin/commands"
	"plugins/internal/plugintest"
)

func TestPermissionTreeMovesAndDeletesNodes(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	const endpoint = "/admin/menus"
	client.GetJSON(endpoint).AssertUnauthorized()
	member.GetJSON(endpoint).AssertForbidden()

	top := map[string]any{"type": 1, "title": "Workspace"}
	topID := plugintest.SavedID(t, manager.PostJSON(endpoint, top))
	sub := map[string]any{"type": 1, "title": "Content", "parent_id": topID}
	subID := plugintest.SavedID(t, manager.PostJSON(endpoint, sub))
	page := map[string]any{"type": 2, "title": "Notes", "name": "Notes", "path": "/notes", "component": "/plugins/admin/menu", "parent_id": subID}
	pageID := plugintest.SavedID(t, manager.PostJSON(endpoint, page))
	pageURL := fmt.Sprintf("%s/%d", endpoint, pageID)
	topURL := fmt.Sprintf("%s/%d", endpoint, topID)
	subURL := fmt.Sprintf("%s/%d", endpoint, subID)

	manager.GetJSON(endpoint).AssertOK().
		AssertJSONPathWhere("data.keys", func(keys []string) bool { return slices.Contains(keys, "permission.menus.index") }).
		AssertJSONFragment(map[string]any{"id": pageID, "parent_id": subID, "children": []int64{}}).
		AssertJSONMissingPath("data.menus.0.roles")
	plugintest.AssertBusinessFailure(t, manager.PostJSON(endpoint, page), "路由名称或路径已存在")
	plugintest.AssertBusinessFailure(t, manager.PutJSON(pageURL, map[string]any{"type": 1, "title": "Notes"}), "不能修改节点类型和权限标识")
	top["parent_id"] = subID
	manager.PutJSON(topURL, top).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "不能将自身或下级节点设为上级", "data": nil})
	manager.DeleteJSON(endpoint + "/0").AssertNotFound()
	plugintest.AssertBusinessFailure(t, manager.DeleteJSON(subURL), "请先移动或删除下级节点")
	client.AssertDatabaseHas("admin_permissions", db.Values{"id": subID})
	manager.PostJSON(endpoint, map[string]any{"type": 4, "title": "Invalid"}).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "内嵌页和外链必须填写链接，其他类型请留空", "data": nil})
	manager.PostJSON(endpoint, map[string]any{"type": 3, "title": "Invalid", "permission_key": "undefined.action", "parent_id": pageID}).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "权限标识未声明", "data": nil})

	page["parent_id"] = 0
	page["title"] = "My Notes"
	manager.PutJSON(pageURL, page).AssertOK().AssertJSONMissingPath("data.deleted_at").
		AssertJSONPath("data.path", "/notes").AssertJSONPath("data.name", "Notes").AssertJSONPath("data.parent_id", 0)
	manager.GetJSON(pageURL).AssertOK().AssertJSONPath("data.title", "My Notes")
	manager.DeleteJSON(subURL).AssertOK().AssertJSONPath("code", 200)
	manager.DeleteJSON(subURL).AssertNotFound()
	manager.PostJSON(endpoint, map[string]any{"type": 1, "title": "Orphan", "parent_id": subID}).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "上级节点不存在", "data": nil})
	manager.DeleteJSON(topURL).AssertOK()
	manager.DeleteJSON(pageURL).AssertOK()
	manager.GetJSON(pageURL).AssertNotFound()
}

func TestPermissionSyncReportsConflictingMenu(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Command("permission:sync:menus").AssertSuccessful()
	if _, err := db.Table("admin_permissions").WhereEq("name", "Menus").
		Update(client.Context(), db.Values{"plugin_id": ""}); err != nil {
		t.Fatal(err)
	}
	err := commands.Sync(client.Context())
	if !errors.Is(err, adminerr.MenuSyncFailed) {
		t.Fatalf("expected menu sync failure, got %v", err)
	}
	if !db.IsUniqueViolation(err) {
		t.Fatalf("expected underlying unique constraint violation, got %v", err)
	}
	client.Command("permission:sync:menus").AssertFailed().
		AssertErrorOutputContains("failed to sync plugin menu").
		AssertErrorOutputMissing("Menus")
}

func TestPermissionSyncKeepsEditsAndRecreatesMissingDefaults(t *testing.T) {
	client, manager := plugintest.Manager(t)
	permissions := db.Table("admin_permissions")
	menuID := plugintest.RowID(t, client, permissions.WhereEq("name", "Menus"))
	actionID := plugintest.RowID(t, client, permissions.WhereEq("permission_key", "permission.menus.store"))
	menuURL := fmt.Sprintf("/admin/menus/%d", menuID)
	menu := map[string]any{
		"type": 2, "name": "Menus", "title": "Custom menus", "path": "/workspace/menus",
		"component": "/plugins/admin/menu", "sort": 7,
	}
	manager.PutJSON(menuURL, menu).AssertOK()
	menu["name"] = "Renamed menus"
	plugintest.AssertBusinessFailure(t, manager.PutJSON(menuURL, menu), "不能修改插件菜单的路由名称或插件按钮的上级")
	roleID := plugintest.SavedID(t, manager.PostJSON("/admin/roles", map[string]any{
		"code": "creator", "name": "Creator", "permission_ids": []int64{actionID},
	}))
	roleURL := fmt.Sprintf("/admin/roles/%d", roleID)
	manager.DeleteJSON(fmt.Sprintf("/admin/menus/%d", actionID)).AssertOK()
	client.AssertDatabaseMissing("admin_permissions", db.Values{"id": actionID})
	client.AssertDatabaseMissing("admin_role_has_permissions", db.Values{"role_id": roleID, "permission_id": actionID})

	client.Command("permission:sync:menus").AssertSuccessful()
	client.Command("permission:sync:menus").AssertSuccessful()
	manager.GetJSON(menuURL).AssertOK().AssertJSONPath("data.title", "Custom menus").
		AssertJSONPath("data.path", "/workspace/menus").AssertJSONPath("data.sort", 7)
	ids, err := permissions.WhereEq("permission_key", "permission.menus.store").Pluck[int64](client.Context(), "id")
	if err != nil || len(ids) != 1 || ids[0] == actionID {
		t.Fatalf("synced action IDs = %v, deleted ID = %d, err = %v", ids, actionID, err)
	}
	manager.GetJSON(roleURL).AssertOK().AssertJSONCount("data.permission_ids", 0)
}

func TestMenuListPermissionDoesNotGrantDetails(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	nodeID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.menus.index"))
	plugintest.GrantMemberPermissions(t, manager, nodeID)

	member.GetJSON("/admin/menus").AssertOK().AssertJSONFragment(map[string]any{"id": nodeID}).AssertDontSee("deleted_at")
	detail := fmt.Sprintf("/admin/menus/%d", nodeID)
	member.GetJSON(detail).AssertForbidden()
	manager.GetJSON(detail).AssertOK().AssertJSONMissingPath("data.deleted_at")
}
