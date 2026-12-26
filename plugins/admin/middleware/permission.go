package middleware

import (
	"cmp"

	"go.laravel.com/web"

	"plugins/admin/auth"
)

type Permission struct{ Action string }

func (p Permission) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, cmp.Or(p.Action, r.Route().Name)); err != nil {
		return web.Fail(err)
	}
	return next(r)
}
