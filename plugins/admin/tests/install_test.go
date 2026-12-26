package admin_test

import (
	"io"
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/lang"

	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/internal/settings"
)

func TestInstallCreatesFirstAdminAndPreservesPassword(t *testing.T) {
	t.Setenv("CATCHADMIN_ADMIN_PASSWORD", "")
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	install := func(input string) error {
		return event.Dispatch(client.Context(), plugin.Installing{Console: console.New(strings.NewReader(input), io.Discard, io.Discard)})
	}
	if err := install("\n" + plugintest.Password + "\n"); err != nil {
		t.Fatal(err)
	}
	if err := install(""); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("admin_permissions", db.Values{"plugin_id": "system"})
	client.AssertDatabaseCount("admin", 1)
	client.AssertDatabaseHas("admin", db.Values{"username": "admin", "is_super_admin": true})
	client.WithToken(admintest.Login(t, client, "admin", plugintest.Password)).GetJSON("/admin/roles").AssertOK()
}

func TestInstallRetriesInvalidPasswordsWithoutConfirmation(t *testing.T) {
	t.Setenv("CATCHADMIN_ADMIN_PASSWORD", "")
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	const password = "八个汉字也能通过"
	tooLong := strings.Repeat("密", 25)
	input := strings.Join([]string{" operator ", "", "short", tooLong, password, ""}, "\n")
	var output strings.Builder
	cli := console.New(strings.NewReader(input), &output, &output)
	if err := event.Dispatch(client.Context(), plugin.Installing{Console: cli}); err != nil {
		t.Fatal(err)
	}
	text := output.String()
	before, _, found := strings.Cut(text, "管理员密码")
	if !found || !strings.Contains(before, "至少 8 个字符，最多 72 字节") {
		t.Fatal("missing password requirements before the first prompt")
	}
	if strings.Count(text, "管理员账号") != 1 || strings.Count(text, "管理员密码（明文显示）") != 4 ||
		strings.Contains(text, "确认使用该密码吗？") || !strings.Contains(text, "请重新输入") {
		t.Fatal("expected retries only for invalid passwords")
	}
	for _, secret := range []string{"short", tooLong, password} {
		if strings.Contains(text, secret) {
			t.Fatal("installer printed a password")
		}
	}
	client.AssertDatabaseCount("admin", 1)
	client.AssertDatabaseHas("admin", db.Values{"username": "operator", "is_super_admin": true})
	admintest.Login(t, client, "operator", password)
}

func TestInstallPromptsWithConfiguredPasswordPolicy(t *testing.T) {
	t.Setenv("CATCHADMIN_ADMIN_PASSWORD", "")
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	policy := settings.Security{MinLength: 12, RequireDigit: true, RequireUppercase: true, RequireLowercase: true, RequireSymbol: true}
	if err := settings.Set(client.Context(), "security", policy); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	cli := console.New(strings.NewReader("admin\nShort1!x\nMissingSymbol1\nStrong-Secret1\n"), &output, &output)
	if err := event.Dispatch(client.Context(), plugin.Installing{Console: cli}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "至少 12 个字符") || !strings.Contains(output.String(), "数字、大写字母、小写字母、特殊字符") {
		t.Fatal("password hint does not match the configured policy")
	}
	client.AssertDatabaseHas("admin", db.Values{"username": "admin", "is_super_admin": true})
}

func TestInstallUnattendedUsesPasswordFromEnvironment(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	var output strings.Builder
	install := func(password string) error {
		t.Setenv("CATCHADMIN_ADMIN_PASSWORD", password)
		return event.Dispatch(client.Context(), plugin.Installing{Console: console.New(nil, &output, &output)})
	}
	for _, password := range []string{"", "short"} {
		if err := install(password); err == nil {
			t.Fatal("accepted missing or invalid unattended password")
		}
		client.AssertDatabaseCount("admin", 0)
	}
	if err := install(plugintest.Password); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), plugintest.Password) {
		t.Fatal("installer printed the environment password")
	}
	client.AssertDatabaseHas("admin", db.Values{"username": "admin", "is_super_admin": true})
	admintest.Login(t, client, "admin", plugintest.Password)
}

func TestInstallDoesNotPromoteAnExistingAccount(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	admintest.Create(client, "admin", plugintest.Password).AssertSuccessful().
		AssertErrorOutputContains("普通管理员")
	err := event.Dispatch(client.Context(), plugin.Installing{Console: console.New(nil, io.Discard, io.Discard)})
	if err == nil {
		t.Fatal("expected installation to require a fresh database")
	}
	client.AssertDatabaseHas("admin", db.Values{"username": "admin", "is_super_admin": false})
}

func TestInstallEnglishAdminPrompts(t *testing.T) {
	t.Setenv("CATCHADMIN_ADMIN_PASSWORD", "")
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	ctx := lang.WithLocale(client.Context(), "en")
	if err := settings.Set(ctx, "security", settings.Security{MinLength: 10, RequireDigit: true, RequireUppercase: true}); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	c := console.New(strings.NewReader("\nshort\nStrong-Secret1\n"), &out, &out)
	for range 2 {
		if err := event.Dispatch(ctx, plugin.Installing{Console: c}); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{"Administrator username", "Administrator password (visible)", "at least 10 characters", "a digit, an uppercase letter", "Please try again.", "Created super administrator admin", "Keeping the existing super administrator"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing English text %q", want)
		}
	}
	if strings.Contains(out.String(), "Strong-Secret1") || strings.Contains(out.String(), "admin.install.") {
		t.Fatal("password or untranslated key in output")
	}
	client.AssertDatabaseCount("admin", 1)
}
