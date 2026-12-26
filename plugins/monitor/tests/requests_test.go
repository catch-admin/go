package monitor_test

import (
	"strings"
	"testing"
)

func TestMonitorListsUseValidatedPagination(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	for _, path := range []string{eventsURL, rulesURL, "/admin/monitor/sessions"} {
		m.GetJSON(path+"?current=0&size=0").AssertOK().
			AssertJSONPath("current", 1).AssertJSONPath("size", 20)
		m.GetJSON(path+"?current=2147483647&size=100").AssertOK().
			AssertJSONPath("current", 2147483647).AssertJSONPath("size", 100)
		m.GetJSON(path+"?current=2&current=1&size=2&size=1").AssertOK().
			AssertJSONPath("current", 1).AssertJSONPath("size", 1)
		m.GetJSON(path+"?current=1&current=-1&size=101").AssertUnprocessable().
			AssertJSONCount("data.current", 1).AssertJSONCount("data.size", 1)
		m.GetJSON(path+"?current=invalid&size=1.5").AssertUnprocessable().
			AssertJSONCount("data.current", 1).AssertJSONCount("data.size", 1)
		m.GetJSON(path+"?current=2147483648&size=-1").AssertUnprocessable().
			AssertJSONCount("data.current", 1).AssertJSONCount("data.size", 1)
	}
	m.GetJSON(rulesURL+"?current=1&current=2&size=1").AssertOK().
		AssertJSONPath("current", 2).AssertJSONPath("data.0.id", "new_ip")
}

func TestMonitorFilterErrors(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.GetJSON(rulesURL+"?enabled=invalid&source=invalid").AssertUnprocessable().
		AssertJSONCount("data.enabled", 1).AssertJSONCount("data.source", 1)
	for _, value := range []string{"true", "false", "on", "off", "yes", "no"} {
		m.GetJSON(rulesURL+"?enabled="+value).AssertUnprocessable().AssertJSONCount("data.enabled", 1)
	}
	m.GetJSON(rulesURL+"?enabled=0").AssertOK().AssertJSONPath("total", 0)
	m.GetJSON(rulesURL+"?enabled=1&source=builtin").AssertOK().AssertJSONPath("total", 3)
	for _, path := range []string{eventsURL, "/admin/monitor/sessions"} {
		m.GetJSON(path + "?keyword=" + strings.Repeat("测", 100)).AssertOK()
		m.GetJSON(path+"?keyword="+strings.Repeat("测", 101)).AssertUnprocessable().
			AssertJSONPath("data.keyword.0", "关键词不能超过 100 个字符")
	}
	m.GetJSON("/admin/monitor/sessions?state=none&keyword="+strings.Repeat("测", 101)).
		AssertUnprocessable().AssertJSONCount("data.keyword", 1).AssertJSONCount("data.state", 1)
	m.GetJSON(eventsURL+"?scope=open&status=resolved&level=bad&type=bad&size=101").
		AssertUnprocessable().AssertJSONCount("data.status", 1).AssertJSONCount("data.level", 1).
		AssertJSONCount("data.type", 1).AssertJSONCount("data.size", 1)
	m.GetJSON(eventsURL+"?from=bad&to=bad").AssertUnprocessable().
		AssertJSONPath("msg", "开始时间格式错误").AssertJSONPath("data.from.0", "开始时间格式错误").
		AssertJSONPath("data.to.0", "结束时间无效")
	m.GetJSON(eventsURL+"?from=2026-01-01T00:00:00Z&to=2026-01-01T00:00:00Z").
		AssertUnprocessable().AssertJSONCount("data.to", 1)
	m.GetJSON(eventsURL + "?from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z").AssertOK()
	m.GetJSON(eventsURL+"/example?before_action_id=bad").AssertUnprocessable().
		AssertJSONCount("data.before_action_id", 1)
}

func TestAuditFormsReturnFieldErrors(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.PostJSON(eventsURL+"/example/actions", map[string]any{"action": "resolve", "remark": "  ", "version": 0}).
		AssertUnprocessable().AssertJSONPath("msg", "请填写处置备注").
		AssertJSONPath("data.remark.0", "请填写处置备注").AssertJSONPath("data.version.0", "事件版本应为正整数").
		AssertHeader("Cache-Control", "no-store")
	m.PostJSON(eventsURL+"/example/actions", map[string]any{"action": "resolve", "remark": strings.Repeat("测", 501), "version": 1}).
		AssertUnprocessable().AssertJSONPath("data.remark.0", "处置备注不能超过 500 个字符")
	m.PostJSON(eventsURL+"/example/actions", map[string]any{"action": "invalid", "remark": "复核", "version": 1}).
		AssertUnprocessable().AssertJSONCount("data.action", 1)
	m.PostJSON("/admin/monitor/audit-rule-previews?hours=2", draft()).AssertUnprocessable().
		AssertJSONCount("data.hours", 1)
	f := draft()
	f["threshold"], f["plugin_id"], f["result"] = 2, "", ""
	m.PostJSON(rulesURL, f).AssertUnprocessable().AssertJSONCount("data.plugin_id", 1).
		AssertJSONCount("data.result", 1).AssertJSONCount("data.group_by", 1).AssertJSONCount("data.window_minutes", 1)
	f = draft()
	f["name"], f["result"], f["group_by"] = "", "invalid", "invalid"
	f["threshold"], f["window_minutes"] = 2, 5
	m.PostJSON(rulesURL, f).AssertUnprocessable().AssertJSONCount("data.name", 1).
		AssertJSONCount("data.result", 1).AssertJSONCount("data.group_by", 1)
	f = draft()
	f["type"] = "unknown"
	m.PostJSON("/admin/monitor/audit-rule-previews?hours=1", f).AssertUnprocessable().AssertJSONCount("data.type", 1)
	f = draft()
	f["action"] = "permission.login-logs.index"
	m.PostJSON(rulesURL, f).AssertUnprocessable().AssertJSONCount("data.action", 1)
	c.AssertDatabaseCount("monitor_audit_rules", 3).AssertDatabaseCount("monitor_audit_actions", 0)
}

func TestRuleStatusInput(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	const path = rulesURL + "/brute_force/enabled"
	for _, body := range []map[string]any{{}, {"enabled": nil}} {
		m.PutJSON(path, body).AssertUnprocessable().AssertJSONPath("data.enabled.0", "请选择启用状态")
	}
	m.PutJSON(path, map[string]any{"enabled": "bad"}).AssertUnprocessable().AssertJSONCount("data.enabled", 1).AssertJSONPath("data.enabled.0", "启用状态无效")
	for _, enabled := range []bool{false, true} {
		m.PutJSON(path, map[string]bool{"enabled": enabled}).AssertOK().AssertJSONPath("data.enabled", enabled)
	}
}

func TestMonitorErrorLocales(t *testing.T) {
	c := auditClient(t)
	en := manager(t, c).WithHeader("Accept-Language", "en")
	en.GetJSON(eventsURL+"?from=bad&to=bad").AssertUnprocessable().
		AssertJSONPath("msg", "Invalid start time format.").
		AssertJSONPath("data.from.0", "Invalid start time format.").AssertJSONPath("data.to.0", "Invalid end time.")
	en.GetJSON(eventsURL+"?keyword="+strings.Repeat("a", 101)+"&size=101").AssertUnprocessable().
		AssertJSONPath("data.keyword.0", "The keyword cannot exceed 100 characters.").
		AssertJSONPath("data.size.0", "The page size must be an integer between 0 and 100.")
	en.PostJSON(eventsURL+"/example/actions", map[string]any{"action": "resolve", "remark": "ok", "version": "bad"}).
		AssertUnprocessable().AssertJSONPath("data.version.0", "The event version must be a positive integer.")
}
