package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/internal/settings"
)

type Profile struct {
	id           int64
	upload       settings.Upload
	Username     string      `json:"username" description:"用户名"`
	Email        *string     `json:"email,omitempty" description:"邮箱"`
	Mobile       *string     `json:"mobile,omitempty" description:"手机号"`
	Avatar       *web.Upload `json:"avatar,omitempty" description:"头像文件"`
	RemoveAvatar bool        `json:"remove_avatar,omitempty" description:"是否移除头像"`
}

func ValidateProfile(r *web.Request, id int64) (Profile, error) {
	options, err := settings.UploadOptions(r)
	if err != nil {
		return Profile{}, err
	}
	f := Profile{id: id, upload: options}
	err = r.ValidateInto(&f)
	return f, err
}

func (f *Profile) Rules() validation.Rules {
	fields := accountFields(f.id, &f.Username, &f.Email, &f.Mobile, loginIdentifier(f.Email, f.Mobile))
	fields = append(fields,
		rule.Field(&f.Avatar, rule.Bail, rule.Image, rule.Max(min(f.upload.ImageKB, f.upload.FileKB)),
			rule.Mimes(f.upload.ImageExtensions...), rule.Mimes(f.upload.Extensions...)),
	)
	return validation.For(f, fields...)
}
