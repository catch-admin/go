package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/internal/settings"
)

type CaptchaPreview struct{}

func (CaptchaPreview) Store(r *web.Request) *web.Response {
	options, err := r.Validate[settings.Captcha]()
	if err != nil {
		return api.Fail(err)
	}
	preview, err := auth.NewCaptcha(options)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(preview).WithHeader("Cache-Control", "no-store")
}
