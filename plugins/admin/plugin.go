// Package admin registers the admin plugin.
package admin

import (
	"embed"
	"slices"

	"go.catchadmin.com/catchadmin/plugin"

	"plugins/admin/commands"
	"plugins/admin/database/migrations"
	"plugins/admin/listeners"
	"plugins/admin/middleware"
	"plugins/admin/routes"
)

//go:embed lang/*.json
var locales embed.FS

func Entry() plugin.Entry {
	entry := plugin.Entry{
		Manifest: plugin.Manifest{
			ID: "admin", Version: "1.0.0", Core: "^0.1.0",
			Title:       "权限管理",
			Description: "提供管理员登录、账号、角色、菜单、部门和岗位管理。",
			Menus: []plugin.Menu{{
				Name: "Access", Path: "/access", Title: "权限管理", Icon: "ri:user-3-line",
				Children: []plugin.Menu{{
					Name: "Admins", Path: "/system/admins", Title: "管理员管理", Component: "/plugins/admin/admin",
					Actions: []plugin.MenuAction{
						{Title: "查看列表", Permission: "permission.admins.index"},
						{Title: "新增", Permission: "permission.admins.store"},
						{Title: "编辑", Permission: "permission.admins.update"},
						{Title: "删除", Permission: "permission.admins.destroy"},
					},
				}, {
					Name: "Role", Path: "/system/role", Title: "角色管理", Component: "/plugins/admin/role",
					Actions: []plugin.MenuAction{
						{Title: "查看列表", Permission: "permission.roles.index"},
						{Title: "新增", Permission: "permission.roles.store"},
						{Title: "编辑", Permission: "permission.roles.update"},
						{Title: "数据权限", Permission: "permission.roles.data-range"},
						{Title: "删除", Permission: "permission.roles.destroy"},
						{Title: "查看详情", Permission: "permission.roles.show"},
					},
				}, {
					Name: "Department", Path: "/system/department", Title: "部门管理", Component: "/plugins/admin/department",
					Actions: []plugin.MenuAction{
						{Title: "查看列表", Permission: "permission.departments.index"},
						{Title: "新增", Permission: "permission.departments.store"},
						{Title: "编辑", Permission: "permission.departments.update"},
						{Title: "删除", Permission: "permission.departments.destroy"},
						{Title: "启用/禁用", Permission: "permission.departments.enable"},
						{Title: "查看详情", Permission: "permission.departments.show"},
					},
				}, {
					Name: "Position", Path: "/system/position", Title: "岗位管理", Component: "/plugins/admin/position",
					Actions: []plugin.MenuAction{
						{Title: "查看列表", Permission: "permission.positions.index"},
						{Title: "新增", Permission: "permission.positions.store"},
						{Title: "编辑", Permission: "permission.positions.update"},
						{Title: "删除", Permission: "permission.positions.destroy"},
						{Title: "启用/禁用", Permission: "permission.positions.enable"},
						{Title: "查看详情", Permission: "permission.positions.show"},
					},
				}, {
					Name: "Menus", Path: "/system/menu", Title: "菜单管理", Component: "/plugins/admin/menu",
					Actions: []plugin.MenuAction{
						{Title: "查看列表", Permission: "permission.menus.index"},
						{Title: "新增", Permission: "permission.menus.store"},
						{Title: "编辑", Permission: "permission.menus.update"},
						{Title: "删除", Permission: "permission.menus.destroy"},
						{Title: "查看详情", Permission: "permission.menus.show"},
					},
				}},
			}},
		},
		Plugin: plugin.Definition{
			Locales:   locales,
			Permanent: true,
			MiddlewareContracts: []plugin.MiddlewareContract{
				{
					Middleware:     middleware.Authenticate{},
					Authentication: true,
				},
				{
					Middleware:    middleware.Permission{},
					Authorization: true,
				},
			},
			ExcelTasks:        routes.Excel.Tasks(),
			Routes:            routes.Admin,
			PermissionActions: routes.PermissionActions(),
			Operations:        operations(),
			Listeners: []plugin.Listener{
				plugin.ListenAtDispatch(commands.SyncEnablingPlugin),
				plugin.ListenAtDispatch(commands.Install),
				plugin.Listen(listeners.RecordLogin),
				plugin.Listen(listeners.RecordLoginFailure),
			},
			Migrations: migrations.All,
			Commands:   commands.All(),
		},
	}

	keys := prepareMenus(nil, entry.Manifest.Menus)
	slices.Sort(keys)
	entry.Manifest.Permissions = slices.Compact(keys)
	return entry
}

func prepareMenus(keys []string, menus []plugin.Menu) []string {
	for i := range menus {
		menu := &menus[i]
		menu.Actions = append(menu.Actions, routes.Excel.MenuActions(menu.Name)...)
		for _, action := range menu.Actions {
			keys = append(keys, action.Permission)
		}
		keys = prepareMenus(keys, menu.Children)
	}
	return keys
}
