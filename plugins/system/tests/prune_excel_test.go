package system_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"plugins/internal/plugintest"
	"plugins/system/commands"
	"plugins/system/enums"
	"plugins/system/models"
)

func TestPruneExcelFiles(t *testing.T) {
	client, _ := plugintest.Manager(t)
	client.FreezeSecond()
	completedAt := client.Now().UTC()
	ctx := client.Context()
	disk := client.Disk("local")
	const dir = "excel/2026/12/17/"
	add := func(status enums.ExcelStatus, source, output string) int64 {
		t.Helper()
		task := models.ExcelTask{Status: status, Disk: "local", Source: source, Output: output}
		if err := model.Create(ctx, &task); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{source, output} {
			if key == "" {
				continue
			}
			if err := storage.Use("local").Put(ctx, task.Disk+"/"+key, []byte("test")); err != nil {
				t.Fatal(err)
			}
			disk.AssertExists(task.Disk + "/" + key)
		}
		return task.ID
	}
	id := add(enums.ExcelCompleted, dir+"original.xlsx", dir+"result-1.xlsx")
	add(enums.ExcelCompleted, "", dir+"result-2.xlsx")
	add(enums.ExcelFailed, dir+"failed.xlsx", "")
	add(enums.ExcelRunning, dir+"running.xlsx", "")
	add(enums.ExcelPending, dir+"waiting.xlsx", "")
	add(enums.ExcelFailed, "files/keep.xlsx", "")
	client.Travel(8 * 24 * time.Hour)
	const recent = dir + "result-7.xlsx"
	add(enums.ExcelCompleted, "", recent)

	if err := commands.PruneExcelTask().Run(ctx); err != nil {
		t.Fatal(err)
	}
	const folder = "local/" + dir
	disk.AssertMissing(folder + "original.xlsx").AssertMissing(folder + "result-1.xlsx")
	disk.AssertMissing(folder + "result-2.xlsx").AssertMissing(folder + "failed.xlsx")
	disk.AssertExists(folder + "running.xlsx").AssertExists(folder + "waiting.xlsx").AssertExists("local/" + recent)
	disk.AssertExists("local/files/keep.xlsx")
	client.AssertDatabaseCount("admin_excel_tasks", 7)
	client.AssertDatabaseHas("admin_excel_tasks", db.Values{"id": id, "updated_at": completedAt, "status": enums.ExcelCompleted, "source": "", "output": ""})
}
