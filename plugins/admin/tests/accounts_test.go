package admin_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"

	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
)

func TestAdminAccountList(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	client.GetJSON("/admin/admins").AssertUnauthorized()
	member.GetJSON("/admin/admins").AssertForbidden()
	manager.GetJSON("/admin/admins?status=3").AssertOK().AssertJSONCount("data", 0).AssertJSONPath("total", 0)
	manager.GetJSON("/admin/admins").AssertOK().AssertJSONPath("current", 1).AssertJSONPath("size", 20)

	managerID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", plugintest.EditorAccount()))
	manager.GetJSON("/admin/admins?current=1&size=10&keyword=%20editor%20&status=1").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.username", "editor").
		AssertJSONPath("data.0.creator_id", managerID).
		AssertJSONMissingPath("data.0.password").AssertJSONMissingPath("data.0.token_hash").
		AssertJSONMissingPath("data.0.remember_token").AssertJSONMissingPath("data.0.token_expires_at")
	manager.GetJSON("/admin/admins?current=2&size=10&keyword=editor").AssertOK().
		AssertJSONCount("data", 0).AssertJSONPath("current", 2).AssertJSONPath("size", 10).AssertJSONPath("total", 1)
	manager.GetJSON("/admin/admins?keyword=editor&status=abc&size=101").AssertOK().
		AssertJSONPath("size", 101).AssertJSONPath("total", 1).AssertJSONPath("data.0.id", id)
	manager.GetJSON("/admin/admins?keyword=ed_tor").AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON("/admin/admins?keyword=not-an-account").AssertOK().AssertJSONCount("data", 0).AssertJSONPath("total", 0)
	manager.GetJSON("/admin/admins?keyword=example.test&status=2").AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON("/admin/admins?keyword=13812345678&status=1").AssertOK().AssertJSONPath("data.0.id", id)
}

func TestAdminListReturnsOrderedAssignmentIDs(t *testing.T) {
	_, manager := plugintest.Manager(t)
	role := plugintest.SavedID(t, manager.PostJSON("/admin/roles", map[string]any{"code": "editor", "name": "Editor"}))
	writer := plugintest.SavedID(t, manager.PostJSON("/admin/positions", map[string]any{"name": "Writer", "sort": 2}))
	reviewer := plugintest.SavedID(t, manager.PostJSON("/admin/positions", map[string]any{"name": "Reviewer", "sort": 1}))
	account := plugintest.EditorAccount()
	account["role_ids"] = []int64{role, role}
	account["position_ids"] = []int64{writer, reviewer, writer}
	manager.PostJSON("/admin/admins", account).AssertOK()

	manager.GetJSON("/admin/admins?keyword=editor").AssertOK().
		AssertJSONPath("data.0.role_ids", []int64{role}).
		AssertJSONPath("data.0.position_ids", []int64{reviewer, writer}).
		AssertJSONMissingPath("data.0.roles").AssertJSONMissingPath("data.0.positions")
}

func TestAdminReportsAllConflictingIdentifiers(t *testing.T) {
	_, manager := plugintest.Manager(t)
	input := plugintest.EditorAccount()
	manager.PostJSON("/admin/admins", input).AssertOK().AssertJSONPath("code", 200)
	want := map[string]any{
		"code": 422, "msg": "用户名已被使用",
		"data": map[string][]string{
			"username": {"用户名已被使用"},
			"email":    {"邮箱已被使用"},
			"mobile":   {"手机号已被使用"},
		},
	}
	manager.PostJSON("/admin/admins", input).AssertUnprocessable().AssertExactJSON(want)
	manager.PutJSON("/admin/user/profile", map[string]any{
		"username": input["username"], "email": input["email"], "mobile": input["mobile"],
	}).AssertUnprocessable().AssertExactJSON(want)
	manager.PostJSON("/admin/admins", map[string]any{
		"username": input["email"], "status": 1, "password": "long-password",
	}).AssertUnprocessable().AssertJSONPath("data.username.0", "用户名已被使用")
	manager.PostJSON("/admin/admins", map[string]any{
		"username": "other", "mobile": input["mobile"], "status": 1, "password": "long-password",
	}).AssertUnprocessable().AssertJSONPath("data.mobile.0", "手机号已被使用")
}

func TestAdminCreationValidatesEmailAndPassword(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PostJSON("/admin/admins", map[string]any{
		"username": "other", "email": strings.Repeat("a", 256), "status": 1, "password": "short",
	}).AssertUnprocessable().AssertJSONCount("data.email", 1).AssertJSONCount("data.password", 1)
	managerID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	manager.PostJSON("/admin/admins", map[string]any{"id": managerID, "username": "bad", "status": 1}).
		AssertUnprocessable().AssertJSONCount("data.password", 1)
	for _, password := range []string{"", "short", strings.Repeat(" ", 8), strings.Repeat("密", 25)} {
		manager.PostJSON("/admin/admins", map[string]any{"username": "bad", "status": 1, "password": password}).
			AssertUnprocessable().AssertJSONCount("data.password", 1)
	}
}

func TestAdminEditKeepsAccountIdentityAndSession(t *testing.T) {
	client, manager := plugintest.Manager(t)
	managerID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	input := plugintest.EditorAccount()
	created := manager.PostJSON("/admin/admins", input)
	id := plugintest.SavedID(t, created)
	created.AssertJSONPath("data.username", "editor").AssertJSONPath("data.creator_id", managerID).
		AssertJSONMissingPath("data.password")
	editor := client.WithToken(admintest.Login(t, client, "editor", "editor-password"))

	delete(input, "password")
	input["id"] = managerID
	manager.PutJSON(fmt.Sprintf("/admin/admins/%d", id), input).AssertOK().
		AssertJSONPath("data.id", id).AssertJSONPath("data.username", "editor").AssertJSONPath("data.creator_id", managerID).
		AssertJSONMissingPath("data.password").AssertJSONMissingPath("data.token_hash").AssertJSONMissingPath("data.deleted_at")
	input["password"] = ""
	manager.PutJSON(fmt.Sprintf("/admin/admins/%d", id), input).AssertOK().AssertJSONPath("code", 200)
	input["password"] = "short"
	manager.PutJSON(fmt.Sprintf("/admin/admins/%d", id), input).AssertUnprocessable().AssertJSONCount("data.password", 1)
	editor.GetJSON("/admin/user/info").AssertOK()
}

func TestAdminUpdatePreservesOmittedContacts(t *testing.T) {
	client, manager := plugintest.Manager(t)
	input := plugintest.EditorAccount()
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", input))
	url := fmt.Sprintf("/admin/admins/%d", id)
	edit := map[string]any{"username": "renamed", "status": 1}
	manager.PutJSON(url, edit).AssertOK().AssertJSONPath("data.email", input["email"]).AssertJSONPath("data.mobile", input["mobile"])
	client.AssertDatabaseHas("admin", db.Values{"id": id, "username": "renamed", "email": input["email"], "mobile": input["mobile"]})

	edit["email"] = "new@example.test"
	manager.PutJSON(url, edit).AssertOK().AssertJSONPath("data.mobile", input["mobile"])
	delete(edit, "email")
	edit["mobile"] = nil
	manager.PutJSON(url, edit).AssertOK().AssertJSONPath("data.email", "new@example.test").AssertJSONPath("data.mobile", nil)
	client.AssertDatabaseHas("admin", db.Values{"id": id, "email": "new@example.test", "mobile": nil})
}

func TestAdminUpdateChecksRemainingLoginMethod(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PutJSON("/admin/user/profile", map[string]any{"username": "manager", "email": "manager@example.test"}).AssertOK()
	input := plugintest.EditorAccount()
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", input))
	url := fmt.Sprintf("/admin/admins/%d", id)
	login := plugintest.LoginSettings(t, client)
	login.Methods = []string{"email"}
	manager.PutJSON("/admin/settings/login", login).AssertOK()

	edit := map[string]any{"username": "renamed", "status": 1}
	manager.PutJSON(url, edit).AssertOK().AssertJSONPath("data.email", input["email"])
	edit["username"], edit["email"] = "rejected", nil
	manager.PutJSON(url, edit).AssertUnprocessable().AssertJSONPath("data.username.0", "请填写登录方式所需的邮箱或手机号")
	client.AssertDatabaseHas("admin", db.Values{"id": id, "username": "renamed", "email": input["email"]})
}

func TestAdminPasswordResetAndDisablingRevokeTokens(t *testing.T) {
	client, manager := plugintest.Manager(t)
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", plugintest.EditorAccount()))
	endpoint := fmt.Sprintf("/admin/admins/%d", id)
	editor := client.WithToken(admintest.Login(t, client, "editor", "editor-password"))
	manager.PutJSON(endpoint, map[string]any{
		"username": "editor", "status": 1, "password": "new-editor-password", "email": "", "mobile": "",
	}).AssertOK().AssertJSONPath("data.id", id).AssertJSONPath("data.email", nil).AssertJSONPath("data.mobile", nil)
	editor.GetJSON("/admin/user/info").AssertUnauthorized()
	client.AssertDatabaseHas("admin", db.Values{"id": id, "email": nil, "mobile": nil})
	client.AssertDatabaseMissing("admin_sessions", db.Values{"admin_id": id})

	editor = client.WithToken(admintest.Login(t, client, "editor", "new-editor-password"))
	manager.PutJSON(endpoint, map[string]any{"username": "editor", "status": 2, "password": ""}).AssertOK()
	editor.GetJSON("/admin/user/info").AssertUnauthorized()
	client.AssertDatabaseHas("admin", db.Values{"id": id, "status": 2})
	client.AssertDatabaseMissing("admin_sessions", db.Values{"admin_id": id})
}

func TestAdminDeletionAndSelfProtection(t *testing.T) {
	client, manager := plugintest.Manager(t)
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", plugintest.EditorAccount()))
	manager.DeleteJSON(fmt.Sprintf("/admin/admins/%d", id)).AssertOK().AssertJSONPath("code", 200)
	client.AssertDatabaseMissing("admin", db.Values{"id": id})

	managerID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	managerURL := fmt.Sprintf("/admin/admins/%d", managerID)
	manager.DeleteJSON(managerURL).AssertForbidden().AssertJSONPath("msg", "不能删除超级管理员")
	plugintest.AssertBusinessFailure(t, manager.PutJSON(managerURL, map[string]any{"username": "manager", "status": 2, "password": ""}),
		"不能停用自己的账号")
}

func TestAccountManagerCannotChangeSuperAdministrator(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	updateID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.update"))
	destroyID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.destroy"))
	plugintest.GrantMemberPermissions(t, manager, updateID, destroyID)
	managerID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	endpoint := fmt.Sprintf("/admin/admins/%d", managerID)
	member.PutJSON(endpoint, map[string]any{"username": "manager", "status": 1, "password": "new-password"}).AssertForbidden().
		AssertExactJSON(map[string]any{"code": 403, "msg": "此操作需要超级管理员权限", "data": nil})
	member.PutJSON(endpoint, map[string]any{"username": "manager", "status": 1, "role_ids": []int64{}}).AssertForbidden().
		AssertExactJSON(map[string]any{"code": 403, "msg": "此操作需要超级管理员权限", "data": nil})
	member.DeleteJSON(endpoint).AssertForbidden().
		AssertExactJSON(map[string]any{"code": 403, "msg": "不能删除超级管理员", "data": nil})
}

func TestAdminCanDeleteOwnAccountWithPermission(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	endpoint := fmt.Sprintf("/admin/admins/%d", id)
	member.DeleteJSON(endpoint).AssertForbidden()
	destroyID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.destroy"))
	plugintest.GrantMemberPermissions(t, manager, destroyID)
	member.DeleteJSON(endpoint).AssertOK().AssertJSONPath("code", 200)
	client.AssertDatabaseMissing("admin", db.Values{"id": id})
	client.AssertDatabaseMissing("admin_sessions", db.Values{"admin_id": id})
	client.AssertDatabaseMissing("admin_has_roles", db.Values{"admin_id": id})
	member.GetJSON("/admin/user/info").AssertUnauthorized()
}

func TestAccountAndRoleWritesIncludeAssignments(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	permissionID := func(key string) int64 {
		return plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", key))
	}
	plugintest.GrantMemberPermissions(t, manager,
		permissionID("permission.admins.index"), permissionID("permission.admins.store"), permissionID("permission.admins.update"),
		permissionID("permission.roles.index"), permissionID("permission.roles.store"), permissionID("permission.roles.update"),
	)

	nodeID := permissionID("permission.menus.index")
	role := map[string]any{"code": "review", "name": "Review", "permission_ids": []int64{nodeID}}
	roleID := plugintest.SavedID(t, member.PostJSON("/admin/roles", role))
	roleURL := fmt.Sprintf("/admin/roles/%d", roleID)
	manager.GetJSON(roleURL).AssertOK().AssertJSONPath("data.permission_ids", []int64{nodeID})
	role["name"], role["permission_ids"] = "Reviewers", []int64{}
	member.PutJSON(roleURL, role).AssertOK()
	member.GetJSON("/admin/roles").AssertOK()
	member.GetJSON(roleURL).AssertForbidden()
	manager.GetJSON(roleURL).AssertOK().AssertJSONPath("data.name", "Reviewers").AssertJSONCount("data.permission_ids", 0)

	account := map[string]any{"username": "reviewer", "status": 1, "password": "reviewer-password", "role_ids": []int64{roleID}}
	adminID := plugintest.SavedID(t, member.PostJSON("/admin/admins", account))
	adminURL := fmt.Sprintf("/admin/admins/%d", adminID)
	member.GetJSON("/admin/admins?keyword=reviewer").AssertOK().AssertJSONPath("data.0.role_ids", []int64{roleID})
	delete(account, "password")
	account["email"], account["role_ids"] = "reviewer@example.test", []int64{}
	member.PutJSON(adminURL, account).AssertOK()
	member.GetJSON("/admin/admins?keyword=reviewer").AssertOK().
		AssertJSONPath("data.0.email", "reviewer@example.test").AssertJSONCount("data.0.role_ids", 0)
}
