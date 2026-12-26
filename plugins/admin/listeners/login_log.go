package listeners

import (
	"context"
	"net/netip"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/events"
	"plugins/admin/models"
)

func RecordLogin(ctx context.Context, e events.LoggedIn) error {
	return saveLoginLog(ctx, models.LoginLog{
		AdminID: &e.AdminID, Account: e.Account, IP: e.IP,
		Status: enums.LoginSucceeded, LoginAt: e.LoginAt,
	}, e.UserAgent)
}

func RecordLoginFailure(ctx context.Context, e events.LoginFailed) error {
	return saveLoginLog(ctx, models.LoginLog{
		AdminID: e.AdminID, Account: e.Account, IP: e.IP,
		Status: enums.LoginFailed, LoginAt: e.FailedAt,
		Message: new(lang.Get(ctx, adminerr.LoginFailed)),
	}, e.UserAgent)
}

func saveLoginLog(ctx context.Context, entry models.LoginLog, userAgent string) error {
	if ip, err := netip.ParseAddr(entry.IP); err == nil {
		switch {
		case ip.IsLoopback():
			entry.Location = new("本机")
		case ip.IsPrivate():
			entry.Location = new("内网")
		}
	}
	entry.Browser, entry.Platform = parseUserAgent(userAgent)
	return model.Create(ctx, &entry)
}

func parseUserAgent(ua string) (browser, platform *string) {
	ua = strings.ToLower(ua)
	switch {
	case strings.Contains(ua, "edg/"), strings.Contains(ua, "edga/"), strings.Contains(ua, "edgios/"):
		browser = new("Edge")
	case strings.Contains(ua, "opr/"), strings.Contains(ua, "opera"):
		browser = new("Opera")
	case strings.Contains(ua, "firefox/"), strings.Contains(ua, "fxios/"):
		browser = new("Firefox")
	case strings.Contains(ua, "chrome/"), strings.Contains(ua, "crios/"):
		browser = new("Chrome")
	case strings.Contains(ua, "safari/"):
		browser = new("Safari")
	case strings.Contains(ua, "msie"), strings.Contains(ua, "trident/"):
		browser = new("IE")
	}
	switch {
	case strings.Contains(ua, "iphone"), strings.Contains(ua, "ipad"):
		platform = new("iOS")
	case strings.Contains(ua, "android"):
		platform = new("Android")
	case strings.Contains(ua, "windows"):
		platform = new("Windows")
	case strings.Contains(ua, "macintosh"):
		platform = new("macOS")
	case strings.Contains(ua, "linux"):
		platform = new("Linux")
	}
	return browser, platform
}
