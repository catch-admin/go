package system_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/schedule"

	"plugins/internal/plugintest"
)

const runsURL = "/admin/schedule-runs"

func TestScheduleManualRunUsesSavedTaskAndPreservesHistory(t *testing.T) {
	client, manager := plugintest.Manager(t)
	client.FreezeSecond()
	id := plugintest.SavedID(t, manager.PostJSON("/admin/schedules", map[string]any{
		"name": "检查存储", "handler": "system.storage.check", "cron": "*/5 * * * *",
	}))
	path := fmt.Sprintf("/admin/schedules/%d", id)
	member := plugintest.Member(t, client)
	member.PostJSON(path+"/runs", nil).AssertForbidden()
	member.GetJSON(runsURL).AssertForbidden()
	manager.GetJSON(runsURL).AssertOK().AssertJSONPath("total", 0).AssertJSONCount("data", 0)
	manager.PostJSON(path+"/runs", map[string]string{"handler": "missing.handler"}).
		AssertOK().AssertJSONPath("code", 200).AssertJSONPath("data", nil)
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "permission.schedule-runs.store", "params": nil})
	client.AssertDatabaseHas("admin_schedules", db.Values{"id": id, "status": 2, "cron": "*/5 * * * *"})
	actor := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	manager.DeleteJSON(path).AssertOK()
	manager.PostJSON(path+"/runs", nil).AssertNotFound()
	now := client.Now().Unix()
	manager.GetJSON(fmt.Sprintf("%s?schedule_id=%d&trigger=manual&started_from=%d&started_to=%d", runsURL, id, now, now+1)).
		AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.name", "检查存储").
		AssertJSONPath("data.0.admin_id", actor).AssertJSONPath("data.0.status", "success").
		AssertJSONPath("data.0.handler", "system.storage.check").AssertJSONPath("data.0.trigger", "manual").
		AssertJSONPath("data.0.schedule_id", id).AssertJSONMissingPath("data.0.params").AssertJSONMissingPath("data.0.options")
	manager.GetJSON(fmt.Sprintf("%s?started_to=%d", runsURL, now)).AssertJSONPath("total", 0)
	manager.GetJSON(runsURL+"?status=failed").AssertJSONPath("total", 0)
	for _, query := range []string{"?size=101", "?trigger=none", "?status=none", "?started_from=3&started_to=2"} {
		manager.GetJSON(runsURL + query).AssertUnprocessable()
	}
}

func TestScheduleRunUsesRegisteredSnapshot(t *testing.T) {
	provider := plugin.Entry{Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0"}}
	var called string
	provider.Plugin.ScheduleHandlers = map[string]plugin.TaskHandler{}
	for _, key := range []string{"daily", "weekly"} {
		provider.Plugin.ScheduleHandlers[key] = plugin.TaskHandler{Title: key, Run: func(context.Context, json.RawMessage) error {
			called = key
			return nil
		}}
	}
	client, manager := plugintest.Manager(t, provider)
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	input := map[string]any{"name": "日报", "handler": "reports.daily", "cron": "* * * * *"}
	id := plugintest.SavedID(t, manager.PostJSON(scheduleCRUDURL, input))
	manager.PutJSON(fmt.Sprintf("%s/%d/status", scheduleCRUDURL, id), map[string]int{"status": 1}).AssertOK()
	ctx := client.Context()
	events := event.New([]event.Listener{event.ListenAtDispatch(event.Dispatch)})
	s := schedule.New(schedule.Config{Cache: cache.From(ctx), Events: events})
	if err := catchadmin.From(ctx).RegisterScheduledTasks(ctx, s); err != nil {
		t.Fatal(err)
	}

	input["name"], input["handler"] = "周报", "reports.weekly"
	path := fmt.Sprintf("%s/%d", scheduleCRUDURL, id)
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.handler", "reports.weekly")
	if due, err := s.Run(ctx, nil); err != nil || due != 1 || called != "daily" {
		t.Fatalf("due=%d called=%q err=%v", due, called, err)
	}
	manager.GetJSON(runsURL).AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.name", "日报").AssertJSONPath("data.0.handler", "reports.daily").
		AssertJSONPath("data.0.status", "success")

	manager.PostJSON(path+"/runs", nil).AssertOK().AssertJSONPath("code", 200)
	if called != "weekly" {
		t.Fatalf("manual run called %q", called)
	}
	manager.GetJSON(runsURL+"?trigger=manual").AssertOK().AssertJSONPath("data.0.name", "周报").
		AssertJSONPath("data.0.handler", "reports.weekly")
}

func TestScheduledTaskFailureProducesOneRecord(t *testing.T) {
	provider := plugin.Entry{Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0"}}
	calls := 0
	provider.Plugin.ScheduleHandlers = map[string]plugin.TaskHandler{
		"daily": {Title: "生成日报", Run: func(ctx context.Context, params json.RawMessage) error {
			calls++
			if string(params) != `{"days":1}` {
				return errors.New("wrong parameters")
			}
			return context.DeadlineExceeded
		}},
	}
	client, manager := plugintest.Manager(t, provider)
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	ctx := client.Context()
	app := catchadmin.From(ctx)
	id := plugintest.SavedID(t, manager.PostJSON("/admin/schedules", map[string]any{
		"name": "日报", "handler": "reports.daily", "cron": "* * * * *", "params": `{"days":1}`,
	}))
	path := fmt.Sprintf("/admin/schedules/%d", id)
	manager.PutJSON(path+"/status", map[string]int{"status": 1}).AssertOK()
	events := event.New([]event.Listener{event.ListenAtDispatch(event.Dispatch)})
	s := schedule.New(schedule.Config{Cache: cache.From(ctx), Events: events})
	if err := app.RegisterScheduledTasks(ctx, s); err != nil {
		t.Fatal(err)
	}
	if due, err := s.Run(ctx, nil); err == nil || due != 1 || calls != 1 {
		t.Fatalf("due=%d calls=%d err=%v", due, calls, err)
	}
	manager.GetJSON(runsURL).AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.status", "failed").AssertJSONPath("data.0.trigger", "auto").
		AssertJSONPath("data.0.error", "任务执行超时").AssertJSONPath("data.0.admin_id", nil)
	manager.PutJSON(path+"/status", map[string]int{"status": 2}).AssertOK()
	next := schedule.New(schedule.Config{})
	if err := app.RegisterScheduledTasks(ctx, next); err != nil || len(next.Tasks()) != 0 {
		t.Fatalf("disabled schedule still loaded: %v %v", next.Tasks(), err)
	}
	manager.PostJSON(path+"/runs", nil).AssertOK().AssertJSONPath("code", 400)
	manager.GetJSON(runsURL+"?trigger=manual&status=failed").AssertJSONPath("total", 1)
	client.Command("catch:plugin:disable reports").AssertSuccessful()
	manager.PostJSON(path+"/runs", nil).AssertJSONPath("code", 400)
	if calls != 2 {
		t.Fatalf("handler ran %d times", calls)
	}
}

func TestScheduleRunLockAndPrivateError(t *testing.T) {
	provider := plugin.Entry{Manifest: plugin.Manifest{ID: "private", Version: "1.0.0"}}
	provider.Plugin.ScheduleHandlers = map[string]plugin.TaskHandler{
		"check": {Title: "检查", Run: func(context.Context, json.RawMessage) error {
			panic("private connection detail")
		}},
	}
	client, manager := plugintest.Manager(t, provider)
	client.Command("catch:plugin:enable private").AssertSuccessful()
	id := plugintest.SavedID(t, manager.PostJSON("/admin/schedules", map[string]string{
		"name": "检查", "handler": "private.check", "cron": "* * * * *",
	}))
	path := fmt.Sprintf("/admin/schedules/%d/runs", id)
	lock := cache.Lock(fmt.Sprintf("catchadmin:system.schedule.%d", id), time.Minute)
	ok, err := lock.Run(client.Context(), func(context.Context) error {
		manager.PostJSON(path, nil).AssertConflict().AssertJSONPath("msg", "任务正在执行")
		return nil
	})
	if err != nil || !ok {
		t.Fatal(err)
	}
	manager.PostJSON(path, nil).AssertJSONPath("msg", "任务执行失败，请查看服务日志")
	manager.GetJSON(runsURL).AssertJSONPath("data.0.error", "任务执行失败，请查看服务日志")
	manager.GetJSON(runsURL+"?status=running").AssertJSONPath("total", 0)
}

func TestScheduleOptions(t *testing.T) {
	calls := 0
	provider := plugin.Entry{Manifest: plugin.Manifest{ID: "reports", Version: "1.0.0"}}
	provider.Plugin.ScheduleHandlers = map[string]plugin.TaskHandler{
		"send": {Title: "发送报表", Run: func(context.Context, json.RawMessage) error {
			calls++
			return nil
		}},
	}
	client, manager := plugintest.Manager(t, provider)
	client.Command("catch:plugin:enable reports").AssertSuccessful()
	input := map[string]any{
		"name": "报表", "handler": "reports.send", "cron": "* * * * *",
		"options": map[string]any{
			"between": []string{"08:00", "18:00"}, "environments": []string{"production"},
			"on_one_runner": false, "overlap_expire": 30, "blocking": true,
		},
	}
	id := plugintest.SavedID(t, manager.PostJSON(scheduleCRUDURL, input).AssertJSONPath("data.options.overlap_expire", 30))
	path := fmt.Sprintf("%s/%d", scheduleCRUDURL, id)
	manager.PutJSON(path+"/status", map[string]int{"status": 1}).AssertOK()
	delete(input, "options")
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.options.on_one_runner", false)
	for _, tc := range []struct {
		environment string
		hour, want  int
	}{
		{"testing", 9, 0}, {"production", 7, 0}, {"production", 9, 1},
	} {
		client.TravelTo(time.Date(2026, 12, 18, tc.hour, 0, 0, 0, time.UTC))
		ctx := client.Context()
		s := schedule.New(schedule.Config{Cache: cache.From(ctx), Environment: tc.environment})
		if err := catchadmin.From(ctx).RegisterScheduledTasks(ctx, s); err != nil {
			t.Fatal(err)
		}
		if tasks := s.Tasks(); len(tasks) != 1 || tasks[0].OnOneRunner {
			t.Fatalf("registered tasks: %+v", tasks)
		}
		calls = 0
		if _, err := s.Run(ctx, nil); err != nil || calls != tc.want {
			t.Fatalf("%s hour=%d calls=%d err=%v", tc.environment, tc.hour, calls, err)
		}
	}
	calls = 0
	input["options"] = map[string]any{"without_overlapping": false}
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.options.without_overlapping", false)
	lock := cache.Lock(fmt.Sprintf("catchadmin:system.schedule.%d", id), time.Minute)
	ok, err := lock.Run(client.Context(), func(context.Context) error {
		manager.PostJSON(path+"/runs", nil).AssertOK().AssertJSONPath("code", 200)
		return nil
	})
	if !ok || err != nil || calls != 1 {
		t.Fatalf("manual calls=%d lock=%v err=%v", calls, ok, err)
	}
}

func TestScheduleOptionsValidation(t *testing.T) {
	_, manager := plugintest.Manager(t)
	for _, options := range []map[string]any{
		{"overlap_expire": 0}, {"overlap_expire": -1}, {"between": []string{"08:00"}},
		{"between": []string{"08:00", "25:00"}}, {"environments": []string{" "}},
	} {
		manager.PostJSON(scheduleCRUDURL, map[string]any{
			"name": "检查存储", "handler": "system.storage.check", "cron": "* * * * *", "options": options,
		}).AssertUnprocessable().AssertJSONCount("data.options", 1)
	}
}
