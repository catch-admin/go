package admin_test

import (
	"slices"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"

	"plugins/admin"
)

func TestPositionExcelRegistration(t *testing.T) {
	entry := admin.Entry()
	want := []plugin.MenuAction{
		{Title: "导入", Permission: "permission.positions.import"},
		{Title: "导出", Permission: "permission.positions.export"},
	}
	var actions []plugin.MenuAction
	for _, root := range entry.Manifest.Menus {
		for _, menu := range root.Children {
			if menu.Name == "Position" {
				actions = menu.Actions
			}
		}
	}
	for _, action := range want {
		if !slices.Contains(actions, action) {
			t.Errorf("missing position menu action %q", action.Permission)
		}
		if _, ok := entry.Plugin.ExcelTasks[action.Permission]; !ok {
			t.Errorf("missing worker for %s", action.Permission)
		}
	}
	if _, ok := entry.Plugin.ExcelTasks["permission.positions.template"]; ok {
		t.Error("the template must be served synchronously")
	}
}
