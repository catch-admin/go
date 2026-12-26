package system_test

import (
	"testing"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/db"

	"plugins/admin"
	"plugins/admin/tests/admintest"
	"plugins/system"
)

func TestSystemOwnership(t *testing.T) {
	identity, services := admin.Entry(), system.Entry()
	if _, err := plugin.NewCatalog(identity); err != nil {
		t.Fatal(err)
	}
	catalog, err := plugin.NewCatalog(identity, services)
	if err != nil {
		t.Fatal(err)
	}
	for name, owner := range map[string]string{
		"permission.roles.index": "admin", "permission.positions.export": "admin",
		"permission.plugins.enable": "system", "permission.operation-logs.index": "system",
		"permission.settings.index": "system", "permission.files.download": "system",
		"permission.upload.file": "", "permission.upload.image": "",
		"permission.dicts.options": "", "permission.excel-tasks.download": "",
	} {
		if got := catalog.PermissionOwner(name); got != owner {
			t.Errorf("%s owner is %q, want %q", name, got, owner)
		}
	}
	if services.Plugin.ExcelTaskStore == nil || identity.Plugin.ExcelTaskStore != nil {
		t.Fatal("system must provide the only Excel task store")
	}
}

func TestAdminLoginBeforeSystemActivation(t *testing.T) {
	c := testapp.New(t, laravel.Options{Packages: []laravel.Package{catchadmin.ServiceProvider(admin.Entry(), system.Entry())}})
	c.AssertDatabaseHas("admin_file_storages", db.Values{"default_slot": 1, "is_public": false})
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	const password = "test-manager-password"
	admintest.Create(c, "manager", password).AssertSuccessful()
	if _, err := db.Table("admin").WhereEq("username", "manager").Update(c.Context(), db.Values{"is_super_admin": true}); err != nil {
		t.Fatal(err)
	}
	manager := c.WithToken(admintest.Login(t, c, "manager", password))
	manager.GetJSON("/admin/config").AssertOK()
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus", 1).AssertJSONPath("data.menus.0.name", "Access")
	manager.GetJSON("/admin/settings").AssertNotFound()
	c.Command("catch:plugin:enable system").AssertSuccessful()
	c.AssertDatabaseHas("admin_permissions", db.Values{"plugin_id": "system", "name": "SystemSetting", "component": "/plugins/system/setting"})
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.tabs.1.component", "/plugins/system/setting/login")
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.menus", 2)
}
