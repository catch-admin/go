package admin_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/webtest"

	"plugins/admin"
	"plugins/admin/adminerr"
	"plugins/admin/auth"
	"plugins/admin/enums"
	"plugins/admin/models"
	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/internal/settings"
)

func TestCreateAdminValidatesPassword(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()

	client.Command("admin:create operator").AssertFailed()
	client.Command("admin:create --no-interaction").AssertFailed()
	client.AssertDatabaseCount("admin", 0)

	tooLong := strings.Repeat("密", 25)
	const password = "八个汉字也能通过"
	var output strings.Builder
	input := strings.Join([]string{"", "  operator  ", "1234567", tooLong, "declined-password", "n", "default-password", "", password, "y", ""}, "\n")
	cli := console.New(strings.NewReader(input), &output, &output)
	for _, cmd := range admin.Entry().Plugin.Commands {
		if cmd.Name() == "admin:create" {
			if err := cmd.Run(client.Context(), cli); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	text := output.String()
	before, _, found := strings.Cut(text, "管理员密码")
	if !found || !strings.Contains(before, "至少 8 个字符，最多 72 字节") ||
		strings.Count(text, "管理员账号") < 2 || strings.Count(text, "管理员密码（明文显示）") != 5 ||
		strings.Count(text, "确认使用该密码吗？") != 3 {
		t.Fatal("expected username, password policy and confirmation retries")
	}
	for _, secret := range []string{"1234567", tooLong, "declined-password", "default-password", password} {
		if strings.Contains(text, secret) {
			t.Fatal("printed a password")
		}
	}
	client.AssertDatabaseCount("admin", 1)
	admintest.Login(t, client, "operator", password)
}

func TestAdminLoginAndLogout(t *testing.T) {
	client := testapp.New(t, laravel.Options{Packages: []laravel.Package{catchadmin.ServiceProvider(admin.Entry())}})
	client.PostJSON("/admin/auth/login", nil).AssertNotFound()
	client.GetJSON("/admin/roles").AssertNotFound()
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	const password = "operator-password"
	admintest.Create(client, "operator", password).
		AssertSuccessful().AssertOutputMissing(password)
	client.AssertDatabaseHas("admin", db.Values{"username": "operator"})
	client.AssertDatabaseMissing("admin", db.Values{"password": password})

	client.GetJSON("/admin/user/info").AssertUnauthorized()
	client.WithToken("invalid").GetJSON("/admin/user/info").AssertUnauthorized()

	login := func() string {
		return admintest.Login(t, client, "operator", password)
	}
	client.FreezeSecond()
	first := login()
	client.WithToken(first).GetJSON("/admin/config").AssertOK().
		AssertJSONPath("data.security.min_length", 8).AssertJSONMissingPath("data.security.ip_allowlist")
	client.WithToken(first).GetJSON("/admin/settings").AssertNotFound()
	client.WithToken(first).GetJSON("/admin/files").AssertNotFound()
	client.AssertDatabaseHas("admin_sessions", db.Values{
		"token_hash": models.TokenHash(first), "token_expires_at": client.Now().UTC().Add(8 * time.Hour),
	})
	client.AssertDatabaseMissing("admin_sessions", db.Values{"token_hash": first})
	client.WithToken(first).GetJSON("/admin/user/info").AssertOK().
		AssertJSONPath("data.username", "operator").
		AssertJSONPathWhere("data.id", func(id int64) bool { return id > 0 }).
		AssertJSONPath("data.email", nil).AssertJSONPath("data.avatar", nil).
		AssertJSONMissingPath("data.password").AssertJSONMissingPath("data.token_hash")

	second := login()
	client.AssertDatabaseCount("admin_sessions", 1)
	client.AssertDatabaseMissing("admin_sessions", db.Values{"token_hash": models.TokenHash(first)})
	client.WithToken(first).GetJSON("/admin/user/info").AssertUnauthorized()
	client.WithToken(second).PostJSON("/admin/auth/logout", nil).AssertOK().
		AssertExactJSON(map[string]any{"code": 200, "msg": "ok", "data": nil})
	client.AssertDatabaseCount("admin_sessions", 0)
	client.AssertDatabaseCount("admin_login_logs", 2)
	client.WithToken(second).GetJSON("/admin/user/info").AssertUnauthorized()

	third := login()
	client.Travel(8 * time.Hour)
	client.WithToken(third).GetJSON("/admin/user/info").AssertUnauthorized()
}

func TestAdminLoginRejectsInvalidCredentials(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	admintest.Create(client, "operator", "original-password").AssertSuccessful()

	client.PostJSON("/admin/auth/login", map[string]string{}).AssertUnprocessable().
		AssertJSONPath("code", 422).
		AssertJSONStructure(map[string]any{"data": []string{"account", "password", "captcha"}})
	client.WithHeader("Accept-Language", "zh-CN").PostJSON("/admin/auth/login", map[string]string{"captcha": "!"}).
		AssertUnprocessable().AssertJSONPath("data.account.0", "请填写账号").AssertJSONPath("data.captcha.0", "验证码格式有误")
	client.WithHeader("Accept-Language", "en").PostJSON("/admin/auth/login", admintest.LoginForm(t, client, "unknown", "other-password")).
		AssertUnauthorized().AssertJSONPath("msg", "The account or password is incorrect, or the account is disabled.")
	for _, name := range []string{"operator", "unknown"} {
		client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, name, "other-password")).
			AssertUnauthorized().AssertExactJSON(map[string]any{"code": 401, "msg": "账号或密码错误，或账号已停用", "data": nil})
	}
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "operator"))
	client.AssertDatabaseHas("admin_login_logs", db.Values{"account": "operator", "admin_id": id, "status": enums.LoginFailed})
	client.AssertDatabaseHas("admin_login_logs", db.Values{"account": "unknown", "admin_id": nil, "status": enums.LoginFailed})

	admintest.Create(client, "operator", "other-password").
		AssertFailed().AssertErrorOutputContains("用户名已被使用")
}

func TestAdminLoginLimitsRepeatedAttempts(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Freeze()
	for range 10 {
		client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, "unknown", "wrong-password")).AssertUnauthorized()
	}
	client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, "unknown", "wrong-password")).AssertTooManyRequests().AssertJSONPath("code", 429)
	client.PostBody("/admin/auth/login", "application/json", []byte("{")).AssertTooManyRequests().AssertJSONPath("code", 429)
}

func TestAdminAccountLoginRecordsSuccessAndReturnsProfile(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	const password = "operator-password"
	const email = "Operator@example.test"
	const mobile = "13800138000"
	const avatar = "images/operator.png"
	admintest.Create(client, "operator", password, "--email="+email, "--mobile="+mobile).AssertSuccessful()
	if _, err := db.Table("admin").WhereEq("username", "operator").Update(client.Context(), db.Values{"avatar": avatar}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin", db.Values{"username": "operator", "login_at": nil, "login_ip": nil})
	client.FreezeSecond()
	admintest.Login(t, client.WithIP("192.0.2.10"), email, password)
	client.AssertDatabaseHas("admin", db.Values{"username": "operator", "login_at": client.Now().UTC(), "login_ip": "192.0.2.10"})

	client.Travel(time.Minute)
	const loginIP = "2001:db8::12"
	browser := client.WithIP(loginIP).WithHeader("User-Agent", "Mozilla/5.0 (Linux; Android 14) Chrome/120 Safari/537 EdgA/120")
	token := admintest.Login(t, browser, mobile, password)
	client.AssertDatabaseHas("admin_login_logs", db.Values{"ip": loginIP, "browser": "Edge", "platform": "Android"})
	lastLogin := client.Now().UTC()
	client.WithToken(token).GetJSON("/admin/user/info").AssertOK().
		AssertJSONPath("data.username", "operator").AssertJSONPath("data.email", email).
		AssertJSONPathWhere("data.avatar", func(link string) bool { return strings.HasSuffix(link, "/storage/"+avatar) })
	client.Travel(time.Minute)
	client.WithIP("192.0.2.11").PostJSON("/admin/auth/login", admintest.LoginForm(t, client, email, "invalid-password")).AssertUnauthorized()
	client.AssertDatabaseHas("admin", db.Values{"username": "operator", "login_at": lastLogin, "login_ip": loginIP})
}

func TestDisabledAdminCannotLogInOrUseExistingToken(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	const password = "operator-password"
	admintest.Create(client, "operator", password).AssertSuccessful()
	token := admintest.Login(t, client, "operator", password)

	account := db.Table("admin").WhereEq("username", "operator")
	if _, err := account.Update(client.Context(), db.Values{"status": enums.StatusDisabled}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON("/admin/user/info").AssertUnauthorized()
	client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, "operator", password)).
		AssertUnauthorized().AssertExactJSON(map[string]any{"code": 401, "msg": "账号或密码错误，或账号已停用", "data": nil})
}

func TestAdminLoginWithEmailShapedUsernameAndAmbiguousAccounts(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	const email = "Operator@example.test"
	const password = "operator-password"
	admintest.Create(client, email, password).AssertSuccessful()
	admintest.Create(client, "other", "other-password", "--email="+email).
		AssertFailed().AssertErrorOutputContains("邮箱已被使用")
	token := admintest.Login(t, client, email, password)
	client.WithToken(token).GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.username", email)
	admintest.Create(client, "other", "other-password").AssertSuccessful()
	if _, err := db.Table("admin").WhereEq("username", "other").Update(client.Context(), db.Values{"email": email}); err != nil {
		t.Fatal(err)
	}
	for _, pass := range []string{password, "other-password"} {
		client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, email, pass)).AssertUnauthorized()
	}
}

func TestLoginFailuresFollowAccountAcrossIdentifiers(t *testing.T) {
	client, manager := plugintest.Manager(t)
	policy := settings.Security{MinLength: 8, LockAttempts: 2, LockMinutes: 1, IPAllowlist: []string{}}
	manager.PutJSON("/admin/settings/security", policy).AssertOK()
	admintest.Create(client, "member", plugintest.Password, "--email=member@example.test", "--mobile=13800138000").AssertSuccessful()

	login := func(account, password string) *webtest.Response {
		form := admintest.LoginForm(t, client, account, password)
		return client.PostJSON("/admin/auth/login", form)
	}
	login("member", "wrong-password").AssertUnauthorized()
	login("member@example.test", plugintest.Password).AssertOK()
	login("member@example.test", "wrong-password").AssertUnauthorized()
	login("13800138000", "wrong-password").AssertUnauthorized()
	login("member", plugintest.Password).AssertTooManyRequests()
	client.Travel(61 * time.Second)
	admintest.Login(t, client, "member", plugintest.Password)
}

func TestLoginUpgradesPasswordHashOnlyOnSuccess(t *testing.T) {
	client := plugintest.New(t)
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	admintest.Create(client, "operator", plugintest.Password).AssertSuccessful()
	ctx := client.Context()
	legacy, err := hash.Make(ctx, plugintest.Password)
	if err != nil {
		t.Fatal(err)
	}
	legacy = strings.Replace(legacy, "$2y$", "$2a$", 1)
	account := db.Table("admin").WhereEq("username", "operator")
	if _, err := account.Update(ctx, db.Values{"password": legacy}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, "operator", "wrong-password")).AssertUnauthorized()
	client.AssertDatabaseHas("admin", db.Values{"username": "operator", "password": legacy})
	admintest.Login(t, client, "operator", plugintest.Password)
	stored, err := account.Value[string](ctx, "password")
	if err != nil || hash.NeedsRehash(ctx, stored) || !hash.Check(plugintest.Password, stored) {
		t.Fatalf("expected an upgraded password hash, err = %v", err)
	}
}

func TestCreateTokenRechecksValidatedAdmin(t *testing.T) {
	for _, change := range []string{"password", "status"} {
		t.Run(change, func(t *testing.T) {
			client := plugintest.New(t)
			ctx := client.Context()
			client.Command("catch:plugin:enable admin").AssertSuccessful()
			admintest.Create(client, "operator", plugintest.Password).AssertSuccessful()
			admin, err := auth.Validate(ctx, "operator", plugintest.Password)
			if err != nil {
				t.Fatal(err)
			}
			values := db.Values{"status": enums.StatusDisabled}
			if change == "password" {
				password, err := hash.Make(ctx, "new-operator-password")
				if err != nil {
					t.Fatal(err)
				}
				values = db.Values{"password": password}
			}
			if _, err := db.Table("admin").WhereEq("id", admin.ID()).Update(ctx, values); err != nil {
				t.Fatal(err)
			}
			token, err := auth.CreateToken(ctx, admin, "192.0.2.1", false)
			if token != "" || !errors.Is(err, adminerr.InvalidCredentials) {
				t.Fatalf("expected credentials to be rejected, err = %v", err)
			}
			client.AssertDatabaseCount("admin_sessions", 0)
			client.AssertDatabaseHas("admin", db.Values{"id": admin.ID(), "login_ip": nil, "login_at": nil})
		})
	}
}
