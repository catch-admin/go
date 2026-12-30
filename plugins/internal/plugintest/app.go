// Package plugintest sets up integration tests for the bundled plugins.
package plugintest

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/webtest"

	"plugins/admin"
	"plugins/admin/enums"
	"plugins/admin/tests/admintest"
	"plugins/internal/settings"
	"plugins/system"
)

func Options(extra ...plugin.Entry) laravel.Options {
	entries := append([]plugin.Entry{admin.Entry(), system.Entry()}, extra...)
	return laravel.Options{
		Packages:   []laravel.Package{catchadmin.ServiceProvider(entries...)},
		Migrations: []db.Migration{{Name: "create_jobs", Run: queue.CreateTables}},
	}
}

func New(t *testing.T, extra ...plugin.Entry) *laraveltest.Client {
	t.Helper()
	return testapp.New(t, Options(extra...), laraveltest.FakeDisk("public", "local"))
}

func FreezeStorageDay(client *laraveltest.Client) string {
	client.FreezeSecond()
	return client.Now().In(catchadmin.Location(client.Context())).Format("2006/01/02")
}

const Password = "test-manager-password"

func BootstrapManager(t *testing.T, extra ...plugin.Entry) *laraveltest.Client {
	t.Helper()
	return SetupManager(t, New(t, extra...))
}

func SetupManager(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	client.Command("catch:plugin:enable admin").AssertSuccessful()
	client.Command("catch:plugin:enable system").AssertSuccessful()
	admintest.Create(client, "manager", Password).AssertSuccessful()
	if _, err := db.Table("admin").WhereEq("username", "manager").Update(client.Context(), db.Values{"is_super_admin": true}); err != nil {
		t.Fatal(err)
	}
	return client
}

func Manager(t *testing.T, extra ...plugin.Entry) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()
	client := BootstrapManager(t, extra...)
	return client, client.WithToken(admintest.Login(t, client, "manager", Password))
}

func Member(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	admintest.Create(client, "member", Password).AssertSuccessful()
	return client.WithToken(admintest.Login(t, client, "member", Password))
}

func GrantMemberPermissions(t *testing.T, manager *laraveltest.Client, ids ...int64) int64 {
	t.Helper()
	role := SavedID(t, manager.PostJSON("/admin/roles", map[string]any{
		"code": "reader", "name": "Reader", "permission_ids": ids,
	}))
	manager.PutJSON(fmt.Sprintf("/admin/roles/%d/data-range", role), map[string]any{
		"data_range": enums.DataRangeAll,
	}).AssertOK().AssertJSONPath("code", 200)
	member := RowID(t, manager, db.Table("admin").WhereEq("username", "member"))
	manager.PutJSON(fmt.Sprintf("/admin/admins/%d", member), map[string]any{
		"username": "member", "status": 1, "role_ids": []int64{role},
	}).AssertOK()
	return role
}

func SavedID(t *testing.T, response *webtest.Response) int64 {
	t.Helper()
	return response.AssertOK().AssertJSONPath("code", 200).AssertJSONMissingPath("data.deleted_at").JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID
}

func RowID(t *testing.T, client *laraveltest.Client, query *db.Query) int64 {
	t.Helper()
	id, err := query.Value[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func CommittedContext(t *testing.T, extra ...plugin.Entry) context.Context {
	t.Helper()
	client := New(t, extra...)
	// RefreshDatabase uses a private SQLite memory database per connection.
	if db.From(client.Context()).Dialect() == db.SQLite {
		options := Options(extra...)
		options.Drivers = testapp.Drivers()
		client = laraveltest.New(t, options, laraveltest.Env(map[string]string{
			"APP_ENV":      "testing",
			"DATABASE_URL": "sqlite:" + filepath.Join(t.TempDir(), "test.sqlite"),
		}))
		client.Command("migrate").AssertSuccessful()
		return client.Context()
	}
	// Independent transactions need committed fixtures in RefreshDatabase's isolated database.
	conn, err := db.Open(db.Config{URL: config.From(client.Context()).Database.URL}, testapp.Drivers()...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn.Context(client.Context())
}

func AssertBusinessFailure(t *testing.T, response *webtest.Response, message string) {
	t.Helper()
	response.AssertOK().AssertExactJSON(map[string]any{"code": 400, "msg": message, "data": nil})
}

func LoginSettings(t *testing.T, client *laraveltest.Client) settings.Login {
	t.Helper()
	login, err := settings.LoginOptions(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return login
}

func EditorAccount() map[string]any {
	return map[string]any{
		"username": "editor", "email": "editor@example.test", "mobile": "13812345678",
		"status": 1, "password": "editor-password",
	}
}
