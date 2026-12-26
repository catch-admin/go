package admin_test

import (
	"encoding/base64"
	"image/png"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"plugins/admin/auth"
	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
)

func TestAdminCaptchaImage(t *testing.T) {
	client := plugintest.New(t)
	const path = "/admin/auth/captcha"
	client.GetJSON(path).AssertNotFound()
	client.Command("catch:plugin:enable admin").AssertSuccessful()

	reply := client.GetJSON(path).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertHeaderMissing("X-RateLimit-Limit").
		AssertJSONPath("data.branding.name", "CatchAdmin").AssertCookiePresent("admin_captcha").
		AssertJSONMissingPath("data.captcha_id").AssertJSONMissingPath("data.captcha_digits").
		AssertJSONMissingPath("data.enabled").AssertJSONPath("data.captcha", true).
		AssertJSONPathWhere("data.image", func(image string) bool {
			data, ok := strings.CutPrefix(image, "data:image/png;base64,")
			_, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
			return ok && err == nil
		})
	c := reply.Cookie("admin_captcha")
	if !c.HttpOnly || c.Path != "/admin/auth" || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 120 {
		t.Fatal("unexpected captcha cookie attributes")
	}
	if c.Value == "" || strings.Contains(reply.Header.Get("Set-Cookie"), c.Value) {
		t.Fatal("expected an encrypted captcha ID")
	}
}

func TestAdminLoginWithoutCaptcha(t *testing.T) {
	client, manager := plugintest.Manager(t)
	login := plugintest.LoginSettings(t, client)
	login.Captcha.Enabled = false
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	client.GetJSON("/admin/auth/captcha").AssertOK().AssertJSONPath("data.captcha", false).
		AssertJSONPath("data.image", "").AssertJSONMissingPath("data.answer")
	client.PostJSON("/admin/auth/login", map[string]string{"account": "manager", "password": plugintest.Password}).
		AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONCount("data", 1).
		AssertJSONStructure(map[string]any{"data": []string{"token"}})
}

func TestCaptchaSettingsSaveWithLogin(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.login.captcha_settings.enabled", true).
		AssertJSONPath("data.login.captcha_settings.type", "digits").AssertJSONPath("data.login.captcha_settings.length", 4).
		AssertJSONPath("data.login.captcha_settings.expire", 120)
	login := plugintest.LoginSettings(t, client)
	login.Expire = 600
	login.Captcha.Length, login.Captcha.Expire = 5, 90
	login.Captcha.Lines, login.Captcha.Noise = []string{}, 0
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.login.captcha_settings.length", 5).
		AssertJSONPath("data.login.captcha_settings.expire", 90).AssertJSONPath("data.login.expire", 600).
		AssertJSONPath("data.login.captcha_settings.noise", 0).AssertJSONCount("data.login.captcha_settings.lines", 0)
	admintest.Login(t, client, "manager", plugintest.Password)
}

func TestCaptchaPreviewAndLogin(t *testing.T) {
	client, manager := plugintest.Manager(t)
	plugintest.Member(t, client)
	const preview = "/admin/settings/captcha/preview"
	client.PostJSON(preview, nil).AssertUnauthorized()
	login := plugintest.LoginSettings(t, client)
	options := &login.Captcha
	options.Type, options.Font, options.Background = "letters", "hand", "#EDF2FF"
	options.Lines = []string{"slim", "sine", "hollow"}
	form := admintest.LoginForm(t, client, "member", plugintest.Password)
	manager.PostJSON(preview, options).AssertOK().AssertHeaderMissing("Set-Cookie").
		AssertHeader("Cache-Control", "no-store").AssertJSONCount("data", 1).
		AssertJSONPathWhere("data.image", func(image string) bool {
			return strings.HasPrefix(image, "data:image/png;base64,")
		})
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.login.captcha_settings.type", "digits")
	client.PostJSON("/admin/auth/login", form).AssertOK()

	for _, mode := range []string{"letters", "mixed"} {
		options.Type = mode
		if mode == "mixed" {
			options.Font, options.Background, options.Length = "bold", "random", 6
		}
		manager.PutJSON("/admin/settings/login", login).AssertOK()
		client.GetJSON("/admin/auth/captcha").AssertOK().AssertJSONPath("data.captcha_type", mode)
		form := admintest.LoginForm(t, client, "member", plugintest.Password)
		code := form["captcha"]
		if len(code) != options.Length || !strings.ContainsAny(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") ||
			strings.ContainsAny(code, "0123456789") != (mode == "mixed") {
			t.Fatalf("unexpected captcha format for %s", mode)
		}
		form["captcha"] = strings.Repeat("!", options.Length)
		client.PostJSON("/admin/auth/login", form).AssertUnprocessable().AssertJSONStructure(map[string]any{"data": []string{"captcha"}})
		form["captcha"] = strings.ToLower(code)
		client.PostJSON("/admin/auth/login", form).AssertOK()
	}
}

func TestCaptchaSettingsRejectInvalidOptions(t *testing.T) {
	_, manager := plugintest.Manager(t)
	valid := map[string]any{
		"enabled": true, "type": "digits", "length": 4, "expire": 120,
		"font": "sans", "background": "random", "lines": []string{"slim"}, "noise": 5,
	}
	for key, value := range map[string]any{
		"type": "other", "font": "unknown.ttf", "background": "red", "noise": 21,
		"length": 3, "expire": 601, "lines": []string{"invalid"}, "enabled": nil,
	} {
		field := key
		if key == "lines" {
			field = "lines.0"
		}
		before := valid[key]
		valid[key] = value
		manager.PutJSON("/admin/settings/login", map[string]any{
			"methods": []string{"username"}, "expire": 600, "login_limit": 10, "remember_expire": 0, "single_session": true, "captcha_settings": valid,
		}).AssertUnprocessable().AssertJSONStructure(map[string]any{"data": []string{"captcha_settings." + field}})
		manager.PostJSON("/admin/settings/captcha/preview", valid).AssertUnprocessable().
			AssertJSONStructure(map[string]any{"data": []string{field}})
		valid[key] = before
	}
}

func TestAdminLoginRequiresFreshCaptcha(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	const password = "operator-password"
	admintest.Create(client, "operator", password).AssertSuccessful()
	const path = "/admin/auth/login"
	reject := func(form map[string]string) {
		t.Helper()
		client.PostJSON(path, form).AssertUnprocessable().AssertJSONPath("code", 422).
			AssertJSONStructure(map[string]any{"data": []string{"captcha"}}).AssertJSONMissingPath("data.token")
	}
	reject(map[string]string{"account": "operator", "password": password})

	form := admintest.LoginForm(t, client, "operator", password)
	answer := form["captcha"]
	form["captcha"] = "0000"
	if answer == "0000" {
		form["captcha"] = "0001"
	}
	reject(form)
	form["captcha"] = answer
	reject(form)

	expired := admintest.LoginForm(t, client, "operator", password)
	client.Travel(2 * time.Minute)
	reject(expired)
	client.AssertDatabaseCount("admin_login_logs", 0)

	form = admintest.LoginForm(t, client, "operator", "wrong-password")
	client.PostJSON(path, form).AssertUnauthorized().AssertCookieExpired("admin_captcha")
	form["password"] = password
	reject(form)
	fresh := admintest.LoginForm(t, client, "operator", password)
	client.PostJSON(path, fresh).AssertOK().AssertCookieExpired("admin_captcha").AssertJSONPath("code", 200)
	reject(fresh)
}

func TestAdminLoginRequiresCaptchaCookie(t *testing.T) {
	client := plugintest.BootstrapManager(t)
	id, answer := admintest.Captcha(t, client)
	form := map[string]string{"account": "manager", "password": plugintest.Password, "captcha": answer, "captcha_id": id}
	client.NewBrowser().PostJSON("/admin/auth/login", form).AssertUnprocessable().
		AssertJSONStructure(map[string]any{"data": []string{"captcha"}}).AssertJSONMissingPath("data.token")
	delete(form, "captcha_id")
	client.PostJSON("/admin/auth/login", form).AssertOK().AssertCookieExpired("admin_captcha")
}

func TestAdminCaptchaAllowsOneConcurrentAttempt(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	id, answer := admintest.Captcha(t, client)
	ctx := client.Context()
	var attempts sync.WaitGroup
	var passed atomic.Int32
	for range 12 {
		attempts.Go(func() {
			ok, err := auth.VerifyCaptcha(ctx, id, answer)
			if err != nil {
				t.Error(err)
			}
			if ok {
				passed.Add(1)
			}
		})
	}
	attempts.Wait()
	if passed.Load() != 1 {
		t.Fatalf("accepted %d attempts for one captcha", passed.Load())
	}
}
