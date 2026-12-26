package settings

import (
	"context"
	"net/netip"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Security struct {
	MinLength        int      `json:"min_length" description:"密码最短长度"`
	RequireDigit     bool     `json:"require_digit" description:"必须含数字"`
	RequireUppercase bool     `json:"require_uppercase" description:"必须含大写字母"`
	RequireLowercase bool     `json:"require_lowercase" description:"必须含小写字母"`
	RequireSymbol    bool     `json:"require_symbol" description:"必须含符号"`
	LockAttempts     int      `json:"lock_attempts" description:"触发锁定的登录失败次数"`
	LockMinutes      int      `json:"lock_minutes" description:"锁定分钟数"`
	IPAllowlist      []string `json:"ip_allowlist" description:"允许登录的 IP 列表"`
}

var SecurityOptions = laravel.Once(func(ctx context.Context) (Security, error) {
	return Read(ctx, "security", Security{MinLength: 8, LockMinutes: 15, IPAllowlist: []string{}})
})

func (f *Security) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RequireDigit, rule.Required),
		rule.Field(&f.RequireUppercase, rule.Required),
		rule.Field(&f.RequireLowercase, rule.Required),
		rule.Field(&f.RequireSymbol, rule.Required),
		rule.Field(&f.MinLength, rule.Required, rule.Min(8), rule.Max(72)),
		rule.Field(&f.LockAttempts, rule.Required, rule.Min(0), rule.Max(100)),
		rule.Field(&f.LockMinutes, rule.Required, rule.Min(1), rule.Max(1440)),
		rule.Field(&f.IPAllowlist, rule.Present, rule.Max(128), rule.Each(rule.Required, rule.Max(64), rule.Distinct)),
	)
}

func (f Security) AllowsIP(ip string) bool {
	if len(f.IPAllowlist) == 0 {
		return true
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	for _, entry := range f.IPAllowlist {
		if a, err := netip.ParseAddr(entry); err == nil && a.Unmap() == addr.Unmap() {
			return true
		}
		if prefix, err := netip.ParsePrefix(entry); err == nil && prefix.Contains(addr.Unmap()) {
			return true
		}
	}
	return false
}
