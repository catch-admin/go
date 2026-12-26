package admin_test

import (
	"net/url"
	"path"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"
	"plugins/internal/plugintest"
)

func TestUserCenter(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	client.GetJSON("/admin/user/profile").AssertUnauthorized()
	member.GetJSON("/admin/user/profile").AssertOK().AssertJSONPath("data.username", "member").
		AssertJSONCount("data", 9).AssertJSONMissingPath("data.actions").AssertJSONMissingPath("data.menus").
		AssertJSONMissingPath("data.password").AssertJSONMissingPath("data.token_hash")
	member.PutJSON("/admin/user/profile", map[string]string{"username": "manager"}).AssertUnprocessable()
	day := plugintest.FreezeStorageDay(client)
	var key, avatarURL string
	member.Upload("/admin/user/profile", url.Values{
		"_method": {"PUT"}, "username": {"reader"}, "mobile": {"13812345678"}, "is_super_admin": {"true"},
	}, webtest.FakeImage("avatar", "avatar.png", 32, 32)).AssertOK().
		AssertJSONPath("data.is_super_admin", false).
		AssertJSONPathWhere("data.avatar", func(link string) bool {
			avatarURL = link
			_, key, _ = strings.Cut(link, "/storage/")
			return path.Dir(key) == "images/"+day && len(path.Base(key)) == 40+len(".png") && strings.HasSuffix(key, ".png")
		})
	client.AssertDatabaseHas("admin", db.Values{"username": "reader", "avatar": key})
	client.Disk("public").AssertExists(key)
	client.Disk("local").AssertMissing(key)
	member.GetJSON("/admin/user/profile").AssertOK().AssertJSONPath("data.username", "reader").
		AssertJSONPath("data.mobile", "13812345678").AssertJSONPath("data.avatar", avatarURL)
	member.PutJSON("/admin/user/profile", map[string]any{"username": "reader", "remove_avatar": true}).
		AssertOK().AssertJSONPath("data.avatar", nil).AssertJSONPath("data.mobile", nil)
	client.AssertDatabaseHas("admin", db.Values{"username": "reader", "avatar": nil})
	client.Disk("public").AssertMissing(key)
	manager.GetJSON("/admin/user/login-logs").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.account", "manager")
	member.GetJSON("/admin/user/login-logs?account=manager&status=1").AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON("/admin/user/login-logs?account=man&status=1&current=2&size=1").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("current", 2).AssertJSONCount("data", 0)
	manager.GetJSON("/admin/user/login-logs?account=man%25").AssertOK().AssertJSONPath("total", 0)

	password := map[string]string{
		"current_password": "wrong", "password": "changed-password", "password_confirmation": "changed-password",
	}
	member.PutJSON("/admin/user/password", password).AssertUnprocessable().AssertJSONPath("data.current_password.0", "当前密码错误")
	password["current_password"] = plugintest.Password
	delete(password, "password_confirmation")
	member.PutJSON("/admin/user/password", password).AssertUnprocessable().AssertJSONStructure(map[string]any{"data": []string{"password"}})
	password["password_confirmation"] = "different-password"
	member.PutJSON("/admin/user/password", password).AssertUnprocessable().AssertJSONStructure(map[string]any{"data": []string{"password"}})
	password["password_confirmation"] = password["password"]
	member.PutJSON("/admin/user/password", password).AssertOK().AssertJSONPath("data", nil)
	member.GetJSON("/admin/user/profile").AssertUnauthorized()
}
