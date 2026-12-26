package settings

import (
	"context"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Login struct {
	Captcha        Captcha  `json:"captcha_settings" description:"登录验证码设置"`
	Expire         int      `json:"expire" description:"登录有效期，秒"`
	RememberExpire int      `json:"remember_expire" description:"记住登录的有效期，秒，0 表示关闭"`
	Methods        []string `json:"methods" description:"登录方式：username、email、mobile"`
	LoginLimit     int      `json:"login_limit" description:"每分钟登录次数上限"`
	SingleSession  bool     `json:"single_session" description:"是否只允许单个登录会话"`
}

type Captcha struct {
	Enabled    bool     `json:"enabled" description:"是否启用验证码"`
	Type       string   `json:"type" description:"digits 数字，letters 字母，mixed 混合"`
	Length     int      `json:"length" description:"验证码字符数"`
	Expire     int      `json:"expire" description:"验证码有效期，秒"`
	Font       string   `json:"font" description:"字体：sans、hand、bold"`
	Background string   `json:"background" description:"random 或十六进制颜色"`
	Lines      []string `json:"lines" request:"nullable" description:"干扰线样式：slim、sine、hollow"`
	Noise      int      `json:"noise" description:"噪点数量"`
}

var LoginOptions = laravel.Once(func(ctx context.Context) (Login, error) {
	return Read(ctx, "login", Login{
		Methods: []string{"username", "email", "mobile"},
		Expire:  28800, LoginLimit: 10, SingleSession: true,
		Captcha: Captcha{
			Enabled: true, Type: "digits", Length: 4, Expire: 120,
			Font: "sans", Background: "#EDF2FF", Lines: []string{"slim"}, Noise: 5,
		},
	})
})

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Captcha, rule.Required),
		rule.Field(&f.Expire, rule.Required, rule.Min(60), rule.Max(2592000)),
		rule.Field(&f.RememberExpire, rule.Bail, rule.Required, rule.Between(0, 2592000),
			rule.When(f.RememberExpire > 0, rule.GT(&f.Expire))),
		rule.Field(&f.SingleSession, rule.Required),
		rule.Field(&f.Methods, rule.Required, rule.Max(3), rule.Each(rule.Required, rule.In("username", "email", "mobile"), rule.Distinct)),
		rule.Field(&f.LoginLimit, rule.Required, rule.Min(1), rule.Max(1000)),
	)
}

func (f *Captcha) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled, rule.Required),
		rule.Field(&f.Type, rule.Required, rule.In("digits", "letters", "mixed")),
		rule.Field(&f.Length, rule.Required, rule.Between(4, 6)),
		rule.Field(&f.Expire, rule.Required, rule.Between(30, 600)),
		rule.Field(&f.Font, rule.Required, rule.In("sans", "hand", "bold")),
		rule.Field(&f.Background, rule.Required, rule.Regex(`^(random|#[0-9a-fA-F]{6})$`)),
		rule.Field(&f.Lines, rule.Present, rule.Max(3), rule.Each(rule.Required, rule.In("slim", "sine", "hollow"), rule.Distinct)),
		rule.Field(&f.Noise, rule.Required, rule.Between(0, 20)),
	)
}

func (f Login) Supports(email, mobile *string) bool {
	return slices.Contains(f.Methods, "username") ||
		email != nil && *email != "" && slices.Contains(f.Methods, "email") ||
		mobile != nil && *mobile != "" && slices.Contains(f.Methods, "mobile")
}
