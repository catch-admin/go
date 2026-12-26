package middleware

import (
	"errors"
	"net/http"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"plugins/admin/events"
	"plugins/internal/settings"
)

type IPAllowlist struct{}

func (IPAllowlist) Handle(r *web.Request, next web.Next) *web.Response {
	if denied := checkIP(r); denied != nil {
		return denied
	}
	return next(r)
}

type LoginThrottle struct{}

func (LoginThrottle) Handle(r *web.Request, next web.Next) *web.Response {
	login, err := settings.LoginOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	response := middleware.ThrottlePerMinute(login.LoginLimit).WithBucket(r.Route().Name).Handle(r, next)
	if _, throttled := errors.AsType[*rate.TooManyAttemptsError](response.Cause()); throttled {
		events.Dispatch(r.Context(), events.LoginThrottled{IP: r.IP()})
	}
	return response
}

func checkIP(r *web.Request) *web.Response {
	security, err := settings.SecurityOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	if !security.AllowsIP(r.IP()) {
		return web.Abort(http.StatusForbidden)
	}
	return nil
}
