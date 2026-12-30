package feature_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
	adminauth "plugins/admin/auth"
)

func TestCatchAdminRegistersManagementCommands(t *testing.T) {
	client := tests.New(t)
	client.Command("catch:plugin:list").AssertSuccessful().
		AssertOutputContains("权限管理").
		AssertOutputContains("系统管理")
	client.Command("catch:plugin:enable missing").AssertFailed()
	client.GetJSON("/admin/missing").AssertNotFound()
}

func TestBuiltinPluginLayout(t *testing.T) {
	client := tests.New(t)
	for _, id := range []string{"admin", "system", "monitor"} {
		client.Command("catch:check --plugin=" + id + " --json").AssertSuccessful()
		client.Command("catch:inspect --plugin=" + id + " --json").AssertSuccessful().
			AssertOutputContains(`"entry":"plugins/` + id + `/plugin.go"`).AssertOutputMissing("unknown_operation")
		path := filepath.Join(config.Root(), "plugins", id, "operations.go")
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			t.Errorf("expected plugin contracts in %s", path)
		}
	}
}

func TestBuiltinPluginDependencies(t *testing.T) {
	client := tests.New(t)
	client.Command("catch:plugin:enable system").AssertFailed()
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.GetJSON("/admin/settings").AssertNotFound()
	client.Command("catch:plugin:enable system").AssertSuccessful()
	client.GetJSON("/admin/settings").AssertUnauthorized()
	client.Command("catch:plugin:disable system").AssertFailed()
}

func TestHostUserSessionCannotAccessAdminProfile(t *testing.T) {
	client := tests.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	user := client.Create(factories.User)
	client.ActingAs(&user).GetJSON("/admin/user/info").AssertUnauthorized()
	if _, err := adminauth.Current(auth.WithUser(client.Context(), &user)); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("current admin for host user: %v", err)
	}
}

func TestAdminUsesHostLanguages(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"APP_LOCALE": "zh-CN", "APP_FALLBACK_LOCALE": "zh-CN"}))
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	const path = "/admin/auth/login"
	body := map[string]string{}
	c.PostJSON(path, body).AssertUnprocessable().AssertJSONPath("data.account.0", "请填写账号")
	c.WithHeader("Accept-Language", "en-US,en;q=0.9,zh-CN;q=0.1").PostJSON(path, body).
		AssertUnprocessable().AssertJSONPath("data.account.0", "The account field is required.")
	c.WithHeader("Accept-Language", "zh").PostJSON(path, body).AssertUnprocessable().AssertJSONPath("data.account.0", "请填写账号")
	// The login page and the Go application read this from the same plugin file.
	en := lang.WithLocale(c.Context(), "en")
	if got := lang.Get(en, "admin.login.subtitle", "name", "Example"); got != "Sign in to the Example console" {
		t.Fatalf("login subtitle: %q", got)
	}
}

func TestAdminRespectsConfiguredLocale(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"APP_LOCALE": "en", "APP_FALLBACK_LOCALE": "zh-CN"}))
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	c.PostJSON("/admin/auth/login", map[string]string{}).AssertUnprocessable().AssertJSONPath("data.account.0", "The account field is required.")
}
