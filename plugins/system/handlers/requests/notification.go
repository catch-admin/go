package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/resource"
	"go.laravel.com/model"

	"plugins/system/models"
)

type NotificationRange struct {
	ThroughID int64  `json:"through_id" description:"通知 ID 上限，包含该编号"`
	Category  string `json:"category,omitzero" description:"通知类别，包含其子类"`
}

func (f NotificationRange) Apply(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
	if f.ThroughID > 0 {
		q = q.WhereLe("id", f.ThroughID)
	}
	if f.Category == "" {
		return q
	}
	return q.WhereGroup(func(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
		return q.WhereEq("type", f.Category).OrWhereLike("type", resource.Prefix.LikePattern(f.Category+"."), true)
	})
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
