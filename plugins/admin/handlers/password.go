package handlers

import (
	"context"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/auth"
	"plugins/admin/events"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
)

type Password struct{}

func (Password) Update(r *web.Request) *web.Response {
	form, err := r.Validate[requests.Password]()
	if err != nil {
		return api.Fail(err)
	}
	admin := models.CurrentAdmin(r)

	// The token guard omits the password hash.
	account := models.ActiveAdmins().WhereEq("id", admin.ID)
	stored, err := account.Value[string](db.Writer(r), "password")
	if err != nil {
		return api.Fail(err)
	}
	if !hash.Check(form.CurrentPassword, stored) {
		return api.Fail(adminerr.CurrentPasswordIncorrect)
	}
	if form.CurrentPassword == form.Password {
		return api.Fail(adminerr.PasswordUnchanged)
	}
	password, err := hash.Make(r, form.Password)
	if err != nil {
		return api.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		updated, err := account.WhereEq("password", stored).Update(ctx, db.Values{"password": password})
		if err != nil {
			return err
		}
		if updated == 0 {
			return adminerr.IncorrectPassword
		}
		return revokeAfterAccountChange(r.WithContext(ctx), admin.ID, true)
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

// Remove the caller's session separately so only other devices count towards the event.
func revokeAfterAccountChange(r *web.Request, id int64, passwordChanged bool) error {
	ctx := r.Context()
	actor := models.CurrentAdmin(r)
	if token := auth.CurrentToken(r); actor.ID == id && token != nil {
		if err := token.Revoke(ctx); err != nil {
			return err
		}
	}
	if passwordChanged {
		events.Dispatch(ctx, events.PasswordChanged{AdminID: id, ActorID: actor.ID})
	}
	return auth.RevokeAllTokens(ctx, id)
}
