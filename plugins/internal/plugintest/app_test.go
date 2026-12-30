package plugintest_test

import (
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"

	"plugins/admin"
	"plugins/internal/plugintest"
	"plugins/monitor"
	"plugins/system"
)

func TestRegistrationDoesNotActivateUnrelatedPlugins(t *testing.T) {
	authors := plugin.Entry{Manifest: plugin.Manifest{ID: "authors", Version: "1.0.0"}}
	publisher := plugin.Entry{Manifest: plugin.Manifest{
		ID: "publisher", Version: "1.0.0", Requires: map[string]string{"authors": "*"},
	}}
	article := plugin.Entry{Manifest: plugin.Manifest{
		ID: "article", Version: "1.0.0", Requires: map[string]string{"publisher": "*"},
	}}
	c := plugintest.New(t, monitor.Entry(), article, publisher, authors)
	if catchadmin.From(c.Context()).Catalog().PermissionOwner("monitor.overview.show") != "monitor" {
		t.Fatal("the registered permission provider is missing")
	}
	c.Command("catch:plugin:enable article").AssertFailed()
	c.Command("catch:plugin:enable publisher").AssertFailed()
	for _, id := range []string{"admin", "system", "authors", "publisher", "article"} {
		c.Command("catch:plugin:enable " + id).AssertSuccessful()
		c.AssertDatabaseHas("catchadmin_plugins", db.Values{"plugin_id": id})
	}
	c.AssertDatabaseMissing("catchadmin_plugins", db.Values{"plugin_id": "monitor"})
}

func TestCrossPluginPermissionsRequireOwner(t *testing.T) {
	for _, tc := range []struct {
		name     string
		manifest plugin.Manifest
		want     string
	}{
		{
			name: "action",
			manifest: plugin.Manifest{Menus: []plugin.Menu{{
				Name: "Articles", Title: "Articles", Path: "/articles",
				Actions: []plugin.MenuAction{{Title: "View", Permission: "monitor.overview.show"}},
			}}},
			want: `permission "monitor.overview.show" requires an explicit dependency on monitor`,
		},
		{
			name: "target page",
			manifest: plugin.Manifest{
				Permissions:     []string{"article.publish"},
				PermissionMenus: map[string]string{"article.publish": "MonitorOverview"},
			},
			want: `permission "article.publish" on page "MonitorOverview" requires an explicit dependency on monitor`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.manifest.ID, tc.manifest.Version = "article", "1.0.0"
			_, err := plugin.NewCatalog(admin.Entry(), system.Entry(), monitor.Entry(), plugin.Entry{Manifest: tc.manifest})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

func TestPermissionAttachedToDependencyPage(t *testing.T) {
	article := plugin.Entry{Manifest: plugin.Manifest{
		ID: "article", Version: "1.0.0",
		Requires:        map[string]string{"monitor": "^1.0.0"},
		Permissions:     []string{"article.publish"},
		PermissionMenus: map[string]string{"article.publish": "MonitorOverview"},
	}}
	c := plugintest.New(t, monitor.Entry(), article)
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	c.Command("catch:plugin:enable system").AssertSuccessful()
	c.Command("catch:plugin:enable article").AssertFailed()
	c.Command("catch:plugin:enable monitor").AssertSuccessful()
	c.Command("catch:plugin:enable article").AssertSuccessful()
	page := plugintest.RowID(t, c, db.Table("admin_permissions").WhereEq("name", "MonitorOverview"))
	c.AssertDatabaseHas("admin_permissions", db.Values{"plugin_id": "article", "permission_key": "article.publish", "parent_id": page})
}
