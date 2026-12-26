package system_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
	"go.catchadmin.com/catchadmin/events"
	"go.catchadmin.com/catchadmin/excel"
	"go.catchadmin.com/catchadmin/exceltask"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"plugins/admin/handlers"
	"plugins/admin/tests/admintest"
	"plugins/internal/plugintest"
	"plugins/system"
	"plugins/system/models"
)

const (
	positionImport   = "/admin/positions/import"
	positionExport   = "/admin/positions/export"
	positionTemplate = "/admin/positions/template"
	taskList         = "/admin/excel-tasks"
)

func taskID(t *testing.T, res *webtest.Response) int64 {
	t.Helper()
	return res.AssertOK().AssertJSONPath("code", 200).AssertJSONCount("data", 1).JSON[struct {
		Data struct {
			ID int64 `json:"task_id"`
		} `json:"data"`
	}]().Data.ID
}

func taskDownload(id int64) string { return fmt.Sprintf("%s/%d/download", taskList, id) }

func workbook(t *testing.T, body string) *excelize.File {
	t.Helper()
	book, err := excelize.OpenReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { book.Close() })
	return book
}

func excelManager(t *testing.T) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()
	client := testapp.New(t, plugintest.Options(), laraveltest.FakeDisk("local"),
		laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "DB_QUEUE": "admin-excel"}))
	plugintest.SetupManager(t, client)
	manager := client.WithToken(admintest.Login(t, client, "manager", plugintest.Password))
	return client, manager
}

func processExcel(t *testing.T, client *laraveltest.Client) queue.Processed {
	t.Helper()
	ctx := client.Context()
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}

	job, err := worker.Reserve(ctx, []string{"admin-excel"})
	if err != nil || job == nil {
		t.Fatalf("reserve: %v", err)
	}
	result, err := worker.Process(ctx, job)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestExcelTaskUsesSubmissionLocale(t *testing.T) {
	client, manager := excelManager(t)
	en := manager.WithHeader("Accept-Language", "en-US")
	plugintest.SavedID(t, manager.PostJSON("/admin/positions", db.Values{"name": "Editor"}))
	taskID(t, en.PostJSON(positionExport, db.Values{}))
	if result := processExcel(t, client); result.Outcome != queue.Succeeded {
		t.Fatal(result)
	}
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.name", "Position")
	manager.GetJSON(inbox).AssertOK().AssertJSONPath("data.0.title", "Position export completed").
		AssertJSONPath("data.0.content", "Exported 1 record.")

	book := workbook(t, manager.Get(positionTemplate).AssertOK().Body)
	if err := book.SetCellValue(book.GetSheetName(0), "A1", "Other"); err != nil {
		t.Fatal(err)
	}
	buf, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	taskID(t, en.Upload(positionImport, nil, webtest.File{Field: "file", Name: "positions.xlsx", Content: buf.Bytes()}))
	if result := processExcel(t, client); result.Outcome != queue.Failed {
		t.Fatal(result)
	}
	const message = "Missing column “岗位名称”."
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.error", message)
	manager.GetJSON(inbox).AssertOK().AssertJSONPath("data.0.title", "Position import failed").
		AssertJSONPath("data.0.content", message)
}

func TestPositionExcelImport(t *testing.T) {
	client, manager := excelManager(t)
	process := func() {
		t.Helper()
		if result := processExcel(t, client); result.Outcome != queue.Succeeded {
			t.Fatalf("worker: %+v", result)
		}
	}
	book := workbook(t, manager.Get(positionTemplate).AssertOK().AssertDownload("岗位-template.xlsx").
		AssertHeader("Content-Type", exceltask.XLSXContentType).Body)
	sheet := book.GetSheetName(0)
	styleID, err := book.GetColStyle(sheet, "B")
	if err != nil {
		t.Fatal(err)
	}
	style, err := book.GetStyle(styleID)
	if err != nil || style.NumFmt != 49 {
		t.Fatalf("code format: %+v %v", style, err)
	}
	put := func(row int, values ...any) {
		t.Helper()
		if err := book.SetSheetRow(sheet, fmt.Sprintf("A%d", row), &values); err != nil {
			t.Fatal(err)
		}
	}
	submit := func() int64 {
		t.Helper()
		buf, err := book.WriteToBuffer()
		if err != nil {
			t.Fatal(err)
		}
		return taskID(t, manager.Upload(positionImport, nil, webtest.File{Field: "file", Name: "岗位.xlsx", Content: buf.Bytes()}))
	}
	put(2, "主管", "0012", "管理", 1, "")
	put(3, "助理", "0012", "", 2, "禁用")
	put(4, "文员", "  ", "", 3, "禁用")
	put(5, "客服", "", "", 4, "启用")
	dir := "excel/" + plugintest.FreezeStorageDay(client)
	id := submit()
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 1).AssertJSONPath("data.0.can_download", false)
	client.AssertDatabaseCount("admin_positions", 0)
	process()
	task, err := model.Find[models.ExcelTask](client.Context(), id)
	if err != nil || path.Dir(task.Source) != dir || path.Dir(task.Output) != dir {
		t.Fatalf("Excel paths: %q, %q, %v", task.Source, task.Output, err)
	}
	client.Disk("local").AssertExists(task.Disk + "/" + task.Source).AssertExists(task.Disk + "/" + task.Output)
	actor := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	client.AssertDatabaseHas("admin_positions", db.Values{"name": "主管", "code": "0012", "creator_id": actor, "status": 1})
	client.AssertDatabaseHas("admin_positions", db.Values{"name": "文员", "code": nil, "status": 2})
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 3).AssertJSONPath("data.0.total", 4).
		AssertJSONPath("data.0.succeeded", 3).AssertJSONPath("data.0.failed", 1).AssertJSONPath("data.0.can_download", true).
		AssertJSONMissingPath("data.0.source").AssertJSONMissingPath("data.0.output").AssertJSONMissingPath("data.0.params")
	book = workbook(t, manager.Get(taskDownload(id)).AssertOK().AssertDownload("岗位-纠错.xlsx").Body)
	rows, err := book.GetRows(sheet)
	if err != nil || len(rows) != 2 || rows[1][1] != "0012" || rows[1][6] != "岗位编码已存在" {
		t.Fatalf("correction: %v %v", rows, err)
	}
	put(2, "助理", "0003", "", 2, "禁用")
	fixed := submit()
	process()
	client.AssertDatabaseHas("admin_positions", db.Values{"name": "助理", "code": "0003", "status": 2})
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.succeeded", 1).AssertJSONPath("data.0.failed", 0).AssertJSONPath("data.0.can_download", false)
	manager.Get(taskDownload(fixed)).AssertNotFound()
	put(2, "", "0004", "", 1, "启用")
	put(3, "无效", "", "", 0, "未知")
	put(4, "排序", "", "", -1, "启用")
	bad := submit()
	process()
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 3).AssertJSONPath("data.0.failed", 3).AssertJSONPath("data.0.succeeded", 0)
	manager.Get(taskDownload(bad)).AssertOK().AssertDownload("岗位-纠错.xlsx")
	client.AssertDatabaseCount("admin_positions", 4)
	manager.GetJSON(inbox).AssertOK().AssertJSONPath("total", 3).
		AssertJSONPath("data.0.type", "excel.import.rejected").AssertJSONPath("data.0.data.task_id", bad).
		AssertJSONPath("data.0.title", "岗位导入未写入数据").AssertJSONPath("data.0.content", "3 条需纠正").
		AssertJSONPath("data.1.type", "excel.import.completed").AssertJSONPath("data.1.data.task_id", fixed).
		AssertJSONPath("data.2.type", "excel.import.rejected").AssertJSONPath("data.2.content", "成功 3 条，失败 1 条")
}

func TestExcelExportUsesSubmissionDate(t *testing.T) {
	client := plugintest.BootstrapManager(t)
	client.TravelTo(time.Date(2026, 12, 31, 16, 5, 0, 0, time.UTC)) // 1 January in Asia/Shanghai.
	manager := client.WithToken(admintest.Login(t, client, "manager", plugintest.Password))
	queuetest.New(client)
	id := taskID(t, manager.PostJSON(positionExport, db.Values{}))
	client.Travel(24 * time.Hour)
	client.Attempt(exceltask.RunTask{TaskID: id}).AssertSucceeded()
	key := fmt.Sprintf("excel/2027/01/01/result-%d.xlsx", id)
	client.Disk("local").AssertExists("local/" + key)
	client.Disk("public").AssertMissing("local/" + key)
	client.AssertDatabaseHas("admin_excel_tasks", db.Values{"id": id, "output": key})
}

func TestPositionExcelExport(t *testing.T) {
	client, manager := plugintest.Manager(t)
	queued := queuetest.New(client)
	for _, row := range []db.Values{
		{"name": "主管甲", "sort": 5, "status": 2, "code": "0001"},
		{"name": "主管乙", "sort": 2, "status": 2},
		{"name": "主管丙", "sort": 2, "status": 2},
		{"name": "主管丁", "sort": 1, "status": 1},
		{"name": "助理", "sort": 1, "status": 2},
	} {
		plugintest.SavedID(t, manager.PostJSON("/admin/positions", row))
	}
	manager.GetJSON("/admin/positions?name=主管&status=2&size=1").AssertOK().AssertJSONPath("total", 3).AssertJSONPath("data.0.name", "主管乙")
	id := taskID(t, manager.PostJSON(positionExport, db.Values{"name": "主管", "status": 2, "size": 1, "current": 2}))
	queued.AssertPushedTimes[exceltask.RunTask](1)
	client.Attempt(exceltask.RunTask{TaskID: id}).AssertSucceeded()
	manager.GetJSON(taskList+"?current=1&size=5").AssertOK().AssertJSONPath("current", 1).AssertJSONPath("size", 5).
		AssertJSONPath("total", 1).AssertJSONPath("data.0.total", 3).AssertJSONPath("data.0.can_download", true).
		AssertJSONMissingPath("data.0.creator_id").AssertJSONMissingPath("data.0.params").
		AssertJSONMissingPath("data.0.source").AssertJSONMissingPath("data.0.output").AssertJSONMissingPath("data.0.disk")
	manager.GetJSON(inbox).AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.type", "excel.export.completed").AssertJSONPath("data.0.title", "岗位导出完成").
		AssertJSONPath("data.0.content", "共导出 3 条记录").AssertJSONPath("data.0.data.task_id", id).
		AssertJSONCount("data.0.data", 1)
	file := manager.Get(taskDownload(id)).AssertOK().AssertDownload("岗位.xlsx").
		AssertHeader("Content-Type", exceltask.XLSXContentType).AssertHeader("Cache-Control", "private, no-store")
	var names []string
	result, err := excel.Import(t.Context(), strings.NewReader(file.Body), func(_ context.Context, row handlers.PositionRow) error {
		names = append(names, row.Name)
		if row.Status != "禁用" || row.Name == "主管甲" && (row.Code == nil || *row.Code != "0001") {
			t.Fatalf("row: %+v", row)
		}
		return nil
	})
	if err != nil || result.Succeeded != 3 || !slices.Equal(names, []string{"主管乙", "主管丙", "主管甲"}) {
		t.Fatalf("export: %v %v", names, err)
	}
}

func TestExcelTaskPermissions(t *testing.T) {
	client, manager := excelManager(t)
	member := plugintest.Member(t, client)
	client.GetJSON(taskList).AssertUnauthorized()
	member.GetJSON(positionTemplate).AssertForbidden()
	member.PostJSON(positionExport, nil).AssertForbidden()
	member.Upload(positionImport, nil, webtest.File{Field: "file", Name: "test.txt", Content: []byte("hi")}).AssertForbidden()
	permission := func(key string) int64 {
		return plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.positions."+key))
	}
	role := plugintest.GrantMemberPermissions(t, manager, permission("import"), permission("export"))
	member.Get(positionTemplate).AssertOK()
	member.Upload(positionImport, nil, webtest.File{Field: "file", Name: "test.txt", Content: []byte("hi")}).AssertUnprocessable()
	member.Upload(positionImport, nil, webtest.File{Field: "file", Name: "test.xlsx", Content: bytes.Repeat([]byte("a"), 12)}).AssertUnprocessable()
	client.AssertDatabaseCount("admin_excel_tasks", 0)

	id := taskID(t, member.PostJSON(positionExport, db.Values{}))
	if result := processExcel(t, client); result.Outcome != queue.Succeeded {
		t.Fatal(result)
	}
	client.Get(taskDownload(id)).AssertUnauthorized()
	member.Get(taskDownload(id)).AssertOK()
	manager.GetJSON(taskList).AssertOK().AssertJSONCount("data", 0)
	manager.Get(taskDownload(id)).AssertNotFound()
	taskID(t, member.PostJSON(positionExport, db.Values{}))

	roleURL := fmt.Sprintf("/admin/roles/%d", role)
	manager.PutJSON(roleURL, db.Values{"code": "reader", "name": "Reader", "permission_ids": []int64{}}).AssertOK()
	member.Get(taskDownload(id)).AssertOK()
	member.PostJSON(positionExport, nil).AssertForbidden()
	if result := processExcel(t, client); result.Outcome != queue.Failed {
		t.Fatal(result)
	}
	member.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 4).AssertJSONPath("data.0.error", "已无权限执行此任务").AssertJSONPath("data.1.can_download", true)
	member.GetJSON(inbox).AssertOK().AssertJSONPath("total", 2).AssertJSONPath("data.0.type", "excel.export.failed").
		AssertJSONPath("data.0.content", "已无权限执行此任务").AssertJSONPath("data.1.data.task_id", id)
	manager.GetJSON(inbox).AssertOK().AssertJSONPath("total", 0)
}

func TestExcelTaskProgress(t *testing.T) {
	client, manager := plugintest.Manager(t)
	queuetest.New(client)
	notifications := eventtest.New(client, eventtest.Only(events.Notify{}))
	id := taskID(t, manager.PostJSON(positionExport, db.Values{}))
	ctx := client.Context()
	store := system.Entry().Plugin.ExcelTaskStore
	jobCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	work, err := store.Start(jobCtx, id)
	if err != nil {
		t.Fatal(err)
	}
	defer work.Output.Close()
	work.Progress(excel.Result{Total: 1000, Succeeded: 1000})
	work.Progress(excel.Result{Total: 2000, Succeeded: 2000})
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 2).AssertJSONPath("data.0.total", 2000)
	if _, err := store.Start(ctx, id); err == nil {
		t.Fatal("duplicate claim")
	}
	cancel()
	work.Progress(excel.Result{Total: 2007, Succeeded: 2007})
	notifications.AssertNotDispatched[events.Notify]()
	if err := store.Fail(ctx, id, fmt.Errorf("private database details")); err != nil {
		t.Fatal(err)
	}
	if err := store.Fail(ctx, id, &excel.HeaderError{Kind: excel.MissingHeaderRow}); err != nil {
		t.Fatal(err)
	}
	if err := store.Complete(ctx, id, excel.Result{}); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 4).AssertJSONPath("data.0.total", 2007).AssertJSONPath("data.0.error", "任务执行失败，请联系管理员")
	notifications.AssertDispatchedTimes[events.Notify](1)
	notifications.AssertDispatched(func(n events.Notify) bool {
		return n.Key == fmt.Sprintf("excel:%d:terminal", id) && n.Content == "任务执行失败，请联系管理员"
	})
}

func TestExcelNotificationFailure(t *testing.T) {
	unavailable := errors.New("notification listener unavailable")
	options := plugintest.Options()
	options.Listeners = []laravel.Listener{
		laravel.Listen(func(context.Context, events.Notify) error { return unavailable }),
	}
	client := plugintest.SetupManager(t, testapp.New(t, options, laraveltest.FakeDisk("local")))
	manager := client.WithToken(admintest.Login(t, client, "manager", plugintest.Password))
	queuetest.New(client)
	id := taskID(t, manager.PostJSON(positionExport, db.Values{}))
	client.Attempt(exceltask.RunTask{TaskID: id}).AssertSucceeded()
	client.AssertReported(unavailable)
	manager.GetJSON(taskList).AssertOK().AssertJSONPath("data.0.status", 3).AssertJSONPath("data.0.can_download", true)
}

func TestExcelTaskIndexes(t *testing.T) {
	plugintest.AssertTableIndexes(t, plugintest.New(t).Context(), "admin_excel_tasks", []string{"id"}, []string{"creator_id", "id"})
}
