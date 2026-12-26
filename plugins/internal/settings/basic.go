package settings

import (
	"context"
	"net/url"
	"strings"
	"unicode"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Basic struct {
	Name            string `json:"name" description:"系统名称"`
	Logo            string `json:"logo" request:"nullable" description:"系统标志"`
	Favicon         string `json:"favicon" request:"nullable" description:"浏览器图标"`
	DefaultAvatar   string `json:"default_avatar" request:"nullable" description:"默认头像"`
	LoginBackground string `json:"login_background" request:"nullable" description:"登录页背景"`
	LoginSubtitle   string `json:"login_subtitle" request:"nullable" description:"登录页副标题"`
	Copyright       string `json:"copyright" request:"nullable" description:"版权信息"`
	Recovery        string `json:"recovery" request:"nullable" description:"找回密码提示"`
	Announcement    string `json:"announcement" request:"nullable" description:"系统公告"`
}

var Branding = laravel.Once(func(ctx context.Context) (Basic, error) {
	return Read(ctx, "basic", Basic{Name: "CatchAdmin"})
})

func (f *Basic) Rules() validation.Rules {
	image := rule.Func(func(ctx context.Context, field validation.Field) error {
		if !ImageAddress(field.String()) {
			return field.Fail("system.settings.invalid_image")
		}
		return nil
	})
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(64)),
		rule.Field(&f.Logo, rule.Present, rule.Max(512), image),
		rule.Field(&f.Favicon, rule.Present, rule.Max(512), image),
		rule.Field(&f.DefaultAvatar, rule.Present, rule.Max(512), image),
		rule.Field(&f.LoginBackground, rule.Present, rule.Max(512), image),
		rule.Field(&f.LoginSubtitle, rule.Present, rule.Max(120)),
		rule.Field(&f.Copyright, rule.Present, rule.Max(160)),
		rule.Field(&f.Recovery, rule.Present, rule.Max(255)),
		rule.Field(&f.Announcement, rule.Present, rule.Max(500)),
	)
}

func ImageAddress(value string) bool {
	if value == "" {
		return true
	}
	if strings.Contains(value, "\\") || strings.ContainsFunc(value, unicode.IsSpace) {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.User != nil {
		return false
	}
	if strings.HasPrefix(value, "/") {
		return len(value) > 1 && !strings.HasPrefix(value, "//")
	}
	return u.Scheme == "https" && u.Hostname() != ""
}
