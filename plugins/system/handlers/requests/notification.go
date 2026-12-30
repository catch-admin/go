package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/model"

	"plugins/system/models"
)

type NotificationRange struct {
	ThroughID int64 `json:"through_id" description:"通知 ID 上限，包含该编号"`
}

func (f NotificationRange) Apply(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
	if f.ThroughID > 0 {
		return q.WhereLe("id", f.ThroughID)
	}
	return q
}

type NotificationFilters struct {
	api.PageParams
	NotificationRange
	Unread bool `json:"unread" description:"是否仅查询未读通知"`
}

func (f NotificationFilters) Apply(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
	if f.Unread {
		q = q.WhereNull("read_at")
	}
	return f.NotificationRange.Apply(q)
}

type NotificationSummaryFilters struct {
	ByCategory bool `json:"by_category" description:"是否按类别统计"`
}
