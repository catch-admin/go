package monitor_test

import (
	"strings"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"plugins/admin"
	"plugins/admin/enums"
	"plugins/admin/middleware"
	"plugins/admin/tests/admintest"
	"plugins/internal/settings"
	"plugins/monitor"
	"plugins/monitor/internal/audit"
	"plugins/monitor/models"
	"plugins/system"
)

const rulesURL = "/admin/monitor/audit-rules"

func auditClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	return auditClientIn(t, "Asia/Shanghai")
}

func auditClientIn(t *testing.T, zone string) *laraveltest.Client {
	t.Helper()
	c := testapp.New(t, laravel.Options{
		Packages: []laravel.Package{catchadmin.ServiceProvider(admin.Entry(), system.Entry(), monitor.Entry())},
	}, laraveltest.FakeDisk("public"), laraveltest.Env(map[string]string{"APP_TIMEZONE": zone}))
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	c.Command("catch:plugin:enable system").AssertSuccessful()
	c.Command("catch:plugin:enable monitor").AssertSuccessful()
	return c
}

func manager(t *testing.T, c *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	const password = "test-manager-password"
	admintest.Create(c, "manager", password).AssertSuccessful()
	if _, err := db.Table("admin").WhereEq("username", "manager").Update(c.Context(), db.Values{"is_super_admin": true}); err != nil {
		t.Fatal(err)
	}
	return c.WithToken(admintest.Login(t, c, "manager", password))
}

func draft() map[string]any {
	return map[string]any{
		"type": "operation", "name": "角色操作", "level": "high", "plugin_id": "admin", "action": "permission.roles.update",
		"result": "success", "threshold": 1,
	}
}

func operation(at time.Time, httpCode int, code any) db.Values {
	return db.Values{"admin_id": 1, "username": "demo", "ip": "192.0.2.12", "plugin_id": "admin",
		"action": "permission.roles.update", "method": "PUT", "path": "/admin/roles/1", "http_code": httpCode, "code": code, "created_at": at}
}

func TestRuleDetailDoesNotRequireOperationOptions(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	permission, err := db.Table("admin_permissions").WhereEq("permission_key", "monitor.audit-rules.show").Value[int64](c.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	role := m.PostJSON("/admin/roles", map[string]any{
		"code": "rule-reader", "name": "Rule reader", "permission_ids": []int64{permission},
	}).AssertOK().JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID
	m.PostJSON("/admin/admins", map[string]any{
		"username": "rule-reader", "password": "reader-password", "status": 1, "role_ids": []int64{role},
	}).AssertOK()
	reader := c.WithToken(admintest.Login(t, c, "rule-reader", "reader-password"))
	reader.GetJSON(rulesURL + "/options").AssertForbidden()
	reader.GetJSON(rulesURL+"/brute_force").AssertOK().AssertJSONPath("data.id", "brute_force").
		AssertJSONPath("data.critical_multiplier", 2).
		AssertJSONCount("data.policy", 8).AssertJSONCount("data.policy.aggregate", 3).
		AssertJSONPath("data.policy.max_history_days", 365).AssertJSONPath("data.policy.max_name_length", 80).
		AssertJSONPath("data.policy.max_threshold", 2147483647).AssertJSONPath("data.policy.aggregate.threshold", 5).
		AssertJSONPath("data.policy.window_minutes", []int{5, 10, 15, 30, 60}).
		AssertJSONPath("data.policy.preview_hours", []int{1, 24, 168}).
		AssertJSONPath("data.policy.default_preview_hours", 24).
		AssertJSONPath("data.policy.defaults.brute_force.level", "high").
		AssertJSONPath("data.policy.defaults.new_ip.history_days", 30).
		AssertJSONPath("data.policy.defaults.access_denied.threshold", 5).
		AssertJSONPath("data.policy.aggregate.group_by", "admin_ip").
		AssertJSONMissingPath("data.plugins").AssertDontSee("permission.roles.update")
	m.GetJSON(rulesURL+"?size=1").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("total", 3).
		AssertJSONMissingPath("meta").AssertJSONMissingPath("data.0.policy").
		AssertJSONMissingPath("data.0.critical_multiplier")
	m.GetJSON(rulesURL+"?name=频繁登录失败&size=1").AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.critical_multiplier", 2).AssertJSONMissingPath("data.0.policy")
	m.GetJSON(rulesURL+"/options").AssertOK().AssertJSONPath("data.template.type", "operation").
		AssertJSONPath("data.template.level", "medium").AssertJSONPath("data.template.result", "success").
		AssertJSONPath("data.template.threshold", 1).AssertJSONPath("data.template.enabled", true).
		AssertJSONPath("data.template.policy.aggregate.window_minutes", 5)
}

func TestRuleManagement(t *testing.T) {
	c := auditClient(t)
	c.GetJSON(rulesURL).AssertUnauthorized()
	m := manager(t, c)
	m.GetJSON(rulesURL+"?source=builtin").AssertOK().AssertJSONPath("total", 3).AssertHeader("Cache-Control", "no-store")
	m.GetJSON(rulesURL+"/options").AssertOK().
		AssertJSONCount("data.plugins", 3).AssertJSONPath("data.plugins.1.value", "system").AssertJSONPath("data.plugins.0.value", "admin").
		AssertJSONPathWhere("data.plugins.0.children.0.children.0.value", func(action string) bool { return action != "" }).
		AssertJSONMissingPath("data.plugins.0.children.0.children.0.children").
		AssertSee("monitor.settings.update").AssertSee("permission.roles.update").
		AssertSee("permission.dicts.options").AssertSee("permission.excel-tasks.download").
		AssertSee("permission.upload.file").AssertSee("permission.upload.image").
		AssertDontSee("permission.operation-logs.index").AssertDontSee("permission.login-logs.index")
	m.GetJSON(rulesURL + "?size=101").AssertUnprocessable()
	m.DeleteJSON(rulesURL + "/brute_force").AssertUnprocessable()
	m.PutJSON(rulesURL+"/new_ip", map[string]any{"name": "新 IP 登录", "type": "new_ip", "history_days": 7, "level": "low"}).AssertOK().AssertJSONPath("data.history_days", 7)
	invalid := draft()
	invalid["plugin_id"] = ""
	m.PostJSON(rulesURL, invalid).AssertUnprocessable().AssertJSONPath("msg", "请选择操作范围")
	invalid = draft()
	invalid["result"] = ""
	m.PostJSON(rulesURL, invalid).AssertUnprocessable().AssertJSONPath("msg", "请选择操作结果")
	invalid = draft()
	invalid["plugin_id"] = "monitor"
	m.PostJSON(rulesURL, invalid).AssertUnprocessable()
	invalid["plugin_id"] = "missing"
	invalid["action"] = ""
	m.PostJSON(rulesURL, invalid).AssertUnprocessable().AssertJSONPath("msg", "当前操作范围不支持审计，请重新选择")
	invalid["plugin_id"] = "monitor"
	invalid["action"] = "monitor.audit.index"
	m.PostJSON("/admin/monitor/audit-rule-previews?hours=1", invalid).AssertUnprocessable()
	invalid = draft()
	invalid["action"] = "permission.login-logs.index"
	m.PostJSON(rulesURL, invalid).AssertUnprocessable().AssertJSONPath("msg", "当前操作范围不支持审计，请重新选择")
	invalid = draft()
	invalid["threshold"] = 2
	m.PostJSON(rulesURL, invalid).AssertUnprocessable()
	m.PostJSON(rulesURL, draft()).AssertOK()
	m.GetJSON(rulesURL+"?source=custom&size=1").AssertOK().AssertJSONPath("total", 1)
}

func TestRuleRejectsIncompatibleConditions(t *testing.T) {
	m := manager(t, auditClient(t))
	f := draft()
	f["group_by"], f["window_minutes"], f["history_days"] = "admin_ip", 5, 7
	m.PostJSON(rulesURL, f).AssertUnprocessable().
		AssertJSONCount("data.group_by", 1).AssertJSONCount("data.window_minutes", 1).
		AssertJSONCount("data.history_days", 1)

	m.PutJSON(rulesURL+"/brute_force", map[string]any{
		"type": "brute_force", "name": "频繁登录失败", "level": "high",
		"threshold": 5, "window_minutes": 5, "plugin_id": "admin",
	}).AssertUnprocessable().AssertJSONCount("data.type", 1)

	ip := map[string]any{"type": "new_ip", "name": "新 IP 登录", "level": "low", "history_days": 7}
	ip["threshold"], ip["window_minutes"], ip["result"] = 0, 5, "success"
	m.PostJSON("/admin/monitor/audit-rule-previews?hours=1", ip).AssertUnprocessable().
		AssertJSONCount("data.threshold", 1).AssertJSONCount("data.window_minutes", 1).
		AssertJSONCount("data.type", 1)
}

func TestRuleNameSearchMatchesLiteralText(t *testing.T) {
	m := manager(t, auditClient(t))
	f := draft()
	f["name"] = `Ops_100%\export`
	m.PostJSON(rulesURL, f).AssertOK()
	for _, keyword := range []string{"_", "%25", "%5C", "ops"} {
		m.GetJSON(rulesURL+"?name="+keyword).AssertOK().AssertJSONPath("total", 1).
			AssertJSONPath("data.0.name", f["name"])
	}
}

func TestRuleOperationsLogged(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.GetJSON(rulesURL).AssertOK()
	m.PostJSON("/admin/monitor/audit-rule-previews?hours=1", draft()).AssertOK()
	c.AssertDatabaseCount("admin_operation_logs", 0)
	m.PostJSON(rulesURL, draft()).AssertOK()
	c.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "monitor.audit-rules.store", "plugin_id": "monitor", "http_code": 200})
}

func TestRuleOptionsReportDisabledLogging(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	const options = rulesURL + "/options"
	m.GetJSON(options).AssertOK().AssertJSONPath("data.operation_log_enabled", true)
	logs, err := settings.LogOptions(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	logs.Enabled, logs.RecordParams = false, false
	m.PutJSON("/admin/settings/operation_log", logs).AssertOK().AssertJSONPath("code", 200)
	m.GetJSON(options).AssertOK().AssertJSONPath("data.operation_log_enabled", false).
		AssertJSONPath("data.plugins.0.value", "admin").AssertSee("permission.settings.update")
	m.PostJSON(rulesURL, draft()).AssertOK().AssertJSONPath("code", 200)
	c.AssertDatabaseMissing("admin_operation_logs", db.Values{"action": "monitor.audit-rules.store"})
}

func TestRuleOptionsFollowRouteProvider(t *testing.T) {
	owner := admin.Entry()
	owner.Manifest.Permissions = append(owner.Manifest.Permissions, "reports.export")
	registrations := 0
	reports := plugin.Entry{
		Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Routes: func(r *routing.Router) {
			registrations++
			r.Middleware(middleware.OperationLog{}).Post("/reports/export", func(*web.Request) *web.Response {
				return web.NoContent()
			}).Name("reports.export")
		}},
	}
	c := testapp.New(t, laravel.Options{
		Packages: []laravel.Package{catchadmin.ServiceProvider(owner, system.Entry(), monitor.Entry(), reports)},
	}, laraveltest.FakeDisk("public"))
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	c.Command("catch:plugin:enable system").AssertSuccessful()
	c.Command("catch:plugin:enable monitor").AssertSuccessful()
	m := manager(t, c)
	f := draft()
	f["action"] = "reports.export"
	m.GetJSON(rulesURL + "/options").AssertOK().AssertDontSee("reports.export")
	m.PostJSON(rulesURL, f).AssertUnprocessable()
	c.Command("catch:plugin:enable reports").AssertSuccessful()
	before := registrations
	m.GetJSON(rulesURL + "/options").AssertOK().AssertSee("reports.export")
	id := m.PostJSON(rulesURL, f).AssertOK().JSON[struct {
		Data models.AuditRule `json:"data"`
	}]().Data.RuleKey
	if registrations != before {
		t.Errorf("options and save re-registered routes %d times", registrations-before)
	}
	c.Command("catch:plugin:disable reports").AssertSuccessful()
	m.GetJSON(rulesURL + "/options").AssertOK().AssertDontSee("reports.export")
	path := rulesURL + "/" + id + "/enabled"
	m.PutJSON(path, map[string]bool{"enabled": false}).AssertOK()
	m.PutJSON(path, map[string]bool{"enabled": true}).AssertUnprocessable().AssertJSONCount("data.action", 1)
	c.Command("catch:plugin:enable reports").AssertSuccessful()
	m.PutJSON(path, map[string]bool{"enabled": true}).AssertOK()
}

func TestPreviewDoesNotWriteOrReadRequestParameters(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	at := c.FreezeSecond().Now().UTC().Add(-time.Minute)
	if err := db.Table("admin_operation_logs").Insert(c.Context(),
		operation(at, 200, 200), operation(at, 200, nil), operation(at, 200, 422), operation(at, 403, 403)); err != nil {
		t.Fatal(err)
	}
	const endpoint = "/admin/monitor/audit-rule-previews?hours="
	f := draft()
	m.PostJSON(endpoint+"2", f).AssertUnprocessable()
	m.PostJSON(endpoint+"24", f).AssertOK().AssertJSONPath("data.scanned", 4).AssertJSONPath("data.events", 1).
		AssertJSONPath("data.samples.0.ip", "192.0.2.*").AssertJSONMissingPath("data.samples.0.username")
	for result, count := range map[string]int{"denied": 1, "failure": 1, "all": 4} {
		f["result"] = result
		m.PostJSON(endpoint+"1", f).AssertOK().AssertJSONPath("data.matched", count)
	}
	c.AssertDatabaseCount("monitor_audit_rules", 3).AssertDatabaseCount("monitor_audit_events", 0).
		AssertDatabaseCount("monitor_audit_evidence", 0).AssertDatabaseCount("monitor_audit_cursors", 0)
}

func TestReplayUsesCurrentlyEnabledRulesAndDeduplicatesByRule(t *testing.T) {
	c := auditClient(t)
	ctx := c.Context()
	start := c.Now().UTC().Truncate(time.Hour)
	c.TravelTo(start.Add(5 * time.Minute))
	m := manager(t, c)
	if err := db.Table("admin_operation_logs").Insert(ctx, operation(start, 200, 200)); err != nil {
		t.Fatal(err)
	}
	f := draft()
	f["result"] = "failure"
	id := m.PostJSON(rulesURL, f).AssertOK().JSON[struct {
		Data models.AuditRule `json:"data"`
	}]().Data.RuleKey
	path := rulesURL + "/" + id
	f = draft()
	f["name"], f["action"] = "后台操作", ""
	m.PostJSON(rulesURL, f).AssertOK()
	replay := func() {
		t.Helper()
		if err := audit.ReplayRange(ctx, start, start.Add(5*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	m.PutJSON(path+"/enabled", map[string]bool{"enabled": false}).AssertOK()
	m.PutJSON(path, draft()).AssertOK().AssertJSONPath("data.id", id).
		AssertJSONPath("data.enabled", false).AssertJSONPath("data.result", "success")
	m.GetJSON(rulesURL+"?enabled=0").AssertOK().AssertJSONPath("total", 1)
	replay()
	c.AssertDatabaseCount("monitor_audit_events", 1).
		AssertDatabaseMissing("monitor_audit_evidence", db.Values{"rule": id})

	m.PutJSON(path+"/enabled", map[string]bool{"enabled": true}).AssertOK()
	replay()
	replay()
	c.AssertDatabaseCount("monitor_audit_rules", 5).AssertDatabaseCount("monitor_audit_events", 2).
		AssertDatabaseCount("monitor_audit_evidence", 2).
		AssertDatabaseHas("monitor_audit_events", db.Values{"trigger_count": 1, "version": 1}).
		AssertDatabaseHas("monitor_audit_evidence", db.Values{"rule": id})

	m.DeleteJSON(path).AssertOK()
	c.AssertDatabaseMissing("monitor_audit_rules", db.Values{"rule_key": id})
	if err := db.Table("admin_operation_logs").Insert(ctx, operation(start.Add(time.Minute), 200, 200)); err != nil {
		t.Fatal(err)
	}
	replay()
	c.AssertDatabaseCount("monitor_audit_events", 3).AssertDatabaseCount("monitor_audit_evidence", 3).
		AssertDatabaseHas("monitor_audit_evidence", db.Values{"rule": id})
}

func TestSavingUnchangedRulesKeepsTheWholeWindow(t *testing.T) {
	c := auditClient(t)
	start := c.Now().UTC().Truncate(5 * time.Minute)
	c.TravelTo(start)
	m := manager(t, c)
	ctx := c.Context()
	for i := 1; i <= 5; i++ {
		at := start.Add(time.Duration(i) * 30 * time.Second)
		if err := db.Table("admin_operation_logs").Insert(ctx, operation(at, 403, 403)); err != nil {
			t.Fatal(err)
		}
		if err := db.Table("admin_login_logs").Insert(ctx, db.Values{
			"admin_id": 1, "account": "a", "ip": "192.0.2.1", "status": enums.LoginFailed, "login_at": at,
		}); err != nil {
			t.Fatal(err)
		}
	}
	c.TravelTo(start.Add(135 * time.Second))
	for _, key := range []string{"brute_force", "access_denied"} {
		path := rulesURL + "/" + key
		f := m.GetJSON(path).AssertOK().JSON[struct {
			Data map[string]any `json:"data"`
		}]().Data
		m.PutJSON(path, f).AssertOK().AssertJSONPath("data.id", key)
	}
	if err := audit.ReplayRange(ctx, start, start.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_rules", 3).AssertDatabaseCount("monitor_audit_events", 2).
		AssertDatabaseHas("monitor_audit_events", db.Values{"type": "access_denied", "trigger_count": 5}).
		AssertDatabaseHas("monitor_audit_events", db.Values{"type": "brute_force", "trigger_count": 5})
}

func TestPreviewOnlyCountsLogsInsideRequestedRange(t *testing.T) {
	c := auditClient(t)
	start := c.Now().UTC().Truncate(time.Hour).Add(7 * time.Minute)
	c.TravelTo(start.Add(time.Hour))
	m := manager(t, c)
	if err := db.Table("admin_operation_logs").Insert(c.Context(),
		operation(start.Add(-time.Second), 200, 200), operation(start, 200, 200)); err != nil {
		t.Fatal(err)
	}
	f := draft()
	f["group_by"], f["threshold"], f["window_minutes"] = "admin_ip", 2, 15
	m.PostJSON("/admin/monitor/audit-rule-previews?hours=1", f).AssertOK().
		AssertJSONPath("data.matched", 1).AssertJSONPath("data.events", 0)
}

func TestReplayUsesCurrentLoginThresholdAcrossRuleEdit(t *testing.T) {
	c := auditClient(t)
	start := c.Now().UTC().Truncate(5 * time.Minute)
	c.TravelTo(start)
	m := manager(t, c)
	c.Travel(500 * time.Millisecond)
	m.PutJSON(rulesURL+"/brute_force", map[string]any{
		"type": "brute_force", "name": "频繁登录失败", "level": "high", "window_minutes": 5, "threshold": 2,
	}).AssertOK()

	ctx := c.Context()
	for _, offset := range []time.Duration{100 * time.Millisecond, 800 * time.Millisecond} {
		if err := db.Table("admin_login_logs").Insert(ctx, db.Values{
			"admin_id": 1, "account": "manager", "ip": "192.0.2.1",
			"status": enums.LoginFailed, "login_at": start.Add(offset),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := audit.ReplayRange(ctx, start, start.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_rules", 3).AssertDatabaseCount("monitor_audit_events", 1).
		AssertDatabaseHas("monitor_audit_events", db.Values{"type": "brute_force", "trigger_count": 2})
}

func TestOperationRuleActionChangeStartsNewEvent(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	ctx := c.Context()
	start := c.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
	f := draft()
	f["name"], f["group_by"], f["threshold"], f["window_minutes"] = "编辑角色", "admin_ip", 2, 15
	rule := m.PostJSON(rulesURL, f).AssertOK().JSON[struct {
		Data models.AuditRule `json:"data"`
	}]().Data

	edit := operation(start, 200, 200)
	remove := operation(start.Add(7*time.Minute), 200, 200)
	remove["action"] = "permission.roles.destroy"
	if err := db.Table("admin_operation_logs").Insert(ctx, edit, edit, remove, remove); err != nil {
		t.Fatal(err)
	}
	if err := audit.ReplayRange(ctx, start, start.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}

	f["name"], f["action"] = "删除角色", "permission.roles.destroy"
	m.PutJSON(rulesURL+"/"+rule.RuleKey, f).AssertOK().AssertJSONPath("code", 200)
	if err := audit.ReplayRange(ctx, start.Add(5*time.Minute), start.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("monitor_audit_events", db.Values{"title": "编辑角色", "trigger_count": 2}).
		AssertDatabaseHas("monitor_audit_events", db.Values{"title": "删除角色", "trigger_count": 2}).
		AssertDatabaseCount("monitor_audit_evidence", 4)
}

func TestThresholdAcrossScanAndPageBoundaries(t *testing.T) {
	c := auditClient(t)
	start := c.Now().UTC().Truncate(time.Hour)
	c.TravelTo(start)
	m := manager(t, c)
	f := draft()
	f["group_by"], f["threshold"], f["window_minutes"] = "admin_ip", 2, 15
	m.PostJSON(rulesURL, f).AssertOK()
	logs := []db.Values{operation(start, 200, 200)}
	for range 499 {
		logs = append(logs, operation(start, 200, 422))
	}
	logs = append(logs, operation(start.Add(11*time.Minute), 200, 200))
	if err := db.Table("admin_operation_logs").Insert(c.Context(), logs...); err != nil {
		t.Fatal(err)
	}
	if err := audit.ReplayRange(c.Context(), start, start.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 0)
	if err := audit.ReplayRange(c.Context(), start.Add(10*time.Minute), start.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 1).AssertDatabaseHas("monitor_audit_events", db.Values{"trigger_count": 2, "version": 2}).
		AssertDatabaseCount("monitor_audit_evidence", 2)
}

func TestBuiltinRules(t *testing.T) {
	c := auditClient(t)
	at := c.Now().UTC().Truncate(time.Hour)
	var denied, logins []db.Values
	for i := range 10 {
		logins = append(logins, db.Values{"admin_id": 1, "account": "a", "ip": "192.0.2.1", "status": enums.LoginFailed, "login_at": at})
		if i < 5 {
			denied = append(denied, operation(at, 403, 403))
		}
	}
	for i, ip := range []string{"192.0.2.2", "192.0.2.3", "192.0.2.2"} {
		logins = append(logins, db.Values{"admin_id": 1, "account": "a", "ip": ip, "status": enums.LoginSucceeded, "login_at": at.Add(time.Duration(i) * time.Second)})
	}
	if err := db.Table("admin_login_logs").Insert(c.Context(), logins...); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("admin_operation_logs").Insert(c.Context(), denied...); err != nil {
		t.Fatal(err)
	}
	if err := audit.ReplayRange(c.Context(), at, at.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 3).
		AssertDatabaseHas("monitor_audit_events", db.Values{"type": "access_denied", "trigger_count": 5, "first_at": at}).
		AssertDatabaseHas("monitor_audit_events", db.Values{"type": "brute_force", "level": "critical", "trigger_count": 10, "first_at": at}).
		AssertDatabaseHas("monitor_audit_events", db.Values{"type": "new_ip", "ip": "192.0.2.3"})
}

func TestAuditTypesForSearchAndPreview(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	const previewURL = "/admin/monitor/audit-rule-previews?hours=1"
	for _, kind := range []string{"brute_force", "new_ip", "access_denied", "operation"} {
		m.GetJSON(eventsURL + "?type=" + kind).AssertOK()
		f := draft()
		if kind != "operation" {
			f = m.GetJSON(rulesURL + "/" + kind).AssertOK().JSON[struct {
				Data map[string]any `json:"data"`
			}]().Data
		}
		m.PostJSON(previewURL, f).AssertOK()
	}
	f := draft()
	f["type"] = "invalid"
	m.PostJSON(previewURL, f).AssertUnprocessable()
	m.GetJSON(eventsURL + "?type=invalid").AssertUnprocessable()
	m.GetJSON(eventsURL + "?scope=open&status=resolved").AssertUnprocessable()
}

func TestRuleCanBeDisabledButNeedsValidSettingsToResume(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	const path = rulesURL + "/brute_force"
	current := db.Table("monitor_audit_rules").WhereEq("rule_key", "brute_force")
	if _, err := current.Update(c.Context(), db.Values{"level": "unknown", "window_minutes": 7}); err != nil {
		t.Fatal(err)
	}
	m.PutJSON(path+"/enabled", map[string]bool{"enabled": false}).AssertOK().AssertJSONPath("data.enabled", false)
	enable := map[string]bool{"enabled": true}
	m.PutJSON(path+"/enabled", enable).AssertUnprocessable().AssertJSONPath("msg", "规则风险等级无效")
	if _, err := current.Update(c.Context(), db.Values{"level": "high"}); err != nil {
		t.Fatal(err)
	}
	m.PutJSON(path+"/enabled", enable).AssertUnprocessable().AssertJSONPath("msg", "请选择统计周期并填写正整数次数")
	c.AssertDatabaseCount("monitor_audit_rules", 3)
	m.PutJSON(path, map[string]any{
		"type": "brute_force", "name": "频繁登录失败", "level": "high", "window_minutes": 5, "threshold": 5,
	}).AssertOK().AssertJSONPath("data.enabled", false)
	m.PutJSON(path+"/enabled", enable).AssertOK().AssertJSONPath("data.enabled", true)
}

func TestInvalidStoredRulePausesScanUntilRepaired(t *testing.T) {
	c := auditClient(t)
	ctx := c.Context()
	start := c.Now().UTC().Truncate(time.Hour).Add(time.Hour)
	c.TravelTo(start)
	m := manager(t, c)
	f := draft()
	f["group_by"], f["threshold"], f["window_minutes"] = "admin_ip", 2, 5
	id := m.PostJSON(rulesURL, f).AssertOK().JSON[struct {
		Data models.AuditRule `json:"data"`
	}]().Data.RuleKey

	if err := audit.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	c.Travel(15 * time.Minute)
	if err := db.Table("admin_operation_logs").Insert(ctx,
		operation(start, 200, 200), operation(start.Add(time.Minute), 200, 200)); err != nil {
		t.Fatal(err)
	}
	rule := db.Table("monitor_audit_rules").WhereEq("rule_key", id)
	for field, invalid := range map[string]any{
		"type": "unknown", "level": "unknown", "result": "unknown", "group_by": "unknown",
		"threshold": 0, "window_minutes": 7,
	} {
		if _, err := rule.Update(ctx, db.Values{field: invalid}); err != nil {
			t.Fatal(err)
		}
		if err := audit.Scan(ctx); err == nil || !strings.Contains(err.Error(), id) {
			t.Fatalf("invalid %s: expected an error identifying rule %q, got %v", field, id, err)
		}
		c.AssertDatabaseHas("monitor_audit_cursors", db.Values{"stream": "logs", "processed_until": start}).
			AssertDatabaseCount("monitor_audit_events", 0).AssertDatabaseCount("monitor_audit_evidence", 0)
		if _, err := rule.Update(ctx, db.Values{field: f[field]}); err != nil {
			t.Fatal(err)
		}
	}
	if err := audit.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("monitor_audit_cursors", db.Values{"stream": "logs", "processed_until": start.Add(15 * time.Minute)}).
		AssertDatabaseCount("monitor_audit_events", 1).AssertDatabaseCount("monitor_audit_evidence", 2)
}

func TestInvalidStoredRuleContextStaysInternal(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	ctx := c.Context()
	if _, err := db.Table("monitor_audit_rules").WhereEq("rule_key", "brute_force").
		Update(ctx, db.Values{"window_minutes": 7}); err != nil {
		t.Fatal(err)
	}
	err := audit.Scan(ctx)
	if err == nil || !strings.Contains(err.Error(), "replay audit logs") ||
		!strings.Contains(err.Error(), `invalid audit rule "brute_force"`) {
		t.Fatalf("expected scan range and rule key in error, got %v", err)
	}
	m.PostJSON("/admin/monitor/audit-analyses", map[string]any{}).AssertStatus(500).
		AssertJSONPath("code", 500).AssertJSONPath("data", nil).
		AssertDontSee("brute_force").AssertDontSee("window_minutes").AssertDontSee("replay audit logs")
}
