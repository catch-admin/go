package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/internal/settings"
	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/options"
)

type Setting struct{}

type SettingDetail struct {
	options.Settings
	Limits options.SettingLimits `json:"limits"`
}

func (Setting) Show(r *web.Request) *web.Response {
	config, err := options.Current(r)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(SettingDetail{config, options.Limits()})
}

func (Setting) Update(r *web.Request) *web.Response {
	config, err := requests.ValidateSettings(r)
	if err != nil {
		return api.Fail(err)
	}
	if err := settings.Set(r, "monitor", config); err != nil {
		return api.Fail(err)
	}
	return api.OK(config)
}
