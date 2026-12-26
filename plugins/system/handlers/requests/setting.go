package requests

import (
	"net/netip"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/middleware"
	"plugins/admin/models"
	"plugins/internal/settings"
	"plugins/system/systemerr"
)

func ValidateSecuritySettings(r *web.Request) (settings.Security, error) {
	in, err := r.Validate[settings.Security]()
	if err != nil {
		return in, err
	}
	return in, checkIP(in, r.IP())
}

func checkIP(f settings.Security, ip string) error {
	if f.IPAllowlist == nil {
		return systemerr.SettingsAllowlistArray
	}
	for _, entry := range f.IPAllowlist {
		if _, err := netip.ParseAddr(entry); err != nil {
			if _, err := netip.ParsePrefix(entry); err != nil {
				return systemerr.SettingsInvalidIP
			}
		}
	}
	if !f.AllowsIP(ip) {
		return systemerr.IPRequired(ip)
	}
	return nil
}

func ValidateLoginSettings(r *web.Request) (settings.Login, error) {
	in, err := r.Validate[settings.Login]()
	if err != nil {
		return in, err
	}
	return in, checkLoginMethods(r, in)
}

func checkLoginMethods(r *web.Request, f settings.Login) error {
	if slices.Contains(f.Methods, "username") {
		return nil
	}
	account := models.CurrentAdmin(r)
	if !f.Supports(account.Email, account.Mobile) {
		return systemerr.SettingsLoginRequired
	}
	current, err := settings.LoginOptions(r)
	if err != nil || slices.Equal(current.Methods, f.Methods) {
		return err
	}
	missing := models.ActiveAdmins()
	for _, field := range []string{"email", "mobile"} {
		if slices.Contains(f.Methods, field) {
			missing = missing.WhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
				return q.WhereNull(field).OrWhereEq(field, "")
			})
		}
	}
	count, err := missing.Count(db.Writer(r))
	if err != nil {
		return err
	}
	if count > 0 {
		return systemerr.AccountsWithoutLogin(count)
	}
	return nil
}

func ValidateLogSettings(r *web.Request) (settings.OperationLog, error) {
	in, err := r.Validate[settings.OperationLog]()
	if err != nil {
		return in, err
	}
	if in.ExcludeActions == nil {
		return in, systemerr.SettingsActionsArray
	}
	if in.ExcludeFields == nil {
		return in, systemerr.SettingsFieldsArray
	}
	if len(in.ExcludeActions) == 0 {
		return in, nil
	}
	actions, err := middleware.LogActions(r)
	if err != nil {
		return in, err
	}
	for _, action := range in.ExcludeActions {
		if !slices.Contains(actions, action) {
			return in, systemerr.SettingsInvalidAction
		}
	}
	return in, nil
}
