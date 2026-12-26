package admin_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/auth"
	"plugins/admin/enums"
	"plugins/admin/models"
	"plugins/internal/plugintest"
)

func TestRoleDataRange(t *testing.T) {
	client, manager := plugintest.Manager(t)
	dept := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "Sales"}))
	id := createRole(t, manager, "sales", 0)
	url := fmt.Sprintf("/admin/roles/%d", id)
	scope := url + "/data-range"
	client.AssertDatabaseHas("admin_roles", db.Values{"id": id, "data_range": 0})
	manager.PutJSON(scope, map[string]any{}).AssertUnprocessable()
	input := map[string]any{"data_range": enums.DataRangeCustom}
	manager.PutJSON(scope, input).AssertUnprocessable()
	input["department_ids"] = []int64{dept, dept}
	manager.PutJSON(scope, input).AssertOK().AssertJSONPath("code", 200)
	manager.PutJSON(url, map[string]any{"code": "sales", "name": "Regional"}).AssertOK()
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.data_range", 2).
		AssertJSONPath("data.department_ids", []int64{dept})

	for _, ids := range []any{nil, []int64{}, []int64{-1}, []int64{dept + 1000}} {
		input["department_ids"] = ids
		manager.PutJSON(scope, input).AssertUnprocessable()
	}
	manager.PutJSON(scope, map[string]any{"data_range": enums.DataRangeAll, "department_ids": []int64{dept}}).AssertUnprocessable()
	for _, invalid := range []any{nil, -1, 6} {
		manager.PutJSON(scope, map[string]any{"data_range": invalid}).AssertUnprocessable()
	}
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.data_range", 2).AssertJSONPath("data.department_ids", []int64{dept})
	manager.PutJSON(scope, map[string]any{"data_range": enums.DataRangeSelf}).AssertOK()
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.data_range", 3).AssertJSONCount("data.department_ids", 0)
	client.AssertDatabaseMissing("admin_role_has_departments", db.Values{"role_id": id})
	manager.PutJSON(scope, map[string]any{"data_range": 0}).AssertOK().AssertJSONPath("code", 200)
	client.AssertDatabaseHas("admin_roles", db.Values{"id": id, "data_range": 0})
	manager.PutJSON("/admin/roles/999999/data-range", map[string]any{"data_range": 1}).AssertNotFound()
}

func TestRoleListIncludesSelectedDepartmentsWithoutRoleDetails(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	action := func(key string) int64 {
		t.Helper()
		return plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", key))
	}
	parent := plugintest.GrantMemberPermissions(t, manager, action("permission.roles.index"), action("permission.departments.index"), action("permission.roles.data-range"))
	child := createRole(t, manager, "sales", parent)
	url := fmt.Sprintf("/admin/roles/%d", child)
	member.GetJSON(url).AssertForbidden()
	for _, name := range []string{"East", "West"} {
		id := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": name}))
		member.PutJSON(url+"/data-range", map[string]any{
			"data_range": enums.DataRangeCustom, "department_ids": []int64{id},
		}).AssertOK().AssertJSONPath("code", 200)
		member.GetJSON("/admin/roles").AssertOK().
			AssertJSONPath("data.0.children.0.department_ids", []int64{id}).
			AssertJSONMissingPath("data.0.children.0.permission_ids")
	}
	member.PutJSON(url+"/data-range", map[string]any{"data_range": enums.DataRangeSelf}).AssertOK()
	member.GetJSON("/admin/roles").AssertOK().AssertJSONMissingPath("data.0.children.0.department_ids")
}

func TestDataRangeOnlyCombinesGrantsForTheCurrentAction(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	root := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "Sales"}))
	child := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "East", "parent_id": root}))
	for name, dept := range map[string]int64{"salesman": root, "eastman": child} {
		plugintest.SavedID(t, manager.PostJSON("/admin/admins", map[string]any{
			"username": name, "department_id": dept, "status": 1, "password": plugintest.Password,
		}))
	}
	// Isolate one log per account from the requests that set up roles and departments.
	accounts, err := model.Query[models.Admin]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, account := range accounts {
		log := models.OperationLog{AdminID: account.ID, Username: account.Username, Action: "test.scope"}
		if err := model.Create(client.Context(), &log); err != nil {
			t.Fatal(err)
		}
	}
	const ownLogs = "/admin/operation-logs?action=test.scope"
	const logsURL = ownLogs + "&scope=all"
	permissions := db.Table("admin_permissions")
	list := plugintest.RowID(t, client, permissions.WhereEq("permission_key", "permission.admins.index"))
	logs := plugintest.RowID(t, client, permissions.WhereEq("permission_key", "permission.operation-logs.index"))
	reader := createRole(t, manager, "reader", 0, list)
	auditor := createRole(t, manager, "audit", 0, logs)
	memberID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	account := fmt.Sprintf("/admin/admins/%d", memberID)
	input := map[string]any{"username": "member", "status": 1, "role_ids": []int64{reader, auditor}}
	manager.PutJSON(account, input).AssertOK().AssertJSONPath("code", 200)
	member.GetJSON("/admin/admins").AssertOK().AssertJSONPath("total", 4)
	member.GetJSON("/admin/admins?keyword=eastman").AssertOK().AssertJSONPath("total", 1)
	member.GetJSON(fmt.Sprintf("/admin/admins?department_id=%d", root)).AssertOK().AssertJSONPath("total", 2)
	member.GetJSON(fmt.Sprintf("/admin/admins?department_id=%d", child)).AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.username", "eastman")

	setRange := func(role int64, value enums.DataRange) {
		t.Helper()
		manager.PutJSON(fmt.Sprintf("/admin/roles/%d/data-range", role), map[string]any{"data_range": value}).
			AssertOK().AssertJSONPath("code", 200)
	}
	setRange(reader, enums.DataRangeAll)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 0)
	setRange(auditor, enums.DataRangeDepartmentAndDescendants)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 0)
	input["department_id"] = root
	manager.PutJSON(account, input).AssertOK().AssertJSONPath("code", 200)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 3)
	setRange(auditor, enums.DataRangeDepartment)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 2)
	member.GetJSON(logsURL+"&username=eastman").AssertOK().AssertJSONPath("total", 0)

	setRange(auditor, enums.DataRangeSelf)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.admin_id", memberID)
	custom := createRole(t, manager, "east", 0, logs)
	manager.PutJSON(fmt.Sprintf("/admin/roles/%d/data-range", custom), map[string]any{
		"data_range": enums.DataRangeCustom, "department_ids": []int64{child},
	}).AssertOK().AssertJSONPath("code", 200)
	input["role_ids"] = []int64{reader, auditor, custom}
	manager.PutJSON(account, input).AssertOK().AssertJSONPath("code", 200)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 2)
	member.GetJSON(logsURL+"&username=eastman").AssertOK().AssertJSONPath("total", 1)
	member.GetJSON(logsURL+"&username=manager").AssertOK().AssertJSONPath("total", 0)
	member.GetJSON(ownLogs).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.admin_id", memberID)
	setRange(auditor, enums.DataRangeUnset)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.username", "eastman")
	member.GetJSON(ownLogs).AssertOK().AssertJSONPath("total", 0)
	setRange(auditor, enums.DataRangeAll)
	member.GetJSON(logsURL).AssertOK().AssertJSONPath("total", 4)
}

func TestRoleDataRangeRequiresIndependentAction(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	permissions := db.Table("admin_permissions")
	store := plugintest.RowID(t, client, permissions.WhereEq("permission_key", "permission.roles.store"))
	update := plugintest.RowID(t, client, permissions.WhereEq("permission_key", "permission.roles.update"))
	scope := plugintest.RowID(t, client, permissions.WhereEq("permission_key", "permission.roles.data-range"))
	assigned := plugintest.GrantMemberPermissions(t, manager, store, update)
	id := createRole(t, member, "sales", 0, store)
	url := fmt.Sprintf("/admin/roles/%d", id)
	client.AssertDatabaseHas("admin_roles", db.Values{"id": id, "name": "sales", "data_range": 0})

	change := map[string]any{"data_range": enums.DataRangeSelf, "name": "Ignored", "permission_ids": []int64{}}
	client.PutJSON(url+"/data-range", change).AssertUnauthorized()
	member.PutJSON(url+"/data-range", change).AssertForbidden()
	client.AssertDatabaseHas("admin_roles", db.Values{"id": id, "data_range": 0})

	grant := func(ids ...int64) {
		t.Helper()
		manager.PutJSON(fmt.Sprintf("/admin/roles/%d", assigned), map[string]any{
			"code": "reader", "name": "Reader", "permission_ids": ids,
		}).AssertOK().AssertJSONPath("code", 200)
	}
	grant(scope)
	member.PutJSON(url, map[string]any{"code": "sales", "name": "Renamed"}).AssertForbidden()
	member.PutJSON(url+"/data-range", change).AssertOK().AssertJSONPath("code", 200)
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.name", "sales").
		AssertJSONPath("data.data_range", 3).AssertJSONPath("data.permission_ids", []int64{store})

	grant(update)
	member.PutJSON(url+"/data-range", map[string]any{"data_range": 1}).AssertForbidden()
	member.PutJSON(url, map[string]any{"code": "sales", "name": "Regional", "permission_ids": []int64{update}}).AssertOK()
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.name", "Regional").
		AssertJSONPath("data.data_range", 3).AssertJSONPath("data.permission_ids", []int64{update})
}

func TestAdminWritesUseActionPermissionsRegardlessOfDataRange(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	account := map[string]any{"username": "target", "password": plugintest.Password, "status": 1}
	member.PostJSON("/admin/admins", account).AssertForbidden()
	dept := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "Support"}))
	var ids []int64
	for _, action := range []string{"admins.store", "admins.update", "admins.destroy"} {
		ids = append(ids, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission."+action)))
	}
	role := plugintest.GrantMemberPermissions(t, manager, ids...)
	roleURL := fmt.Sprintf("/admin/roles/%d", role)
	manager.PutJSON(roleURL+"/data-range", map[string]any{
		"data_range": enums.DataRangeCustom, "department_ids": []int64{dept},
	}).AssertOK().AssertJSONPath("code", 200)
	member.PutJSON(roleURL+"/data-range", map[string]any{"data_range": enums.DataRangeAll}).AssertForbidden()
	member.PutJSON(roleURL, map[string]any{"code": "reader", "name": "Reader", "permission_ids": ids}).AssertForbidden()

	target := plugintest.SavedID(t, member.PostJSON("/admin/admins", account))
	client.AssertDatabaseHas("admin", db.Values{"id": target, "department_id": 0})
	url := fmt.Sprintf("/admin/admins/%d", target)
	delete(account, "password")
	account["username"], account["department_id"], account["role_ids"] = "updated", dept, []int64{role}
	member.PutJSON(url, account).AssertOK().AssertJSONPath("data.username", "updated")
	client.AssertDatabaseHas("admin", db.Values{"id": target, "department_id": dept})
	client.AssertDatabaseHas("admin_has_roles", db.Values{"admin_id": target, "role_id": role})
	account["department_id"] = 0
	member.PutJSON(url, account).AssertOK().AssertJSONPath("data.department_id", 0)
	client.AssertDatabaseHas("admin", db.Values{"id": target, "department_id": 0})
	account["username"], account["password"] = "second", plugintest.Password
	second := plugintest.SavedID(t, member.PostJSON("/admin/admins", account))
	client.AssertDatabaseHas("admin_has_roles", db.Values{"admin_id": second, "role_id": role})
	member.DeleteJSON(url).AssertOK().AssertJSONPath("code", 200)
	client.AssertDatabaseMissing("admin", db.Values{"id": target})
	client.AssertDatabaseMissing("admin_has_roles", db.Values{"admin_id": target})
	client.AssertDatabaseHas("admin", db.Values{"id": second})
}

func TestAdminCannotChangeOwnDepartmentWithAllData(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	dept := plugintest.SavedID(t, manager.PostJSON("/admin/departments", map[string]any{"name": "Support"}))
	update := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.admins.update"))
	plugintest.GrantMemberPermissions(t, manager, update)
	id := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	member.PutJSON(fmt.Sprintf("/admin/admins/%d", id), map[string]any{
		"username": "member", "status": 1, "department_id": dept,
	}).AssertForbidden()
	client.AssertDatabaseHas("admin", db.Values{"id": id, "department_id": 0})
}

func TestAdminScopeApplyGroupsOrAndPreservesSystemRows(t *testing.T) {
	client, _ := plugintest.Manager(t)
	plugintest.Member(t, client)
	q := model.Query[models.Admin]().WhereEq("username", "manager").OrWhereEq("username", "member")
	for _, tc := range []struct {
		scope auth.AdminScope
		want  int
	}{
		{auth.AdminScope{}, 0},
		{auth.AdminScope{All: true}, 2},
	} {
		got, err := tc.scope.Apply(q, "creator_id").Count(client.Context())
		if err != nil || got != tc.want {
			t.Fatalf("all=%v: count=%d, want %d, err=%v", tc.scope.All, got, tc.want, err)
		}
	}
}
