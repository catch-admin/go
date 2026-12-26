package handlers

import (
	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/internal/settings"
)

type Config struct{}

type ClientConfig struct {
	Timezone string `json:"timezone"`
	Basic    struct {
		Name          string `json:"name"`
		Logo          string `json:"logo"`
		Favicon       string `json:"favicon"`
		DefaultAvatar string `json:"default_avatar"`
	} `json:"basic"`
	Login struct {
		Methods []string `json:"methods"`
	} `json:"login"`
	Security struct {
		MinLength        int  `json:"min_length"`
		RequireDigit     bool `json:"require_digit"`
		RequireUppercase bool `json:"require_uppercase"`
		RequireLowercase bool `json:"require_lowercase"`
		RequireSymbol    bool `json:"require_symbol"`
	} `json:"security"`
	Upload struct {
		FileKB          int      `json:"file_kb"`
		ImageKB         int      `json:"image_kb"`
		AvatarKB        int      `json:"avatar_kb"`
		Extensions      []string `json:"extensions"`
		ImageExtensions []string `json:"image_extensions"`
	} `json:"upload"`
}

// Show returns only the settings used by signed-in clients.
func (Config) Show(r *web.Request) *web.Response {
	basic, err := settings.Branding(r)
	if err != nil {
		return api.Fail(err)
	}
	login, err := settings.LoginOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	security, err := settings.SecurityOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	upload, err := settings.UploadOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	data := ClientConfig{Timezone: catchadmin.Location(r).String()}
	data.Basic.Name, data.Basic.Logo = basic.Name, basic.Logo
	data.Basic.Favicon, data.Basic.DefaultAvatar = basic.Favicon, basic.DefaultAvatar
	data.Login.Methods = login.Methods
	data.Security.MinLength = security.MinLength
	data.Security.RequireDigit = security.RequireDigit
	data.Security.RequireUppercase = security.RequireUppercase
	data.Security.RequireLowercase = security.RequireLowercase
	data.Security.RequireSymbol = security.RequireSymbol
	data.Upload.FileKB, data.Upload.ImageKB, data.Upload.AvatarKB = upload.FileKB, upload.ImageKB, upload.AvatarKB
	data.Upload.Extensions, data.Upload.ImageExtensions = upload.FileExtensions(), upload.ImageExtensions
	return api.OK(data).WithHeader("Cache-Control", "no-store")
}
