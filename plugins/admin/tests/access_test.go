package admin_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin/access"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"plugins/admin"
	adminauth "plugins/admin/auth"
	"plugins/admin/middleware"
	"plugins/admin/models"
	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/system"
)

func TestAdminRegistersRouteMiddleware(t *testing.T) {
	for _, entry := range []plugin.Entry{admin.Entry(), system.Entry()} {
		router := routing.New()
		entry.Plugin.Routes(router)
		for _, route := range router.Routes() {
			want := web.Stack{middleware.Authenticate{}, middleware.OperationLog{}, middleware.Permission{}}.Names()
			switch route.Name {
			case "admin.captcha":
				want = web.Stack{middleware.IPAllowlist{}, laravelmiddleware.EncryptCookies{}}.Names()
			case "admin.login":
				want = web.Stack{middleware.IPAllowlist{}, middleware.LoginThrottle{}, laravelmiddleware.EncryptCookies{}}.Names()
			case "admin.config", "admin.info", "admin.logout", "admin.profile.show", "admin.profile.update",
				"admin.password.update", "admin.login-logs.index", "admin.excel-tasks.index",
				"admin.notifications.index", "admin.notifications.summary", "admin.notifications.read", "admin.notifications.read-all":
				want = web.Stack{middleware.Authenticate{}}.Names()
			case "permission.upload.file", "permission.upload.image", "permission.dicts.options", "permission.excel-tasks.download":
				want = web.Stack{middleware.Authenticate{}, middleware.OperationLog{}}.Names()
			case "permission.positions.options":
				if entry.Plugin.PermissionActions[route.Name] != "permission.positions.index" || slices.Contains(entry.Manifest.Permissions, route.Name) {
					t.Fatal("position options must reuse the list permission")
				}
				want = web.Stack{middleware.Authenticate{}, middleware.Permission{}}.Names()
			case "admin.captcha-preview", "permission.positions.template", "permission.file-storage-providers.index",
				"permission.schedule-handlers.index":
				want = web.Stack{middleware.Authenticate{}, middleware.Permission{}}.Names()
			default:
				switch route.Name {
				case "permission.operation-logs.index", "permission.login-logs.index":
					want = web.Stack{middleware.Authenticate{}, middleware.Permission{}}.Names()
				case "permission.settings.update", "permission.file-storage-checks.store", "permission.file-storage-checks.complete",
					"permission.file-storages.store", "permission.file-storages.update", "permission.file-storages.default", "permission.file-storages.status",
					"permission.schedules.store", "permission.schedules.update", "permission.schedules.enable",
					"permission.schedules.destroy", "permission.schedule-runs.store":
					want = web.Stack{middleware.Authenticate{}, middleware.RequiredOperationLog{}, middleware.Permission{}}.Names()
				}
				if !slices.Contains(entry.Manifest.Permissions, route.Name) {
					t.Errorf("missing permission for %s", route.Name)
				}
			}
			if !slices.Equal(route.Middleware, want) {
				t.Errorf("%s middleware = %v, want %v", route.Name, route.Middleware, want)
			}
		}
	}
}

func TestLogActionsFollowMiddleware(t *testing.T) {
	const ordinary, required = "reports.settings.update", "reports.publish"
	client, manager := plugintest.Manager(t, plugin.Entry{
		Manifest: plugin.Manifest{
			ID: "reports", Version: "1.0.0", Requires: map[string]string{"admin": "*"},
			Permissions: []string{ordinary, required},
		},
		Plugin: plugin.Definition{Routes: func(r *routing.Router) {
			group := r.Middleware(middleware.Authenticate{})
			save := func(*web.Request) *web.Response { return web.NoContent() }
			group.Middleware(middleware.OperationLog{}, middleware.Permission{}).Put("/reports/settings", save).Name(ordinary)
			group.Middleware(middleware.RequiredOperationLog{}, middleware.Permission{}).Put("/reports/publish", save).Name(required)
		}},
	})
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPathWhere("data.log_actions", func(actions []string) bool {
		return slices.Contains(actions, ordinary) && !slices.Contains(actions, required)
	})
	groups, err := middleware.LogActionsByPlugin(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{ordinary, required} {
		if _, ok := groups["reports"][action]; !ok {
			t.Errorf("missing logged action %q for reports", action)
		}
	}
	manager.PutJSON("/admin/reports/publish", map[string]string{"note": "private"}).AssertNoContent()
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": required, "params": nil})
}

func TestOperationLogResponseCode(t *testing.T) {
	client, manager := plugintest.Manager(t, plugin.Entry{
		Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Routes: func(router *routing.Router) {
			group := router.Middleware(middleware.Authenticate{}, middleware.OperationLog{})
			group.Get("/reports/empty", func(*web.Request) *web.Response {
				return web.NoContent()
			}).Name("reports.empty")
			group.Get("/reports/invalid", func(*web.Request) *web.Response {
				return web.JSON(map[string]string{"code": "invalid"})
			}).Name("reports.invalid")
		}},
	})
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	manager.GetJSON("/admin/roles").AssertOK().AssertNothingReported()
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "permission.roles.index", "code": 200, "params": nil})
	manager.GetJSON("/admin/reports/empty").AssertNoContent().AssertNothingReported()
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "reports.empty", "http_code": 204, "code": nil})
	manager.GetJSON("/admin/reports/invalid").AssertOK().AssertJSONPath("code", "invalid").
		AssertReportedWhere(func(err *json.UnmarshalTypeError) bool { return err.Field == "code" })
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "reports.invalid", "http_code": 200, "code": nil})
}

func TestOperationLogLimitsFilteredJSONByByteLength(t *testing.T) {
	_, manager := plugintest.Manager(t)
	keyword := "中<" + strings.Repeat("a", 5000-len(`{"keyword":"中<"}`))
	path := "/admin/admins?token=hidden&keyword=" + url.QueryEscape(keyword)
	manager.GetJSON(path).AssertOK().AssertNothingReported()
	manager.GetJSON("/admin/operation-logs").AssertOK().
		AssertJSONPath("data.0.params", map[string]string{"keyword": keyword})

	manager.GetJSON(path + "x").AssertOK().AssertNothingReported()
	manager.GetJSON("/admin/operation-logs").AssertOK().AssertJSONPath("data.0.params", map[string]any{
		"_truncated": true, "_original_bytes": 5001, "_field_count": 1,
	})
}

func TestAdminGuardProvidesCurrentAdmin(t *testing.T) {
	client, manager := plugintest.Manager(t, plugin.Entry{
		Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Routes: func(router *routing.Router) {
			router.Middleware(middleware.Authenticate{}).Get("/reports/me", func(r *web.Request) *web.Response {
				ctx := db.Writer(r.Context())
				account := models.CurrentAdmin(ctx)
				current, err := adminauth.Current(ctx)
				if err != nil {
					return api.Fail(err)
				}
				return api.OK(map[string]any{
					"username":        r.User[models.Admin]().Username,
					"id":              auth.ID(ctx),
					"subject":         access.Current(ctx).ID,
					"current":         current.ID,
					"super":           account.IsSuperAdmin,
					"has_credentials": account.Password != "",
				})
			}).Name("reports.me")
		}},
	})
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	client.GetJSON("/admin/reports/me").AssertUnauthorized()
	manager.GetJSON("/admin/reports/me").AssertOK().AssertJSONPath("data.username", "manager").
		AssertJSONPath("data.id", fmt.Sprint(id)).AssertJSONPath("data.subject", fmt.Sprint(id)).
		AssertJSONPath("data.current", id).AssertJSONPath("data.super", true).AssertJSONPath("data.has_credentials", false)
}

func TestAdminGuardRejectsMismatchedSubject(t *testing.T) {
	ctx := auth.WithUser(t.Context(), &models.Admin{ID: 12, IsSuperAdmin: true})
	ctx = access.WithSubject(ctx, &access.Subject{ID: "34"})
	if _, err := adminauth.Current(ctx); !db.IsNotFound(err) {
		t.Fatalf("current admin with mismatched subject: %v", err)
	}
}

func TestAdminRejectsEmptySubjectID(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.ActingAs(&models.Admin{}).GetJSON("/admin/user/info").
		AssertStatus(500).AssertJSONPath("code", 500).AssertDontSee("empty subject ID")
}

func TestSubjectAloneCannotAuthenticateAdmin(t *testing.T) {
	client := plugintest.BootstrapManager(t)
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	client.ActingAs(&access.Subject{ID: fmt.Sprint(id)}).GetJSON("/admin/user/info").AssertUnauthorized()
}

func TestPluginListIncludesManifestMetadata(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	client.GetJSON("/admin/plugins").AssertUnauthorized()
	member.GetJSON("/admin/plugins").AssertForbidden()
	manager.GetJSON("/admin/plugins").AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.1.id", "system").
		AssertJSONPath("data.0.id", "admin").
		AssertJSONPath("data.0.title", "权限管理").
		AssertJSONPath("data.0.description", "提供管理员登录、账号、角色、菜单、部门和岗位管理。")
}

func TestProfileAndRouteUseTheSameRolePermissions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.is_super_admin", false).
		AssertJSONCount("data.role_codes", 0).AssertJSONCount("data.actions", 0).AssertJSONCount("data.menus", 0)

	const key = "permission.roles.index"
	node := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", key))
	member.GetJSON("/admin/roles").AssertForbidden()
	roleID := plugintest.GrantMemberPermissions(t, manager, node)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.role_codes", []string{"reader"}).
		AssertJSONPath("data.actions", []string{key})
	member.GetJSON("/admin/user/profile").AssertOK().AssertJSONPath("data.role_names", []string{"Reader"})
	member.GetJSON("/admin/roles").AssertOK()

	manager.PutJSON(fmt.Sprintf("/admin/roles/%d", roleID), map[string]any{
		"code": "reader", "name": "Reader", "permission_ids": []int64{},
	}).AssertOK()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.role_codes", []string{"reader"}).
		AssertJSONCount("data.actions", 0)
	member.GetJSON("/admin/roles").AssertForbidden()
}

func TestMultipleRolesMergePermissionsForAssignedAccountOnly(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	nodes := db.Table("admin_permissions")
	view := plugintest.RowID(t, client, nodes.WhereEq("permission_key", "permission.roles.index"))
	edit := plugintest.RowID(t, client, nodes.WhereEq("permission_key", "permission.roles.update"))
	show := plugintest.RowID(t, client, nodes.WhereEq("permission_key", "permission.roles.show"))
	anotherView := plugintest.SavedID(t, manager.PostJSON("/admin/menus", map[string]any{
		"type": 3, "title": "List roles", "permission_key": "permission.roles.index",
	}))
	editor := plugintest.SavedID(t, manager.PostJSON("/admin/roles", map[string]any{
		"code": "editor", "name": "Editor", "permission_ids": []int64{view, edit},
	}))
	reader := plugintest.SavedID(t, manager.PostJSON("/admin/roles", map[string]any{
		"code": "reader", "name": "Reader", "permission_ids": []int64{anotherView, show},
	}))
	manager.PostJSON("/admin/admins", map[string]any{
		"username": "operator", "password": plugintest.Password, "status": 1, "role_ids": []int64{reader, editor},
	}).AssertOK()
	manager.GetJSON("/admin/admins?keyword=operator").AssertOK().AssertJSONPath("data.0.role_ids", []int64{editor, reader})
	operator := client.WithToken(admintest.Login(t, client, "operator", plugintest.Password))
	operator.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.role_codes", []string{"editor", "reader"}).
		AssertJSONPath("data.actions", []string{"permission.roles.index", "permission.roles.show", "permission.roles.update"})
	operator.GetJSON("/admin/roles").AssertOK()
	member.GetJSON("/admin/roles").AssertForbidden()
}

func TestPluginActivationControlsActionsAndRoutes(t *testing.T) {
	const publish = "announcement.publish"
	announcement := plugin.Entry{
		Manifest: plugin.Manifest{
			ID: "announcement", Version: "1.0.0", Permissions: []string{publish},
			Requires: map[string]string{"admin": "*"},
		},
		Plugin: plugin.Definition{Routes: func(route *routing.Router) {
			route.Middleware(middleware.Authenticate{}, middleware.Permission{}).
				Post("/announcements/publish", func(*web.Request) *web.Response {
					return api.OK("published")
				}).Name(publish)
		}},
	}
	const endpoint = "/admin/announcements/publish"
	client, manager := plugintest.Manager(t, announcement)
	member := plugintest.Member(t, client)
	member.PostJSON(endpoint, nil).AssertNotFound()
	client.Command("catch:plugin:enable announcement").AssertSuccessful()
	member.PostJSON(endpoint, nil).AssertForbidden()
	manager.GetJSON("/admin/user/info").AssertOK().
		AssertJSONPath("data.actions", append([]string{publish}, builtInPermissions()...))
	manager.PostJSON(endpoint, nil).AssertOK()

	node := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", publish))
	plugintest.GrantMemberPermissions(t, manager, node)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", []string{publish}).AssertJSONCount("data.menus", 0)
	member.PostJSON(endpoint, nil).AssertOK()

	client.Command("catch:plugin:disable announcement").AssertSuccessful()
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", builtInPermissions())
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.actions", 0)
	manager.PostJSON(endpoint, nil).AssertNotFound()
	member.PostJSON(endpoint, nil).AssertNotFound()
	client.Command("catch:plugin:enable announcement").AssertSuccessful()
	member.PostJSON(endpoint, nil).AssertOK()
}

func TestExistingTokenReflectsSuperAdminChanges(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	member := plugintest.Member(t, client)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.is_super_admin", false)
	member.GetJSON("/admin/roles").AssertForbidden()

	if _, err := db.Table("admin").WhereEq("username", "member").Update(client.Context(), db.Values{"is_super_admin": true}); err != nil {
		t.Fatal(err)
	}
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.is_super_admin", true).
		AssertJSONCount("data.role_codes", 0).AssertJSONPath("data.actions", admin.Entry().Manifest.Permissions).
		AssertJSONPath("data.menus.0.children.0.name", "Admins")
	member.GetJSON("/admin/roles").AssertOK()

	const key = "permission.menus.index"
	plugintest.GrantMemberPermissions(t, member, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", key)))
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", admin.Entry().Manifest.Permissions)
	if _, err := db.Table("admin").WhereEq("username", "member").Update(client.Context(), db.Values{"is_super_admin": false}); err != nil {
		t.Fatal(err)
	}
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.is_super_admin", false).
		AssertJSONPath("data.role_codes", []string{"reader"}).AssertJSONPath("data.actions", []string{key})
	member.GetJSON("/admin/roles").AssertForbidden()
	member.GetJSON("/admin/menus").AssertOK()
}
