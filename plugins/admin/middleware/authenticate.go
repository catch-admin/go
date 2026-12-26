package middleware

import (
	"go.catchadmin.com/catchadmin/access"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	adminauth "plugins/admin/auth"
	"plugins/admin/events"
	"plugins/admin/models"
)

type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	if denied := checkIP(r); denied != nil {
		return denied
	}
	return auth.Via(adminauth.Identify).Handle(r, func(r *web.Request) *web.Response {
		id := auth.ID(r)
		if id == "" {
			return web.Fail(adminerr.EmptySubjectID)
		}
		r = r.WithContext(access.WithSubject(r.Context(), &access.Subject{ID: id}))
		events.Dispatch(r.Context(), events.UserAuthenticated{AdminID: models.CurrentAdmin(r).ID, IP: r.IP(), Route: r.Route().Name})
		return next(r)
	})
}
