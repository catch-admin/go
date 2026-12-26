package models

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/resource"
	"go.laravel.com/db"
	"go.laravel.com/model"

	admin "plugins/admin/models"
	"plugins/monitor/enums"
)

const maxOperationDurationMS = int64(8 * time.Hour / time.Millisecond)

type SessionCounts struct {
	Total   int `json:"total"`
	Active  int `json:"active"`
	Idle    int `json:"idle"`
	Unknown int `json:"unknown"`
}

// A newer login can expire first, so filter expired sessions before choosing one per account.
func sessionAccounts(now time.Time) *db.Query {
	latest := model.Query[admin.AdminSession]().WhereGt("token_expires_at", now).
		GroupBy("admin_id").Select().Select("max(id)")
	accounts := admin.ActiveAdmins().Select("admin.id", "username", "avatar", "department_id", "s.login_at", "s.login_ip").
		Join("admin_sessions as s", "s.admin_id", "=", "admin.id").
		WhereIn("s.id", latest)
	return db.TableSub(accounts, "admin")
}

type SessionFilters struct {
	Keyword     string
	State       enums.SessionState
	ActiveSince time.Time
}

func (f SessionFilters) matchAccount(q *db.Query) *db.Query {
	if f.Keyword == "" {
		return q
	}
	pattern := resource.Contains.LikePattern(f.Keyword)
	departments := model.Query[admin.Department]().WhereLike("name", pattern, false).Select("id")
	return q.WhereIn("department_id", departments).
		OrWhereLike("admin.username", pattern, false).
		OrWhereEq("login_ip", f.Keyword)
}

func (f SessionFilters) matchState(q *db.Query) *db.Query {
	switch f.State {
	case enums.SessionActive:
		return q.WhereGe("last_seen_at", f.ActiveSince)
	case enums.SessionIdle:
		return q.WhereLt("last_seen_at", f.ActiveSince)
	case enums.SessionUnknown:
		return q.WhereNull("last_seen_at")
	}
	return q
}

// CountOnlineAccounts counts one valid session per enabled account, without activity logs.
func CountOnlineAccounts(ctx context.Context, now time.Time, keyword string) (int, error) {
	f := SessionFilters{Keyword: keyword}
	return sessionAccounts(now).Scope(f.matchAccount).Count(db.Writer(ctx))
}

func OnlineSessions(ctx context.Context, now time.Time, f SessionFilters) *db.Query {
	accounts := sessionAccounts(now).Scope(f.matchAccount)
	activity := accounts.Select("admin.id", "admin.username", "admin.avatar", "admin.department_id", "admin.login_at", "admin.login_ip").
		LeftJoinOn("admin_operation_logs as ops", func(on *db.Query) *db.Query {
			return sessionOperation(ctx, on, now)
		}).
		SelectRaw("case when admin.login_at <= ? then coalesce(max(ops.created_at), admin.login_at) end as last_seen_at", now).
		GroupBy("admin.id", "admin.username", "admin.avatar", "admin.department_id", "admin.login_at", "admin.login_ip")

	return db.TableSub(activity, "sessions").Scope(f.matchState).
		OrderByRaw("last_seen_at is null").OrderByDesc("last_seen_at").OrderByDesc("id")
}

func SessionState(lastSeen *time.Time, now time.Time, activeWindow time.Duration) enums.SessionState {
	if lastSeen == nil {
		return enums.SessionUnknown
	}
	if lastSeen.Before(now.Add(-activeWindow)) {
		return enums.SessionIdle
	}
	return enums.SessionActive
}

func CountSessions(ctx context.Context, now time.Time, activeWindow time.Duration) (SessionCounts, error) {
	ctx = db.Writer(ctx)
	accounts := sessionAccounts(now)
	cutoff := now.Add(-activeWindow)
	counts, err := accounts.Select("count(*) as total").
		SelectRaw("count(case when login_at is null or login_at > ? then 1 end) as unknown", now).
		SelectRaw("count(case when login_at >= ? and login_at <= ? then 1 end) as active", cutoff, now).
		First[SessionCounts](ctx)
	if err != nil {
		return SessionCounts{}, err
	}
	counts.Idle = counts.Total - counts.Active - counts.Unknown
	if counts.Idle == 0 {
		return counts, nil
	}

	observed, err := accounts.WhereLt("login_at", cutoff).
		JoinOn("admin_operation_logs as ops", func(on *db.Query) *db.Query {
			return sessionOperation(ctx, on, now).WhereGe("ops.created_at", cutoff)
		}).
		CountDistinct(ctx, "admin.id")
	if err != nil {
		return SessionCounts{}, err
	}
	observed = min(observed, counts.Idle)
	counts.Active += observed
	counts.Idle -= observed
	return counts, nil
}

// Allow one second of uncertainty when excluding requests started before this login.
func sessionOperation(ctx context.Context, on *db.Query, now time.Time) *db.Query {
	on = on.WhereColumn("ops.admin_id", "=", "admin.id").
		WhereLe("ops.created_at", now).
		WhereColumn("ops.created_at", ">", "admin.login_at").
		WhereBetween("ops.duration", 0, maxOperationDurationMS)
	if db.From(ctx).Dialect() == db.Postgres {
		return on.WhereRaw("ops.created_at - (cast(ops.duration as bigint) + 1000) * interval '1 millisecond' > admin.login_at")
	}
	return on.WhereRaw("ops.created_at > timestampadd(microsecond, (ops.duration + 1000) * 1000, admin.login_at)")
}
