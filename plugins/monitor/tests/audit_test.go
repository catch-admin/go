package monitor_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"

	admin "plugins/admin/enums"
	"plugins/admin/tests/admintest"
	"plugins/monitor/enums"
	"plugins/monitor/internal/audit"
	"plugins/monitor/internal/ipmask"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

const eventsURL = "/admin/monitor/audit-events"

func TestIPMasks(t *testing.T) {
	for _, tc := range []struct{ ip, audit, session string }{
		{"192.0.2.1", "192.0.2.*", "192.0.2.*"},
		{"::ffff:192.0.2.1", "192.0.2.*", "192.0.2.*"},
		{"2001:db8:1234:5678::1", "2001:db8:1234::/48", "2001:db8:1234:5678::/64"},
		{"invalid", "***", ""},
	} {
		if a, s := ipmask.Audit(tc.ip), ipmask.Session(tc.ip); a != tc.audit || s != tc.session {
			t.Errorf("mask %q: audit %q, session %q, want %q and %q", tc.ip, a, s, tc.audit, tc.session)
		}
	}
}

func TestAuditSummaryAndOverviewUseOpenEvents(t *testing.T) {
	c := auditClient(t)
	c.TravelTo(time.Date(2026, 12, 14, 16, 30, 0, 0, time.UTC))
	m := manager(t, c)
	now := c.Now().UTC()
	events := []models.AuditEvent{
		{Title: "Ops_100%", Status: enums.AuditPending, Level: enums.AuditHigh, Score: 80, FirstAt: now},
		{Title: "OpsX100%", Status: enums.AuditAcknowledged, Level: enums.AuditCritical, Score: 95, FirstAt: now.Add(-time.Hour)},
		{Title: "Ops_100%", Status: enums.AuditResolved, Level: enums.AuditCritical, Score: 95, FirstAt: now},
		{Status: enums.AuditIgnored, Level: enums.AuditHigh, Score: 80, FirstAt: now},
	}
	for i := range events {
		e := &events[i]
		e.EventNo, e.Type, e.LastAt = "SE"+strconv.Itoa(i), enums.AuditBruteForce, now
		e.Username, e.IP, e.AdminID = new("manager"), new("2001:db8:1234:5678::1"), new(int64(1))
		if err := model.Create(c.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	m.GetJSON(eventsURL+"/summary").AssertOK().
		AssertJSONPath("data.open", 2).AssertJSONPath("data.critical_open", 1).
		AssertJSONPath("data.highest_level", "critical").AssertJSONPath("data.new_today", 3).
		AssertJSONPath("data.distribution", map[string]int{"low": 0, "medium": 0, "high": 1, "critical": 1}).
		AssertJSONCount("data.recent", 4).AssertJSONPath("data.recent.0.username", "m***").
		AssertJSONPath("data.recent.0.ip", "2001:db8:1234::/48").AssertJSONPath("data.recent.0.admin_id", nil)
	m.GetJSON(eventsURL).AssertOK().AssertJSONPath("data.0.ip", "2001:db8:1234::/48")
	m.GetJSON(eventsURL+"?scope=open").AssertOK().AssertJSONPath("total", 2)
	m.GetJSON(eventsURL+"?scope=open&keyword=ops_100%25").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.event_no", events[0].EventNo)
	m.GetJSON(eventsURL+"?scope=open&status=pending&level=high&type=brute_force").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.event_no", events[0].EventNo)
	m.GetJSON(eventsURL+"/"+events[0].EventNo).AssertOK().
		AssertJSONPath("data.evidence", []any{}).AssertJSONPath("data.related_logs", []any{}).
		AssertJSONPath("data.actions", []any{}).AssertJSONCount("data.allowed_actions", 3)
	m.GetJSON("/admin/monitor/overview").AssertOK().
		AssertJSONPath("data.history_minutes", 60).
		AssertJSONPath("data.security.open", 2).AssertJSONPath("data.security.critical_open", 1).
		AssertJSONPath("data.security.highest_level", "critical").AssertJSONMissingPath("data.security.distribution")
}

func TestAuditDayAndFiltersUseConfiguredTimezone(t *testing.T) {
	const zone = "America/New_York"
	for _, tc := range []struct {
		start time.Time
		hours int
	}{
		{time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC), 23},
		{time.Date(2026, 11, 1, 4, 0, 0, 0, time.UTC), 25},
	} {
		t.Run(tc.start.Format(time.DateOnly), func(t *testing.T) {
			c := auditClientIn(t, zone)
			end := tc.start.Add(time.Duration(tc.hours) * time.Hour)
			c.TravelTo(end.Add(-time.Second))
			m := manager(t, c)
			m.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.timezone", zone)
			m.GetJSON("/admin/monitor/overview").AssertOK().AssertJSONPath("data.timezone", zone).
				AssertJSONPath("data.login.days.6.date", tc.start.Format(time.DateOnly))
			for i, at := range []time.Time{tc.start.Add(-time.Second), tc.start, end.Add(-time.Second), end} {
				event := models.AuditEvent{
					EventNo: "SE" + strconv.Itoa(i), Type: enums.AuditBruteForce, Level: enums.AuditHigh,
					Status: enums.AuditPending, Score: 80, FirstAt: at, LastAt: at,
				}
				if err := model.Create(c.Context(), &event); err != nil {
					t.Fatal(err)
				}
			}
			m.GetJSON(eventsURL+"/summary").AssertOK().AssertJSONPath("data.new_today", 2)
			from, to := tc.start.Format(time.DateOnly)+"T00:00", end.Format(time.DateOnly)+"T00:00"
			m.GetJSON(eventsURL+"?from="+from+"&to="+to).AssertOK().AssertJSONCount("data", 2).
				AssertJSONPath("data.0.event_no", "SE2").AssertJSONPath("data.1.event_no", "SE1")
			m.GetJSON(eventsURL+"?from="+tc.start.Format(time.RFC3339)+"&to="+end.Format(time.RFC3339)).
				AssertOK().AssertJSONCount("data", 2)
			m.GetJSON(eventsURL + "?from=2026-03-08T02:30").AssertUnprocessable()
		})
	}
}

func TestOverviewKeepsOtherModulesWhenAuditFails(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	now := c.Now().UTC()
	event := models.AuditEvent{
		EventNo: "SE1", Type: enums.AuditBruteForce, Level: "invalid",
		Status: enums.AuditPending, FirstAt: now, LastAt: now,
	}
	if err := model.Create(c.Context(), &event); err != nil {
		t.Fatal(err)
	}
	m.GetJSON("/admin/monitor/overview").AssertOK().
		AssertReported(monitorerr.InvalidAuditLevel).
		AssertJSONPath("data.unavailable", []string{"security"}).
		AssertJSONMissingPath("data.security").
		AssertJSONPath("data.sessions.total", 1).
		AssertJSONPath("data.cache.status", "local").
		AssertJSONPath("data.runtime.active_plugins", 3).
		AssertJSONCount("data.login.days", 7)
}

func TestAuditHistoryCursorOnlyWhenAnotherPageExists(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	ctx := c.Context()
	event := models.AuditEvent{
		EventNo: "SE-page", Type: enums.AuditBruteForce, Status: enums.AuditPending,
		Level: enums.AuditHigh, Score: 80, FirstAt: c.Now(), LastAt: c.Now(),
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	path := eventsURL + "/" + event.EventNo
	const size = api.DefaultPageSize
	ids := make([]int64, size+1)
	for i := range ids {
		row := models.AuditAction{
			EventID: event.ID, Action: enums.AuditAcknowledge, OperatorName: "manager",
			FromStatus: enums.AuditPending, ToStatus: enums.AuditAcknowledged, CreatedAt: c.Now(),
		}
		if err := model.Create(ctx, &row); err != nil {
			t.Fatal(err)
		}
		ids[i] = row.ID
		if i+1 == size {
			m.GetJSON(path).AssertOK().AssertJSONCount("data.actions", size).AssertJSONPath("data.next_before", nil)
		}
	}
	m.GetJSON(path).AssertOK().AssertJSONCount("data.actions", size).
		AssertJSONPath("data.actions."+strconv.Itoa(size-1)+".id", ids[1]).AssertJSONPath("data.next_before", ids[1])
	m.GetJSON(path+"?before_action_id="+strconv.FormatInt(ids[1], 10)).AssertOK().
		AssertJSONCount("data.actions", 1).AssertJSONPath("data.actions.0.id", ids[0]).AssertJSONPath("data.next_before", nil)
}

func TestAuditDetailRestrictsRelatedLogins(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	ctx := c.Context()
	permission, err := db.Table("admin_permissions").WhereEq("permission_key", "monitor.audit.show").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}
	role := m.PostJSON("/admin/roles", map[string]any{
		"code": "auditor", "name": "Auditor", "permission_ids": []int64{permission},
	}).AssertOK().JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID
	m.PostJSON("/admin/admins", map[string]any{
		"username": "auditor", "password": "auditor-password", "status": 1, "role_ids": []int64{role},
	}).AssertOK()
	reader := c.WithToken(admintest.Login(t, c, "auditor", "auditor-password"))
	now := c.Now().UTC()
	event := models.AuditEvent{
		EventNo: "SE1", Type: enums.AuditBruteForce, Status: enums.AuditPending,
		Level: enums.AuditHigh, Score: 80, FirstAt: now, LastAt: now,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("monitor_audit_events", db.Values{"id": event.ID, "description": ""})
	for i, name := range []string{"manager", "auditor"} {
		logID, err := db.Table("admin_login_logs").WhereEq("account", name).Value[int64](ctx, "id")
		if err != nil {
			t.Fatal(err)
		}
		evidence := models.AuditEvidence{
			EventID: event.ID, Source: enums.SourceLogin, SourceID: logID,
			Rule: "brute_force", Score: 80, OccurredAt: now.Add(-time.Duration(i) * time.Minute),
		}
		if i == 0 {
			evidence.Payload = new(db.NewJSON(map[string]any{"previous_ip": "192.0.2.*", "context": map[string]any{"count": 2}}))
		}
		if err := model.Create(ctx, &evidence); err != nil {
			t.Fatal(err)
		}
	}
	path := eventsURL + "/" + event.EventNo
	reader.GetJSON(path).AssertOK().AssertJSONMissingPath("data.description").AssertJSONPath("data.evidence_total", 2).
		AssertJSONPath("data.related_logs.0", "关联日志受限").AssertJSONPath("data.related_logs.1.account", "auditor")
	m.GetJSON(path).AssertOK().AssertJSONPath("data.related_logs.0.account", "manager").
		AssertJSONPath("data.evidence.0.payload.previous_ip", "192.0.2.*").AssertJSONPath("data.evidence.0.payload.context.count", 2).
		AssertJSONPath("data.evidence.1.payload", nil).AssertJSONMissingPath("data.evidence.0.source_id").
		AssertJSONPath("data.related_logs.1.account", "auditor")
}

func TestAuditSummaryRanksTopIPsByDistinctEvents(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	m := manager(t, c)
	now := c.Now().UTC()
	since := now.Add(-24 * time.Hour)
	rows := []db.Values{
		{"ip": "192.0.6.1", "event_id": 1, "score": 80, "occurred_at": since},
		{"ip": "192.0.6.1", "event_id": 1, "score": 70, "occurred_at": now},
		{"ip": "192.0.6.1", "event_id": 2, "score": 70, "occurred_at": since},
		{"ip": "192.0.5.1", "event_id": 3, "score": 95, "occurred_at": now},
		{"ip": "192.0.4.1", "event_id": 4, "score": 95, "occurred_at": since},
		{"ip": "192.0.3.1", "event_id": 5, "score": 80, "occurred_at": now},
		{"ip": "192.0.2.1", "event_id": 6, "score": 80, "occurred_at": now},
		{"ip": "192.0.1.1", "event_id": 7, "score": 80, "occurred_at": now},
		{"ip": "192.0.3.1", "event_id": 8, "score": 95, "occurred_at": since.Add(-time.Second)},
		{"ip": "192.0.3.1", "event_id": 9, "score": 69, "occurred_at": now},
		{"ip": nil, "event_id": 10, "score": 95, "occurred_at": now},
	}
	for i, row := range rows {
		row["source"], row["source_id"], row["rule"] = "login", int64(i+1), "brute_force"
	}
	if err := db.Table("monitor_audit_evidence").Insert(c.Context(), rows...); err != nil {
		t.Fatal(err)
	}

	m.GetJSON(eventsURL+"/summary").AssertOK().AssertJSONCount("data.top_ips", 5).
		AssertJSONPath("data.top_ips.0.ip", "192.0.6.*").AssertJSONPath("data.top_ips.0.events", 2).
		AssertJSONPath("data.top_ips.0.max_score", 80).AssertJSONPath("data.top_ips.0.last_at", now.Format(time.RFC3339)).
		AssertJSONPath("data.top_ips.1.ip", "192.0.5.*").AssertJSONPath("data.top_ips.2.ip", "192.0.4.*").
		AssertJSONPath("data.top_ips.3.ip", "192.0.1.*").AssertJSONPath("data.top_ips.4.ip", "192.0.2.*")
}

func TestAuditActionConflicts(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	ctx := c.Context()
	start := c.Now().UTC().Truncate(time.Hour)
	addDenied := func(n int) {
		t.Helper()
		logs := make([]db.Values, n)
		for i := range logs {
			logs[i] = operation(start, http.StatusForbidden, http.StatusForbidden)
		}
		if err := db.Table("admin_operation_logs").Insert(ctx, logs...); err != nil {
			t.Fatal(err)
		}
		if err := audit.ReplayRange(ctx, start, start.Add(5*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	addDenied(5)
	event, err := db.Table("monitor_audit_events").First[models.AuditEvent](ctx)
	if err != nil {
		t.Fatal(err)
	}
	m.GetJSON(eventsURL+"/"+event.EventNo).AssertOK().
		AssertJSONPath("data.related_logs.0.action", "permission.roles.update").
		AssertJSONPath("data.related_logs.0.http_code", http.StatusForbidden).
		AssertJSONMissingPath("data.related_logs.0.params")
	path := eventsURL + "/" + event.EventNo + "/actions"
	resolve := map[string]any{"action": "resolve", "version": event.Version, "remark": "已处理"}
	m.PostJSON(path, resolve).AssertOK().AssertJSONPath("data.status", "resolved").
		AssertJSONPath("data.version", event.Version+1).AssertHeader("Cache-Control", "no-store")
	m.PostJSON(path, resolve).AssertConflict().AssertJSONPath("code", http.StatusConflict).
		AssertJSONPath("msg", "事件已更新，请重新查看").AssertHeader("Cache-Control", "no-store")
	m.PostJSON(path, map[string]any{"action": "reopen", "version": event.Version, "remark": "旧版本"}).
		AssertConflict().AssertJSONPath("msg", "事件已更新，请重新查看")
	c.AssertDatabaseCount("monitor_audit_actions", 1)

	addDenied(1)
	m.PostJSON(path, map[string]any{"action": "reopen", "version": event.Version + 1, "remark": "重新检查"}).
		AssertConflict().AssertJSONPath("code", http.StatusConflict).
		AssertJSONPath("msg", "该组已有未关闭事件").AssertHeader("Cache-Control", "no-store")
	c.AssertDatabaseCount("monitor_audit_actions", 1)
	c.AssertDatabaseHas("monitor_audit_events", db.Values{"id": event.ID, "status": "resolved", "version": event.Version + 1})

	other, err := db.Table("monitor_audit_events").WhereEq("open_key", event.GroupKey).First[models.AuditEvent](ctx)
	if err != nil {
		t.Fatal(err)
	}
	m.PostJSON(eventsURL+"/"+other.EventNo+"/actions", map[string]any{"action": "ignore", "version": other.Version, "remark": "合并复核"}).
		AssertOK().AssertJSONPath("data.status", "ignored")
	m.PostJSON(path, map[string]any{"action": "reopen", "version": event.Version + 1, "remark": "重新检查"}).
		AssertOK().AssertJSONPath("data.status", "pending")
	c.AssertDatabaseHas("monitor_audit_events", db.Values{"id": event.ID, "open_key": event.GroupKey}).
		AssertDatabaseCount("monitor_audit_actions", 3)
}

func TestMonitorRequestErrors(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.GetJSON(eventsURL+"?from=invalid").AssertUnprocessable().AssertJSONPath("code", http.StatusUnprocessableEntity).
		AssertJSONPath("msg", "开始时间格式错误").AssertHeader("Cache-Control", "no-store")
	m.GetJSON("/admin/monitor/sessions/0").AssertNotFound().
		AssertJSONPath("code", http.StatusNotFound).AssertJSONPath("msg", "会话不存在").AssertHeader("Cache-Control", "no-store")
}

func TestAuditEscalationReopensOnceAndKeepsManualActionsSeparate(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	ctx := c.Context()
	adminID, err := db.Table("admin").WhereEq("username", "manager").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}
	start := c.Now().UTC().Truncate(time.Hour)
	replay := func() {
		t.Helper()
		if err := audit.ReplayRange(ctx, start, start.Add(5*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	addFailures := func(n int) {
		t.Helper()
		logs := make([]db.Values, n)
		for i := range logs {
			logs[i] = db.Values{
				"admin_id": adminID, "account": "manager", "ip": "192.0.2.1",
				"status": admin.LoginFailed, "login_at": start,
			}
		}
		if err := db.Table("admin_login_logs").Insert(ctx, logs...); err != nil {
			t.Fatal(err)
		}
		replay()
	}

	addFailures(5)
	event, err := db.Table("monitor_audit_events").First[models.AuditEvent](ctx)
	if err != nil {
		t.Fatal(err)
	}
	path := eventsURL + "/" + event.EventNo
	m.GetJSON(path).AssertOK().AssertJSONPath("data.allowed_actions", []string{"acknowledge", "resolve", "ignore"}).
		AssertJSONPath("data.remark_max_length", 500).
		AssertJSONPath("data.remark_required", map[string]bool{"acknowledge": false, "resolve": true, "ignore": true}).
		AssertJSONPath("data.evidence.0.source", "login").AssertJSONPath("data.score", 80).
		AssertJSONPath("data.related_logs.0.account", "manager").
		AssertJSONMissingPath("data.related_logs.0.admin_id")
	m.PostJSON(path+"/actions", map[string]any{"action": "ignore", "version": event.Version, "remark": "  "}).AssertUnprocessable()
	m.PostJSON(path+"/actions", map[string]any{"action": "acknowledge", "version": event.Version}).
		AssertOK().AssertJSONPath("data.status", "acknowledged")
	m.PostJSON(path+"/actions", map[string]any{"action": "reopen", "version": event.Version + 1, "remark": "复核"}).AssertConflict()
	addFailures(4)
	m.GetJSON(path).AssertOK().AssertJSONPath("data.status", "acknowledged").
		AssertJSONPath("data.allowed_actions", []string{"resolve", "ignore"}).
		AssertJSONMissingPath("data.remark_required.acknowledge")

	addFailures(1)
	replay()
	m.GetJSON(path).AssertOK().AssertJSONPath("data.status", "pending").AssertJSONPath("data.score", 95).
		AssertJSONPath("data.level", "critical").AssertJSONPath("data.trigger_count", 10).
		AssertJSONPath("data.actions.0.action", "reopen").AssertJSONPath("data.actions.0.operator_name", "system")
	c.AssertDatabaseCount("monitor_audit_events", 1).AssertDatabaseCount("monitor_audit_actions", 2).
		AssertDatabaseCount("monitor_audit_evidence", 10)

	reopened, err := db.Table("monitor_audit_actions").WhereEq("action", "reopen").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}
	addFailures(11)
	m.GetJSON(path+"?before_action_id="+strconv.FormatInt(reopened, 10)).AssertOK().
		AssertJSONCount("data.actions", 1).AssertJSONPath("data.actions.0.action", "acknowledge").
		AssertJSONPath("data.evidence_total", 21).AssertJSONCount("data.evidence", 20).
		AssertJSONCount("data.related_logs", 20)
}
