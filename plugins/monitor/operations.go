package monitor

import (
	"go.catchadmin.com/catchadmin/plugin"

	"plugins/monitor/handlers"
	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/audit"
	"plugins/monitor/internal/options"
	"plugins/monitor/internal/queue"
	"plugins/monitor/models"
)

func operations() []plugin.Operation {
	return []plugin.Operation{
		{Route: "monitor.overview.show", Summary: "监控概览", Description: "汇总在线会话、审计、服务器、缓存和运行状态，unavailable 列出不可用部分。", Query: requests.OverviewQuery{}, Response: handlers.OverviewData{}},
		{Route: "monitor.server.show", Summary: "服务器监控详情", Description: "查看服务器 CPU、内存、磁盘使用情况和采样历史。", Response: handlers.ServerDetail{}},
		{Route: "monitor.cache.show", Summary: "缓存监控详情", Description: "查看缓存状态、命中率和采样历史。", Response: handlers.CacheDetail{}},
		{Route: "monitor.queues.show", Summary: "队列监控", Description: "读取当前队列运行快照，失败任务明细需单独查询。", Response: queue.Snapshot{}},
		{Route: "monitor.failed-jobs.index", Summary: "失败任务列表", Description: "分页查询队列中执行失败的任务。", Query: requests.PageQuery{}, Response: models.FailedJob{}, Page: true},
		{Route: "monitor.settings.show", Summary: "读取监控设置", Description: "读取当前采样、告警、审计设置及取值范围。", Response: handlers.SettingDetail{}},
		{Route: "monitor.settings.update", Summary: "更新监控设置", Description: "提交完整监控配置。先读取当前值和限制，提交时省略 limits。", Body: options.Settings{}, Response: options.Settings{}},
		{Route: "monitor.sessions.index", Summary: "在线会话列表", Description: "按账号、部门、登录 IP 或活跃状态分页查询管理后台会话。", Query: requests.SessionQuery{}, Response: handlers.SessionRow{}, Page: true},
		{Route: "monitor.sessions.show", Summary: "在线会话详情", Description: "按会话 ID 查看登录和最近活动信息。", Response: handlers.SessionRow{}},
		{Route: "monitor.sessions.summary", Summary: "在线会话统计", Description: "查询管理后台在线人数及会话活跃情况。", Response: handlers.SessionStats{}},
		{Route: "monitor.audit.index", Summary: "审计事件列表", Description: "按事件编号、标题、等级、状态、类型和最后发生时间查询。", Query: requests.AuditQuery{}, Response: models.AuditEvent{}, Page: true},
		{Route: "monitor.audit.summary", Summary: "审计事件统计", Description: "汇总审计事件和处理情况。", Response: models.AuditSummary{}},
		{Route: "monitor.audit.show", Summary: "审计事件详情", Description: "按事件编号 no 查看证据、处理记录、当前版本和允许的操作。", Query: requests.AuditHistoryQuery{}, Response: models.AuditDetail{}},
		{Route: "monitor.audit.analyze", Summary: "手动分析审计日志", Description: "按监控设置中的分析时长重新分析近期日志，可能生成或更新审计事件。", Response: handlers.AnalysisResult{}},
		{Route: "monitor.audit.handle", Summary: "处理审计事件", Description: "先查询事件详情，根据允许的操作和当前版本确认、解决、忽略或重新打开事件。", Body: requests.AuditAction{}, Response: handlers.ActionResult{}},
		{Route: "monitor.audit-rules.index", Summary: "审计规则列表", Description: "按名称、来源和启用状态分页查询内置或自定义规则。", Query: requests.AuditRuleQuery{}, Response: handlers.RuleRow{}, Page: true},
		{Route: "monitor.audit-rules.options", Summary: "审计规则配置选项", Description: "查询可用插件、操作标识、阈值限制及预览时间范围。", Response: handlers.RuleOptions{}},
		{Route: "monitor.audit-rules.show", Summary: "审计规则详情", Description: "按规则 ID 获取当前条件和编辑选项。", Response: handlers.RuleEditor{}},
		{Route: "monitor.audit-rules.store", Summary: "新增审计规则", Description: "仅可创建 operation 类型的自定义操作规则，创建后默认启用。", Body: requests.RuleForm{}, Response: models.AuditRule{}},
		{Route: "monitor.audit-rules.update", Summary: "编辑审计规则", Description: "提交完整条件。规则类型不可变，内置规则保留原名称。", Body: requests.RuleForm{}, Response: handlers.RuleRow{}},
		{Route: "monitor.audit-rules.destroy", Summary: "删除审计规则", Description: "仅可删除自定义规则，内置规则可停用。"},
		{Route: "monitor.audit-rules.enable", Summary: "启停审计规则", Description: "按规则 ID 设置目标启用状态。", Body: requests.RuleStatus{}, Response: handlers.RuleRow{}},
		{Route: "monitor.audit-rules.preview", Summary: "预览审计规则", Description: "使用最近指定小时的日志试算命中情况，返回统计和样本，不保存规则。", Query: requests.RulePreviewQuery{}, Body: requests.RuleForm{}, Response: audit.PreviewResult{}},
	}
}
