package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/internal/settings"
)

type Login struct {
	Account  string `json:"account" description:"登录账号"`
	Password string `json:"password" description:"登录密码"`
	Remember bool   `json:"remember,omitempty" description:"是否保持登录"`
	Captcha  string `json:"captcha,omitempty" description:"登录验证码"`
}

func ValidateLogin(r *web.Request, captcha settings.Captcha) (Login, error) {
	captchaFormat := func(check rule.Check) validation.Rule {
		return check.Message("admin.auth.captcha_format")
	}
	var f Login
	err := r.ValidateInto(&f,
		rule.Field(&f.Account, rule.Bail, rule.Required, rule.Max(255)).Label("admin.auth.account"),
		rule.Field(&f.Password, rule.Bail, rule.Required, passwordBytes).Label("admin.auth.password"),
		rule.Field(&f.Captcha, rule.When(captcha.Enabled, rule.Bail,
			rule.Required,
			rule.When(captcha.Type == "digits", captchaFormat(rule.Digits(captcha.Length))),
			rule.When(captcha.Type == "letters", captchaFormat(rule.Size(captcha.Length)), captchaFormat(rule.ASCII), captchaFormat(rule.Alpha)),
			rule.When(captcha.Type == "mixed", captchaFormat(rule.Size(captcha.Length)), captchaFormat(rule.ASCII), captchaFormat(rule.AlphaNum)),
		)).Label("admin.auth.captcha"),
	)
	return f, err
}
