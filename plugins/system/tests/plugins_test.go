package system_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"plugins/admin"
	"plugins/internal/plugintest"
)

func TestPluginViews(t *testing.T) {
	client, manager := plugintest.Manager(t, plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0", Core: "^0.1.0", Requires: map[string]string{"admin": "*"},
	}})
	root := t.TempDir()
	config.From(client.Context()).App.BasePath = root
	web := filepath.Join(root, "plugins", "reports", "web")
	if err := os.MkdirAll(web, 0755); err != nil {
		t.Fatal(err)
	}
	const pkg = `{"dependencies":{"charts":"^3.2.1","tools":"file:../tools","git":"https://example.org/repo.git"},
		"devDependencies":{"vite":"8.0.0"},"scripts":{"build":"vite"}}`
	if err := os.WriteFile(filepath.Join(web, "package.json"), []byte(pkg), 0644); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON("/admin/plugins").AssertOK().AssertJSONCount("data", 3).
		AssertJSONPath("data.0.id", "admin").
		AssertJSONPath("data.0.core", "").
		AssertJSONPath("data.0.dependencies", []string{}).
		AssertJSONMissingPath("data.0.dependency_details").
		AssertJSONCount("data.0.menus", 1).
		AssertJSONPath("data.0.menus.0.name", "Access").
		AssertJSONCount("data.0.menus.0.children", 5).
		AssertJSONPath("data.0.menus.0.children.2.component", "/plugins/admin/department").
		AssertJSONPath("data.0.menus.0.children.2.actions.0.permission", "permission.departments.index").
		AssertJSONPath("data.0.menus.0.children.4.component", "/plugins/admin/menu").
		AssertJSONPath("data.0.menus.0.children.4.actions.0.permission", "permission.menus.index").
		AssertJSONPath("data.2.id", "system").
		AssertJSONPath("data.2.enabled", true).
		AssertJSONPath("data.2.permanent", true).
		AssertJSONPath("data.2.dependencies", []string{"admin"}).
		AssertJSONPath("data.2.dependency_details.plugins.admin", "^1.0.0").
		AssertJSONMissingPath("data.2.dependency_details.frontend").
		AssertJSONPath("data.2.menus.0.name", "System").
		AssertJSONCount("data.2.menus.0.children", 7).
		AssertJSONPath("data.2.menus.0.children.0.component", "/plugins/system/setting").
		AssertJSONPath("data.2.menus.0.children.0.actions.2.permission", "permission.file-storages.index").
		AssertJSONPath("data.2.menus.0.children.1.component", "/plugins/system/dict").
		AssertJSONCount("data.2.menus.0.children.1.actions", 10).
		AssertJSONPath("data.2.menus.0.children.2.component", "/plugins/system/file-center").
		AssertJSONCount("data.2.menus.0.children.2.actions", 10).
		AssertJSONPath("data.2.menus.0.children.3.component", "/plugins/system/schedule").
		AssertJSONCount("data.2.menus.0.children.3.actions", 7).
		AssertJSONPath("data.0.permissions", admin.Entry().Manifest.Permissions).
		AssertJSONPath("data.0.enabled", true).
		AssertJSONPath("data.0.setup", false).
		AssertJSONPath("data.0.permanent", true).
		AssertJSONPath("data.1.id", "reports").
		AssertJSONPath("data.1.core", "^0.1.0").
		AssertJSONPath("data.1.enabled", false).
		AssertJSONPath("data.1.dependencies", []string{"admin"}).
		AssertJSONPath("data.1.dependency_details.plugins.admin", "*").
		AssertJSONPath("data.1.dependency_details.frontend", map[string]string{"charts": "^3.2.1"}).
		AssertJSONMissingPath("data.1.dependency_details.backend")
}

func TestPluginChangesRespectDependencies(t *testing.T) {
	client, manager := plugintest.Manager(t,
		plugin.Entry{Manifest: plugin.Manifest{ID: "base", Version: "1.0.0"}},
		plugin.Entry{Manifest: plugin.Manifest{ID: "stats", Version: "1.0.0", Requires: map[string]string{"base": "*"}}},
		plugin.Entry{Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0", Requires: map[string]string{"stats": "*"}}},
	)
	const base = "/admin/plugins/base/enabled"
	const stats = "/admin/plugins/stats/enabled"
	const reports = "/admin/plugins/reports/enabled"

	assertPluginRestriction(t, manager.GetJSON("/admin/plugins"), "reports", map[string]any{
		"code": "missing_dependencies", "plugins": []string{"base", "stats"},
	})
	plugintest.AssertBusinessFailure(t, manager.PutJSON(reports, nil), "请先启用依赖插件（base, stats）")
	plugintest.AssertBusinessFailure(t, manager.WithHeader("Accept-Language", "en").PutJSON(reports, nil), "enable dependencies first: base, stats")
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "reports"})
	manager.PutJSON(base, nil).AssertOK().AssertJSONPath("data", nil)
	manager.PutJSON(stats, nil).AssertOK()
	assertPluginRestriction(t, manager.GetJSON("/admin/plugins"), "reports", nil)
	manager.PutJSON(reports, nil).AssertOK()
	manager.PutJSON(reports, nil).AssertOK()
	assertPluginRestriction(t, manager.GetJSON("/admin/plugins"), "base", map[string]any{
		"code": "active_dependents", "plugins": []string{"reports", "stats"},
	})
	plugintest.AssertBusinessFailure(t, manager.DeleteJSON(base), "请先停用依赖当前插件的插件（reports, stats）")
	client.AssertDatabaseHas("catchadmin_plugins", db.Values{"plugin_id": "base"})
	client.AssertDatabaseHas("catchadmin_plugins", db.Values{"plugin_id": "reports"})

	manager.DeleteJSON(reports).AssertOK()
	manager.DeleteJSON(reports).AssertOK()
	manager.DeleteJSON(stats).AssertOK()
	assertPluginRestriction(t, manager.GetJSON("/admin/plugins"), "base", nil)
	manager.DeleteJSON(base).AssertOK().AssertJSONPath("data", nil)
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "reports"})
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "base"})
}

func TestPluginChangesFollowActionGrants(t *testing.T) {
	client, manager := plugintest.Manager(t, plugin.Entry{Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0"}})
	member := plugintest.Member(t, client)
	const path = "/admin/plugins/reports/enabled"
	client.PutJSON(path, nil).AssertUnauthorized()
	client.DeleteJSON(path).AssertUnauthorized()

	member.PutJSON(path, nil).AssertForbidden()
	member.DeleteJSON(path).AssertForbidden()
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "reports"})
	enable := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.plugins.enable"))
	disable := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.plugins.disable"))
	role := plugintest.GrantMemberPermissions(t, manager, enable)
	member.PutJSON(path, nil).AssertOK()
	member.DeleteJSON(path).AssertForbidden()
	client.AssertDatabaseHas("catchadmin_plugins", db.Values{"plugin_id": "reports"})
	manager.PutJSON(fmt.Sprintf("/admin/roles/%d", role), map[string]any{
		"name": "Reader", "code": "reader", "permission_ids": []int64{disable},
	}).AssertOK()
	member.DeleteJSON(path).AssertOK()
	member.PutJSON(path, nil).AssertForbidden()
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "reports"})
}

func TestPluginChangesRequireCLISetupAndProtectPermanentPlugins(t *testing.T) {
	var setup []string
	client, manager := plugintest.Manager(t, plugin.Entry{
		Manifest: plugin.Manifest{ID: "archive", Version: "1.0.0"},
		Plugin: plugin.Definition{BeforeEnable: func(_ context.Context, arg string) error {
			setup = append(setup, arg)
			return nil
		}},
	})
	const path = "/admin/plugins/archive/enabled"
	list := manager.GetJSON("/admin/plugins")
	assertPluginRestriction(t, list, "archive", map[string]any{"code": "setup"})
	assertPluginRestriction(t, list, "admin", map[string]any{"code": "permanent"})
	plugintest.AssertBusinessFailure(t, manager.PutJSON(path, map[string]string{"setup": "web"}), "请使用命令行初始化插件")
	client.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "archive"})
	client.Command("catch:plugin:enable archive cli").AssertSuccessful()
	assertPluginRestriction(t, manager.GetJSON("/admin/plugins"), "archive", nil)
	manager.PutJSON(path, nil).AssertOK()
	if len(setup) != 1 || setup[0] != "cli" {
		t.Fatalf("setup calls = %v, want [cli]", setup)
	}

	plugintest.AssertBusinessFailure(t, manager.DeleteJSON("/admin/plugins/admin/enabled"), "插件不可停用")
	client.Command("catch:plugin:disable admin").AssertFailed().AssertErrorOutputContains("plugin cannot be disabled")
	manager.GetJSON("/admin/user/info").AssertOK()
	manager.PutJSON("/admin/plugins/missing/enabled", nil).AssertNotFound().
		AssertJSONPath("code", 404).AssertJSONPath("msg", "插件不存在")
	manager.WithHeader("Accept-Language", "en").DeleteJSON("/admin/plugins/missing/enabled").
		AssertNotFound().AssertJSONPath("msg", "unknown plugin")
}

func pluginPath(t *testing.T, response *webtest.Response, id string) string {
	t.Helper()
	rows := response.AssertOK().JSON[struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}]().Data
	for i, row := range rows {
		if row.ID == id {
			return fmt.Sprintf("data.%d", i)
		}
	}
	t.Fatalf("plugin %q missing from the list", id)
	return ""
}

func assertPluginRestriction(t *testing.T, response *webtest.Response, id string, want map[string]any) {
	t.Helper()
	path := pluginPath(t, response, id) + ".restriction"
	if want == nil {
		response.AssertJSONMissingPath(path)
	} else {
		response.AssertJSONPath(path, want)
	}
}
