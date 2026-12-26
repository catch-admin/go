package routes

import (
	"go.catchadmin.com/catchadmin/exceltask"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"plugins/admin/handlers"
	"plugins/admin/handlers/requests"
	"plugins/admin/middleware"
)

var Excel = excelResources{
	{
		menu: "Position",
		sheet: exceltask.Resource("positions", handlers.Position{}).
			Import(requests.ExcelFile).
			Export().
			Async(),
	},
}

type excelResources []struct {
	menu  string
	sheet exceltask.Registration
}

func excelPermission(resource string, kind exceltask.Type) string {
	return "permission." + resource + "." + string(kind)
}

func templateRoute(resource string) string { return "permission." + resource + ".template" }

func (resources excelResources) templateActions() map[string]string {
	actions := make(map[string]string)
	for _, r := range resources {
		for _, a := range r.sheet.Actions {
			if a.Type == exceltask.TypeImport {
				actions[templateRoute(r.sheet.Name)] = excelPermission(r.sheet.Name, a.Type)
			}
		}
	}
	return actions
}

func (resources excelResources) Routes(signedIn, authorized *routing.Router) {
	for _, r := range resources {
		for _, a := range r.sheet.Actions {
			key := excelPermission(r.sheet.Name, a.Type)
			group := authorized
			if a.Type == exceltask.TypeImport {
				signedIn.Middleware(middleware.Permission{Action: key}).
					Get("/"+r.sheet.Name+"/template", a.Template).Name(templateRoute(r.sheet.Name))
				group = authorized.Limits(web.Limits{Files: 1})
			}
			group.Post("/"+r.sheet.Name+"/"+string(a.Type), a.Handle).Name(key)
		}
	}
}

func (resources excelResources) Tasks() map[string]exceltask.Handler {
	tasks := make(map[string]exceltask.Handler)
	for _, r := range resources {
		for _, a := range r.sheet.Actions {
			if a.Task != nil {
				tasks[excelPermission(r.sheet.Name, a.Type)] = *a.Task
			}
		}
	}
	return tasks
}

func (resources excelResources) MenuActions(menu string) []plugin.MenuAction {
	var actions []plugin.MenuAction
	for _, r := range resources {
		if r.menu != menu {
			continue
		}
		for _, a := range r.sheet.Actions {
			title := "导出"
			if a.Type == exceltask.TypeImport {
				title = "导入"
			}
			actions = append(actions, plugin.MenuAction{Title: title, Permission: excelPermission(r.sheet.Name, a.Type)})
		}
	}
	return actions
}
