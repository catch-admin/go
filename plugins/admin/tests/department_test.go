package admin_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"plugins/internal/plugintest"
)

func TestDepartmentTree(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	const departments = "/admin/departments"
	client.GetJSON(departments).AssertUnauthorized()
	member.GetJSON(departments).AssertForbidden()
	manager.PostJSON(departments, map[string]any{"name": "", "email": "bad"}).
		AssertUnprocessable().AssertJSONCount("data.name", 1).AssertJSONCount("data.email", 1)

	other := plugintest.SavedID(t, manager.PostJSON(departments, map[string]any{"name": "Sales", "sort": 2}))
	root := plugintest.SavedID(t, manager.PostJSON(departments, map[string]any{"name": "Operations", "sort": 1}))
	child := map[string]any{"parent_id": root, "name": "Editorial", "principal": "Alice", "mobile": "13800000000", "sort": 3, "email": "team@example.com"}
	childID := plugintest.SavedID(t, manager.PostJSON(departments, child))
	childURL := fmt.Sprintf("%s/%d", departments, childID)
	rootURL := fmt.Sprintf("%s/%d", departments, root)
	leaf := plugintest.SavedID(t, manager.PostJSON(departments, map[string]any{"parent_id": childID, "name": "News"}))
	manager.PostJSON(departments, child).AssertUnprocessable().AssertJSONCount("data.name", 1)
	manager.GetJSON(departments).AssertOK().AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", root).AssertJSONPath("data.1.id", other).
		AssertJSONPath("data.0.children.0.principal", "Alice")
	manager.GetJSON(departments+"?name=%20EWS%20&status=1").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.children.0.children.0.id", leaf).
		AssertJSONPath("data.0.children.0.children.0.children", []int64{})
	manager.PutJSON(childURL, map[string]string{"name": "Editorial", "principal": "Bob"}).AssertOK()
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.parent_id", root).AssertJSONPath("data.principal", "Bob").
		AssertJSONPath("data.mobile", "13800000000").AssertJSONPath("data.email", "team@example.com").
		AssertJSONPath("data.sort", 3).AssertJSONMissingPath("data.children")
	manager.PutJSON(childURL, map[string]any{"name": "Editorial", "principal": nil, "mobile": nil, "email": nil, "sort": 0}).
		AssertOK().AssertJSONPath("data.parent_id", root).AssertJSONPath("data.principal", nil).
		AssertJSONPath("data.mobile", nil).AssertJSONPath("data.email", nil).AssertJSONPath("data.sort", 0)
	manager.PutJSON(rootURL, map[string]any{"name": "Operations", "parent_id": leaf}).AssertUnprocessable()
	plugintest.AssertBusinessFailure(t, manager.DeleteJSON(rootURL), "请先移动或删除下级部门")

	toggle := fmt.Sprintf("%s/enable/%d", departments, root)
	manager.PutJSON(toggle, nil).AssertOK().AssertJSONPath("code", 200)
	manager.GetJSON(departments+"?status=2").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.status", 2).AssertJSONPath("data.0.children.0.status", 2).
		AssertJSONPath("data.0.children.0.children.0.status", 2)
	manager.PutJSON(toggle, nil).AssertOK()
	manager.GetJSON(departments+"?status=2").AssertOK().AssertJSONCount("data", 0)

	child["parent_id"], child["name"] = other, "Publishing"
	manager.PutJSON(childURL, child).AssertOK().AssertJSONPath("data.name", "Publishing")
	manager.DeleteJSON(rootURL).AssertOK().AssertJSONPath("code", 200)
	manager.GetJSON(rootURL).AssertNotFound()
	plugintest.GrantMemberPermissions(t, manager, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.departments.index")))
	member.GetJSON(departments).AssertOK()
	member.GetJSON(childURL).AssertForbidden()
	manager.GetJSON(childURL).AssertOK().AssertJSONPath("data.parent_id", other)
	member.PutJSON(childURL, child).AssertForbidden()
	member.PutJSON(fmt.Sprintf("%s/enable/%d", departments, other), nil).AssertForbidden()
}

func TestAdminDepartmentAssignmentAndFilter(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	root := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "Operations"}))
	child := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "News", "parent_id": root}))
	input := map[string]any{"username": "editor", "password": "editor-password", "department_id": child, "status": 1}
	id := plugintest.SavedID(t, manager.PostJSON("/admin/admins", input))
	url := fmt.Sprintf("/admin/admins/%d", id)
	childURL := fmt.Sprintf("/admin/departments/%d", child)
	plugintest.AssertBusinessFailure(t, manager.DeleteJSON(childURL), "该部门已关联管理员或角色，请先解除关联")
	filter := fmt.Sprintf("/admin/admins?department_id=%d", root)
	manager.GetJSON(filter).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.id", id).
		AssertJSONPath("data.0.department_id", child)
	manager.GetJSON(filter+"&keyword=other").AssertOK().AssertJSONPath("total", 0)

	delete(input, "password")
	delete(input, "department_id")
	manager.PutJSON(url, input).AssertOK().AssertJSONPath("data.department_id", child)
	input["department_id"] = child + 1000
	manager.PutJSON(url, input).AssertUnprocessable().AssertJSONCount("data.department_id", 1)
	input["department_id"] = 0
	role := plugintest.GrantMemberPermissions(t, manager,
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.index")),
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.update")),
	)
	member.GetJSON("/admin/departments").AssertForbidden()
	member.GetJSON(filter).AssertOK().AssertJSONPath("data.0.id", id)
	member.PutJSON(url, input).AssertOK().AssertJSONPath("data.department_id", 0)
	manager.GetJSON(filter).AssertOK().AssertJSONPath("total", 0)
	manager.DeleteJSON(childURL).AssertOK().AssertJSONPath("code", 200)

	if err := db.Table("admin_role_has_departments").Insert(client.Context(), db.Values{"role_id": role, "department_id": root}); err != nil {
		t.Fatal(err)
	}
	plugintest.AssertBusinessFailure(t, manager.DeleteJSON(fmt.Sprintf("/admin/departments/%d", root)), "该部门已关联管理员或角色，请先解除关联")
}
