// Package monitor registers the system monitoring plugin.
package monitor

import (
	"embed"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	laravel "go.laravel.com"

	"plugins/monitor/database/migrations"
	"plugins/monitor/internal/audit"
	"plugins/monitor/internal/queue"
	"plugins/monitor/models"
	"plugins/monitor/routes"
)

//go:embed lang/*.json
var locales embed.FS

func Entry() plugin.Entry {
	collector := &queue.Collector{}
	pages := []plugin.Menu{
		{Name: "MonitorOverview", Title: "监控总览", Path: "overview", Component: "/plugins/monitor/overview", Icon: "ri:dashboard-line",
			Actions: []plugin.MenuAction{{Title: "查看总览", Permission: "monitor.overview.show"}}},
		{Name: "MonitorOnlineUser", Title: "在线用户", Path: "online-user", Component: "/plugins/monitor/online-user", Icon: "ri:user-follow-line",
			Actions: []plugin.MenuAction{
				{Title: "查看列表", Permission: "monitor.sessions.index"},
				{Title: "查看会话态势", Permission: "monitor.sessions.summary"},
				{Title: "查看会话详情", Permission: "monitor.sessions.show"},
			}},
		{Name: "MonitorServer", Title: "服务器监控", Path: "server", Component: "/plugins/monitor/server", Icon: "ri:server-line",
			Actions: []plugin.MenuAction{{Title: "查看服务器信息", Permission: "monitor.server.show"}}},
		{Name: "MonitorCache", Title: "缓存监控", Path: "cache", Component: "/plugins/monitor/cache", Icon: "ri:database-2-line",
			Actions: []plugin.MenuAction{{Title: "查看缓存信息", Permission: "monitor.cache.show"}}},
		{Name: "MonitorQueue", Title: "队列监控", Path: "queue", Component: "/plugins/monitor/queue", Icon: "ri:stack-line",
			Actions: []plugin.MenuAction{
				{Title: "查看队列监控", Permission: "monitor.queues.show"},
				{Title: "查看失败任务", Permission: "monitor.failed-jobs.index"},
			}},
		{Name: "MonitorSecurityAudit", Title: "安全审计", Path: "security-audit", Component: "/plugins/monitor/security-audit", Icon: "ri:shield-check-line",
			Actions: []plugin.MenuAction{
				{Title: "查看列表", Permission: "monitor.audit.index"},
				{Title: "查看风险分布", Permission: "monitor.audit.summary"},
				{Title: "查看事件详情", Permission: "monitor.audit.show"},
				{Title: "分析近期日志", Permission: "monitor.audit.analyze"},
				{Title: "处置事件", Permission: "monitor.audit.handle"},
			}},
		{Name: "MonitorAuditRules", Title: "审计规则", Path: "audit-rules", Component: "/plugins/monitor/audit-rule", Hidden: true,
			Meta: plugin.MenuMeta{ActivePath: "/monitor/security-audit"},
			Actions: []plugin.MenuAction{
				{Title: "查看列表", Permission: "monitor.audit-rules.index"},
				{Title: "查看操作选项", Permission: "monitor.audit-rules.options"},
				{Title: "查看详情", Permission: "monitor.audit-rules.show"},
				{Title: "新增", Permission: "monitor.audit-rules.store"},
				{Title: "编辑", Permission: "monitor.audit-rules.update"},
				{Title: "删除", Permission: "monitor.audit-rules.destroy"},
				{Title: "启停", Permission: "monitor.audit-rules.enable"},
				{Title: "命中预览", Permission: "monitor.audit-rules.preview"},
			}},
	}
	permissions := []string{"monitor.settings.show", "monitor.settings.update"}
	for _, page := range pages {
		for _, action := range page.Actions {
			permissions = append(permissions, action.Permission)
		}
	}
	return plugin.Entry{
		Manifest: plugin.Manifest{
			ID: "monitor", Version: "1.0.0", Core: "^0.1.0",
			Title:       "系统监控",
			Description: "集中查看在线用户、服务器资源、缓存、队列和安全审计事件。",
			Settings:    []plugin.Setting{{Name: "monitor", Title: "监控配置", Component: "/plugins/monitor/setting", Sort: 60}},
			Requires:    map[string]string{"admin": "^1.0.0", "system": "^1.0.0"},
			Permissions: permissions,
			PermissionTitles: map[string]string{
				"monitor.settings.show":   "查看监控配置",
				"monitor.settings.update": "更新监控配置",
			},
			PermissionMenus: map[string]string{
				"monitor.settings.show":   "SystemSetting",
				"monitor.settings.update": "SystemSetting",
			},
			Menus: []plugin.Menu{{Name: "Monitor", Title: "系统监控", Path: "/monitor", Icon: "ri:pulse-line", Children: pages}},
		},
		Plugin: plugin.Definition{
			Locales:    locales,
			Operations: operations(),
			Routes:     routes.Admin,
			Migrations: migrations.All,
			Commands:   []laravel.Command{audit.Replay{}},
			Ticks: []laravel.Tick{{
				Name: "server.sample", Every: time.Minute, Immediately: true,
				When: func(h laravel.Host) bool { return h.IsServer() },
				Run:  bounded(sampleServer),
			}, {
				Name: "queue.worker", Every: 15 * time.Second, Immediately: true, RunOnShutdown: true,
				When: func(h laravel.Host) bool { return h.IsWorker() },
				Run:  bounded(collector.Tick),
			}},
			ScheduledCalls: scheduledCalls(),
			Listeners:      []plugin.Listener{plugin.ListenAtDispatch(models.ProtectAuditLogs), plugin.Listen(collector.Record)},
		},
	}
}
