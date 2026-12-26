package system_test

import (
	"fmt"
	"maps"
	"testing"
	"time"

	"go.laravel.com/db"

	"plugins/internal/plugintest"
	"plugins/system/internal/schedules"
)

const scheduleCRUDURL = "/admin/schedules"

func TestScheduleCRUD(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.GetJSON("/admin/schedule-handlers").AssertOK().
		AssertJSONFragment(map[string]any{"system.storage.check": "检查默认存储配置"})
	input := map[string]any{"name": "检查_存储", "handler": "system.storage.check", "cron": "*/5 * * * *"}
	id := plugintest.SavedID(t, manager.PostJSON(scheduleCRUDURL, input).AssertJSONPath("data.status", 2).
		AssertJSONPath("data.params", "").AssertJSONPath("data.options.blocking", false))
	path := fmt.Sprintf("%s/%d", scheduleCRUDURL, id)
	input["name"] = "检查所有存储"
	other := plugintest.SavedID(t, manager.PostJSON(scheduleCRUDURL, input))
	manager.PutJSON(fmt.Sprintf("%s/%d/status", scheduleCRUDURL, other), map[string]int{"status": 1}).AssertOK()
	tasks, err := schedules.Load(client.Context())
	if err != nil || len(tasks) != 1 || tasks[0].Options.OverlapDuration() != 24*time.Hour {
		t.Fatalf("default schedule lock: %+v, %v", tasks, err)
	}
	manager.GetJSON(scheduleCRUDURL+"?keyword=检查_&handler=system.storage.check&status=2&size=5").
		AssertOK().AssertJSONPath("total", 1).AssertJSONPath("size", 5).AssertJSONPath("data.0.id", id)
	manager.GetJSON(scheduleCRUDURL+"?handler=missing").AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON(scheduleCRUDURL+"?status=1").AssertOK().AssertJSONPath("total", 1)

	input["name"], input["cron"], input["params"] = "工作日检查", "0 9 * * MON-FRI", `{"folder":"reports"}`
	input["options"] = map[string]any{"on_one_runner": false}
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.status", 2).
		AssertJSONPath("data.options.on_one_runner", false).AssertJSONPath("data.options.blocking", false).
		AssertJSONPath("data.name", input["name"]).AssertJSONPath("data.cron", input["cron"]).
		AssertJSONPath("data.params", input["params"])
	delete(input, "params")
	input["options"] = nil
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.params", `{"folder":"reports"}`).AssertJSONPath("data.options.on_one_runner", false)
	input["params"] = ""
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.params", "")
	manager.PutJSON(path+"/status", map[string]int{}).AssertUnprocessable().AssertJSONCount("data.status", 1)
	manager.PutJSON(path+"/status", map[string]int{"status": 1}).AssertOK().AssertJSONPath("data", nil)
	client.AssertDatabaseHas("admin_schedules", db.Values{"id": id, "status": 1})
	manager.PutJSON(path+"/status", map[string]int{"status": 2}).AssertOK()
	client.AssertDatabaseHas("admin_schedules", db.Values{"id": id, "status": 2})
	manager.PutJSON(path+"/status", map[string]int{"status": 2}).AssertOK()
	manager.DeleteJSON(path).AssertOK()
	client.AssertDatabaseMissing("admin_schedules", db.Values{"id": id})
	manager.PutJSON(path+"/status", map[string]int{"status": 1}).AssertNotFound()
	manager.PutJSON(path+"/status", map[string]int{"status": 2}).AssertNotFound()
	manager.PutJSON(path, input).AssertNotFound()
	manager.DeleteJSON(path).AssertNotFound()
}

func TestScheduleCRUDValidation(t *testing.T) {
	client, manager := plugintest.Manager(t)
	valid := map[string]any{"name": "检查存储", "handler": "system.storage.check", "cron": "* * * * *"}
	for _, test := range []struct {
		field string
		value any
	}{
		{"name", " "}, {"handler", "system.logs.prune"}, {"handler", "unknown.task"},
		{"cron", "* * * * * *"}, {"cron", "60 * * * *"}, {"cron", "*/0 * * * *"},
		{"params", `{"broken":}`},
	} {
		in := maps.Clone(valid)
		in[test.field] = test.value
		manager.PostJSON(scheduleCRUDURL, in).AssertUnprocessable().AssertJSONCount("data."+test.field, 1)
	}
	manager.GetJSON(scheduleCRUDURL + "?status=bad").AssertUnprocessable()
	manager.GetJSON(scheduleCRUDURL + "?size=101").AssertUnprocessable()
	valid["params"] = "  \t"
	id := plugintest.SavedID(t, manager.PostJSON(scheduleCRUDURL, valid).AssertJSONPath("data.params", ""))
	path := fmt.Sprintf("%s/%d/status", scheduleCRUDURL, id)
	if _, err := db.Table("admin_schedules").WhereEq("id", id).Update(client.Context(),
		db.Values{"handler": "removed.task", "status": 1}); err != nil {
		t.Fatal(err)
	}
	manager.PutJSON(path, map[string]int{"status": 2}).AssertOK()
	manager.PutJSON(path, map[string]int{"status": 1}).AssertUnprocessable().AssertJSONCount("data.handler", 1)
	client.AssertDatabaseHas("admin_schedules", db.Values{"id": id, "status": 2})
}

func TestScheduleCRUDPermissions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	member.GetJSON("/admin/schedule-handlers").AssertForbidden()
	var grants []int64
	for _, action := range []string{"index", "store", "update"} {
		node := db.Table("admin_permissions").WhereEq("permission_key", "permission.schedules."+action)
		grants = append(grants, plugintest.RowID(t, client, node))
	}
	plugintest.GrantMemberPermissions(t, manager, grants...)
	member.GetJSON("/admin/schedule-handlers").AssertOK()
	input := map[string]any{"name": "存储检查", "handler": "system.storage.check", "cron": "0 0 * * *"}
	input["status"] = 1
	id := plugintest.SavedID(t, member.PostJSON(scheduleCRUDURL, input).AssertJSONPath("data.status", 2))
	path := fmt.Sprintf("%s/%d", scheduleCRUDURL, id)
	member.PutJSON(path, input).AssertOK().AssertJSONPath("data.status", 2)
	member.PutJSON(path+"/status", map[string]int{"status": 1}).AssertForbidden()
	member.PostJSON(path+"/runs", nil).AssertForbidden()
	member.GetJSON("/admin/schedule-runs").AssertForbidden()
	member.DeleteJSON(path).AssertForbidden()
	client.AssertDatabaseHas("admin_schedules", db.Values{"id": id, "status": 2})
}
