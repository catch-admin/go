package monitor_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin/tests/testapp"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	admin "plugins/admin/enums"
	"plugins/internal/plugintest"
	"plugins/internal/settings"
	"plugins/monitor"
	"plugins/monitor/enums"
	"plugins/monitor/internal/audit"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

const configURL = "/admin/monitor/settings"

func TestMonitorSettingsFollowPluginLifecycle(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	const enabled = "/admin/plugins/monitor/enabled"
	m.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.tabs.5.component", "/plugins/monitor/setting")
	cfg := options.Defaults()
	cfg.ActiveMinutes = 12
	m.PutJSON(configURL, cfg).AssertOK()
	m.DeleteJSON(enabled).AssertOK().AssertJSONPath("code", 200)
	m.GetJSON("/admin/settings").AssertOK().AssertJSONCount("data.tabs", 5)
	m.GetJSON(configURL).AssertNotFound()
	m.PutJSON(configURL, options.Defaults()).AssertNotFound()
	m.PutJSON(enabled, nil).AssertOK().AssertJSONPath("code", 200)
	m.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.tabs.5.name", "monitor")
	m.GetJSON(configURL).AssertOK().AssertJSONPath("data.active_minutes", 12)
}

func TestMonitorSettingsRequiredFields(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	data := m.GetJSON(configURL).AssertOK().AssertJSONCount("data", 24).JSON[struct {
		Data map[string]any `json:"data"`
	}]().Data
	delete(data, "limits")
	for name, value := range maps.Clone(data) {
		delete(data, name)
		m.PutJSON(configURL, data).AssertUnprocessable().AssertJSONCount("data", 1).AssertJSONCount("data."+name, 1)
		data[name] = value
	}
}

func TestMonitorSettings(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	c.GetJSON(configURL).AssertUnauthorized()
	m := manager(t, c)
	m.GetJSON(configURL).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("data.active_minutes", 5).AssertJSONPath("data.auto_audit", true).
		AssertJSONPath("data.event_days", 0).AssertJSONPath("data.evidence_days", 0)
	m.PutJSON(configURL, map[string]any{"sample_cache": false}).AssertUnprocessable()
	invalid := options.Defaults()
	invalid.CPUWarning = invalid.CPUCritical
	m.PutJSON(configURL, invalid).AssertUnprocessable().AssertJSONPath("data.cpu_critical.0", "CPU 严重阈值必须大于警告阈值")
	m.WithHeader("Accept-Language", "en").PutJSON(configURL, invalid).AssertUnprocessable().
		AssertJSONPath("data.cpu_critical.0", "The critical CPU threshold must exceed the warning threshold.")
	invalid = options.Defaults()
	invalid.EventDays = 7
	m.PutJSON(configURL, invalid).AssertUnprocessable().AssertJSONCount("data.event_days", 1)
	invalid = options.Defaults()
	invalid.EventDays, invalid.EvidenceDays = options.Limits().MinEventDays, options.Limits().MinEventDays+1
	m.PutJSON(configURL, invalid).AssertUnprocessable().AssertJSONCount("data.evidence_days", 1)
	invalid = options.Defaults()
	for _, value := range []string{"25:00", "3:00"} {
		invalid.PruneAt = value
		m.PutJSON(configURL, invalid).AssertUnprocessable().AssertJSONCount("data.prune_at", 1)
	}
	logs, err := settings.LogOptions(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	logs.Enabled, logs.RecordParams = false, false
	m.PutJSON("/admin/settings/operation_log", logs).AssertOK()
	cfg := options.Defaults()
	cfg.ActiveMinutes, cfg.AnalysisHours, cfg.DelayMinutes, cfg.ProbeTimeoutMS = 15, 6, 10, 500
	cfg.SampleOnline, cfg.SampleServer, cfg.SampleCache, cfg.AutoAudit = false, false, false, false
	m.PutJSON(configURL, cfg).AssertOK().AssertJSONPath("data.sample_cache", false).
		AssertJSONCount("data", 23).AssertJSONMissingPath("data.limits").
		AssertJSONPath("data.event_days", 0).AssertJSONPath("data.evidence_days", 0)
	c.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "monitor.settings.update", "plugin_id": "monitor", "params": nil, "http_code": 200})
	m.GetJSON(configURL).AssertOK().AssertJSONPath("data.active_minutes", 15).AssertJSONPath("data.analysis_hours", 6)
	c.Travel(6 * time.Minute)
	m.GetJSON("/admin/monitor/sessions?state=active").AssertOK().AssertJSONPath("total", 1)
	m.GetJSON("/admin/monitor/overview").AssertOK().
		AssertJSONPath("data.sessions.active", 1).AssertJSONPath("data.sessions.active_minutes", 15).
		AssertJSONPath("data.sessions.sampling_enabled", false).AssertJSONPath("data.server.sampling_enabled", false).
		AssertJSONPath("data.cache.sampling_enabled", false).AssertJSONPath("data.cache.delay_minutes", 10).
		AssertJSONPath("data.security.scan.status", "paused").AssertJSONPath("data.security.scan.analysis_hours", 6)
	m.GetJSON("/admin/monitor/cache").AssertOK().AssertJSONPath("data.probe_timeout_ms", 500)
	m.PostJSON("/admin/monitor/audit-analyses", map[string]any{}).AssertOK().AssertJSONPath("data.hours", 6)
	plugin := monitor.Entry().Plugin
	for _, task := range plugin.ScheduledCalls {
		if err := task.Run(c.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if err := plugin.Ticks[0].Run(c.Context()); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"monitor_audit_cursors", "monitor_server_samples", "monitor_online_samples", "monitor_cache_samples"} {
		c.AssertDatabaseCount(table, 0)
	}
}

func TestMonitorLimitsMatchValidationAndReplay(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.GetJSON(configURL).AssertOK().
		AssertJSONPath("data.limits.active_minutes.max", 1440).
		AssertJSONPath("data.limits.probe_timeout_ms.min", 100).
		AssertJSONPath("data.limits.cpu_critical.max", 100).
		AssertJSONPath("data.limits.analysis_hours.max", 168).
		AssertJSONPath("data.limits.initial_hours.max", 168).
		AssertJSONPath("data.limits.event_days.min", 0).
		AssertJSONPath("data.limits.event_days.max", 3650).
		AssertJSONPath("data.limits.min_event_days", 8)
	cfg := options.Defaults()
	cfg.InitialHours, cfg.AnalysisHours, cfg.EventDays = 168, 168, 8
	m.PutJSON(configURL, cfg).AssertOK().AssertJSONMissingPath("data.limits")
	cfg.AnalysisHours++
	m.PutJSON(configURL, cfg).AssertUnprocessable().AssertJSONCount("data.analysis_hours", 1)
	now := c.Now().UTC()
	if err := audit.ReplayRange(c.Context(), now.Add(-168*time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if err := audit.ReplayRange(c.Context(), now.Add(-168*time.Hour-time.Second), now); err != monitorerr.InvalidReplayInterval {
		t.Fatalf("overlong replay: %v", err)
	}
}

func TestMonitorConfiguredScanAndPrune(t *testing.T) {
	c := auditClientIn(t, "UTC")
	c.TravelTo(time.Date(2026, 12, 14, 16, 30, 0, 0, time.UTC))
	m := manager(t, c)
	cfg := options.Defaults()
	cfg.InitialHours, cfg.BacklogMinutes = 1, 60
	cfg.PruneAt, cfg.RetentionDays = "16:31", 2
	m.PutJSON(configURL, cfg).AssertOK()
	ctx := c.Context()
	now := c.Now().UTC()
	if err := audit.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	cursor, err := models.CurrentAuditCursor(ctx)
	if err != nil || !cursor.ProcessedUntil.Equal(now) {
		t.Fatalf("initial scan: %+v %v", cursor, err)
	}
	m.GetJSON(eventsURL+"/summary").AssertOK().AssertJSONPath("data.scan.backlog", false)
	for _, days := range []int{1, 3} {
		if err := model.Create(ctx, &models.OnlinePoint{SampledAt: now.AddDate(0, 0, -days)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, task := range monitor.Entry().Plugin.ScheduledCalls {
		if task.Name != "history.prune" {
			continue
		}
		if err := task.Run(ctx); err != nil {
			t.Fatal(err)
		}
		c.AssertDatabaseCount("monitor_online_samples", 2)
		c.Travel(time.Minute)
		if err := task.Run(c.Context()); err != nil {
			t.Fatal(err)
		}
	}
	c.AssertDatabaseCount("monitor_online_samples", 1)
}

func TestScanLimitsEachRunAndResumes(t *testing.T) {
	c := auditClient(t)
	boundary := c.Now().UTC().Truncate(models.AuditWindow)
	c.TravelTo(boundary.Add(time.Minute))
	m := manager(t, c)
	cfg := options.Defaults()
	cfg.InitialHours = 26
	m.PutJSON(configURL, cfg).AssertOK()
	if err := audit.Scan(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("monitor_audit_cursors", db.Values{"stream": "logs", "processed_until": boundary.Add(-time.Hour)})
	m.GetJSON(eventsURL+"/summary").AssertOK().AssertJSONPath("data.scan.backlog", true)
	if err := audit.Scan(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("monitor_audit_cursors", db.Values{"stream": "logs", "processed_until": boundary})
	m.GetJSON(eventsURL+"/summary").AssertOK().AssertJSONPath("data.scan.backlog", false)
}

func TestScanStopsBetweenBatches(t *testing.T) {
	for _, mode := range []string{"budget", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			opts := plugintest.Options(monitor.Entry())
			var afterAdvance func()
			opts.QueryListener = func(_ context.Context, q db.ExecutedQuery) {
				sql := strings.ToLower(q.SQL)
				if afterAdvance != nil && strings.HasPrefix(sql, "update ") && strings.Contains(sql, "monitor_audit_cursors") {
					afterAdvance()
					afterAdvance = nil
				}
			}
			c := testapp.New(t, opts)
			boundary := c.Now().UTC().Truncate(models.AuditWindow)
			c.TravelTo(boundary)
			ctx, cancel := context.WithCancel(c.Context())
			defer cancel()
			var want error
			if mode == "budget" {
				afterAdvance = func() { c.Travel(30 * time.Second) }
			} else {
				afterAdvance = cancel
				want = context.Canceled
			}
			if err := audit.Scan(ctx); !errors.Is(err, want) {
				t.Fatalf("scan error = %v, want %v", err, want)
			}
			c.AssertDatabaseHas("monitor_audit_cursors", db.Values{"stream": "logs", "processed_until": boundary.Add(-24*time.Hour + 15*time.Minute)})
			if err := audit.Scan(c.Context()); err != nil {
				t.Fatal(err)
			}
			c.AssertDatabaseHas("monitor_audit_cursors", db.Values{"stream": "logs", "processed_until": boundary})
		})
	}
}

func TestScanRevisitsThePreviousWindowForLateLogs(t *testing.T) {
	c := auditClient(t)
	boundary := time.Date(2026, 12, 14, 16, 30, 0, 0, time.UTC)
	c.TravelTo(boundary.Add(2 * time.Minute))
	ctx := c.Context()
	if _, err := models.InitialAuditCursor(ctx, boundary.Add(-5*time.Minute), boundary); err != nil {
		t.Fatal(err)
	}
	if err := audit.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	cursor, err := models.CurrentAuditCursor(ctx)
	if err != nil || !cursor.ProcessedUntil.Equal(boundary) {
		t.Fatalf("unaligned scan cursor: %+v %v", cursor, err)
	}
	logs := make([]db.Values, 5)
	for i := range logs {
		logs[i] = db.Values{"account": "late", "ip": "192.0.2.10", "status": admin.LoginFailed, "login_at": boundary.Add(-5 * time.Minute)}
	}
	if err := db.Table("admin_login_logs").Insert(ctx, logs...); err != nil {
		t.Fatal(err)
	}
	if err := audit.Scan(ctx); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 1)
	c.Travel(5 * time.Minute)
	if err := audit.Scan(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 1).AssertDatabaseCount("monitor_audit_evidence", 5)
}

func TestProtectAuditLogsWhilePaused(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	cfg := options.Defaults()
	cfg.AutoAudit = false
	manager(t, c).PutJSON(configURL, cfg).AssertOK()
	now := c.Now().UTC()
	ctx := c.Context()
	pending := now.AddDate(0, 0, -10)
	if _, err := models.InitialAuditCursor(ctx, pending, now); err != nil {
		t.Fatal(err)
	}
	limits := settings.PruningLogs{LoginBefore: now.AddDate(0, 0, -1), OperationBefore: now.AddDate(0, 0, -1)}
	if err := event.Dispatch(ctx, &limits); err != nil {
		t.Fatal(err)
	}
	if limits.LoginBefore.After(pending.AddDate(0, 0, -30)) || limits.OperationBefore.After(pending.Add(-5*time.Minute)) {
		t.Fatalf("audit window was not protected: %+v", limits)
	}
	limits = settings.PruningLogs{}
	if err := event.Dispatch(ctx, &limits); err != nil || limits != (settings.PruningLogs{}) {
		t.Fatalf("disabled log retention changed: %+v %v", limits, err)
	}
}

func TestDisabledMonitorDoesNotExtendLogRetention(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	c.Command("catch:plugin:disable monitor").AssertSuccessful()
	requested := settings.PruningLogs{LoginBefore: c.Now(), OperationBefore: c.Now()}
	limits := requested
	if err := event.Dispatch(c.Context(), &limits); err != nil || limits != requested {
		t.Fatalf("disabled monitor changed log retention: %+v %v", limits, err)
	}

	c.Command("catch:plugin:enable monitor").AssertSuccessful()
	if err := event.Dispatch(c.Context(), &limits); err != nil || !limits.LoginBefore.Before(requested.LoginBefore) || !limits.OperationBefore.Before(requested.OperationBefore) {
		t.Fatalf("re-enabled monitor did not protect source logs: %+v %v", limits, err)
	}
}

func TestPruneClosedAudits(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	ctx := c.Context()
	now := c.Now().UTC()
	for _, status := range enums.AuditStatuses() {
		e := models.AuditEvent{EventNo: string(status), Type: enums.AuditBruteForce, Level: enums.AuditHigh, Status: status, FirstAt: now, LastAt: now}
		if err := model.Create(ctx, &e); err != nil {
			t.Fatal(err)
		}
		if err := model.Create(ctx, &models.AuditEvidence{EventID: e.ID, Source: enums.SourceLogin, SourceID: e.ID, Rule: "brute_force", IP: new("192.0.2.*"), OccurredAt: now, Payload: new(db.NewJSON(map[string]any{"scope": "example"}))}); err != nil {
			t.Fatal(err)
		}
		if err := model.Create(ctx, &models.AuditAction{EventID: e.ID, Action: enums.AuditAcknowledge, CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	cfg := options.Defaults()
	c.Travel(10 * 24 * time.Hour)
	if err := models.PruneClosedAudits(c.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 4)
	cfg.EvidenceDays = 3
	if err := models.PruneClosedAudits(c.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_evidence", 4)
	count, err := db.Table("monitor_audit_evidence").WhereNull("ip").WhereNull("payload").Count(ctx)
	if err != nil || count != 2 {
		t.Fatalf("unexpected redacted evidence: %d, %v", count, err)
	}
	cfg.EventDays = 8
	if _, err := models.InitialAuditCursor(ctx, now.Add(-time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if err := models.PruneClosedAudits(c.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_events", 4)
	cursor, err := models.InitialAuditCursor(ctx, now, c.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := cursor.Advance(ctx, c.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := models.PruneClosedAudits(c.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_audit_cursors", 1)
	for _, table := range []string{"monitor_audit_events", "monitor_audit_evidence", "monitor_audit_actions"} {
		c.AssertDatabaseCount(table, 2)
	}
	for _, status := range enums.OpenAuditStatuses() {
		c.AssertDatabaseHas("monitor_audit_events", db.Values{"status": status})
	}
}

func TestAuditCursorRejectsStaleProgress(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	ctx := c.Context()
	now := c.Now().UTC()
	start := now.Add(-time.Hour)
	cursor, err := models.InitialAuditCursor(ctx, start, now)
	if err != nil {
		t.Fatal(err)
	}
	stale, err := models.InitialAuditCursor(ctx, now, now)
	if err != nil || !stale.ProcessedUntil.Equal(start) {
		t.Fatalf("initial progress changed: %+v, %v", stale, err)
	}
	if err := cursor.Advance(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err := stale.Advance(ctx, now.Add(time.Minute)); !errors.Is(err, monitorerr.CursorChanged) {
		t.Fatalf("stale progress should conflict, got %v", err)
	}
	current, err := models.CurrentAuditCursor(ctx)
	if err != nil || !current.ProcessedUntil.Equal(now) {
		t.Fatalf("unexpected progress: %+v, %v", current, err)
	}
}

func TestMonitorCountsMultipleDevicesOnce(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	m := manager(t, c)
	ctx := c.Context()
	id, err := db.Table("admin").InsertGetID(ctx, db.Values{"username": "multiple", "password": "hash"})
	if err != nil {
		t.Fatal(err)
	}
	for _, session := range []struct {
		ip            string
		login, expiry time.Duration
	}{
		{"192.0.2.2", -5 * time.Minute, time.Hour},
		{"192.0.2.3", -4 * time.Minute, time.Hour},
		{"192.0.2.4", 0, time.Minute},
	} {
		if err := db.Table("admin_sessions").Insert(ctx, db.Values{
			"admin_id": id, "token_hash": session.ip, "token_expires_at": c.Now().Add(session.expiry),
			"login_at": c.Now().Add(session.login), "login_ip": session.ip,
		}); err != nil {
			t.Fatal(err)
		}
	}
	m.GetJSON("/admin/monitor/sessions/summary").AssertOK().AssertJSONPath("data.total", 2)
	m.GetJSON("/admin/monitor/sessions?keyword=192.0.2.4").AssertOK().AssertJSONPath("total", 1)
	c.Travel(2 * time.Minute)
	m.GetJSON("/admin/monitor/sessions/summary").AssertOK().AssertJSONPath("data.total", 2).AssertJSONPath("data.idle", 1)
	m.GetJSON("/admin/monitor/sessions?keyword=192.0.2.3").AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.username", "multiple")
	c.Travel(time.Hour)
	m.GetJSON("/admin/monitor/sessions/summary").AssertOK().AssertJSONPath("data.total", 1)
}

func TestMonitorSettingsFollowActionGrants(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.GetJSON("/admin/menus").AssertOK().AssertJSONCount("data.menus", 3).
		AssertDontSee("permission.upload.file").AssertDontSee("permission.upload.image").
		AssertDontSee("permission.dicts.options").AssertDontSee("permission.excel-tasks.download")
	page := plugintest.RowID(t, c, db.Table("admin_permissions").WhereEq("name", "SystemSetting"))
	for _, key := range []string{"monitor.settings.show", "monitor.settings.update"} {
		c.AssertDatabaseHas("admin_permissions", db.Values{"parent_id": page, "plugin_id": "monitor", "permission_key": key})
	}
	reader := plugintest.Member(t, c)
	reader.GetJSON(configURL).AssertForbidden()
	reader.PutJSON(configURL, options.Defaults()).AssertForbidden()
	read := plugintest.RowID(t, c, db.Table("admin_permissions").WhereEq("permission_key", "monitor.settings.show"))
	write := plugintest.RowID(t, c, db.Table("admin_permissions").WhereEq("permission_key", "monitor.settings.update"))
	role := plugintest.GrantMemberPermissions(t, m, read)
	reader.GetJSON(configURL).AssertOK()
	reader.PutJSON(configURL, options.Defaults()).AssertForbidden()
	m.PutJSON(fmt.Sprintf("/admin/roles/%d", role), map[string]any{
		"name": "Reader", "code": "reader", "permission_ids": []int64{write},
	}).AssertOK()
	reader.GetJSON(configURL).AssertForbidden()
	reader.PutJSON(configURL, options.Defaults()).AssertOK()
}
