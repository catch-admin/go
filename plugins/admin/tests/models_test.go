package admin_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	"plugins/admin/models"
	"plugins/internal/plugintest"
)

func TestOrganizationAndLogTableIndexes(t *testing.T) {
	ctx := plugintest.New(t).Context()
	for table, indexes := range map[string][][]string{
		"admin_departments":          {{"id"}},
		"admin_positions":            {{"id"}},
		"admin_has_positions":        {{"admin_id", "position_id"}},
		"admin_role_has_departments": {{"role_id", "department_id"}},
		"admin_operation_logs":       {{"id"}, {"created_at"}, {"admin_id", "created_at"}},
		"admin_login_logs":           {{"id"}, {"login_at", "id"}, {"admin_id", "login_at", "id"}},
	} {
		plugintest.AssertTableIndexes(t, ctx, table, indexes...)
	}
}

func TestLoginMethodAndExactIdentifierMatching(t *testing.T) {
	ctx := plugintest.New(t).Context()
	account := models.Admin{Username: "alpha", Email: new("m_one@example.test")}
	if err := model.Create(ctx, &account); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value   string
		methods []string
		match   bool
	}{
		{"alpha", nil, false},
		{"alpha", []string{"unsupported"}, false},
		{"m_one@example.test", []string{"email"}, true},
		{"m%one@example.test", []string{"email"}, false},
		{"m_one@example.test", []string{"username"}, false},
	} {
		matched, err := models.MatchingAccounts(tc.value, tc.methods).Exists(ctx)
		if err != nil || matched != tc.match {
			t.Errorf("methods %v, identifier %q: matched %t, err %v", tc.methods, tc.value, matched, err)
		}
	}
}

func TestAdminIdentifiersFollowColumnEquality(t *testing.T) {
	ctx := plugintest.New(t).Context()
	account := models.Admin{Username: "User@example.test", Email: new("Other@example.test")}
	if err := model.Create(ctx, &account); err != nil {
		t.Fatal(err)
	}
	for column, value := range map[string]string{"username": "user@example.test", "email": "other@example.test"} {
		want, err := model.Query[models.Admin]().WhereEq(column, value).Exists(ctx)
		if err != nil {
			t.Fatal(err)
		}
		matched, err := models.MatchingAccounts(value, []string{column}).Exists(ctx)
		if err != nil || matched != want {
			t.Errorf("%s login match = %t, want %t, err %v", column, matched, want, err)
		}
		taken, err := models.IdentifierTaken(ctx, 0, value)
		if err != nil || taken != want {
			t.Errorf("%s conflict = %t, want %t, err %v", column, taken, want, err)
		}
	}
}

func TestAdminOrganizationRelations(t *testing.T) {
	client := plugintest.New(t)
	ctx := client.Context()
	department := models.Department{ID: 1 << 32, Name: "Operations"}
	if err := model.Create(ctx, &department); err != nil {
		t.Fatal(err)
	}
	admin := models.Admin{Username: "operator", DepartmentID: department.ID}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.AdminSession{
		AdminID: admin.ID, TokenHash: models.TokenHash("test-token"), TokenExpiresAt: client.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	child := models.Department{Name: "Content", CreatorID: admin.ID}
	if err := model.CreateRelated(ctx, &department, &child, "children"); err != nil {
		t.Fatal(err)
	}
	position := models.Position{Name: "Editor", CreatorID: admin.ID}
	if err := model.CreateRelated(ctx, &admin, &position, "positions"); err != nil {
		t.Fatal(err)
	}
	role := models.Role{Code: "editor", DataRange: enums.DataRangeCustom}
	if err := model.CreateRelated(ctx, &department, &role, "roles"); err != nil {
		t.Fatal(err)
	}
	admin, err := models.FromToken(ctx, "test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Load(ctx, &admin, "department.children", "positions.creator"); err != nil {
		t.Fatal(err)
	}
	if admin.Department == nil || admin.Department.ID != department.ID || admin.Department.Status != enums.StatusEnabled {
		t.Fatalf("department = %+v", admin.Department)
	}
	if len(admin.Department.Children) != 1 || admin.Department.Children[0].ID != child.ID {
		t.Fatalf("children = %+v", admin.Department.Children)
	}
	if err := model.Load(ctx, &child, "parent", "creator"); err != nil {
		t.Fatal(err)
	}
	if child.Parent == nil || child.Parent.ID != department.ID || child.Creator == nil || child.Creator.ID != admin.ID {
		t.Fatalf("child department = %+v", child)
	}
	if len(admin.Positions) != 1 || admin.Positions[0].ID != position.ID || admin.Positions[0].Status != enums.StatusEnabled {
		t.Fatalf("positions = %+v", admin.Positions)
	}
	if creator := admin.Positions[0].Creator; creator == nil || creator.ID != admin.ID {
		t.Fatal("missing position creator")
	}
	if err := model.Load(ctx, &role, "departments"); err != nil {
		t.Fatal(err)
	}
	if role.DataRange != enums.DataRangeCustom || len(role.Departments) != 1 || role.Departments[0].ID != department.ID {
		t.Fatalf("role = %+v", role)
	}
}

func TestAdminLogRecords(t *testing.T) {
	client := plugintest.New(t)
	ctx := client.Context()
	client.FreezeSecond()
	now := client.Now().UTC()
	login := models.LoginLog{Account: "unknown", IP: "::1", Status: enums.LoginFailed, LoginAt: now}
	if err := model.Create(ctx, &login); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_login_logs", db.Values{
		"id": login.ID, "admin_id": nil, "account": "unknown", "status": enums.LoginFailed, "login_at": now,
	})

	admin := models.Admin{Username: "operator"}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatal(err)
	}
	success := models.LoginLog{Account: admin.Username, IP: "::1", Status: enums.LoginSucceeded, LoginAt: now}
	if err := model.CreateRelated(ctx, &admin, &success, "login_logs"); err != nil {
		t.Fatal(err)
	}
	params := db.NewJSON(map[string]any{"name": "Editor"})
	operation := models.OperationLog{
		Username: admin.Username, PluginID: "admin", Action: "permission.role.update",
		Path: "/admin/roles/3", Method: "PUT", Params: &params, IP: "::1",
		HTTPCode: 200, Code: new(400), Duration: 40000,
	}
	if err := model.CreateRelated(ctx, &admin, &operation, "operation_logs"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_operation_logs", db.Values{
		"id": operation.ID, "admin_id": admin.ID, "http_code": 200, "code": 400, "duration": 40000, "created_at": now,
	})
	if err := model.Load(ctx, &admin, "login_logs", "operation_logs"); err != nil {
		t.Fatal(err)
	}
	if len(admin.LoginLogs) != 1 || admin.LoginLogs[0].ID != success.ID ||
		len(admin.OperationLogs) != 1 || admin.OperationLogs[0].ID != operation.ID {
		t.Fatal("unexpected logs for operator")
	}
	if operation.Params == nil || operation.Params.V["name"] != "Editor" {
		t.Fatalf("operation params = %v", operation.Params)
	}
}

func TestAdminSortBounds(t *testing.T) {
	for _, tc := range []struct {
		resource string
		input    map[string]any
		min      int64
	}{
		{"menus", map[string]any{"type": 1, "title": "Directory"}, math.MinInt32},
		{"departments", map[string]any{"name": "Operations"}, 0},
		{"positions", map[string]any{"name": "Editor"}, 0},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			_, manager := plugintest.Manager(t)
			url := "/admin/" + tc.resource
			for _, value := range []int64{tc.min - 1, math.MaxInt32 + 1} {
				tc.input["sort"] = value
				manager.PostJSON(url, tc.input).AssertUnprocessable().AssertJSONCount("data.sort", 1)
			}

			tc.input["sort"] = math.MaxInt32
			created := manager.PostJSON(url, tc.input).AssertOK().AssertJSONPath("data.sort", math.MaxInt32)
			id := plugintest.SavedID(t, created)
			tc.input["sort"] = tc.min
			manager.PutJSON(fmt.Sprintf("%s/%d", url, id), tc.input).AssertOK().AssertJSONPath("data.sort", tc.min)
		})
	}
}
