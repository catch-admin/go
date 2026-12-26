package system_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"plugins/admin/auth"
	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/internal/settings"
)

func TestLoginMethodsAndCaptchaSettings(t *testing.T) {
	client, manager := plugintest.Manager(t)
	login := plugintest.LoginSettings(t, client)
	login.Methods = []string{"email"}
	manager.PutJSON("/admin/settings/login", login).AssertUnprocessable()
	login.Methods = []string{"username"}
	login.Captcha.Length, login.Captcha.Expire = 6, 30
	login.LoginLimit = 1
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	admintest.Create(client, "member", plugintest.Password, "--email=member@example.test").AssertSuccessful()

	browser := client.WithIP("192.0.2.5")
	form := admintest.LoginForm(t, browser, "member", plugintest.Password)
	if len(form["captcha"]) != 6 {
		t.Fatal("wrong captcha length")
	}
	client.Travel(31 * time.Second)
	browser.PostJSON("/admin/auth/login", form).AssertUnprocessable()
	browser.PostJSON("/admin/auth/login", form).AssertTooManyRequests()
	browser.GetJSON("/admin/auth/captcha").AssertOK()
	other := client.WithIP("192.0.2.6")
	other.PostJSON("/admin/auth/login", admintest.LoginForm(t, other, "member@example.test", plugintest.Password)).AssertUnauthorized()
	admintest.Login(t, client.WithIP("192.0.2.7"), "member", plugintest.Password)
}

func TestSecurityLockAndIPSettings(t *testing.T) {
	client, manager := plugintest.Manager(t)
	policy := settings.Security{MinLength: 8, LockMinutes: 2, LockAttempts: 2, IPAllowlist: []string{"invalid"}}
	manager = manager.WithIP("192.0.2.8")
	manager.PutJSON("/admin/settings/security", policy).AssertUnprocessable()
	policy.IPAllowlist = []string{"192.0.2.5"}
	manager.PutJSON("/admin/settings/security", policy).AssertUnprocessable()
	policy.IPAllowlist = []string{"192.0.2.0/24", "2001:db8::1"}
	manager.PutJSON("/admin/settings/security", policy).AssertOK()
	manager.WithIP("192.0.3.1").GetJSON("/admin/user/info").AssertForbidden()
	manager.WithIP("192.0.3.1").GetJSON("/admin/auth/captcha").AssertForbidden()
	manager.WithIP("192.0.3.1").PostJSON("/admin/auth/login", nil).AssertForbidden()
	for _, ip := range []string{"192.0.2.1", "2001:db8::1"} {
		browser := client.WithIP(ip)
		browser.PostJSON("/admin/auth/login", admintest.LoginForm(t, browser, "manager", "wrong-password")).AssertUnauthorized()
	}
	browser := client.WithIP("192.0.2.2")
	browser.PostJSON("/admin/auth/login", admintest.LoginForm(t, browser, "manager", plugintest.Password)).AssertTooManyRequests()
	client.Travel(121 * time.Second)
	admintest.Login(t, browser, "manager", plugintest.Password)
}

func TestSecurityPasswordStrength(t *testing.T) {
	client, manager := plugintest.Manager(t)
	admintest.Create(client, "member", plugintest.Password).AssertSuccessful()
	policy := settings.Security{MinLength: 12, LockMinutes: 2, RequireDigit: true, RequireUppercase: true, RequireLowercase: true, RequireSymbol: true, IPAllowlist: []string{}}
	manager.PutJSON("/admin/settings/security", policy).AssertOK()
	manager.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.security.min_length", 12)
	manager.PostJSON("/admin/admins", map[string]any{"username": "test", "password": plugintest.Password, "status": 1}).AssertUnprocessable()
	member := client.WithToken(admintest.Login(t, client, "member", plugintest.Password))
	member.GetJSON("/admin/user/info").AssertOK()
	member.PutJSON("/admin/user/password", map[string]string{"current_password": plugintest.Password, "password": "missing-symbol1", "password_confirmation": "missing-symbol1"}).AssertUnprocessable()
	const changed = "Changed-password1"
	member.PutJSON("/admin/user/password", map[string]string{"current_password": plugintest.Password, "password": changed, "password_confirmation": changed}).AssertOK()
	member.GetJSON("/admin/user/info").AssertUnauthorized()
	client.WithToken(admintest.Login(t, client, "member", changed)).GetJSON("/admin/user/info").AssertOK()
}

func TestSecurityConcurrentSessions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	first := plugintest.Member(t, client)
	login := plugintest.LoginSettings(t, client)
	login.SingleSession = false
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	second := client.WithToken(admintest.Login(t, client.WithIP("192.0.2.8"), "member", plugintest.Password))
	client.AssertDatabaseCount("admin_sessions", 3)
	first.GetJSON("/admin/user/info").AssertOK()
	second.PostJSON("/admin/auth/logout", nil).AssertOK()
	client.AssertDatabaseHas("admin", db.Values{"username": "member", "login_ip": "192.0.2.8"})
	client.AssertDatabaseMissing("admin_sessions", db.Values{"login_ip": "192.0.2.8"})
	first.GetJSON("/admin/user/info").AssertOK()
	second.GetJSON("/admin/user/info").AssertUnauthorized()
	third := client.WithToken(admintest.Login(t, client, "member", plugintest.Password))
	first.PostJSON("/admin/auth/logout", nil).AssertOK()
	first.GetJSON("/admin/user/info").AssertUnauthorized()
	third.GetJSON("/admin/user/info").AssertOK()
	last := client.WithToken(admintest.Login(t, client, "member", plugintest.Password))
	const changed = "changed-password"
	third.PutJSON("/admin/user/password", map[string]string{"current_password": plugintest.Password, "password": changed, "password_confirmation": changed}).AssertOK()
	third.GetJSON("/admin/user/info").AssertUnauthorized()
	last.GetJSON("/admin/user/info").AssertUnauthorized()
	client.AssertDatabaseCount("admin_sessions", 1)
	manager.GetJSON("/admin/user/info").AssertOK()
}

func TestLoginSettingsRejectPartialOrNullValues(t *testing.T) {
	client, manager := plugintest.Manager(t)
	login := plugintest.LoginSettings(t, client)
	valid := map[string]any{"captcha_settings": login.Captcha, "methods": []string{"username"}, "expire": 60, "login_limit": 3, "remember_expire": 0, "single_session": true}
	manager.PutJSON("/admin/settings/login", valid).AssertOK().AssertJSONMissingPath("data.captcha_limit")
	for key, value := range valid {
		valid[key] = nil
		manager.PutJSON("/admin/settings/login", valid).AssertUnprocessable()
		delete(valid, key)
		manager.PutJSON("/admin/settings/login", valid).AssertUnprocessable()
		valid[key] = value
	}
	manager.PutJSON("/admin/settings/login", map[string]any{"expire": 300}).AssertUnprocessable()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONMissingPath("data.login.captcha").AssertJSONPath("data.login.login_limit", 3).
		AssertJSONMissingPath("data.login.captcha_limit")
}

func TestRememberLoginExpiry(t *testing.T) {
	client, manager := plugintest.Manager(t)
	client.FreezeSecond()
	admintest.Create(client, "member", plugintest.Password).AssertSuccessful()

	const path = "/admin/settings/login"
	login := plugintest.LoginSettings(t, client)
	login.Expire = 600
	for _, invalid := range []int{-1, 599, 600, 2592001} {
		login.RememberExpire = invalid
		manager.PutJSON(path, login).AssertUnprocessable().
			AssertJSONStructure(map[string]any{"data": []string{"remember_expire"}})
	}
	signIn := func(remember bool) *laraveltest.Client {
		t.Helper()
		_, answer := admintest.Captcha(t, client)
		response := client.PostJSON("/admin/auth/login", map[string]any{
			"account": "member", "password": plugintest.Password, "captcha": answer, "remember": remember,
		}).AssertOK().JSON[struct {
			Data auth.LoginResult `json:"data"`
		}]()
		return client.WithToken(response.Data.Token)
	}

	login.RememberExpire = 0
	manager.PutJSON(path, login).AssertOK()
	client.GetJSON("/admin/auth/captcha").AssertOK().AssertJSONPath("data.remember_expire", 0)
	disabled := signIn(true)
	disabled.GetJSON("/admin/user/info").AssertOK()
	client.Travel(10 * time.Minute)
	disabled.GetJSON("/admin/user/info").AssertUnauthorized()

	login.RememberExpire = 7 * 86400
	manager.PutJSON(path, login).AssertOK()
	client.GetJSON("/admin/auth/captcha").AssertOK().AssertJSONPath("data.remember_expire", login.RememberExpire)
	normal := signIn(false)
	normal.GetJSON("/admin/user/info").AssertOK()
	client.Travel(10 * time.Minute)
	normal.GetJSON("/admin/user/info").AssertUnauthorized()

	remembered := signIn(true)
	client.Travel(7*24*time.Hour - time.Second)
	remembered.GetJSON("/admin/user/info").AssertOK()
	client.Travel(time.Second)
	remembered.GetJSON("/admin/user/info").AssertUnauthorized()
}

func TestLoginMethodsProtectEnabledAccounts(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	manager.PutJSON("/admin/user/profile", map[string]any{"username": "manager", "email": "manager@example.test"}).AssertOK()
	manager.PostJSON("/admin/admins", map[string]any{"username": "disabled", "password": plugintest.Password, "status": 2}).AssertOK()
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", map[string]any{"username": "removed", "password": plugintest.Password, "status": 1}))
	manager.DeleteJSON(fmt.Sprintf("/admin/admins/%d", id)).AssertOK()

	login := plugintest.LoginSettings(t, client)
	login.Methods = []string{"email", "mobile"}
	manager.PutJSON("/admin/settings/login", login).AssertUnprocessable().AssertSee("1 个启用账号")
	member.GetJSON("/admin/config").AssertOK().AssertJSONCount("data.login.methods", 3)
	member.PutJSON("/admin/user/profile", map[string]any{"username": "member", "mobile": "13800000001"}).AssertOK()
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	member.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.login.methods", login.Methods)
	login.Methods = []string{"email"}
	manager.PutJSON("/admin/settings/login", login).AssertUnprocessable().AssertSee("1 个启用账号")
	manager.WithHeader("Accept-Language", "en").PutJSON("/admin/settings/login", login).
		AssertUnprocessable().AssertSee("one active account")
}

func TestLoginMethodsRetainAccessAfterProfileChanges(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PutJSON("/admin/user/profile", map[string]any{"username": "manager", "email": "manager@example.test"}).AssertOK()
	login := plugintest.LoginSettings(t, client)
	login.Methods = []string{"email"}
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	manager.PutJSON("/admin/user/profile", map[string]any{"username": "manager"}).AssertUnprocessable()
	manager.PutJSON("/admin/user/profile", map[string]any{"username": "manager", "email": "new@example.test"}).AssertOK()
	manager.PostJSON("/admin/admins", map[string]any{"username": "operator", "password": plugintest.Password, "status": 1}).AssertUnprocessable()
	admintest.Login(t, client, "new@example.test", plugintest.Password)
}

func TestSecuritySettingsRejectNullValues(t *testing.T) {
	_, manager := plugintest.Manager(t)
	valid := map[string]any{
		"min_length": 8, "require_digit": false, "require_lowercase": false, "require_uppercase": false, "require_symbol": false,
		"ip_allowlist": []string{}, "lock_attempts": 0, "lock_minutes": 15,
	}
	manager.PutJSON("/admin/settings/security", valid).AssertOK()
	for key, value := range valid {
		t.Run(key, func(t *testing.T) {
			valid[key] = nil
			manager.PutJSON("/admin/settings/security", valid).AssertUnprocessable()
			delete(valid, key)
			manager.PutJSON("/admin/settings/security", valid).AssertUnprocessable()
			valid[key] = value
		})
	}
}
