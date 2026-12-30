package monitor_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	admin "plugins/admin/models"
	"plugins/monitor/internal/audit"
	"plugins/monitor/models"
)

func TestMonitorOverviewStatuses(t *testing.T) {
	c := auditClient(t)
	m := manager(t, c)
	m.GetJSON("/admin/monitor/server").AssertOK().AssertJSONPath("data.identifiers_visible", true).
		AssertJSONCount("data.history", 0)
	m.GetJSON("/admin/monitor/cache").AssertOK().AssertJSONPath("data.status", "local").
		AssertJSONCount("data.history", 0).AssertJSONMissingPath("data.namespaces")
	m.GetJSON("/admin/monitor/sessions/summary").AssertOK().
		AssertJSONPath("data.total", 1).AssertJSONPath("data.enabled_users", 1).
		AssertJSONMissingPath("data.users").AssertJSONPath("data.idle_rate", 0).
		AssertJSONCount("data.history", 0).AssertJSONMissingPath("data.recent")
	m.GetJSON("/admin/monitor/overview").AssertOK().
		AssertJSONCount("data.unavailable", 0).
		AssertJSONMissingPath("data.online_total").
		AssertJSONPath("data.sessions.total", 1).AssertJSONPath("data.sessions.enabled_users", 1).
		AssertJSONMissingPath("data.sessions.users").AssertJSONCount("data.sessions.history", 0).
		AssertJSONPath("data.sessions.recent.0.username", "manager").
		AssertJSONPath("data.runtime.active_plugins", 3).
		AssertJSONPath("data.login.recent.0.account", "m***").
		AssertJSONPath("data.login.recent.0.success", true).
		AssertJSONPath("data.security.open", 0).AssertJSONPath("data.security.highest_level", nil).
		AssertJSONPath("data.cache.status", "local").AssertJSONPath("data.cache.db", nil).
		AssertJSONMissingPath("data.cache.prefix").AssertJSONCount("data.cache.history", 0).
		AssertJSONCount("data.server.history", 0).AssertJSONMissingPath("data.server.system").
		AssertJSONMissingPath("data.server.identifiers_visible").AssertJSONMissingPath("data.server.process.pid").
		AssertJSONPathWhere("data.server.health.status", func(status string) bool {
			return slices.Contains([]string{"healthy", "warning", "critical", "unknown"}, status)
		}).
		AssertJSONPath("data.security.scan.status", "pending").
		AssertJSONPath("data.security.scan.lag_seconds", nil).
		AssertJSONPath("data.security.scan.backlog", false)

	if err := audit.Scan(c.Context()); err != nil {
		t.Fatal(err)
	}
	m.GetJSON(eventsURL+"/summary").AssertOK().
		AssertJSONPath("data.open", 0).AssertJSONPath("data.recent", []any{}).AssertJSONPath("data.top_ips", []any{}).
		AssertJSONPath("data.scan.status", "ok").AssertJSONPath("data.scan.backlog", false).
		AssertJSONPath("data.distribution", map[string]int{"low": 0, "medium": 0, "high": 0, "critical": 0})
}

func TestLoginTrendScopesRecentLoginsAcrossShanghaiMidnight(t *testing.T) {
	ctx := auditClient(t).Context()
	now := time.Date(2026, 12, 14, 16, 0, 0, 0, time.UTC)
	if err := db.Table("admin_login_logs").Insert(ctx,
		db.Values{"admin_id": 1, "account": "a", "ip": "192.0.2.1", "status": enums.LoginSucceeded, "login_at": now},
		db.Values{"admin_id": 1, "account": "a", "ip": "192.0.2.1", "status": enums.LoginFailed, "login_at": now.Add(-time.Second)},
		db.Values{"admin_id": 1, "account": "a", "ip": "192.0.2.1", "status": enums.LoginSucceeded, "login_at": now.AddDate(0, 0, -7)},
		db.Values{"admin_id": 2, "account": "b", "ip": "192.0.2.2", "status": enums.LoginFailed, "login_at": now},
	); err != nil {
		t.Fatal(err)
	}
	days, recent, err := models.LoginTrend(ctx, admin.Admin{ID: 1}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 7 || days[6] != (models.LoginDay{Date: "2026-12-15", Success: 1}) ||
		days[5] != (models.LoginDay{Date: "2026-12-14", Failed: 1}) {
		t.Fatalf("unexpected login days: %+v", days)
	}
	if len(recent) != 3 || recent[0].Account != "a" || !recent[2].LoginAt.Equal(now.AddDate(0, 0, -7)) {
		t.Fatalf("unexpected recent logins: %+v", recent)
	}
}

func TestOnlineSampleReplacesSameMinute(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	if err := models.SampleOnline(c.Context()); err != nil {
		t.Fatal(err)
	}
	m := manager(t, c)
	if err := models.SampleOnline(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("monitor_online_samples", 1)
	m.GetJSON("/admin/monitor/sessions/summary").AssertOK().
		AssertJSONCount("data.history", 1).AssertJSONMissingPath("data.history.0.id").
		AssertJSONPath("data.history.0.total", 1).AssertJSONPath("data.history.0.active", 1).
		AssertJSONPath("data.history.0.idle", 0).AssertJSONPath("data.history.0.unknown", 0)
}

func TestOverviewAndDetailHistoryWindows(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	m := manager(t, c)
	now := c.Now().UTC().Truncate(time.Minute)
	for _, ago := range []time.Duration{24 * time.Hour, 24*time.Hour - time.Minute, time.Hour, time.Hour - time.Minute, 0, -time.Minute} {
		if err := model.Create(c.Context(), &models.OnlinePoint{SampledAt: now.Add(-ago)}); err != nil {
			t.Fatal(err)
		}
	}
	m.GetJSON("/admin/monitor/overview").AssertOK().AssertJSONCount("data.sessions.history", 2)
	m.GetJSON("/admin/monitor/sessions/summary").AssertOK().AssertJSONCount("data.history", 4)

	generatedAt := now.Add(59 * time.Second)
	c.TravelTo(generatedAt.Add(time.Second))
	rows, err := models.OnlineHistory(c.Context(), generatedAt, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || !rows[1].SampledAt.Equal(now) {
		t.Fatalf("history shifted past %s: %+v", generatedAt, rows)
	}
}

func TestSessionStateAndActivitySource(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	m := manager(t, c)
	const sessionsURL = "/admin/monitor/sessions?state="
	m.GetJSON(sessionsURL + "invalid").AssertUnprocessable()
	c.Travel(5 * time.Minute)
	m.GetJSON(sessionsURL+"active").AssertOK().AssertJSONPath("data.0.state", "active").
		AssertJSONPath("data.0.activity_source", "login")
	c.Travel(time.Second)
	m.GetJSON(sessionsURL+"idle").AssertOK().AssertJSONPath("data.0.state", "idle")

	id, err := db.Table("admin").WhereEq("username", "manager").Value[int64](c.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	logs := db.Table("admin_operation_logs")
	future := operation(c.Now().Add(time.Second), 200, 200)
	future["admin_id"] = id
	if err := logs.Insert(c.Context(), future); err != nil {
		t.Fatal(err)
	}
	const summaryURL = "/admin/monitor/sessions/summary"
	m.GetJSON(summaryURL).AssertOK().AssertJSONPath("data.idle", 1)
	m.GetJSON(sessionsURL+"active").AssertOK().AssertJSONPath("total", 0)

	// This request started before login but was logged at the observation time.
	log := operation(c.Now(), 200, 200)
	log["admin_id"] = id
	log["duration"] = (6 * time.Minute).Milliseconds()
	if err := logs.Insert(c.Context(), log); err != nil {
		t.Fatal(err)
	}
	m.GetJSON(sessionsURL+"active").AssertOK().AssertJSONPath("data.0.activity_source", "operation")
	m.GetJSON(summaryURL).AssertOK().AssertJSONPath("data.total", 1).
		AssertJSONPath("data.active", 1).AssertJSONPath("data.idle", 0)
}

func TestOnlineSessionPagination(t *testing.T) {
	c := auditClient(t).FreezeSecond()
	m := manager(t, c)
	ctx := c.Context()
	c.Travel(10 * time.Minute)
	now := c.Now().UTC()
	dept, err := db.Table("admin_departments").InsertGetID(ctx, db.Values{"name": "Ops_100%"})
	if err != nil {
		t.Fatal(err)
	}
	add := func(name string, login *time.Time, department int64) int64 {
		t.Helper()
		id, err := db.Table("admin").InsertGetID(ctx, db.Values{
			"username": name, "password": "hash", "department_id": department,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Table("admin_sessions").Insert(ctx, db.Values{
			"admin_id": id, "token_hash": name, "token_expires_at": now.Add(time.Hour),
			"login_at": login, "login_ip": "192.0.2.41",
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	older := add("operator", new(now.Add(-time.Hour)), dept)
	add("Alice", new(now.Add(-5*time.Minute)), dept)
	add("Alice2", new(now.Add(-5*time.Minute)), 0)
	add("missing", nil, 0)
	add("future", new(now.Add(time.Minute)), 0)
	for _, offset := range []time.Duration{-time.Minute, -2 * time.Minute} {
		log := operation(now.Add(offset), 200, 200)
		log["admin_id"] = older
		if err := db.Table("admin_operation_logs").Insert(ctx, log); err != nil {
			t.Fatal(err)
		}
	}

	const path = "/admin/monitor/sessions"
	m.GetJSON(path+"?size=2").AssertOK().AssertJSONPath("total", 6).AssertJSONCount("data", 2).
		AssertJSONPath("data.0.username", "operator").AssertJSONPath("data.0.activity_source", "operation").
		AssertJSONPath("data.0.ip", "192.0.2.*").AssertJSONPath("data.1.username", "Alice2").
		AssertJSONMissingPath("data.0.login_ip")
	m.GetJSON(path+"?current=2&size=2").AssertOK().AssertJSONPath("data.0.username", "Alice").
		AssertJSONPath("data.1.username", "manager").AssertJSONPath("data.1.is_current", true)
	m.GetJSON(path+"?current=3&size=2").AssertOK().AssertJSONPath("data.0.username", "future").
		AssertJSONPath("data.1.username", "missing").AssertJSONPath("data.0.last_seen_at", nil)
	m.GetJSON(path+"?state=active&size=1&current=2&keyword=ops").AssertOK().
		AssertJSONPath("total", 2).AssertJSONPath("data.0.username", "Alice").
		AssertJSONPath("data.0.department", "Ops_100%")
	m.GetJSON(path+"?state=idle").AssertOK().AssertJSONPath("total", 1)
	m.GetJSON(path+"?state=unknown").AssertOK().AssertJSONPath("total", 2)
	m.GetJSON(path+"?keyword=aLIce&size=1&current=3").AssertOK().
		AssertJSONPath("total", 2).AssertJSONCount("data", 0)
	m.GetJSON(path+"?keyword=%25").AssertOK().AssertJSONPath("total", 2)
	m.GetJSON(path+"?keyword=192.0.2.4").AssertOK().AssertJSONPath("total", 0)
	m.GetJSON(path+"?keyword=192.0.2.41").AssertOK().AssertJSONPath("total", 5)
	m.GetJSON(path+"/"+strconv.FormatInt(older, 10)).AssertOK().AssertJSONPath("data.ip", "192.0.2.41")
	m.GetJSON(path+"/summary").AssertOK().AssertJSONPath("data.active", 3).
		AssertJSONPath("data.idle", 1).AssertJSONPath("data.unknown", 2)

	for i := range 3 {
		add("extra"+strconv.Itoa(i), nil, 0)
	}
	m.GetJSON("/admin/monitor/overview?view=dashboard").AssertOK().
		AssertJSONCount("data.unavailable", 0).AssertJSONPath("data.online_total", 9).
		AssertJSONPath("data.runtime.active_plugins", 3).AssertJSONCount("data.server.history", 0).
		AssertJSONPath("data.cache.status", "local").AssertJSONPath("data.cache.history", nil).
		AssertJSONMissingPath("data.login").AssertJSONMissingPath("data.security").AssertJSONMissingPath("data.sessions")
	m.GetJSON("/admin/monitor/overview").AssertOK().AssertJSONPath("data.sessions.total", 9).
		AssertJSONCount("data.sessions.recent", 8).AssertJSONPath("data.sessions.recent.0.username", "operator").
		AssertJSONPath("data.sessions.recent.0.ip", "192.0.2.*")
}
