package routes

import (
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"plugins/admin/middleware"
	"plugins/monitor/handlers"
)

func Admin(router *routing.Router) {
	signedIn := router.Prefix("/monitor").Name("monitor.").Middleware(middleware.Authenticate{}, web.MiddlewareFunc(noStore))
	group := signedIn.Middleware(middleware.Permission{})
	logged := signedIn.Middleware(middleware.OperationLog{}, middleware.Permission{})
	group.Get("/settings", handlers.Setting{}.Show).Name("settings.show")
	signedIn.Middleware(middleware.RequiredOperationLog{}, middleware.Permission{}).
		Put("/settings", handlers.Setting{}.Update).Name("settings.update")
	group.Get("/overview", handlers.Overview{}.Show).Name("overview.show")
	group.Get("/sessions", handlers.Session{}.Index).Name("sessions.index")
	group.Get("/sessions/summary", handlers.SessionSummary{}.Show).Name("sessions.summary")
	group.Get("/sessions/{id}", handlers.Session{}.Show).Name("sessions.show")
	group.Get("/server", handlers.Server{}.Show).Name("server.show")
	group.Get("/cache", handlers.Cache{}.Show).Name("cache.show")
	group.Get("/queues", handlers.Queue{}.Show).Name("queues.show")
	group.Get("/failed-jobs", handlers.FailedJob{}.Index).Name("failed-jobs.index")
	group.Get("/audit-events", handlers.AuditEvent{}.Index).Name("audit.index")
	group.Get("/audit-events/summary", handlers.AuditSummary{}.Show).Name("audit.summary")
	group.Get("/audit-events/{no}", handlers.AuditEvent{}.Show).Name("audit.show")

	logged.Post("/audit-analyses", handlers.AuditAnalysis{}.Store).Name("audit.analyze").
		Middleware(laravelmiddleware.ThrottlePerMinute(2).WithBucket("monitor.audit.analyze"))
	logged.Post("/audit-events/{no}/actions", handlers.AuditAction{}.Store).Name("audit.handle")

	handler := handlers.AuditRule{}
	read := group.Prefix("/audit-rules").Name("audit-rules.")
	read.Get("", handler.Index).Name("index")
	read.Get("/options", handlers.AuditRuleOptions{}.Index).Name("options")
	read.Get("/{id}", handler.Show).Name("show")
	rules := logged.Prefix("/audit-rules").Name("audit-rules.")
	rules.Post("", handler.Store).Name("store")
	rules.Put("/{id}", handler.Update).Name("update")
	rules.Delete("/{id}", handler.Destroy).Name("destroy")
	rules.Put("/{id}/enabled", handlers.AuditRuleStatus{}.Update).Name("enable")
	group.Post("/audit-rule-previews", handlers.AuditRulePreview{}.Store).Name("audit-rules.preview")
}

func noStore(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("Cache-Control", "no-store")
}
