package admin_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"plugins/admin/enums"
	"plugins/internal/plugintest"
)

func TestAdminEnumValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values any
		want   string
	}{
		{"status", []enums.Status{enums.StatusEnabled, enums.StatusDisabled}, "[1,2]"},
		{"login status", []enums.LoginStatus{enums.LoginSucceeded, enums.LoginFailed}, "[1,2]"},
		{"permission type", []enums.PermissionType{
			enums.PermissionDirectory, enums.PermissionPage, enums.PermissionAction,
			enums.PermissionIframe, enums.PermissionExternal,
		}, "[1,2,3,4,5]"},
		{"data range", []enums.DataRange{
			enums.DataRangeUnset, enums.DataRangeAll, enums.DataRangeCustom,
			enums.DataRangeSelf, enums.DataRangeDepartment, enums.DataRangeDepartmentAndDescendants,
		}, "[0,1,2,3,4,5]"},
	} {
		got, err := json.Marshal(tc.values)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tc.want {
			t.Errorf("%s = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestPositionStatus(t *testing.T) {
	_, manager := plugintest.Manager(t)
	const positions = "/admin/positions"
	manager.PostJSON(positions, map[string]any{"name": "Editor", "status": 3}).
		AssertUnprocessable().AssertJSONCount("data.status", 1)
	id := plugintest.SavedID(t, manager.PostJSON(positions, map[string]any{"name": "Editor", "code": "editor", "status": 2}))
	manager.PostJSON(positions, map[string]string{"name": "Other", "code": "editor"}).
		AssertUnprocessable().AssertJSONPath("data.code.0", "岗位编码已存在")
	url := fmt.Sprintf("%s/%d", positions, id)
	manager.GetJSON(positions+"?name=%20Editor%20&status=2").AssertOK().AssertJSONPath("data.0.id", id).
		AssertJSONPath("data.0.status", 2)
	manager.GetJSON(positions+"?name=Edit_r&status=2&current=2&size=1").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("current", 2).AssertJSONCount("data", 0)

	manager.PutJSON(url, map[string]any{"name": "Senior editor", "code": "editor", "status": 1}).AssertOK()
	manager.GetJSON(url).AssertOK().AssertJSONPath("data.name", "Senior editor").AssertJSONPath("data.status", 2)

	for _, want := range []int{1, 2} {
		manager.PutJSON(fmt.Sprintf("%s/enable/%d", positions, id), nil).AssertOK().AssertJSONPath("code", 200)
		manager.GetJSON(url).AssertOK().AssertJSONPath("data.status", want)
	}
}
