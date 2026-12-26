package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_16_000000_create_admin_dicts", Run: createAdminDicts},
	{Name: "2026_12_16_000001_create_admin_dict_items", Run: createAdminDictItems},
	{Name: "2026_12_16_000002_create_admin_file_storages", Run: createAdminFileStorages},
	{Name: "2026_12_16_000003_create_admin_file_folders", Run: createAdminFileFolders},
	{Name: "2026_12_16_000004_create_admin_files", Run: createAdminFiles},
	{Name: "2026_12_16_000005_create_admin_excel_tasks", Run: createAdminExcelTasks},
	{Name: "2026_12_17_000001_create_admin_notifications", Run: createAdminNotifications},
	{Name: "2026_12_18_122602_create_admin_schedules", Run: createAdminSchedules},
	{Name: "2026_12_18_122603_create_admin_schedule_runs", Run: createAdminScheduleRuns},
}
