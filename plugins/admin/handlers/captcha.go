package handlers

import (
	"net/http"
	"path"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/internal/settings"
)

const captchaCookie = "admin_captcha"

func clearCaptcha(r *web.Request) *http.Cookie {
	c := cookie.Forget(captchaCookie)
	c.Path = path.Dir(r.Route().URI)
	return c
}

type Captcha struct{}

type LoginChallenge struct {
	Branding       settings.Basic `json:"branding"`
	Methods        []string       `json:"methods"`
	RememberExpire int            `json:"remember_expire"`
	Captcha        bool           `json:"captcha"`
	CaptchaType    string         `json:"captcha_type"`
	Image          string         `json:"image"`
}

func (Captcha) Show(r *web.Request) *web.Response {
	branding, err := settings.Branding(r)
	if err != nil {
		return api.Fail(err)
	}
	login, err := settings.LoginOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	options := login.Captcha
	data := LoginChallenge{
		Branding: branding, Methods: login.Methods, RememberExpire: login.RememberExpire,
		Captcha: options.Enabled, CaptchaType: options.Type,
	}
	if !options.Enabled {
		return api.OK(data).WithHeader("Cache-Control", "no-store").WithCookie(clearCaptcha(r))
	}

	challenge, err := auth.NewCaptcha(options)
	if err != nil {
		return api.Fail(err)
	}
	ttl := time.Duration(options.Expire) * time.Second
	id, err := challenge.Store(r, ttl)
	if err != nil {
		return api.Fail(err)
	}
	c := cookie.New(captchaCookie, id, ttl)
	c.Path = path.Dir(r.Route().URI)
	c.SameSite = http.SameSiteLaxMode
	data.Image = challenge.Image
	return api.OK(data).WithHeader("Cache-Control", "no-store").WithCookie(c)
}
