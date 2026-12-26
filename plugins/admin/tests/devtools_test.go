package admin_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"plugins/admin"
	"plugins/admin/middleware"
	"plugins/system"
)

func TestAdminDevTools(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	c := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{catchadmin.ServiceProvider(admin.Entry(), system.Entry())},
	}, laraveltest.Env(map[string]string{"APP_BASE_PATH": root, "DATABASE_URL": "", "CATCHADMIN_ROUTE_PREFIX": "/ops"}))
	for route, permission := range map[string]string{
		"admin.captcha-preview":                   "permission.settings.index",
		"permission.file-storage-providers.index": "permission.file-storages.index",
		"permission.positions.options":            "permission.positions.index",
		"permission.positions.template":           "permission.positions.import",
	} {
		owner := "system"
		if route == "permission.positions.template" || route == "permission.positions.options" {
			owner = "admin"
		}
		c.Command("catch:inspect --route=" + route + " --json").AssertSuccessful().
			AssertOutputContains(`"permission":"` + permission + `"`).AssertOutputContains(`"permission_owner":"` + owner + `"`)
	}
	c.Command("catch:inspect --route=permission.positions.index --json").AssertSuccessful().
		AssertOutputContains(`"uri":"/ops/positions"`).AssertOutputContains("plugins/admin/handlers/position.go").
		AssertOutputContains("/plugins/admin/position").AssertOutputMissing("permission.positions.update").
		AssertOutputContains("PositionList").AssertOutputMissing("all=1")
	c.Command("catch:inspect --route=admin.info --json").AssertSuccessful().
		AssertOutputContains(`"$ref":"#/components/schemas/AdminAuthMenu"`).AssertOutputMissing("unknown_operation")
	c.Command("catch:inspect --route=admin.captcha --json").AssertSuccessful().
		AssertOutputContains("captcha_type").AssertOutputContains(`"image"`).AssertOutputMissing("unknown_operation")
	c.Command("catch:inspect --route=permission.admins.index --json").AssertSuccessful().
		AssertOutputContains("role_ids").AssertOutputContains("position_ids").AssertOutputMissing("unknown_operation")
	c.Command("catch:inspect --route=permission.dicts.index --json").AssertSuccessful().
		AssertOutputContains(`"keyword"`).AssertOutputContains(`"status"`).AssertOutputMissing("unknown_operation")
	c.Command("catch:inspect --route=permission.dict-items.index --json").AssertSuccessful().
		AssertOutputContains(`"label"`).AssertOutputContains(`"value"`).AssertOutputMissing("unknown_operation")
	c.Command("catch:inspect --route=admin.config --json").AssertSuccessful().
		AssertOutputContains("min_length").AssertOutputMissing("ip_allowlist").AssertOutputMissing("unknown_operation")
	c.Command("catch:inspect --route=permission.settings.index --json").AssertSuccessful().
		AssertOutputContains("plugins/system/handlers/setting.go").AssertOutputContains("login_subtitle").AssertOutputMissing("unknown_operation")
	c.Command("catch:check --json").AssertSuccessful().AssertOutputMissing("handler_authorization")
}

func TestCheckAdminAccessRules(t *testing.T) {
	handler := func(*web.Request) *web.Response { return web.NoContent() }
	entry := plugin.Entry{
		Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0", Permissions: []string{"reports.show", "reports.index"}},
		Plugin: plugin.Definition{
			MiddlewareContracts: []plugin.MiddlewareContract{
				{Middleware: middleware.Authenticate{}, Authentication: true},
				{Middleware: middleware.Permission{}, Authorization: true},
			},
			Routes: func(router *routing.Router) {
				router.Get("/reports", handler).Name("reports.index")
				router.Middleware(middleware.Permission{}, middleware.Authenticate{}).Get("/reports/{id}", handler).Name("reports.show")
				router.Middleware(middleware.Authenticate{}, middleware.Permission{}).Post("/reports", handler).Name("reports.store")
			}},
	}
	c := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{catchadmin.ServiceProvider(entry)}}, laraveltest.Env(map[string]string{"DATABASE_URL": ""}))
	c.Command("catch:check --json").AssertExitCode(1).
		AssertOutputMissing("missing_dependency").
		AssertOutputContains("missing_permission_middleware").
		AssertOutputContains("missing_authentication").
		AssertOutputContains(`"code":"missing_permission"`).AssertOutputContains("reports.store")
}

func TestCheckMiddlewareProvider(t *testing.T) {
	provider := plugin.Entry{
		Manifest: plugin.Manifest{ID: "member", Version: "1.0.0"},
		Plugin: plugin.Definition{MiddlewareContracts: []plugin.MiddlewareContract{
			{Middleware: middleware.Authenticate{}, Authentication: true},
		}},
	}
	consumer := plugin.Entry{
		Manifest: plugin.Manifest{ID: "mall", Version: "1.0.0"},
		Plugin: plugin.Definition{Routes: func(router *routing.Router) {
			router.Middleware(middleware.Authenticate{}).Get("/mall", func(*web.Request) *web.Response {
				return web.NoContent()
			}).Name("mall.index")
		}},
	}
	for _, required := range []bool{false, true} {
		if required {
			consumer.Manifest.Requires = map[string]string{"member": "^1.0.0"}
		}
		c := laraveltest.New(t, laravel.Options{
			Packages: []laravel.Package{catchadmin.ServiceProvider(provider, consumer)},
		}, laraveltest.Env(map[string]string{"DATABASE_URL": ""}))
		result := c.Command("catch:check --plugin=mall --json")
		if required {
			result.AssertSuccessful().AssertOutputMissing("missing_dependency")
		} else {
			result.AssertExitCode(1).AssertOutputContains("missing_dependency").AssertOutputContains("Add member to Requires")
		}
	}
}

func TestPositionContracts(t *testing.T) {
	root := t.TempDir()
	c := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{catchadmin.ServiceProvider(admin.Entry())},
	}, laraveltest.Env(map[string]string{"APP_BASE_PATH": root, "DATABASE_URL": ""}))
	c.Command("catch:gen:types --plugin=admin --json").AssertSuccessful()
	data, err := os.ReadFile(filepath.Join(root, "plugins/admin/web/types/api.generated.ts"))
	if err != nil {
		t.Fatal(err)
	}
	for name, fields := range map[string][]string{
		"CreatePositionBody":            {"name: string", "status?: number", "sort?: number", "code?: string | null", "description?: string | null"},
		"UpdatePositionBody":            {"name: string", "sort?: number", "code?: string | null", "description?: string | null"},
		"PermissionPositionsExportBody": {"current?: number", "name?: string", "size?: number", "status?: number"},
		"PositionOptionListResponse":    {"data: Array<", "id: number", "name: string", "status: number"},
	} {
		_, rest, _ := strings.Cut(string(data), "export type "+name+" ")
		body, _, _ := strings.Cut(rest, "export ")
		if name == "UpdatePositionBody" && strings.Contains(body, "status") {
			t.Error("ordinary edits must not include status")
		}
		for _, field := range fields {
			if !strings.Contains(body, field) {
				t.Errorf("%s missing %s", name, field)
			}
		}
	}
}
