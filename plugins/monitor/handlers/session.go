package handlers

import (
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"plugins/admin/models"
	"plugins/monitor/enums"
	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/ipmask"
	"plugins/monitor/internal/options"
	monitormodels "plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type Session struct{}
type SessionSummary struct{}

type SessionRow struct {
	ID              int64                `json:"id"`
	Username        string               `json:"username"`
	Avatar          *string              `json:"avatar"`
	Department      *string              `json:"department,omitempty" db:"-"`
	Positions       []string             `json:"positions,omitempty" db:"-"`
	Roles           []string             `json:"roles,omitempty" db:"-"`
	IP              string               `json:"ip" db:"-"`
	State           enums.SessionState   `json:"state" db:"-"`
	IsCurrent       bool                 `json:"is_current" db:"-"`
	LoginAt         *time.Time           `json:"login_at"`
	LastSeenAt      *time.Time           `json:"last_seen_at"`
	ActivitySource  enums.ActivitySource `json:"activity_source" db:"-"`
	DurationSeconds *int64               `json:"duration_seconds" db:"-"`
	LoginIP         *string              `json:"-"`
	DepartmentID    int64                `json:"-"`
}

func prepareSessionRows(r *web.Request, rows []SessionRow, now time.Time, activeWindow time.Duration, relations ...string) error {
	if len(rows) == 0 {
		return nil
	}
	actor := models.CurrentAdmin(r)
	accounts := make([]models.Admin, len(rows))
	for i, row := range rows {
		accounts[i] = models.Admin{ID: row.ID, DepartmentID: row.DepartmentID}
	}
	if err := model.LoadMany(db.Writer(r), accounts, relations...); err != nil {
		return err
	}
	// Match the database's precision at the activity boundary.
	now = now.Truncate(db.From(r).TimePrecision())
	for i, account := range accounts {
		row := &rows[i]
		row.IsCurrent = row.ID == actor.ID
		if row.LoginIP != nil {
			row.IP = ipmask.Session(*row.LoginIP)
		}
		if row.LoginAt != nil {
			row.DurationSeconds = new(max(0, int64(now.Sub(*row.LoginAt).Seconds())))
		}
		row.State = monitormodels.SessionState(row.LastSeenAt, now, activeWindow)
		switch {
		case row.LastSeenAt == nil || row.LoginAt == nil:
			row.ActivitySource = enums.ActivityUnknown
		case row.LastSeenAt.After(*row.LoginAt):
			row.ActivitySource = enums.ActivityOperation
		default:
			row.ActivitySource = enums.ActivityLogin
		}
		if account.Department != nil {
			row.Department = &account.Department.Name
		}
		for _, role := range account.Roles {
			row.Roles = append(row.Roles, role.Name)
		}
		for _, position := range account.Positions {
			row.Positions = append(row.Positions, position.Name)
		}
	}
	return nil
}

type SessionStats struct {
	options.Sampling
	ActiveMinutes int `json:"active_minutes"`
	monitormodels.SessionCounts
	AsOf         time.Time                    `json:"as_of"`
	Scope        enums.UserScope              `json:"scope"`
	EnabledUsers int                          `json:"enabled_users"`
	IdleRate     *float64                     `json:"idle_rate"`
	History      *[]monitormodels.OnlinePoint `json:"history"`
	Recent       []recentSession              `json:"recent,omitzero"`
}

type recentSession struct {
	Username   string             `json:"username"`
	Avatar     *string            `json:"avatar"`
	Department *string            `json:"department,omitzero"`
	State      enums.SessionState `json:"state"`
	IP         string             `json:"ip"`
	LastSeenAt *time.Time         `json:"last_seen_at"`
}

func summary(r *web.Request, now time.Time, span time.Duration) (*SessionStats, error) {
	cfg, err := options.Current(r)
	if err != nil {
		return nil, err
	}
	counts, err := monitormodels.CountSessions(r, now, cfg.ActiveWindow())
	if err != nil {
		return nil, err
	}
	enabled, err := models.ActiveAdmins().Count(db.Writer(r))
	if err != nil {
		return nil, err
	}
	rows, err := monitormodels.OnlineHistory(r, now, span)
	s := &SessionStats{
		SessionCounts: counts, ActiveMinutes: cfg.ActiveMinutes, Sampling: cfg.Sampling(cfg.SampleOnline),
		History: history(r, rows, err),
		AsOf:    now, Scope: enums.UserScopeAll,
		EnabledUsers: enabled,
	}
	if counts.Total > 0 {
		s.IdleRate = new(float64(counts.Idle*1000/counts.Total) / 10)
	}
	return s, nil
}

func sessionsSummary(r *web.Request, now time.Time) (*SessionStats, error) {
	s, err := summary(r, now, overviewHistorySpan)
	if err != nil {
		return nil, err
	}
	window := time.Duration(s.ActiveMinutes) * time.Minute
	accounts := monitormodels.OnlineSessions(r, now, monitormodels.SessionFilters{})
	rows, err := accounts.Limit(8).Get[SessionRow](db.Writer(r))
	if err != nil {
		return nil, err
	}
	if err := prepareSessionRows(r, rows, now, window, "department"); err != nil {
		return nil, err
	}
	s.Recent = make([]recentSession, 0, len(rows))
	for _, row := range rows {
		s.Recent = append(s.Recent, recentSession{
			Username: row.Username, Avatar: row.Avatar, Department: row.Department,
			State: row.State, IP: row.IP, LastSeenAt: row.LastSeenAt,
		})
	}
	return s, nil
}

func (SessionSummary) Show(r *web.Request) *web.Response {
	s, err := summary(r, date.Now(r).UTC(), detailHistorySpan)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(s)
}

func (Session) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.SessionQuery]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(r); err != nil {
		return api.Fail(err)
	}
	now := date.Now(r).UTC()
	cfg, err := options.Current(r)
	if err != nil {
		return api.Fail(err)
	}
	window := cfg.ActiveWindow()
	page, err := sessionPage(r, now, window, f)
	if err != nil {
		return api.Fail(err)
	}
	err = prepareSessionRows(r, page.Items(), now, window, "department", "roles", "positions")
	return api.Page(page, err)
}

func sessionPage(r *web.Request, now time.Time, window time.Duration, f requests.SessionQuery) (*pagination.Paginator[SessionRow], error) {
	ctx := db.Writer(r)
	accounts := monitormodels.OnlineSessions(ctx, now, monitormodels.SessionFilters{
		Keyword: f.Keyword, State: f.State, ActiveSince: now.Add(-window),
	})
	if f.State != "" {
		return accounts.Paginate[SessionRow](ctx, f.Page)
	}

	// Without a state filter, only the page rows need the last activity time.
	total, err := monitormodels.CountOnlineAccounts(ctx, now, f.Keyword)
	if err != nil {
		return nil, err
	}
	rows := []SessionRow{}
	if f.Page.Offset() < total {
		rows, err = accounts.ForPage(f.Page.Number, f.Page.Size).Get[SessionRow](ctx)
		if err != nil {
			return nil, err
		}
	}
	return pagination.New(rows, total, f.Page), nil
}

func (Session) Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	now := date.Now(r).UTC()
	cfg, err := options.Current(r)
	if err != nil {
		return api.Fail(err)
	}
	accounts := monitormodels.OnlineSessions(r, now, monitormodels.SessionFilters{})
	rows, err := accounts.WhereEq("id", id).Get[SessionRow](db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	if len(rows) == 0 {
		return api.Fail(monitorerr.SessionNotFound)
	}
	if err := prepareSessionRows(r, rows, now, cfg.ActiveWindow(), "department", "roles", "positions"); err != nil {
		return api.Fail(err)
	}
	row := rows[0]
	if row.LoginIP != nil {
		row.IP = *row.LoginIP
	}
	return api.OK(row)
}
