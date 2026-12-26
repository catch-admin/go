package admin_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"

	"plugins/admin/auth"
	"plugins/admin/enums"
	"plugins/admin/events"
	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/internal/settings"
)

func TestAuthenticationEvents(t *testing.T) {
	client := plugintest.BootstrapManager(t)
	client.FreezeSecond()
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	dispatched := eventtest.New(client, eventtest.Only(
		events.AttemptingLogin{}, events.CredentialsValidated{}, events.LoggedIn{},
		events.LoginFailed{}, events.LoggedOut{}, events.UserAuthenticated{},
	))
	const ip = "192.0.2.10"
	browser := client.WithIP(ip).WithHeader("User-Agent", "Browser/1.0")
	browser.PostJSON("/admin/auth/login", nil).AssertUnprocessable()
	browser.PostJSON("/admin/auth/login", map[string]string{
		"account": "manager", "password": plugintest.Password, "captcha": "1234",
	}).AssertUnprocessable()
	browser.GetJSON("/admin/user/info").AssertUnauthorized()
	dispatched.AssertNothingDispatched()

	_, answer := admintest.Captcha(t, browser)
	login := browser.PostJSON("/admin/auth/login", map[string]any{
		"account": "manager", "password": plugintest.Password, "captcha": answer, "remember": true,
	}).AssertOK().JSON[struct {
		Data auth.LoginResult `json:"data"`
	}]()
	dispatched.AssertDispatchedTimes[events.AttemptingLogin](1)
	dispatched.AssertDispatchedTimes[events.CredentialsValidated](1)
	dispatched.AssertDispatchedTimes[events.LoggedIn](1)
	dispatched.AssertDispatched(func(e events.LoggedIn) bool {
		return e.AdminID == id && e.Account == "manager" && e.IP == ip && e.Remember &&
			e.UserAgent == "Browser/1.0" && e.LoginAt.Equal(client.Now())
	})
	dispatched.AssertNotDispatched[events.LoginFailed]()
	dispatched.AssertNotDispatched[events.UserAuthenticated]()
	signedIn := browser.WithToken(login.Data.Token)
	signedIn.GetJSON("/admin/user/info").AssertOK()
	dispatched.AssertDispatched(func(e events.UserAuthenticated) bool {
		return e.AdminID == id && e.Route == "admin.info" && e.IP == ip
	})
	signedIn.PostJSON("/admin/auth/logout", nil).AssertOK()
	signedIn.PostJSON("/admin/auth/logout", nil).AssertUnauthorized()
	dispatched.AssertDispatchedTimes[events.UserAuthenticated](2)
	dispatched.AssertDispatchedTimes[events.LoggedOut](1)
	dispatched.AssertDispatched(func(e events.LoggedOut) bool { return e.AdminID == id && e.IP == ip })
	client.AssertDatabaseCount("admin_login_logs", 0) // The fake replaced the log listeners.
}

func TestLoginThrottledEvents(t *testing.T) {
	client, manager := plugintest.Manager(t)
	client.FreezeSecond()
	login := plugintest.LoginSettings(t, client)
	login.LoginLimit = 3
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	manager.PutJSON("/admin/settings/security", settings.Security{
		MinLength: 8, LockAttempts: 1, LockMinutes: 1, IPAllowlist: []string{},
	}).AssertOK()
	dispatched := eventtest.New(client, eventtest.Only(
		events.LoginFailed{}, events.LoginThrottled{}, events.LoggedIn{}, events.CredentialsValidated{},
	))
	const ip = "192.0.2.21"
	browser := client.WithIP(ip)
	for _, name := range []string{"unknown", "manager"} {
		browser.PostJSON("/admin/auth/login", admintest.LoginForm(t, browser, name, "incorrect")).AssertUnauthorized()
	}
	browser.PostJSON("/admin/auth/login", admintest.LoginForm(t, browser, "manager", plugintest.Password)).AssertTooManyRequests()
	browser.PostBody("/admin/auth/login", "application/json", []byte("{")).AssertTooManyRequests()
	dispatched.AssertDispatchedTimes[events.LoginFailed](2)
	dispatched.AssertDispatched(func(e events.LoginFailed) bool { return e.Account == "unknown" && e.AdminID == nil })
	dispatched.AssertDispatched(func(e events.LoginFailed) bool { return e.Account == "manager" && e.AdminID != nil })
	dispatched.AssertDispatchedTimes[events.LoginThrottled](2)
	dispatched.AssertDispatched(func(e events.LoginThrottled) bool { return e.IP == ip && e.Account == "manager" })
	dispatched.AssertDispatched(func(e events.LoginThrottled) bool { return e.IP == ip && e.Account == "" })
	dispatched.AssertNotDispatched[events.LoggedIn]()
	dispatched.AssertNotDispatched[events.CredentialsValidated]()
}

func TestPasswordAndOtherDeviceEvents(t *testing.T) {
	client, manager := plugintest.Manager(t)
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", plugintest.EditorAccount()))
	actor := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	endpoint := fmt.Sprintf("/admin/admins/%d", id)
	dispatched := eventtest.New(client, eventtest.Only(events.PasswordChanged{}, events.OtherDevicesLoggedOut{}, events.LoggedOut{}))
	editor := func(password string) string { return admintest.Login(t, client, "editor", password) }
	editor("editor-password")
	signedIn := client.WithToken(editor("editor-password"))
	dispatched.AssertDispatchedTimes[events.OtherDevicesLoggedOut](1)
	dispatched.AssertDispatched(func(e events.OtherDevicesLoggedOut) bool { return e.AdminID == id && e.Count == 1 })
	signedIn.PutJSON("/admin/user/password", map[string]string{
		"current_password": "editor-password", "password": "updated-password", "password_confirmation": "updated-password",
	}).AssertOK()
	dispatched.AssertDispatchedTimes[events.OtherDevicesLoggedOut](1)
	dispatched.AssertDispatched(func(e events.PasswordChanged) bool { return e.AdminID == id && e.ActorID == id })

	login := plugintest.LoginSettings(t, client)
	login.SingleSession = false
	manager.PutJSON("/admin/settings/login", login).AssertOK()
	editor("updated-password")
	editor("updated-password")
	manager.PutJSON(endpoint, map[string]any{"username": "editor", "status": 1, "password": "reset-password"}).AssertOK()
	dispatched.AssertDispatched(func(e events.PasswordChanged) bool { return e.AdminID == id && e.ActorID == actor })
	dispatched.AssertDispatched(func(e events.OtherDevicesLoggedOut) bool { return e.AdminID == id && e.Count == 2 })
	editor("reset-password")
	manager.PutJSON(endpoint, map[string]any{"username": "editor", "status": 2}).AssertOK()
	dispatched.AssertDispatchedTimes[events.PasswordChanged](2)
	dispatched.AssertDispatchedTimes[events.OtherDevicesLoggedOut](3)
	dispatched.AssertNotDispatched[events.LoggedOut]()
}

func TestOtherDeviceEventSkipsRollbackAndExpiredSessions(t *testing.T) {
	client := plugintest.BootstrapManager(t)
	client.FreezeSecond()
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	dispatched := eventtest.New(client, eventtest.Only(events.OtherDevicesLoggedOut{}))
	first := admintest.Login(t, client, "manager", plugintest.Password)
	rollback := errors.New("cancel revocation")
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if err := auth.RevokeAllTokens(ctx, id); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	client.WithToken(first).GetJSON("/admin/user/info").AssertOK()
	client.Travel(8 * time.Hour)
	admintest.Login(t, client, "manager", plugintest.Password)
	dispatched.AssertNothingDispatched()
}

func TestLoginObserversCannotChangeAuthenticationResult(t *testing.T) {
	var successes, failures int
	observer := plugin.Entry{
		Manifest: plugin.Manifest{ID: "observer", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Listeners: []plugin.Listener{
			plugin.Listen(func(context.Context, events.LoggedIn) error {
				successes++
				panic("observer failed")
			}),
			plugin.Listen(func(context.Context, events.LoginFailed) error {
				failures++
				return errors.New("observer failed")
			}),
		}},
	}
	client := plugintest.BootstrapManager(t, observer)
	admintest.Login(t, client, "manager", plugintest.Password)
	if successes != 0 {
		t.Fatal("disabled plugin received a login event")
	}
	client.Command("catch:plugin:enable observer").AssertSuccessful()
	token := admintest.Login(t, client, "manager", plugintest.Password)
	client.WithToken(token).GetJSON("/admin/user/info").AssertOK()
	browser := client.WithHeader("Accept-Language", "en")
	browser.PostJSON("/admin/auth/login", admintest.LoginForm(t, browser, "manager", "incorrect")).AssertUnauthorized()
	if successes != 1 || failures != 1 {
		t.Fatalf("observer received %d successes and %d failures", successes, failures)
	}
	client.AssertDatabaseCount("admin_login_logs", 3)
	client.AssertDatabaseHas("admin_login_logs", db.Values{
		"account": "manager", "status": enums.LoginFailed,
		"message": "The account or password is incorrect, or the account is disabled.",
	})
}

func TestCredentialsValidatedDoesNotGuaranteeLogin(t *testing.T) {
	observer := plugin.Entry{
		Manifest: plugin.Manifest{ID: "observer", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Listeners: []plugin.Listener{
			plugin.Listen(func(ctx context.Context, e events.CredentialsValidated) error {
				_, err := db.Table("admin").WhereEq("id", e.AdminID).Update(ctx, db.Values{"status": enums.StatusDisabled})
				return err
			}),
		}},
	}
	client := plugintest.BootstrapManager(t, observer)
	client.Command("catch:plugin:enable observer").AssertSuccessful()
	dispatched := eventtest.New(client, eventtest.Only(events.LoggedIn{}, events.LoginFailed{}))
	client.PostJSON("/admin/auth/login", admintest.LoginForm(t, client, "manager", plugintest.Password)).AssertUnauthorized()
	dispatched.AssertNotDispatched[events.LoggedIn]()
	dispatched.AssertDispatchedTimes[events.LoginFailed](1)
	client.AssertDatabaseCount("admin_sessions", 0)
}
