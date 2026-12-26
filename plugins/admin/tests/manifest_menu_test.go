package admin_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"

	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
)

func TestPermissionSyncPreservesManifestMenuMetadata(t *testing.T) {
	const help = "https://example.com/help"
	const report = "https://example.com/report"
	client := plugintest.New(t, plugin.Entry{Manifest: plugin.Manifest{
		ID: "docs", Version: "1.0.0",
		Menus: []plugin.Menu{{
			Name: "Tools", Title: "Tools", Path: "/tools", Icon: "ri:tools-line",
			Children: []plugin.Menu{
				{Name: "Guide", Title: "Guide", Path: "guide", Component: "/guide", Hidden: true,
					Meta: plugin.MenuMeta{KeepAlive: true, ActivePath: "/tools", OpenNewTab: true}},
				{Name: "Reports", Title: "Reports", Path: "/outside/iframe/reports", IsIframe: true,
					Meta: plugin.MenuMeta{Link: report, IsHideTab: true}},
				{Name: "Help", Title: "Help", Meta: plugin.MenuMeta{Link: help, ShowTextBadge: "New"}},
			},
		}},
	}})
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Command("catch:plugin:enable docs").AssertSuccessful()
	admintest.Create(client, "manager", plugintest.Password).AssertSuccessful()
	manager := client.WithToken(admintest.Login(t, client, "manager", plugintest.Password))
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus", 0)
	if _, err := db.Table("admin").WhereEq("username", "manager").Update(client.Context(), db.Values{"is_super_admin": true}); err != nil {
		t.Fatal(err)
	}

	assertMenus := func() {
		t.Helper()
		manager.GetJSON("/admin/user/info").AssertOK().AssertJSONFragment(map[string]any{
			"name": "Tools", "meta": map[string]string{"icon": "ri:tools-line"},
			"children": []any{
				map[string]any{"path": "/tools/guide", "meta": map[string]any{
					"isHide": true, "keepAlive": true, "activePath": "/tools", "openNewTab": true,
				}},
				map[string]any{"type": 4, "path": "/outside/iframe/reports", "meta": map[string]any{
					"link": report, "isHideTab": true,
				}},
				map[string]any{"meta": map[string]string{"link": help, "showTextBadge": "New"}},
			},
		})
	}
	assertMenus()
	client.Command("permission:sync:menus").AssertSuccessful()
	assertMenus()
	manager.GetJSON("/admin/menus").AssertOK().AssertJSONFragment(map[string]any{
		"name": "Tools", "children": []any{
			map[string]any{"name": "Guide", "type": 2},
			map[string]any{"name": "Reports", "type": 4},
			map[string]any{"name": "Help", "type": 5},
		},
	})
}

func TestStandalonePermissionTitles(t *testing.T) {
	client, _ := plugintest.Manager(t, plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0",
		Permissions:      []string{"reports.export", "reports.read"},
		PermissionTitles: map[string]string{"reports.export": "导出报表"},
	}})
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	for key, title := range map[string]string{
		"reports.export": "导出报表", "reports.read": "reports.read",
	} {
		client.AssertDatabaseHas("admin_permissions", db.Values{"parent_id": 0, "permission_key": key, "title": title})
	}
	_, err := db.Table("admin_permissions").WhereEq("permission_key", "reports.export").Update(client.Context(), db.Values{"title": "自定义导出"})
	if err != nil {
		t.Fatal(err)
	}
	client.Command("permission:sync:menus").AssertSuccessful()
	client.AssertDatabaseHas("admin_permissions", db.Values{"permission_key": "reports.export", "title": "自定义导出"})
}

func TestPluginCanAttachToAdminBeforeSuperAdmin(t *testing.T) {
	client := plugintest.New(t, plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0", Requires: map[string]string{"admin": "*"},
		Permissions:     []string{"reports.configure"},
		PermissionMenus: map[string]string{"reports.configure": "Admins"},
	}})
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	page := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Admins"))
	client.AssertDatabaseHas("admin_permissions", db.Values{"plugin_id": "reports", "permission_key": "reports.configure", "parent_id": page})
	client.AssertDatabaseCount("admin", 0)
}

func TestPermissionSyncAttachesActionsToDependencyPage(t *testing.T) {
	client := plugintest.New(t, plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0", Requires: map[string]string{"system": "*"},
		Permissions:      []string{"reports.read", "reports.configure"},
		PermissionTitles: map[string]string{"reports.configure": "报表配置"},
		PermissionMenus:  map[string]string{"reports.configure": "SystemSetting"},
	}})
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Command("catch:plugin:enable system").AssertSuccessful()
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	page := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "SystemSetting"))
	client.AssertDatabaseHas("admin_permissions", db.Values{"plugin_id": "reports", "permission_key": "reports.configure", "parent_id": page, "title": "报表配置"})
	client.AssertDatabaseHas("admin_permissions", db.Values{"plugin_id": "reports", "permission_key": "reports.read", "parent_id": 0})
	client.Command("permission:sync:menus").AssertSuccessful()
	client.Command("catch:plugin:disable reports").AssertSuccessful()
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	if n, err := db.Table("admin_permissions").WhereEq("permission_key", "reports.configure").Count(client.Context()); err != nil || n != 1 {
		t.Fatalf("expected one reports.configure action, got %d, err=%v", n, err)
	}
}

func TestPluginEnableOnlyImportsItsOwnMenusAndActions(t *testing.T) {
	reports := plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0", Permissions: []string{"reports.read"},
		Menus: []plugin.Menu{{
			Name: "Reports", Title: "Reports", Path: "/reports", Component: "/reports",
			Actions: []plugin.MenuAction{{Title: "Read", Permission: "reports.read"}},
		}},
	}}
	client, manager := plugintest.Manager(t, reports)
	nodes := db.Table("admin_permissions")
	const adminKey = "permission.menus.store"
	client.AssertDatabaseMissing("admin_permissions", db.Values{"plugin_id": "reports"})
	id := plugintest.RowID(t, client, nodes.WhereEq("permission_key", adminKey))
	manager.DeleteJSON(fmt.Sprintf("/admin/menus/%d", id)).AssertOK().AssertJSONPath("code", 200)

	client.Command("catch:plugin:enable reports").AssertSuccessful()
	page := plugintest.RowID(t, client, nodes.WhereEq("name", "Reports"))
	client.AssertDatabaseHas("admin_permissions", db.Values{"parent_id": page, "permission_key": "reports.read"})
	client.AssertDatabaseMissing("admin_permissions", db.Values{"permission_key": adminKey})
	client.Command("permission:sync:menus").AssertSuccessful()
	client.AssertDatabaseHas("admin_permissions", db.Values{"permission_key": adminKey})
}

func TestPluginEnableVetoRollsBackPermissionSync(t *testing.T) {
	const key = "reports.read"
	reports := plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0", Permissions: []string{key},
	}}
	blocker := plugin.Entry{
		Manifest: plugin.Manifest{ID: "blocker", Version: "1.0.0"},
		Plugin: plugin.Definition{Listeners: []plugin.Listener{
			plugin.Listen(func(_ context.Context, e plugin.Enabling) error {
				if e.ID == "reports" {
					return errors.New("reports activation rejected")
				}
				return nil
			}),
		}},
	}
	client := plugintest.New(t, reports, blocker)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Command("catch:plugin:enable blocker").AssertSuccessful()
	node := db.Values{"plugin_id": "reports", "permission_key": key}
	client.AssertDatabaseMissing("admin_permissions", node)

	client.Command("catch:plugin:enable reports").AssertFailed().AssertErrorOutputContains("reports activation rejected")
	client.AssertDatabaseMissing("admin_permissions", node)
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "reports"})

	client.Command("catch:plugin:disable blocker").AssertSuccessful()
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	client.AssertDatabaseHas("admin_permissions", node)
	client.AssertDatabaseHas("catchadmin_plugins", db.Values{"plugin_id": "reports"})
}
