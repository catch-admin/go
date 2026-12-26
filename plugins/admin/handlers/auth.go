package handlers

import (
	"errors"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/auth"
	"plugins/admin/events"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
	"plugins/internal/settings"
)

func Login(r *web.Request) *web.Response {
	options, err := settings.LoginOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	form, err := requests.ValidateLogin(r, options.Captcha)
	if err != nil {
		return api.Fail(err)
	}

	if !options.Captcha.Enabled {
		return issueToken(r, form)
	}

	id := r.CookieValue(captchaCookie)
	if id == "" {
		return api.Fail(adminerr.InvalidCaptcha)
	}
	valid, err := auth.VerifyCaptcha(r, id, form.Captcha)
	if err != nil {
		return api.Fail(err)
	}
	if !valid {
		return api.Fail(adminerr.InvalidCaptcha).WithCookie(clearCaptcha(r))
	}
	return issueToken(r, form).WithCookie(clearCaptcha(r))
}

func issueToken(r *web.Request, form requests.Login) *web.Response {
	events.Dispatch(r.Context(), events.AttemptingLogin{Account: form.Account, IP: r.IP(), Remember: form.Remember})
	admin, err := auth.Validate(r, form.Account, form.Password)
	if err != nil {
		return loginFailed(r, form.Account, err)
	}
	events.Dispatch(r.Context(), events.CredentialsValidated{AdminID: admin.ID(), IP: r.IP()})
	token, err := auth.CreateToken(r, admin, r.IP(), form.Remember)
	if err != nil {
		return loginFailed(r, form.Account, err)
	}
	events.Dispatch(r.Context(), events.LoggedIn{
		AdminID: admin.ID(), Account: form.Account, IP: r.IP(), UserAgent: r.UserAgent(),
		Remember: form.Remember, LoginAt: date.Now(r).UTC(),
	})
	return api.OK(auth.LoginResult{Token: token}).WithHeader("Cache-Control", "no-store")
}

func loginFailed(r *web.Request, account string, err error) *web.Response {
	if failure, ok := errors.AsType[*auth.LoginFailure](err); ok {
		events.Dispatch(r.Context(), events.LoginFailed{
			AdminID: failure.AdminID, Account: account, IP: r.IP(),
			UserAgent: r.UserAgent(), FailedAt: date.Now(r).UTC(),
		})
		return api.Fail(adminerr.LoginRejected)
	}
	if errors.Is(err, adminerr.LoginThrottled) {
		events.Dispatch(r.Context(), events.LoginThrottled{Account: account, IP: r.IP()})
	}
	return api.Fail(err)
}

func Logout(r *web.Request) *web.Response {
	token := auth.CurrentToken(r)
	if token == nil {
		return api.Fail(adminerr.InvalidCredentials)
	}
	if err := token.Revoke(r); err != nil {
		return api.Fail(err)
	}
	events.Dispatch(r.Context(), events.LoggedOut{AdminID: models.CurrentAdmin(r).ID, IP: r.IP(), LogoutAt: date.Now(r).UTC()})
	return api.OK(nil)
}
