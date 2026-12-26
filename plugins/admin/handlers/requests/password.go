package requests

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/internal/settings"
)

type Password struct {
	CurrentPassword      string `json:"current_password" description:"当前密码"`
	Password             string `json:"password" description:"新密码"`
	PasswordConfirmation string `json:"password_confirmation" description:"再次输入新密码"`
}

func (f *Password) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Bail, rule.Required, passwordBytes).Label("admin.auth.password"),
		rule.Field(&f.Password, rule.Bail, rule.Required, passwordBytes, newPassword, rule.Confirmed).Label("admin.auth.password"),
	)
}

var passwordBytes = hash.Password.Message("admin.password.max_bytes")

var newPassword = rule.Func(func(ctx context.Context, field validation.Field) error {
	policy, err := settings.SecurityOptions(ctx)
	if err != nil {
		return err
	}
	if err := rule.Min(policy.MinLength).Validate(ctx, field); err != nil {
		return err
	}
	value := field.String()
	switch {
	case policy.RequireDigit && !strings.ContainsFunc(value, unicode.IsDigit):
		return field.Fail("admin.password.digit")
	case policy.RequireUppercase && !strings.ContainsFunc(value, unicode.IsUpper):
		return field.Fail("admin.password.upper")
	case policy.RequireLowercase && !strings.ContainsFunc(value, unicode.IsLower):
		return field.Fail("admin.password.lower")
	case policy.RequireSymbol && !strings.ContainsFunc(value, func(ch rune) bool { return unicode.IsPunct(ch) || unicode.IsSymbol(ch) }):
		return field.Fail("admin.password.symbol")
	}
	return nil
})
