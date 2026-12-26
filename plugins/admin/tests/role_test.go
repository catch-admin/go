package admin_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"plugins/internal/plugintest"
)

func createRole(t *testing.T, manager *laraveltest.Client, code string, parentID int64, permissions ...int64) int64 {
	t.Helper()
	role := map[string]any{"code": code, "name": code, "parent_id": parentID}
	if len(permissions) > 0 {
		role["permission_ids"] = permissions
	}
	return plugintest.SavedID(t, manager.PostJSON("/admin/roles", role))
}

func TestRoleTreeAndRename(t *testing.T) {
	client, manager := plugintest.Manager(t)
	root := createRole(t, manager, "management", 0)
	client.FreezeSecond()
	created := client.Now().UTC()
	child := createRole(t, manager, "editors", root)
	leaf := createRole(t, manager, "news", child)
	manager.GetJSON("/admin/roles").AssertOK().AssertJSONCount("data", 1).AssertDontSee("deleted_at").
		AssertJSONPath("data.0.id", root).AssertJSONPath("data.0.parent_id", 0).
		AssertJSONPath("data.0.children.0.id", child).
		AssertJSONPath("data.0.children.0.children.0.id", leaf).
		AssertJSONCount("data.0.children.0.children.0.children", 0).
		AssertJSONMissingPath("data.0.permission_ids").AssertJSONMissingPath("data.0.department_ids")
	client.AssertDatabaseHas("admin_roles", db.Values{"id": child, "created_at": created, "updated_at": created, "deleted_at": nil})

	client.Travel(time.Minute)
	url := fmt.Sprintf("/admin/roles/%d", child)
	manager.PutJSON(url, map[string]string{"code": "editors", "name": "Senior editors"}).AssertOK()
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.parent_id", root).AssertJSONPath("data.name", "Senior editors").
		AssertJSONPath("data.permission_ids", []int64{}).AssertJSONPath("data.department_ids", []int64{}).AssertJSONMissingPath("data.children")
	client.AssertDatabaseHas("admin_roles", db.Values{"id": child, "created_at": created, "updated_at": client.Now().UTC()})
}

func TestRoleStoresCheckedActionAndItsParentsWithoutGrantingSiblings(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	folder := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Access"))
	page := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "Role"))
	edit := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.update"))
	ids := []int64{folder, page, edit}
	root := plugintest.GrantMemberPermissions(t, manager, ids...)
	child := createRole(t, manager, "child", root, ids...)
	manager.GetJSON(fmt.Sprintf("/admin/roles/%d", child)).AssertOK().AssertJSONPath("data.permission_ids", ids)
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.actions", []string{"permission.roles.update"})
	member.GetJSON("/admin/roles").AssertForbidden()
}

func TestChildRoleDoesNotInheritParentPermissions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	view := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.index"))
	root := createRole(t, manager, "management", 0, view)
	child := createRole(t, manager, "editors", root)
	memberID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	manager.PutJSON(fmt.Sprintf("/admin/admins/%d", memberID), map[string]any{
		"username": "member", "status": 1, "role_ids": []int64{child},
	}).AssertOK()
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.role_codes.0", "editors").AssertJSONCount("data.actions", 0)
	member.GetJSON("/admin/roles").AssertForbidden()

	leaf := createRole(t, manager, "news", child)
	url := fmt.Sprintf("/admin/roles/%d", leaf)
	input := map[string]any{"code": "news", "name": "News", "permission_ids": []int64{view}}
	manager.PutJSON(url, input).AssertUnprocessable().AssertJSONPath("msg", "所选权限超出上级角色的权限范围")
	input["permission_ids"] = []int64{}
	manager.PutJSON(url, input).AssertOK().AssertJSONPath("code", 200)
}

func TestRoleMovesPreserveGrantsAndRejectCycles(t *testing.T) {
	client, manager := plugintest.Manager(t)
	view := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.index"))
	root := createRole(t, manager, "management", 0, view)
	child := createRole(t, manager, "editors", root)
	leaf := createRole(t, manager, "news", child)
	rootURL := fmt.Sprintf("/admin/roles/%d", root)
	childURL := fmt.Sprintf("/admin/roles/%d", child)
	parent := map[string]any{"code": "management", "name": "Management", "parent_id": leaf}
	manager.PutJSON(rootURL, parent).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "不能将角色自身或下级角色设为上级", "data": nil})
	editors := map[string]any{"code": "editors", "name": "Editors", "parent_id": child}
	manager.PutJSON(childURL, editors).AssertUnprocessable()

	editors["parent_id"] = 0
	manager.PutJSON(childURL, editors).AssertOK().AssertJSONPath("data.parent_id", 0)
	parent["parent_id"] = child
	manager.PutJSON(rootURL, parent).AssertOK().AssertJSONPath("data.parent_id", child)
	editors["parent_id"] = root
	manager.PutJSON(childURL, editors).AssertUnprocessable().AssertJSONPath("msg", "不能将角色自身或下级角色设为上级")
	manager.GetJSON(rootURL).AssertOK().AssertJSONPath("data.parent_id", child).AssertJSONPath("data.permission_ids", []int64{view})
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.parent_id", 0)
}

func TestRoleDeletionRequiresMovingChildren(t *testing.T) {
	client, manager := plugintest.Manager(t)
	root := createRole(t, manager, "management", 0)
	child := createRole(t, manager, "editors", root)
	leaf := createRole(t, manager, "news", child)
	rootURL := fmt.Sprintf("/admin/roles/%d", root)
	manager.DeleteJSON("/admin/roles/0").AssertNotFound()
	plugintest.AssertBusinessFailure(t, manager.DeleteJSON(rootURL), "请先移动或删除下级角色")
	client.AssertDatabaseHas("admin_roles", db.Values{"id": root})

	manager.PutJSON(fmt.Sprintf("/admin/roles/%d", child), map[string]any{
		"code": "editors", "name": "Editors", "parent_id": 0,
	}).AssertOK().AssertJSONPath("code", 200)
	manager.DeleteJSON(rootURL).AssertOK().AssertJSONPath("code", 200)
	manager.DeleteJSON(rootURL).AssertNotFound()
	manager.GetJSON("/admin/roles").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", child).AssertJSONPath("data.0.parent_id", 0).
		AssertJSONPath("data.0.children.0.id", leaf)
	manager.PostJSON("/admin/roles", map[string]any{"code": "orphan", "name": "Orphan", "parent_id": root}).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "上级角色不存在", "data": nil})
}

func TestRolePermissionAssignmentsAreLimitedToTheParent(t *testing.T) {
	client, manager := plugintest.Manager(t)
	const roles = "/admin/roles"
	view := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.index"))
	edit := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.update"))
	other := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.menus.index"))
	parent := map[string]any{"code": "team", "name": "Team", "permission_ids": []int64{view, edit}}
	parentID := plugintest.SavedID(t, manager.PostJSON(roles, parent))
	child := map[string]any{"code": "staff", "name": "Staff", "parent_id": parentID, "permission_ids": []int64{view, other}}
	manager.PostJSON(roles, child).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "所选权限超出上级角色的权限范围", "data": nil})
	client.AssertDatabaseMissing("admin_roles", db.Values{"code": "staff"})

	child["permission_ids"] = []int64{view, view}
	childID := plugintest.SavedID(t, manager.PostJSON(roles, child))
	childURL := fmt.Sprintf("%s/%d", roles, childID)
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.permission_ids", []int64{view})
	delete(child, "parent_id")
	child["name"], child["permission_ids"] = "Invalid", []int64{edit, other}
	manager.PutJSON(childURL, child).AssertUnprocessable()
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.parent_id", parentID).AssertJSONPath("data.name", "Staff").
		AssertJSONPath("data.permission_ids", []int64{view})

	manager.PutJSON(childURL, map[string]any{
		"code": "team", "name": "Staff", "permission_ids": []int64{edit},
	}).AssertUnprocessable().AssertJSONPath("code", 422).
		AssertJSONPath("msg", "角色编码已存在").
		AssertJSONPath("data.code", []string{"角色编码已存在"})
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.code", "staff").AssertJSONPath("data.permission_ids", []int64{view})

	child["name"], child["permission_ids"] = "Staff", []int64{edit}
	manager.PutJSON(childURL, child).AssertOK()
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.permission_ids", []int64{edit})
	grandchild := createRole(t, manager, "intern", childID, edit)
	unrelated := createRole(t, manager, "independent", 0, edit)

	parent["permission_ids"] = []int64{view}
	manager.PutJSON(fmt.Sprintf("%s/%d", roles, parentID), parent).AssertOK()
	manager.GetJSON(childURL).AssertOK().AssertJSONCount("data.permission_ids", 0)
	manager.GetJSON(fmt.Sprintf("%s/%d", roles, grandchild)).AssertOK().AssertJSONCount("data.permission_ids", 0)
	manager.GetJSON(fmt.Sprintf("%s/%d", roles, unrelated)).AssertOK().AssertJSONPath("data.permission_ids", []int64{edit})

	child["parent_id"], child["permission_ids"] = 0, []int64{other}
	manager.PutJSON(childURL, child).AssertOK()
	child["parent_id"] = parentID
	manager.PutJSON(childURL, child).AssertUnprocessable()
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.parent_id", 0).
		AssertJSONPath("data.permission_ids", []int64{other})
}

func TestRevokeMultiplePermissionsFromDescendants(t *testing.T) {
	client, manager := plugintest.Manager(t)
	view := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.index"))
	edit := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.roles.update"))
	keep := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.menus.index"))
	root := createRole(t, manager, "team", 0, view, edit, keep)
	child := createRole(t, manager, "staff", root, view, edit, keep)
	leaf := createRole(t, manager, "intern", child, view, edit, keep)
	independent := createRole(t, manager, "other", 0, edit)
	update := func(id int64, code string, parent int64, permissions []int64) {
		t.Helper()
		manager.PutJSON(fmt.Sprintf("/admin/roles/%d", id), map[string]any{
			"code": code, "name": code, "parent_id": parent, "permission_ids": permissions,
		}).AssertOK()
	}
	update(root, "team", 0, []int64{keep})
	for _, id := range []int64{child, leaf} {
		manager.GetJSON(fmt.Sprintf("/admin/roles/%d", id)).AssertOK().AssertJSONPath("data.permission_ids", []int64{keep})
	}
	update(child, "staff", root, []int64{})
	manager.GetJSON(fmt.Sprintf("/admin/roles/%d", leaf)).AssertOK().AssertJSONCount("data.permission_ids", 0)
	manager.GetJSON(fmt.Sprintf("/admin/roles/%d", independent)).AssertOK().AssertJSONPath("data.permission_ids", []int64{edit})
}

func TestRoleAndAccountAssignments(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	nodeID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.menus.index"))
	role := map[string]any{"code": "editor", "name": "Editor", "permission_ids": []int64{nodeID, nodeID}}
	roleID := plugintest.SavedID(t, manager.PostJSON("/admin/roles", role))
	roleURL := fmt.Sprintf("/admin/roles/%d", roleID)
	manager.PostJSON("/admin/roles", role).AssertUnprocessable().AssertJSONPath("code", 422).
		AssertJSONPath("msg", "角色编码已存在").
		AssertJSONPath("data.code", []string{"角色编码已存在"})
	delete(role, "permission_ids")
	role["name"] = "Editors"
	manager.PutJSON(roleURL, role).AssertOK().AssertJSONPath("data.name", "Editors").AssertJSONMissingPath("data.deleted_at")
	adminID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	adminURL := fmt.Sprintf("/admin/admins/%d", adminID)
	account := map[string]any{"username": "member", "email": "editor@example.test", "status": 1, "role_ids": []int64{roleID, roleID}}
	manager.PutJSON(adminURL, account).AssertOK().AssertJSONPath("data.email", "editor@example.test")

	manager.GetJSON(roleURL).AssertOK().AssertJSONMissingPath("data.deleted_at").
		AssertJSONPath("data.permission_ids", []int64{nodeID})
	manager.GetJSON("/admin/admins?keyword=member").AssertOK().AssertJSONMissingPath("data.0.deleted_at").
		AssertJSONPath("data.0.role_ids", []int64{roleID})
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONPath("data.email", "editor@example.test").AssertDontSee("deleted_at").
		AssertJSONPath("data.role_codes.0", role["code"]).AssertJSONCount("data.actions", 1)
	member.GetJSON("/admin/menus").AssertOK()
	member.PostJSON("/admin/menus", map[string]any{"type": 1, "title": "New"}).AssertForbidden()

	role["permission_ids"] = []int64{}
	manager.PutJSON(roleURL, role).AssertOK()
	member.GetJSON("/admin/menus").AssertForbidden()

	disposable := plugintest.SavedID(t, manager.PostJSON("/admin/menus", map[string]any{
		"type": 3, "title": "Temporary grant", "permission_key": "permission.menus.index",
	}))
	role["permission_ids"] = []int64{disposable}
	manager.PutJSON(roleURL, role).AssertOK()
	manager.GetJSON(roleURL).AssertOK().AssertJSONPath("data.permission_ids", []int64{disposable})
	manager.DeleteJSON(fmt.Sprintf("/admin/menus/%d", disposable)).AssertOK()
	client.AssertDatabaseMissing("admin_role_has_permissions", db.Values{"permission_id": disposable})
	manager.GetJSON(roleURL).AssertOK().AssertJSONPath("data.permission_ids", []int64{})
	role["permission_ids"] = []int64{nodeID}
	manager.PutJSON(roleURL, role).AssertOK()
	member.GetJSON("/admin/menus").AssertOK()
	manager.DeleteJSON(roleURL).AssertOK()
	client.AssertDatabaseMissing("admin_roles", db.Values{"id": roleID})
	manager.GetJSON(roleURL).AssertNotFound()
	manager.PutJSON(roleURL, role).AssertNotFound()
	manager.PutJSON(adminURL, account).AssertUnprocessable()
	member.GetJSON("/admin/menus").AssertForbidden()
	client.AssertDatabaseMissing("admin_has_roles", db.Values{"role_id": roleID})
	client.AssertDatabaseMissing("admin_role_has_permissions", db.Values{"role_id": roleID})
	client.AssertDatabaseHas("admin", db.Values{"id": adminID})
	client.AssertDatabaseHas("admin_permissions", db.Values{"id": nodeID})
	manager.PostJSON("/admin/roles", role).AssertOK().AssertJSONPath("code", 200)
}

func TestDeletingRoleClearsOnlyItsDepartmentAssignments(t *testing.T) {
	client, manager := plugintest.Manager(t)
	departmentID := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]string{"name": "Operations"}))
	roleID := plugintest.SavedID(t, manager.PostJSON("/admin/roles", map[string]string{"code": "editor", "name": "Editor"}))
	otherID := plugintest.SavedID(t, manager.PostJSON("/admin/roles", map[string]string{"code": "reader", "name": "Reader"}))
	for _, id := range []int64{roleID, otherID} {
		if err := db.Table("admin_role_has_departments").Insert(client.Context(), db.Values{"role_id": id, "department_id": departmentID}); err != nil {
			t.Fatal(err)
		}
	}

	manager.DeleteJSON(fmt.Sprintf("/admin/roles/%d", roleID)).AssertOK().AssertJSONPath("code", 200)
	client.AssertDatabaseMissing("admin_role_has_departments", db.Values{"role_id": roleID})
	client.AssertDatabaseHas("admin_role_has_departments", db.Values{"role_id": otherID, "department_id": departmentID})
	client.AssertDatabaseHas("admin_departments", db.Values{"id": departmentID})
}

func TestInvalidAssignmentsLeaveRolesAndAccountsUnchanged(t *testing.T) {
	client, manager := plugintest.Manager(t)
	nodeID := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.menus.index"))
	role := map[string]any{"code": "reporters", "name": "Reporters", "permission_ids": []int64{nodeID, nodeID + 1000}}
	manager.PostJSON("/admin/roles", role).AssertUnprocessable()
	client.AssertDatabaseMissing("admin_roles", db.Values{"code": "reporters"})
	client.AssertDatabaseMissing("admin_role_has_permissions", db.Values{"permission_id": nodeID})
	role["permission_ids"] = []int64{nodeID}
	roleID := plugintest.SavedID(t, manager.PostJSON("/admin/roles", role))
	roleURL := fmt.Sprintf("/admin/roles/%d", roleID)

	account := map[string]any{
		"username": "reporter", "password": "reporter-password", "status": 1, "role_ids": []int64{roleID, roleID + 1000},
	}
	manager.PostJSON("/admin/admins", account).AssertUnprocessable()
	client.AssertDatabaseMissing("admin", db.Values{"username": "reporter"})
	client.AssertDatabaseMissing("admin_has_roles", db.Values{"role_id": roleID})
	account["role_ids"] = []int64{roleID}
	adminID := plugintest.SavedID(t, manager.PostJSON("/admin/admins", account))
	adminURL := fmt.Sprintf("/admin/admins/%d", adminID)
	delete(account, "password")
	delete(account, "role_ids")
	manager.PutJSON(adminURL, account).AssertOK()

	role["name"], role["permission_ids"] = "Invalid", nil
	manager.PutJSON(roleURL, role).AssertUnprocessable().AssertJSONCount("data.permission_ids", 1)
	role["permission_ids"] = []int64{-1}
	manager.PutJSON(roleURL, role).AssertUnprocessable()
	role["permission_ids"] = []int64{nodeID + 1000}
	manager.PutJSON(roleURL, role).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "所选权限节点不存在", "data": nil})
	manager.GetJSON(roleURL).AssertOK().AssertJSONPath("data.name", "Reporters").AssertJSONPath("data.permission_ids", []int64{nodeID})

	account["username"], account["role_ids"] = "manager", []int64{}
	manager.PutJSON(adminURL, account).AssertUnprocessable().AssertJSONCount("data.username", 1)
	client.AssertDatabaseHas("admin_has_roles", db.Values{"admin_id": adminID, "role_id": roleID})

	account["username"], account["role_ids"] = "invalid", nil
	manager.PutJSON(adminURL, account).AssertUnprocessable().AssertJSONCount("data.role_ids", 1)
	account["role_ids"] = []int64{-1}
	manager.PutJSON(adminURL, account).AssertUnprocessable()
	account["role_ids"] = []int64{roleID + 1000}
	manager.PutJSON(adminURL, account).AssertUnprocessable().
		AssertExactJSON(map[string]any{"code": 422, "msg": "所选角色不存在", "data": nil})
	manager.GetJSON("/admin/admins?keyword=reporter").AssertOK().
		AssertJSONPath("data.0.id", adminID).AssertJSONPath("data.0.role_ids", []int64{roleID})
}
