package system_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin/events"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"plugins/internal/plugintest"
	"plugins/system/models"
)

const inbox = "/admin/user/notifications"

func TestNotifyAfterCommit(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	ctx := client.Context()
	adminID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	memberID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	n := events.Notify{
		Type: "purchasing.approved", Title: "采购申请已通过", Key: "purchase:123:approved",
		To: []int64{adminID, memberID, memberID, 0, -1, 9999999}, Data: map[string]any{"request_id": 123},
	}
	manager.GetJSON(inbox+"/summary").AssertOK().AssertJSONPath("data.latest_id", 0).
		AssertJSONPath("data.unread_count", 0).AssertJSONMissingPath("data.by_category")
	manager.GetJSON(inbox+"/summary?by_category=true").AssertOK().AssertJSONPath("data.by_category", map[string]int{})
	rollback := errors.New("cancel approval")
	err := db.Transaction(ctx, func(tx context.Context) error {
		if err := event.Dispatch(tx, events.Notify{Type: "cancelled", To: n.To, Title: "撤销"}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	if err := db.Transaction(ctx, func(tx context.Context) error { return event.Dispatch(tx, n) }); err != nil {
		t.Fatal(err)
	}
	// Laravel's test HTTP client waits for outstanding background work before returning.
	client.GetJSON(inbox).AssertUnauthorized()
	client.AssertDatabaseCount("admin_notifications", 2)
	memberNotice := plugintest.RowID(t, client, db.Table("admin_notifications").WhereEq("admin_id", memberID))
	manager.GetJSON(inbox+fmt.Sprintf("?admin_id=%d", memberID)).AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.type", n.Type).AssertJSONPath("data.0.data.request_id", 123).
		AssertJSONMissingPath("data.0.admin_id").AssertJSONMissingPath("data.0.event_key")
	read := fmt.Sprintf("%s/%d/read", inbox, memberNotice)
	manager.PutJSON(read, nil).AssertNotFound()
	member.GetJSON(inbox+"/summary").AssertOK().AssertJSONPath("data.unread_count", 1).AssertJSONPath("data.latest_id", memberNotice)
	type readResponse struct {
		Data models.Notification `json:"data"`
	}
	first := member.PutJSON(read, nil).AssertOK().AssertJSONPath("data.data.request_id", 123).
		AssertJSONMissingPath("data.admin_id").AssertJSONMissingPath("data.event_key").JSON[readResponse]()
	if first.Data.ReadAt == nil {
		t.Fatal("missing read time")
	}
	client.Travel(time.Minute)
	n.Title = "重复发送"
	if err := models.RecordNotifications(ctx, n); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("admin_notifications", 2)
	again := member.PutJSON(read, nil).AssertOK().AssertJSONPath("data.title", "采购申请已通过").JSON[readResponse]()
	if again.Data.ReadAt == nil || !again.Data.ReadAt.Equal(*first.Data.ReadAt) {
		t.Fatal("reading a notification twice changed its read time")
	}
	member.GetJSON(inbox+"?unread=1").AssertOK().AssertJSONPath("total", 0)
	member.GetJSON(inbox+"/summary").AssertOK().AssertJSONPath("data.unread_count", 0).AssertJSONPath("data.latest_id", memberNotice)
	manager.GetJSON(inbox+"/summary").AssertOK().AssertJSONPath("data.unread_count", 1)
}

func TestNotificationRange(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	adminID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	memberID := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "member"))
	for _, kind := range []string{"audit.warning", "audit.warning", "other", "audit.resolved"} {
		if err := models.RecordNotifications(client.Context(), events.Notify{
			Type: kind, Title: kind, To: []int64{adminID, memberID, adminID}, Data: map[string]any{"kind": kind},
		}); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseCount("admin_notifications", 8)
	manager.GetJSON(inbox+"/summary?by_category=1").AssertOK().AssertJSONPath("data.unread_count", 4).
		AssertJSONPath("data.by_category.audit", 3).AssertJSONPath("data.by_category.other", 1)
	manager.GetJSON(inbox+"?category=audit&size=200").AssertOK().AssertJSONPath("size", 50).
		AssertJSONPath("total", 3).AssertJSONPath("data.0.type", "audit.resolved").AssertJSONPath("data.0.data.kind", "audit.resolved")
	page := manager.GetJSON(inbox+"?size=1&current=2").AssertOK().AssertJSONPath("data.0.type", "other").
		JSON[struct {
		Data []models.Notification `json:"data"`
	}]()
	bound := page.Data[0].ID
	manager.GetJSON(fmt.Sprintf("%s?through_id=%d", inbox, bound)).AssertOK().AssertJSONPath("total", 3)
	for _, form := range []db.Values{{}, {"through_id": 0}, {"through_id": -1}, {"through_id": bound, "category": "%"}} {
		manager.PutJSON(inbox+"/read", form).AssertUnprocessable()
	}
	batch := db.Values{"through_id": bound, "category": "audit"}
	manager.PutJSON(inbox+"/read", batch).AssertOK().AssertJSONPath("data.updated", 2)
	manager.PutJSON(inbox+"/read", batch).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.updated", 0)
	manager.GetJSON(inbox+"?unread=1").AssertOK().AssertJSONPath("total", 2)
	manager.GetJSON(inbox+"?unread=true&size=5").AssertOK().AssertJSONPath("total", 2)
	manager.PutJSON(inbox+"/read", db.Values{"through_id": bound}).AssertOK().AssertJSONPath("data.updated", 1)
	manager.GetJSON(inbox+"?unread=1").AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.type", "audit.resolved").AssertJSONPath("data.0.data.kind", "audit.resolved")
	member.GetJSON(inbox+"/summary").AssertOK().AssertJSONPath("data.unread_count", 4)
}
