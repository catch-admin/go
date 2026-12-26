package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"plugins/admin/middleware"
	"plugins/system/handlers"
)

const (
	captchaPreview   = "admin.captcha-preview"
	storageProviders = "permission.file-storage-providers.index"
	scheduleHandlers = "permission.schedule-handlers.index"
)

// PermissionActions lists routes that reuse a different action's permission.
func PermissionActions() map[string]string {
	return map[string]string{
		captchaPreview:   "permission.settings.index",
		storageProviders: "permission.file-storages.index",
		scheduleHandlers: "permission.schedules.index",
	}
}

func Admin(route *routing.Router) {
	signedIn := route.Middleware(middleware.Authenticate{})
	signedIn.Get("/user/notifications", handlers.Notification{}.Index).Name("admin.notifications.index")
	signedIn.Get("/user/notifications/summary", handlers.NotificationSummary{}.Show).Name("admin.notifications.summary")
	signedIn.Put("/user/notifications/{id}/read", handlers.NotificationRead{}.Update).Name("admin.notifications.read")
	signedIn.Put("/user/notifications/read", handlers.NotificationBatchRead{}.Update).Name("admin.notifications.read-all")
	signedIn.Get("/excel-tasks", handlers.ExcelTask{}.Index).Name("admin.excel-tasks.index")

	logged := signedIn.Middleware(middleware.OperationLog{}).Name("permission.")
	logged.Get("/excel-tasks/{id}/download", handlers.ExcelDownload{}.Show).Name("excel-tasks.download")

	upload := logged.Prefix("/upload").Limits(web.Limits{Files: 1})
	upload.Post("/file", handlers.FileUpload{}.Store).Name("upload.file")
	upload.Post("/image", handlers.ImageUpload{}.Store).Name("upload.image")

	permission := logged.Middleware(middleware.Permission{})
	permission.Get("/files", handlers.File{}.Index).Name("files.index")
	permission.Get("/files/summary", handlers.FileSummary{}.Show).Name("files.summary")
	permission.Get("/files/{id}", handlers.File{}.Show).Name("files.show")
	permission.Get("/files/{id}/content", handlers.FileContent{}.Show).Name("files.download")
	permission.Put("/files/{id}", handlers.File{}.Update).Name("files.update")
	permission.Post("/file-moves", handlers.FileMove{}.Store).Name("files.move")
	permission.Post("/file-deletions", handlers.FileDeletion{}.Store).Name("files.destroy")

	folders := handlers.FileFolder{}
	permission.Post("/file-folders", folders.Store).Name("file-folders.store")
	permission.Put("/file-folders/{id}", folders.Update).Name("file-folders.update")
	permission.Delete("/file-folders/{id}", folders.Destroy).Name("file-folders.destroy")

	setting := handlers.Setting{}
	actions := PermissionActions()
	permission.Get("/settings", setting.Index).Name("settings.index")
	signedIn.Middleware(middleware.Permission{Action: actions[captchaPreview]}).
		Post("/settings/captcha/preview", handlers.CaptchaPreview{}.Store).Name(captchaPreview)
	signedIn.Middleware(middleware.RequiredOperationLog{}, middleware.Permission{}).
		Put("/settings/{group}", setting.Update).Name("permission.settings.update")

	signedIn.Middleware(middleware.Permission{Action: actions[storageProviders]}).
		Get("/file-storage-providers", handlers.FileStorageProvider{}.Index).Name(storageProviders)
	permission.Get("/file-storages", handlers.FileStorage{}.Index).Name("file-storages.index")
	// Storage settings and scheduled task parameters may contain private data.
	audited := signedIn.Middleware(middleware.RequiredOperationLog{}, middleware.Permission{}).Name("permission.")
	audited.Post("/file-storage-checks", handlers.FileStorageCheck{}.Store).Name("file-storage-checks.store")
	audited.Put("/file-storage-checks/{check}/completion", handlers.FileStorageCheck{}.Complete).Name("file-storage-checks.complete")
	audited.Post("/file-storages", handlers.FileStorage{}.Store).Name("file-storages.store")
	audited.Put("/file-storages/{id}", handlers.FileStorage{}.Update).Name("file-storages.update")
	audited.Put("/file-storages/{id}/default", handlers.DefaultFileStorage{}.Update).Name("file-storages.default")
	audited.Put("/file-storages/{id}/status", handlers.FileStorageStatus{}.Update).Name("file-storages.status")

	signedIn.Middleware(middleware.Permission{Action: actions[scheduleHandlers]}).
		Get("/schedule-handlers", handlers.ScheduleHandler{}.Index).Name(scheduleHandlers)
	schedules := handlers.Schedule{}
	permission.Get("/schedules", schedules.Index).Name("schedules.index")
	permission.Get("/schedule-runs", handlers.ScheduleRun{}.Index).Name("schedule-runs.index")
	audited.Post("/schedules", schedules.Store).Name("schedules.store")
	audited.Put("/schedules/{id}", schedules.Update).Name("schedules.update")
	audited.Put("/schedules/{id}/status", handlers.ScheduleStatus{}.Update).Name("schedules.enable")
	audited.Delete("/schedules/{id}", schedules.Destroy).Name("schedules.destroy")
	audited.Post("/schedules/{id}/runs", handlers.ScheduleRun{}.Store).Name("schedule-runs.store")

	dicts := handlers.Dict{}
	permission.Get("/dicts", dicts.Index).Name("dicts.index")
	permission.Post("/dicts", dicts.Store).Name("dicts.store")
	permission.Put("/dicts/{id}", dicts.Update).Name("dicts.update")
	permission.Put("/dicts/{id}/status", handlers.DictStatus{}.Update).Name("dicts.enable")
	permission.Delete("/dicts/{id}", dicts.Destroy).Name("dicts.destroy")

	items := handlers.DictItem{}
	permission.Get("/dicts/{dict}/items", items.Index).Name("dict-items.index")
	permission.Post("/dicts/{dict}/items", items.Store).Name("dict-items.store")
	permission.Put("/dicts/{dict}/items/{id}", items.Update).Name("dict-items.update")
	permission.Put("/dicts/{dict}/items/{id}/status", handlers.DictItemStatus{}.Update).Name("dict-items.enable")
	permission.Delete("/dicts/{dict}/items/{id}", items.Destroy).Name("dict-items.destroy")
	logged.Get("/dict-options/{code}", handlers.DictOption{}.Index).Name("dicts.options")

	logs := permission.Without(middleware.OperationLog{})
	logs.Get("/operation-logs", handlers.OperationLog{}.Index).Name("operation-logs.index")
	logs.Get("/login-logs", handlers.LoginLog{}.Index).Name("login-logs.index")

	plugins := handlers.Plugin{}
	permission.Get("/plugins", plugins.Index).Name("plugins.index")
	permission.Put("/plugins/{id}/enabled", plugins.Enable).Name("plugins.enable")
	permission.Delete("/plugins/{id}/enabled", plugins.Disable).Name("plugins.disable")
}
