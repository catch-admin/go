// Package system registers system settings, files, dictionaries and audit tools.
package system

import (
	"embed"
	"slices"

	"go.catchadmin.com/catchadmin/plugin"

	"plugins/system/commands"
	"plugins/system/database/migrations"
	"plugins/system/internal/schedules"
	"plugins/system/internal/tasks"
	"plugins/system/listeners"
	"plugins/system/routes"
)

//go:embed lang/*.json
var locales embed.FS

func Entry() plugin.Entry {
	pages := []plugin.Menu{{
		Name: "SystemSetting", Path: "/system/setting", Title: "系统配置", Component: "/plugins/system/setting",
		Actions: []plugin.MenuAction{
			{Title: "查看配置", Permission: "permission.settings.index"},
			{Title: "保存配置", Permission: "permission.settings.update"},
			{Title: "查看存储", Permission: "permission.file-storages.index"},
			{Title: "新增存储", Permission: "permission.file-storages.store"},
			{Title: "编辑存储", Permission: "permission.file-storages.update"},
			{Title: "测试连接", Permission: "permission.file-storage-checks.store"},
			{Title: "确认直传检测", Permission: "permission.file-storage-checks.complete"},
			{Title: "设为默认", Permission: "permission.file-storages.default"},
			{Title: "启用或停用", Permission: "permission.file-storages.status"},
		},
	}, {
		Name: "Dict", Path: "/system/dict", Title: "数据字典", Component: "/plugins/system/dict",
		Actions: []plugin.MenuAction{
			{Title: "查看字典类型", Permission: "permission.dicts.index"},
			{Title: "新增字典类型", Permission: "permission.dicts.store"},
			{Title: "编辑字典类型", Permission: "permission.dicts.update"},
			{Title: "启停字典类型", Permission: "permission.dicts.enable"},
			{Title: "删除字典类型", Permission: "permission.dicts.destroy"},
			{Title: "查看字典项", Permission: "permission.dict-items.index"},
			{Title: "新增字典项", Permission: "permission.dict-items.store"},
			{Title: "编辑字典项", Permission: "permission.dict-items.update"},
			{Title: "启停字典项", Permission: "permission.dict-items.enable"},
			{Title: "删除字典项", Permission: "permission.dict-items.destroy"},
		},
	}, {
		Name: "FileCenter", Path: "/system/file-center", Title: "文件中心", Component: "/plugins/system/file-center",
		Actions: []plugin.MenuAction{
			{Title: "查看文件列表", Permission: "permission.files.index"},
			{Title: "查看目录和统计", Permission: "permission.files.summary"},
			{Title: "查看文件详情", Permission: "permission.files.show"},
			{Title: "预览、下载和分享", Permission: "permission.files.download"},
			{Title: "重命名文件", Permission: "permission.files.update"},
			{Title: "移动文件", Permission: "permission.files.move"},
			{Title: "删除文件", Permission: "permission.files.destroy"},
			{Title: "新建目录", Permission: "permission.file-folders.store"},
			{Title: "编辑目录", Permission: "permission.file-folders.update"},
			{Title: "删除目录", Permission: "permission.file-folders.destroy"},
		},
	}, {
		Name: "Schedule", Path: "/system/schedule", Title: "定时任务", Component: "/plugins/system/schedule",
		Actions: []plugin.MenuAction{
			{Title: "查看任务", Permission: "permission.schedules.index"},
			{Title: "新增任务", Permission: "permission.schedules.store"},
			{Title: "编辑任务", Permission: "permission.schedules.update"},
			{Title: "启停任务", Permission: "permission.schedules.enable"},
			{Title: "删除任务", Permission: "permission.schedules.destroy"},
			{Title: "立即执行", Permission: "permission.schedule-runs.store"},
			{Title: "查看执行记录", Permission: "permission.schedule-runs.index"},
		},
	}, {
		Name: "PluginManager", Path: "/system/plugins", Title: "插件管理", Component: "/plugins/system/plugins",
		Actions: []plugin.MenuAction{
			{Title: "查看列表", Permission: "permission.plugins.index"},
			{Title: "启用", Permission: "permission.plugins.enable"},
			{Title: "停用", Permission: "permission.plugins.disable"},
		},
	}, {
		Name: "OperationLog", Path: "/system/operation-log", Title: "操作日志", Component: "/plugins/system/operation-log",
		Actions: []plugin.MenuAction{{Title: "查看列表", Permission: "permission.operation-logs.index"}},
	}, {
		Name: "LoginLog", Path: "/system/login-log", Title: "登录日志", Component: "/plugins/system/login-log",
		Actions: []plugin.MenuAction{{Title: "查看列表", Permission: "permission.login-logs.index"}},
	}}
	manifest := plugin.Manifest{
		ID: "system", Version: "1.0.0", Core: "^0.1.0",
		Title:       "系统管理",
		Description: "提供系统配置、插件管理、数据字典、定时任务、文件中心、日志、通知和 Excel 任务管理。",
		Requires:    map[string]string{"admin": "^1.0.0"},
		Settings: []plugin.Setting{
			{Name: "basic", Title: "基础配置", Component: "/plugins/system/setting/basic", Sort: 10},
			{Name: "login", Title: "登录配置", Component: "/plugins/system/setting/login", Sort: 20},
			{Name: "security", Title: "安全配置", Component: "/plugins/system/setting/security", Sort: 30},
			{Name: "operation_log", Title: "日志配置", Component: "/plugins/system/setting/operation-log", Sort: 40},
			{Name: "upload", Title: "上传配置", Component: "/plugins/system/setting/upload", Sort: 50},
		},
		Menus: []plugin.Menu{{Name: "System", Path: "/system", Title: "系统管理", Icon: "ri:settings-3-line", Children: pages}},
	}
	for _, page := range pages {
		for _, action := range page.Actions {
			manifest.Permissions = append(manifest.Permissions, action.Permission)
		}
	}
	slices.Sort(manifest.Permissions)
	return plugin.Entry{
		Manifest: manifest,
		Plugin: plugin.Definition{
			Locales:           locales,
			Permanent:         true,
			Routes:            routes.Admin,
			Operations:        operations(),
			PermissionActions: routes.PermissionActions(),
			ExcelTaskStore:    tasks.Store{},
			ScheduledCalls:    []plugin.ScheduledCall{commands.PruneLogsTask(), commands.PruneFilesTask(), commands.PruneExcelTask()},
			ScheduleHandlers: map[string]plugin.TaskHandler{
				"storage.check": {Title: "检查默认存储配置", Run: schedules.CheckStorage},
			},
			LoadScheduledTasks: schedules.Load,
			Listeners: []plugin.Listener{
				plugin.Listen(listeners.HandleNotify),
				plugin.ListenAtDispatch(listeners.ScheduleStarting),
				plugin.ListenAtDispatch(listeners.ScheduleFinished),
				plugin.ListenAtDispatch(listeners.ScheduleFailed),
			},
			Migrations: migrations.All,
		},
	}
}
