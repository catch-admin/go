package admin_test

import (
	"fmt"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"plugins/internal/plugintest"
)

func TestMenuOptionalFields(t *testing.T) {
	_, manager := plugintest.Manager(t)
	const endpoint = "/admin/menus"
	parent := plugintest.SavedID(t, manager.PostJSON(endpoint, map[string]any{"type": 1, "title": "Tools"}))
	id := plugintest.SavedID(t, manager.PostJSON(endpoint, map[string]any{
		"type": 1, "title": "Reports", "parent_id": parent, "name": "Reports", "path": "/reports",
		"icon": "chart", "sort": 7, "hidden": true,
	}))
	url := fmt.Sprintf("%s/%d", endpoint, id)
	manager.PutJSON(url, map[string]any{"type": 1, "title": "Charts"}).AssertOK().
		AssertJSONPath("data.parent_id", parent).AssertJSONPath("data.name", "Reports").AssertJSONPath("data.path", "/reports").
		AssertJSONPath("data.icon", "chart").AssertJSONPath("data.sort", 7).AssertJSONPath("data.hidden", true)
	manager.PutJSON(url, map[string]any{
		"type": 1, "title": "Charts", "parent_id": 0, "icon": "", "sort": 0, "hidden": false,
	}).AssertOK().AssertJSONPath("data.parent_id", 0).AssertJSONPath("data.icon", "").
		AssertJSONPath("data.sort", 0).AssertJSONPath("data.hidden", false)
}

func TestPermissionLinkMenus(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	const endpoint = "/admin/menus"
	const framePath = "/outside/iframe/report"
	const report = "https://reports.example.com/view?mode=compact"
	const help = "http://help.example.com/"
	parent := plugintest.SavedID(t, manager.PostJSON(endpoint, map[string]any{"type": 1, "title": "Tools"}))
	frame := map[string]any{
		"type": 4, "parent_id": parent, "title": "Report", "path": framePath,
		"meta": map[string]string{"link": report},
	}
	frameID := plugintest.SavedID(t, manager.PostJSON(endpoint, frame))
	frameURL := fmt.Sprintf("%s/%d", endpoint, frameID)
	linkID := plugintest.SavedID(t, manager.PostJSON(endpoint, map[string]any{
		"type": 5, "parent_id": parent, "title": "Help", "meta": map[string]string{"link": help},
	}))
	linkURL := fmt.Sprintf("%s/%d", endpoint, linkID)
	manager.GetJSON(frameURL).AssertOK().AssertJSONPath("data.status", 1).AssertJSONPath("data.meta.link", report)
	manager.GetJSON(linkURL).AssertOK().AssertJSONPath("data.type", 5).AssertJSONPath("data.meta.link", help)

	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus", 0)
	plugintest.GrantMemberPermissions(t, manager, parent, frameID, linkID)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus", 1).
		AssertJSONPath("data.menus.0.id", parent).AssertJSONPath("data.menus.0.type", 1).
		AssertJSONPath("data.menus.0.meta.title", "Tools").AssertJSONCount("data.menus.0.children", 2).
		AssertJSONPath("data.menus.0.children.0.id", frameID).AssertJSONPath("data.menus.0.children.0.type", 4).
		AssertJSONPath("data.menus.0.children.0.name", "").
		AssertJSONPath("data.menus.0.children.0.path", framePath).
		AssertJSONMissingPath("data.menus.0.children.0.meta.isIframe").
		AssertJSONPath("data.menus.0.children.0.meta.link", report).
		AssertJSONPath("data.menus.0.children.1.id", linkID).AssertJSONPath("data.menus.0.children.1.type", 5).
		AssertJSONPath("data.menus.0.children.1.name", "").
		AssertJSONPath("data.menus.0.children.1.path", "").
		AssertJSONPath("data.menus.0.children.1.meta.link", help)

	frame["status"] = 2
	frame["meta"] = map[string]string{"link": "https://reports.example.com/monthly"}
	manager.PutJSON(frameURL, frame).AssertOK().AssertJSONPath("data.status", 2)
	manager.PutJSON(frameURL, map[string]any{
		"type": 4, "parent_id": parent, "title": "Monthly report", "path": framePath,
	}).AssertOK()
	manager.GetJSON(endpoint).AssertOK().AssertJSONFragment(map[string]any{
		"id": parent, "children": []any{
			map[string]any{"id": frameID, "title": "Monthly report", "type": 4, "status": 2, "meta": frame["meta"]},
			map[string]any{"id": linkID, "type": 5, "status": 1},
		},
	})
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus.0.children", 1).
		AssertJSONPath("data.menus.0.children.0.meta.link", help)
	manager.DeleteJSON(frameURL).AssertOK()
	manager.DeleteJSON(linkURL).AssertOK()
	manager.GetJSON(frameURL).AssertNotFound()
	manager.GetJSON(linkURL).AssertNotFound()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus", 0)
}

func TestPermissionPageStatusControlsNavigationAndAccess(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	const key = "permission.menus.index"
	id := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", key))
	pageID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Menus"))
	client.AssertDatabaseHas("admin_permissions", db.Values{"id": pageID, "permission_key": ""})
	client.AssertDatabaseHas("admin_permissions", db.Values{"id": id, "type": 3, "title": "查看列表", "parent_id": pageID})
	endpoint := fmt.Sprintf("/admin/menus/%d", pageID)
	plugintest.GrantMemberPermissions(t, manager, pageID, id)
	member.GetJSON("/admin/menus").AssertOK()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", []string{key})
	page := map[string]any{
		"type": 2, "name": "Menus", "title": "My menus", "path": "/system/menu", "component": "/plugins/admin/menu",
		"status": 2, "icon": "list", "hidden": true,
		"meta": map[string]any{
			"keepAlive": true, "isHideTab": true, "fixedTab": true, "isFullPage": true,
			"showBadge": true, "showTextBadge": "New", "activePath": "/access", "openNewTab": true,
		},
	}
	manager.PutJSON(endpoint, page).AssertOK().AssertJSONPath("data.status", 2)
	manager.GetJSON(endpoint).AssertOK().AssertJSONFragment(page)
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", builtInPermissions()).
		AssertJSONMissing(map[string]string{"name": "Menus"})
	member.GetJSON("/admin/menus").AssertForbidden()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.actions", 0).AssertJSONCount("data.menus", 0)

	page["status"] = 1
	manager.PutJSON(endpoint, page).AssertOK()
	member.GetJSON("/admin/menus").AssertOK()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", []string{key}).
		AssertJSONPath("data.menus.0.name", "Menus").AssertJSONPath("data.menus.0.meta.title", "My menus").
		AssertJSONPath("data.menus.0.meta.icon", "list").AssertJSONPath("data.menus.0.meta.isHide", true).
		AssertJSONFragment(page["meta"])

	page["meta"] = map[string]any{}
	manager.PutJSON(endpoint, page).AssertOK()
	manager.GetJSON(endpoint).AssertOK().AssertJSONPath("data.meta", map[string]any{})
}

func TestMenuStatusCascadesToPagesAndActions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	nodes := db.Table("admin_permissions")
	root := plugintest.RowID(t, client, nodes.WhereEq("name", "Access"))
	list := plugintest.RowID(t, client, nodes.WhereEq("permission_key", "permission.admins.index"))
	action := plugintest.RowID(t, client, nodes.WhereEq("permission_key", "permission.admins.update"))
	plugintest.GrantMemberPermissions(t, manager, list, action)

	endpoint := fmt.Sprintf("/admin/menus/%d", root)
	input := map[string]any{"type": 1, "name": "Access", "path": "/access", "title": "权限管理", "status": 2}
	manager.PutJSON(endpoint, input).AssertOK()
	client.AssertDatabaseHas("admin_permissions", db.Values{"id": action, "status": 2})
	member.GetJSON("/admin/admins").AssertForbidden()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.actions", 0)

	input["status"] = 1
	manager.PutJSON(endpoint, input).AssertOK()
	member.GetJSON("/admin/admins").AssertOK()
	member.GetJSON("/admin/user/info").AssertOK().
		AssertJSONPath("data.actions", []string{"permission.admins.index", "permission.admins.update"})
}

func TestMenuComponentMustStayInItsPlugin(t *testing.T) {
	_, manager := plugintest.Manager(t, plugin.Entry{Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0"}})
	page := map[string]any{
		"type": 2, "name": "Custom", "title": "Custom", "path": "/custom", "component": "/plugins/admin/menu",
	}
	created := manager.PostJSON("/admin/menus", page).AssertOK().AssertJSONPath("data.plugin_id", "admin")
	url := fmt.Sprintf("/admin/menus/%d", plugintest.SavedID(t, created))

	page["component"] = "/plugins/admin/role"
	manager.PutJSON(url, page).AssertOK().AssertJSONPath("data.component", "/plugins/admin/role")

	page["component"] = "/plugins/reports/overview"
	manager.PutJSON(url, page).AssertUnprocessable().AssertJSONPath("msg", "组件必须属于当前插件")
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.plugin_id", "admin").
		AssertJSONPath("data.component", "/plugins/admin/role")
}

func TestPermissionMenuValidation(t *testing.T) {
	_, manager := plugintest.Manager(t)
	manager.WithHeader("Accept-Language", "zh-CN").PostJSON("/admin/menus", map[string]any{
		"type": 5, "title": "Invalid port", "meta": map[string]string{"link": "https://example.com:65536/"},
	}).AssertUnprocessable().AssertJSONPath("msg", "链接端口无效")
	const frame = "/outside/iframe/report"
	link := map[string]string{"link": "https://example.com"}
	for _, input := range []map[string]any{
		{"type": 6, "title": "Unknown type"},
		{"type": 1, "title": "Zero status", "status": 0},
		{"type": 1, "title": "Unknown status", "status": 3},
		{"type": 1, "title": "Directory link", "meta": link},
		{"type": 3, "title": "Action badge", "permission_key": "permission.menus.index", "meta": map[string]bool{"showBadge": true}},
		{"type": 5, "title": "Missing link"},
		{"type": 5, "title": "Relative link", "meta": map[string]string{"link": "//example.com"}},
		{"type": 5, "title": "Script link", "meta": map[string]string{"link": "javascript:alert(1)"}},
		{"type": 5, "title": "Missing host", "meta": map[string]string{"link": "https:///path"}},
		{"type": 5, "title": "Invalid port", "meta": map[string]string{"link": "https://example.com:65536/"}},
		{"type": 5, "title": "External route", "path": "/report", "meta": link},
		{"type": 5, "title": "External component", "component": "/report", "meta": link},
		{"type": 4, "title": "Missing iframe link", "path": frame},
		{"type": 4, "title": "Invalid iframe link", "path": frame, "meta": map[string]string{"link": "file:///tmp/report"}},
		{"type": 4, "title": "Iframe component", "path": frame, "component": "/report", "meta": link},
		{"type": 4, "title": "Iframe prefix", "path": "/report", "meta": link},
		{"type": 4, "title": "Iframe segment", "path": frame + "/extra", "meta": link},
		{"type": 4, "title": "Iframe space", "path": frame + " details", "meta": link},
		{"type": 2, "title": "Page key", "name": "Report", "path": "/report", "component": "/report", "permission_key": "permission.menus.index"},
		{"type": 2, "title": "Page link", "name": "Report", "path": "/report", "component": "/report", "meta": link},
		{"type": 2, "title": "Active path", "name": "Active", "path": "/active", "component": "/report", "meta": map[string]string{"activePath": "//example.com"}},
		{"type": 2, "title": "Page path", "name": "Remote", "path": "https://example.com", "component": "/report"},
		{"type": 2, "title": "Missing file", "name": "Empty", "path": "/empty", "component": "/plugins/admin"},
		{"type": 2, "title": "Unknown plugin", "name": "Unknown", "path": "/unknown", "component": "/plugins/missing/page"},
		{"type": 2, "title": "Page component", "name": "Widget", "path": "/widget", "component": "//example.com"},
	} {
		manager.PostJSON("/admin/menus", input).AssertUnprocessable()
	}
}
