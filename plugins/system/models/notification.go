package models

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"go.catchadmin.com/catchadmin/events"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	admin "plugins/admin/models"
)

type Notification struct {
	model.Model

	ID        int64                    `json:"id"`
	AdminID   int64                    `json:"-"`
	EventKey  *string                  `json:"-"`
	Type      string                   `json:"type"`
	Title     string                   `json:"title"`
	Content   string                   `json:"content"`
	Data      db.JSON[json.RawMessage] `json:"data"`
	ReadAt    *time.Time               `json:"read_at"`
	CreatedAt time.Time                `json:"created_at"`
}

func (*Notification) TableName() string { return "admin_notifications" }

type NotificationCount struct {
	Type   string
	Amount int
}

func NotificationCounts(ctx context.Context, q *model.Builder[Notification]) ([]NotificationCount, error) {
	return q.GroupBy("type").Select("type").Select("count(*) as amount").Get[NotificationCount](ctx)
}

func RecordNotifications(ctx context.Context, n events.Notify) error {
	if len(n.To) == 0 {
		return nil
	}
	n.Type = strings.TrimSpace(n.Type)
	n.Title = strings.TrimSpace(n.Title)
	if n.Type == "" || n.Title == "" || utf8.RuneCountInString(n.Type) > 96 ||
		utf8.RuneCountInString(n.Title) > 128 || utf8.RuneCountInString(n.Key) > 128 {
		return errors.New("admin: invalid notification type, title or key")
	}
	ids, err := admin.ActiveAdmins().WhereIn("id", n.To).Pluck[int64](db.Writer(ctx), "id")
	if err != nil || len(ids) == 0 {
		return err
	}
	payload, err := db.NewJSON(n.Data).MarshalJSON()
	if err != nil {
		return err
	}
	now := date.Now(ctx).UTC()
	if n.Key == "" {
		data := db.NewJSON(json.RawMessage(payload))
		rows := make([]Notification, len(ids))
		for i, id := range ids {
			rows[i] = Notification{
				AdminID: id, Type: n.Type, Title: n.Title, Content: n.Content,
				Data: data, CreatedAt: now,
			}
		}
		return model.InsertMany(ctx, rows)
	}

	data := string(payload)
	rows := make([]db.Values, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, db.Values{
			"admin_id": id, "event_key": n.Key, "type": n.Type, "title": n.Title,
			"content": n.Content, "data": data, "created_at": now,
		})
	}
	// Upsert would modify previously delivered messages, including their read state.
	_, err = db.Table("admin_notifications").InsertOrIgnore(ctx, rows...)
	return err
}
