package admin_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"plugins/internal/plugintest"
)

func TestPositionInput(t *testing.T) {
	_, manager := plugintest.Manager(t)
	const path = "/admin/positions"
	manager.PostJSON(path, map[string]any{}).AssertUnprocessable().AssertJSONPath("msg", "请填写岗位名称")
	manager.PostJSON(path, map[string]any{"name": "Invalid", "status": nil}).AssertUnprocessable().AssertJSONCount("data.status", 1)
	manager.PostJSON(path, map[string]any{"name": strings.Repeat("岗", 129), "code": strings.Repeat("a", 129), "description": strings.Repeat("详", 1001), "sort": -1}).
		AssertUnprocessable().AssertJSONCount("data", 4).AssertJSONPath("msg", "岗位名称不能超过 128 个字符")
	id := plugintest.SavedID(t, manager.PostJSON(path, map[string]any{"name": "First", "code": "first", "description": "text", "sort": 7}))
	detail := fmt.Sprintf("%s/%d", path, id)
	manager.GetJSON(detail).AssertOK().AssertJSONPath("data.status", 1).AssertJSONCount("data", 9).
		AssertJSONMissingPath("data.admins").AssertJSONMissingPath("data.creator").AssertJSONMissingPath("data.deleted_at")
	manager.PostJSON(path, map[string]any{"name": "Other", "code": "other"}).AssertOK().AssertJSONPath("code", 200)
	manager.PutJSON(detail, map[string]any{"name": "Conflict", "code": "other"}).AssertUnprocessable().AssertJSONPath("data.code.0", "岗位编码已存在")
	manager.PutJSON(detail, map[string]any{"name": "Renamed"}).AssertOK().
		AssertJSONPath("data.code", "first").AssertJSONPath("data.description", "text").AssertJSONPath("data.sort", 7)
	manager.PutJSON(detail, map[string]any{"name": "Updated", "code": "first", "description": nil}).AssertOK().
		AssertJSONPath("data.name", "Updated").AssertJSONPath("data.description", nil).AssertJSONPath("data.status", 1)
	manager.PutJSON(detail, map[string]any{"name": "No code", "code": nil, "sort": 0}).AssertOK().AssertJSONPath("data.code", nil).AssertJSONPath("data.sort", 0)
}

func TestDeletingPositionClearsOnlyItsAdminAssignments(t *testing.T) {
	client, manager := plugintest.Manager(t)
	const path = "/admin/positions"
	writer := plugintest.SavedID(t, manager.PostJSON(path, map[string]string{"name": "Writer"}))
	reviewer := plugintest.SavedID(t, manager.PostJSON(path, map[string]string{"name": "Reviewer"}))
	account := plugintest.EditorAccount()
	account["position_ids"] = []int64{writer, reviewer}
	adminID := plugintest.SavedID(t, manager.PostJSON("/admin/admins", account))
	client.AssertDatabaseHas("admin_has_positions", db.Values{"admin_id": adminID, "position_id": writer})

	manager.DeleteJSON(fmt.Sprintf("%s/%d", path, writer)).AssertOK().AssertJSONPath("code", 200)
	client.AssertDatabaseMissing("admin_positions", db.Values{"id": writer})
	client.AssertDatabaseMissing("admin_has_positions", db.Values{"position_id": writer})
	client.AssertDatabaseHas("admin_has_positions", db.Values{"admin_id": adminID, "position_id": reviewer})
	client.AssertDatabaseHas("admin", db.Values{"id": adminID})
}

func TestPositionNameSearchMatchesLiteralText(t *testing.T) {
	_, manager := plugintest.Manager(t)
	const path = "/admin/positions"
	id := plugintest.SavedID(t, manager.PostJSON(path, db.Values{"name": "Edit_r 100%"}))
	plugintest.SavedID(t, manager.PostJSON(path, db.Values{"name": "Editor 1000"}))

	for _, keyword := range []string{"Edit_r", "100%"} {
		query := "?name=" + url.QueryEscape(keyword)
		manager.GetJSON(path+query).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.id", id)
		manager.GetJSON(path+"/options"+query).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", id)
	}
}

func TestPositionListPermission(t *testing.T) {
	client, manager := plugintest.Manager(t)
	const path = "/admin/positions"
	const options = path + "/options"
	client.GetJSON(options).AssertUnauthorized()
	client.GetJSON(path).AssertUnauthorized()
	member := plugintest.Member(t, client)
	member.GetJSON(path).AssertForbidden()
	member.GetJSON(options).AssertForbidden()
	plugintest.GrantMemberPermissions(t, manager, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.positions.index")))
	member.GetJSON(path).AssertOK().AssertJSONPath("current", 1).AssertJSONPath("size", 20).AssertJSONPath("total", 0).AssertJSONPath("data", []any{})

	member.GetJSON(options).AssertOK().AssertExactJSON(map[string]any{"code": 200, "msg": "ok", "data": []any{}})
	last := plugintest.SavedID(t, manager.PostJSON(path, map[string]any{"name": "Editor", "status": 2, "sort": 2, "code": "hidden"}))
	first := plugintest.SavedID(t, manager.PostJSON(path, map[string]any{"name": "Writer", "sort": 1}))
	rows := []map[string]any{{"id": first, "name": "Writer", "status": 1}, {"id": last, "name": "Editor", "status": 2}}
	member.GetJSON(options + "?size=1").AssertOK().AssertExactJSON(map[string]any{"code": 200, "msg": "ok", "data": rows})
	member.GetJSON(path+"?all=1&size=1").AssertOK().AssertJSONPath("total", 2).AssertJSONCount("data", 1)
	member.GetJSON(options+"?name=dit&status=2").AssertOK().AssertJSONPath("data", rows[1:])
	member.GetJSON(options+"?name=dit&status=1").AssertOK().AssertJSONCount("data", 0)
	member.GetJSON(fmt.Sprintf("%s/%d", path, first)).AssertForbidden()
}

func TestAdminErrorLocales(t *testing.T) {
	_, manager := plugintest.Manager(t)
	root := createRole(t, manager, "parent", 0)
	createRole(t, manager, "child", root)
	en := manager.WithHeader("Accept-Language", "en-US")
	en.DeleteJSON(fmt.Sprintf("/admin/roles/%d", root)).AssertOK().
		AssertJSONPath("code", 400).AssertJSONPath("msg", "Move or delete the child roles first.")
	en.PostJSON("/admin/positions", map[string]any{"name": strings.Repeat("x", 129)}).
		AssertUnprocessable().AssertJSONPath("data.name.0", "The position name field must not exceed 128 characters.")
	en.PostJSON("/admin/positions", map[string]any{"name": "Editor", "code": "edit"}).AssertOK()
	en.PostJSON("/admin/positions", map[string]any{"name": "Other", "code": "edit"}).
		AssertUnprocessable().AssertJSONPath("data.code.0", "This position code is already in use.")
}
