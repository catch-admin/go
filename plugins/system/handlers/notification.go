package handlers

import (
	"strings"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	admin "plugins/admin/models"
	"plugins/system/handlers/requests"
	"plugins/system/models"
)

type Notification struct{}
type NotificationSummary struct{}
type NotificationRead struct{}
type NotificationBatchRead struct{}

func myNotifications(r *web.Request) *model.Builder[models.Notification] {
	return model.Query[models.Notification]().WhereEq("admin_id", admin.CurrentAdmin(r).ID)
}

func (Notification) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.NotificationFilters]()
	if err != nil {
		return api.Fail(err)
	}
	f.Size = min(max(f.Size, 0), 50)
	q := myNotifications(r).Scope(f.Apply).OrderByDesc("id")
	return api.Page(q.Paginate(db.Writer(r), f.Page()))
}

type NotificationSummaryResponse struct {
	LatestID    int64          `json:"latest_id"`
	UnreadCount int            `json:"unread_count"`
	ByCategory  map[string]int `json:"by_category,omitzero"`
}

func (NotificationSummary) Show(r *web.Request) *web.Response {
	f, err := r.Query[requests.NotificationSummaryFilters]()
	if err != nil {
		return api.Fail(err)
	}
	ctx := db.Writer(r)
	q := myNotifications(r)
	latest, err := q.Max[*int64](ctx, "id")
	if err != nil {
		return api.Fail(err)
	}
	var summary NotificationSummaryResponse
	if latest != nil {
		summary.LatestID = *latest
	}
	unread := q.WhereNull("read_at").WhereLe("id", summary.LatestID)
	if !f.ByCategory {
		summary.UnreadCount, err = unread.Count(ctx)
		if err != nil {
			return api.Fail(err)
		}
		return api.OK(summary)
	}
	counts, err := models.NotificationCounts(ctx, unread)
	if err != nil {
		return api.Fail(err)
	}
	summary.ByCategory = make(map[string]int)
	for _, row := range counts {
		category, _, _ := strings.Cut(row.Type, ".")
		summary.ByCategory[category] += row.Amount
		summary.UnreadCount += row.Amount
	}
	return api.OK(summary)
}

func markRead(r *web.Request, q *model.Builder[models.Notification]) (int64, error) {
	return q.WhereNull("read_at").Update(r, db.Values{"read_at": date.Now(r).UTC()})
}

func (NotificationRead) Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	q := myNotifications(r).WhereEq("id", id)
	if _, err := markRead(r, q); err != nil {
		return api.Fail(err)
	}
	item, err := q.First(db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(item)
}

type NotificationReadCount struct {
	Updated int64 `json:"updated"`
}

func (NotificationBatchRead) Update(r *web.Request) *web.Response {
	// Reject legacy category-scoped requests before they can mark other categories as read.
	var form struct {
		requests.NotificationRange
		Category string `json:"category"`
	}
	if err := r.ValidateInto(&form,
		rule.Field(&form.ThroughID, rule.Required, rule.Min(1)),
		rule.Field(&form.Category, rule.Missing),
	); err != nil {
		return api.Fail(err)
	}
	updated, err := markRead(r, myNotifications(r).Scope(form.Apply))
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(NotificationReadCount{Updated: updated})
}
