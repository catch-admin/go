package system_test

import (
	"fmt"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tests/testapp"
	"go.laravel.com/db"

	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/internal/settings"
)

func TestSignedInConfig(t *testing.T) {
	client, manager := plugintest.Manager(t)
	client.GetJSON("/admin/config").AssertUnauthorized()
	member := plugintest.Member(t, client)
	member.GetJSON("/admin/settings").AssertForbidden()
	upload, err := settings.UploadOptions(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	member.GetJSON("/admin/config").AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertExactJSON(map[string]any{"code": 200, "msg": "ok", "data": map[string]any{
			"timezone": catchadmin.Location(client.Context()).String(),
			"basic":    map[string]string{"name": "CatchAdmin", "logo": "", "favicon": "", "default_avatar": ""},
			"login":    map[string]any{"methods": []string{"username", "email", "mobile"}},
			"security": map[string]any{
				"min_length": 8, "require_digit": false, "require_uppercase": false,
				"require_lowercase": false, "require_symbol": false,
			},
			"upload": map[string]any{
				"file_kb": upload.FileKB, "image_kb": upload.ImageKB, "avatar_kb": upload.AvatarKB,
				"extensions": upload.Extensions, "image_extensions": upload.ImageExtensions,
			},
		}})
	manager.PutJSON("/admin/settings/basic", settings.Basic{Name: "Team", LoginSubtitle: "welcome"}).AssertOK()
	member.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.basic.name", "Team").AssertDontSee("welcome")
}

func TestSettingsFollowActionGrants(t *testing.T) {
	client, manager := plugintest.Manager(t)
	client.GetJSON("/admin/settings").AssertUnauthorized()
	member := plugintest.Member(t, client)
	const preview = "/admin/settings/captcha/preview"
	captcha := plugintest.LoginSettings(t, client).Captcha
	member.GetJSON("/admin/settings").AssertForbidden()
	member.PostJSON(preview, captcha).AssertForbidden()
	page := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "SystemSetting"))
	read := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.settings.index"))
	write := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.settings.update"))
	role := plugintest.GrantMemberPermissions(t, manager, page, read)
	member.GetJSON("/admin/user/info").AssertOK().
		AssertJSONPath("data.menus.0.name", "SystemSetting").
		AssertJSONPath("data.actions", []string{"permission.settings.index"})
	member.GetJSON("/admin/settings").AssertOK()
	member.PostJSON(preview, captcha).AssertOK().AssertJSONMissingPath("data.answer")
	member.PutJSON("/admin/settings/basic", settings.Basic{Name: "Team"}).AssertForbidden()
	client.AssertDatabaseCount("admin_settings", 0)
	manager.PutJSON(fmt.Sprintf("/admin/roles/%d", role), map[string]any{
		"name": "Reader", "code": "reader", "permission_ids": []int64{page, write},
	}).AssertOK()
	member.GetJSON("/admin/settings").AssertForbidden()
	member.PostJSON(preview, captcha).AssertForbidden()
	member.PutJSON("/admin/settings/basic", settings.Basic{Name: "Team"}).AssertOK().AssertJSONPath("data.name", "Team")
}

func TestSettingsValidation(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PutJSON("/admin/settings/unknown", map[string]any{}).AssertNotFound()
	manager.PutJSON("/admin/settings/basic", settings.Basic{Name: "Test", Logo: "//other.test/logo"}).AssertUnprocessable().AssertJSONCount("data.logo", 1)
	manager.PutJSON("/admin/settings/login", map[string]any{"expire": 60}).AssertUnprocessable()
	manager.PutJSON("/admin/settings/login", map[string]any{"expire": 0}).AssertUnprocessable()
	client.AssertDatabaseCount("admin_settings", 0)
}

func TestSettingsSaveAndRefresh(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.basic.name", "CatchAdmin").
		AssertJSONMissingPath("data.session_storage_ready").
		AssertJSONPath("data.login.captcha_settings.enabled", true).AssertJSONPath("data.login.expire", 28800).
		AssertJSONPath("data.operation_log.max_bytes", 5000)
	manager.PutJSON("/admin/settings/basic", settings.Basic{Name: "Team", Logo: "/logo.png"}).AssertOK().AssertJSONPath("code", 200)
	client.GetJSON("/admin/auth/captcha").AssertOK().AssertJSONPath("data.branding.name", "Team")
	manager.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.basic.logo", "/logo.png")
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONMissingPath("data.branding").AssertJSONMissingPath("data.password_policy")
	manager.PutJSON("/admin/settings/basic", settings.Basic{Name: "研发后台"}).AssertOK()
	client.AssertDatabaseCount("admin_settings", 9)
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.basic.name", "研发后台").AssertJSONPath("data.basic.logo", "")
	ctx := client.Context()
	if fallback, err := settings.Get(ctx, "custom.limit", 5000); err != nil || fallback != 5000 {
		t.Fatalf("default limit %d: %v", fallback, err)
	}
	if err := settings.Set(ctx, "custom", map[string]any{"codes": []string{"a", "b"}, "enabled": false}); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set(ctx, "custom", map[string]any{"enabled": true}); err != nil {
		t.Fatal(err)
	}
	codes, err := settings.Get[[]string](ctx, "custom.codes")
	if err != nil || len(codes) != 2 || codes[1] != "b" {
		t.Fatalf("codes %v: %v", codes, err)
	}
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONMissingPath("data.custom")
}

func TestExcelRetentionSettings(t *testing.T) {
	client := plugintest.SetupManager(t, testapp.New(t, plugintest.Options()))
	manager := client.WithToken(admintest.Login(t, client, "manager", plugintest.Password))
	const endpoint = "/admin/settings/upload"
	const field = "data.upload.excel_retention_days"
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath(field, 7)
	upload, err := settings.UploadOptions(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, days := range []int{30, 3650, 0} {
		upload.ExcelRetentionDays = days
		manager.PutJSON(endpoint, upload).AssertOK().AssertJSONPath("data.excel_retention_days", days)
		manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath(field, days)
	}
	for _, days := range []int{-1, 3651} {
		upload.ExcelRetentionDays = days
		manager.PutJSON(endpoint, upload).AssertUnprocessable().AssertJSONCount("data.excel_retention_days", 1)
	}
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath(field, 0)
}

func TestLoginSettingsApplyToNewSessions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	plugintest.Member(t, client)
	form := map[string]string{"account": "member", "password": plugintest.Password}
	client.PostJSON("/admin/auth/login", form).AssertUnprocessable()
	options := plugintest.LoginSettings(t, client)
	options.Captcha.Enabled, options.Expire = false, 60
	manager.PutJSON("/admin/settings/login", options).AssertOK().AssertJSONPath("code", 200)
	client.GetJSON("/admin/auth/captcha").AssertOK().AssertCookieExpired("admin_captcha").
		AssertHeaderMissing("X-RateLimit-Limit").AssertJSONMissingPath("data.enabled").
		AssertJSONPath("data.captcha", false).AssertJSONPath("data.image", "")
	login := client.PostJSON("/admin/auth/login", form).AssertOK().JSON[struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}]()
	member := client.WithToken(login.Data.Token)
	member.GetJSON("/admin/user/info").AssertOK()
	options.Captcha.Enabled, options.Expire = true, 28800
	manager.PutJSON("/admin/settings/login", options).AssertOK()
	client.PostJSON("/admin/auth/login", form).AssertUnprocessable()
	client.Travel(time.Minute)
	member.GetJSON("/admin/user/info").AssertUnauthorized()
	manager.GetJSON("/admin/user/info").AssertOK()
}

func TestOperationLogSettings(t *testing.T) {
	client, manager := plugintest.Manager(t)
	const url = "/admin/settings/operation_log"
	options, err := settings.LogOptions(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	options.ExcludeFields = []string{"KEYword"}
	manager.PutJSON(url, options).AssertOK().AssertJSONPath("code", 200)
	manager.GetJSON("/admin/admins?keyword=private&password=hidden&size=2").AssertOK()
	manager.GetJSON("/admin/operation-logs").AssertOK().AssertJSONPath("data.0.params", map[string]string{"size": "2"})
	options.ExcludeFields = []string{}
	options.MaxBytes = 10
	manager.PutJSON(url, options).AssertOK()
	manager.GetJSON("/admin/admins?keyword=example").AssertOK()
	manager.GetJSON("/admin/operation-logs").AssertOK().AssertJSONPath("data.0.params._truncated", true)
	options.RecordParams = false
	manager.PutJSON(url, options).AssertOK()
	manager.GetJSON("/admin/admins?keyword=example").AssertOK()
	manager.GetJSON("/admin/operation-logs").AssertOK().AssertJSONPath("data.0.params", nil)
	options.Enabled = false
	manager.PutJSON(url, options).AssertOK()
	manager.GetJSON("/admin/roles").AssertOK()
	client.AssertDatabaseMissing("admin_operation_logs", db.Values{"action": "permission.roles.index"})
	manager.PutJSON("/admin/settings/basic", settings.Basic{Name: "Test"}).AssertOK()
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "permission.settings.update", "path": "/admin/settings/basic", "params": nil})
}

func TestSettingsFollowEnabledPlugins(t *testing.T) {
	client, manager := plugintest.Manager(t, plugin.Entry{Manifest: plugin.Manifest{
		ID: "reports", Version: "1.0.0", Requires: map[string]string{"admin": "*"},
		Settings: []plugin.Setting{{Name: "reports", Title: "报表配置", Component: "/plugins/reports/setting", Sort: 25}},
	}})
	const path = "/admin/plugins/reports/enabled"
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONCount("data.tabs", 5)
	manager.PutJSON(path, nil).AssertOK()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONCount("data.tabs", 6).
		AssertJSONPath("data.tabs.2.name", "reports").AssertJSONPath("data.tabs.2.component", "/plugins/reports/setting").
		AssertJSONPath("data.tabs.3.name", "security").AssertJSONMissingPath("data.reports")
	if err := settings.Set(client.Context(), "reports", map[string]int{"days": 30}); err != nil {
		t.Fatal(err)
	}
	manager.PutJSON("/admin/settings/reports", map[string]int{"days": 10}).AssertNotFound()
	manager.DeleteJSON(path).AssertOK()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONCount("data.tabs", 5).AssertJSONPath("data.tabs.2.name", "security")
	manager.PutJSON(path, nil).AssertOK()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.tabs.2.name", "reports")
	if days, err := settings.Get[int](client.Context(), "reports.days"); err != nil || days != 30 {
		t.Fatalf("retained days %v: %v", days, err)
	}
}

func TestSettingsBranding(t *testing.T) {
	client, manager := plugintest.Manager(t)
	const path = "/admin/settings/basic"
	for _, value := range []string{"//cdn.test/img", "http://cdn.test/img", "/\\cdn.test/img", "javascript:alert(1)", "https://x@y.test"} {
		manager.PutJSON(path, settings.Basic{Name: "Team", Favicon: value}).AssertUnprocessable().AssertJSONCount("data.favicon", 1)
	}
	basic := settings.Basic{Name: "Team", Logo: "/team.png", Favicon: "/icon.ico", DefaultAvatar: "/avatar.png",
		LoginBackground: "https://cdn.test/bg.webp", LoginSubtitle: "内部平台", Recovery: "联系管理员", Copyright: "© Team", Announcement: "维护通知"}
	manager.PutJSON(path, basic).AssertOK()
	manager.PutJSON(path, map[string]string{"name": "Team 2", "logo": ""}).AssertUnprocessable().AssertJSONCount("data.favicon", 1)
	client.GetJSON("/admin/auth/captcha").AssertOK().AssertJSONPath("data.branding.favicon", "/icon.ico").
		AssertJSONPath("data.branding.announcement", "维护通知").AssertJSONPath("data.branding.login_background", "https://cdn.test/bg.webp").
		AssertJSONPath("data.branding.recovery", "联系管理员").AssertJSONPath("data.branding.login_subtitle", "内部平台").
		AssertJSONPath("data.branding.copyright", "© Team")
	manager.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.basic.default_avatar", "/avatar.png").AssertJSONMissingPath("data.basic.copyright")
	basic.Announcement = ""
	manager.PutJSON(path, basic).AssertOK()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.basic.announcement", "").AssertJSONPath("data.basic.favicon", "/icon.ico")
}

func TestSettingsRequireCompleteGroups(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PutJSON("/admin/settings/basic", map[string]string{"name": "Team", "logo": ""}).
		AssertUnprocessable().AssertJSONCount("data.announcement", 1)
	manager.PutJSON("/admin/settings/login", map[string]any{"expire": 120}).
		AssertUnprocessable().AssertJSONCount("data.methods", 1)
	manager.PutJSON("/admin/settings/operation_log", map[string]any{
		"enabled": true, "record_params": false, "max_bytes": 5000, "exclude_fields": []string{},
	}).AssertUnprocessable().AssertJSONCount("data.methods", 1).
		AssertJSONCount("data.exclude_actions", 1).AssertJSONCount("data.slow_ms", 1).
		AssertJSONCount("data.login_retention_days", 1).AssertJSONCount("data.operation_retention_days", 1)
	client.AssertDatabaseCount("admin_settings", 0)
}

func TestSettingsInputAndSavedValues(t *testing.T) {
	_, manager := plugintest.Manager(t)
	groups := manager.GetJSON("/admin/settings").AssertOK().AssertJSONCount("data", 7).JSON[struct {
		Data map[string]any `json:"data"`
	}]().Data
	for _, group := range []string{"basic", "login", "security", "operation_log", "upload"} {
		values := groups[group].(map[string]any)
		manager.PutJSON("/admin/settings/"+group, values).AssertOK().AssertHeader("Cache-Control", "no-store").
			AssertJSONPath("data", values)
	}
	basic := groups["basic"].(map[string]any)
	basic["logo"] = nil
	manager.PutJSON("/admin/settings/basic", basic).AssertOK().AssertJSONPath("data.logo", "")
	delete(basic, "logo")
	manager.PutJSON("/admin/settings/basic", basic).AssertUnprocessable().AssertJSONCount("data.logo", 1)

	upload := groups["upload"].(map[string]any)
	delete(upload, "watermark")
	manager.PutJSON("/admin/settings/upload", upload).AssertOK().AssertJSONPath("data.watermark", "")
	upload["watermark"] = nil
	manager.PutJSON("/admin/settings/upload", upload).AssertOK().AssertJSONPath("data.watermark", "")

	login := groups["login"].(map[string]any)
	captcha := login["captcha_settings"].(map[string]any)
	captcha["lines"] = nil
	manager.PostJSON("/admin/settings/captcha/preview", captcha).AssertOK().AssertJSONMissingPath("data.answer")
	manager.PutJSON("/admin/settings/login", login).AssertOK().AssertJSONPath("data.captcha_settings.lines", []string{})
	delete(captcha, "lines")
	manager.PutJSON("/admin/settings/login", login).AssertUnprocessable()
}
