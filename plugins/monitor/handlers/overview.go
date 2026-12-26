package handlers

import (
	"context"
	"fmt"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/task"
	"go.laravel.com/web"

	admin "plugins/admin/enums"
	adminmodels "plugins/admin/models"
	"plugins/monitor/enums"
	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/clock"
	"plugins/monitor/internal/ipmask"
	"plugins/monitor/models"
)

type Overview struct{}

type OverviewData struct {
	GeneratedAt    time.Time             `json:"generated_at"`
	HistoryMinutes int                   `json:"history_minutes"`
	Timezone       string                `json:"timezone"`
	Unavailable    []string              `json:"unavailable"`
	OnlineTotal    *int                  `json:"online_total,omitzero" description:"工作台在线账号数"`
	Sessions       *SessionStats         `json:"sessions,omitzero"`
	Security       *models.AuditOverview `json:"security,omitzero"`
	Server         *serverOverview       `json:"server,omitzero"`
	Cache          *cacheOverview        `json:"cache,omitzero"`
	Runtime        *runtimeStats         `json:"runtime,omitzero"`
	Login          *loginStats           `json:"login,omitzero"`
}

type runtimeStats struct {
	ActivePlugins int `json:"active_plugins"`
}

type loginStats struct {
	Days   []models.LoginDay `json:"days"`
	Recent []recentLogin     `json:"recent"`
	Scope  enums.UserScope   `json:"scope"`
}

type recentLogin struct {
	Account *string   `json:"account"`
	IP      *string   `json:"ip"`
	Browser *string   `json:"browser"`
	Success bool      `json:"success"`
	LoginAt time.Time `json:"login_at"`
}

func (Overview) Show(r *web.Request) *web.Response {
	f, err := r.Query[requests.OverviewQuery]()
	if err != nil {
		return api.Fail(err)
	}
	dashboard := f.View == "dashboard"
	data := OverviewData{
		GeneratedAt:    date.Now(r).UTC(),
		HistoryMinutes: int(overviewHistorySpan / time.Minute),
		Timezone:       clock.Location(r).String(),
		Unavailable:    []string{},
	}
	report := func(name string, err error) {
		if err != nil {
			r.Report(fmt.Errorf("load monitor overview %s: %w", name, err))
			data.Unavailable = append(data.Unavailable, name)
		}
	}

	server := task.Go(r, func(ctx context.Context) (*serverOverview, error) {
		return serverSummary(r.WithContext(ctx), data.GeneratedAt)
	})
	cache := task.Go(r, func(ctx context.Context) (*cacheOverview, error) {
		return cacheSummary(r.WithContext(ctx), data.GeneratedAt, !dashboard)
	})
	plugins := task.Go(r, catchadmin.From(r).ActiveIDs)

	var login *task.Task[*loginStats]
	if dashboard {
		total, err := models.CountOnlineAccounts(r, data.GeneratedAt, "")
		report("sessions", err)
		if err == nil {
			data.OnlineTotal = &total
		}
	} else {
		sessions := task.Go(r, func(ctx context.Context) (*SessionStats, error) {
			return sessionsSummary(r.WithContext(ctx), data.GeneratedAt)
		})
		security := task.Go(r, func(ctx context.Context) (*models.AuditOverview, error) {
			summary, _, err := models.AuditRisk(ctx, data.GeneratedAt)
			return summary, err
		})
		login = task.Go(r, func(ctx context.Context) (*loginStats, error) {
			return loginSummary(r.WithContext(ctx), data.GeneratedAt)
		})

		data.Sessions, err = sessions.Wait()
		report("sessions", err)
		data.Security, err = security.Wait()
		report("security", err)
	}
	data.Server, err = server.Wait()
	report("server", err)
	data.Cache, err = cache.Wait()
	report("cache", err)
	active, err := plugins.Wait()
	report("runtime", err)
	if err == nil {
		data.Runtime = &runtimeStats{ActivePlugins: len(active)}
	}
	if login != nil {
		data.Login, err = login.Wait()
		report("login", err)
	}
	return api.OK(data)
}

func loginSummary(r *web.Request, now time.Time) (*loginStats, error) {
	actor := adminmodels.CurrentAdmin(r)
	days, logs, err := models.LoginTrend(r, *actor, now)
	if err != nil {
		return nil, err
	}
	scope := enums.UserScopeSelf
	if actor.IsSuperAdmin {
		scope = enums.UserScopeAll
	}
	recent := make([]recentLogin, 0, len(logs))
	for _, l := range logs {
		recent = append(recent, recentLogin{
			Account: mask(&l.Account), IP: new(ipmask.Audit(l.IP)), Browser: l.Browser,
			Success: l.Status == admin.LoginSucceeded, LoginAt: l.LoginAt,
		})
	}
	return &loginStats{Days: days, Recent: recent, Scope: scope}, nil
}
