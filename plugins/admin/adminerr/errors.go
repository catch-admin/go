// Package adminerr defines shared errors for the admin plugin.
package adminerr

import (
	"errors"
	"net/http"

	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

var (
	EmptySubjectID     = errors.New("admin: empty subject ID")
	InvalidCredentials = &web.Error{Status: http.StatusUnauthorized}
	LoginRejected      = api.NewError(http.StatusUnauthorized, LoginFailed)

	MenuSyncFailed   = errors.New("failed to sync plugin menu")
	ActionSyncFailed = errors.New("failed to sync plugin permission")

	SuperAdminRequired     = api.NewError(http.StatusForbidden, "admin.auth.super_admin_required")
	CannotDeleteSuperAdmin = api.NewError(http.StatusForbidden, "admin.account.cannot_delete_super_admin")
	ParentNotFound         = api.NewError(http.StatusUnprocessableEntity, "admin.tree.parent_not_found")
	ParentCycle            = api.NewError(http.StatusUnprocessableEntity, "admin.tree.parent_cycle")
	InvalidParentType      = api.NewError(http.StatusUnprocessableEntity, "admin.tree.invalid_parent_type")

	UndeclaredPermissionKey = api.NewError(http.StatusUnprocessableEntity, "admin.menu.undeclared_permission")
	UnknownPluginComponent  = api.NewError(http.StatusUnprocessableEntity, "admin.menu.unknown_component")
	ComponentPluginMismatch = api.NewError(http.StatusUnprocessableEntity, "admin.menu.component_mismatch")
	InvalidMenuPath         = api.NewError(http.StatusUnprocessableEntity, "admin.menu.invalid_path")
	InvalidMenuLink         = api.NewError(http.StatusUnprocessableEntity, "admin.menu.invalid_link")
	UnexpectedComponent     = api.NewError(http.StatusUnprocessableEntity, "admin.menu.unexpected_component")
	UnexpectedPermissionKey = api.NewError(http.StatusUnprocessableEntity, "admin.menu.unexpected_permission")
	IncompletePage          = api.NewError(http.StatusUnprocessableEntity, "admin.menu.incomplete_page")
	InvalidAction           = api.NewError(http.StatusUnprocessableEntity, "admin.menu.invalid_action")
	InvalidIframePath       = api.NewError(http.StatusUnprocessableEntity, "admin.menu.invalid_iframe")
	InvalidExternalPath     = api.NewError(http.StatusUnprocessableEntity, "admin.menu.invalid_external")

	DepartmentNotFound        = api.NewError(http.StatusUnprocessableEntity, "admin.department.not_found")
	CustomDepartmentsRequired = api.NewError(http.StatusUnprocessableEntity, "admin.department.custom_required")
	UnexpectedDepartments     = api.NewError(http.StatusUnprocessableEntity, "admin.department.unexpected")
	DepartmentOutsideScope    = api.NewError(http.StatusForbidden, "admin.department.outside_scope")

	PositionNotFound        = api.NewError(http.StatusUnprocessableEntity, "admin.position.not_found")
	RoleNotFound            = api.NewError(http.StatusUnprocessableEntity, "admin.role.not_found")
	UnknownParentRole       = api.NewError(http.StatusUnprocessableEntity, "admin.role.parent_not_found")
	RoleCycle               = api.NewError(http.StatusUnprocessableEntity, "admin.role.cycle")
	PermissionNotFound      = api.NewError(http.StatusUnprocessableEntity, "admin.role.permission_not_found")
	PermissionOutsideParent = api.NewError(http.StatusUnprocessableEntity, "admin.role.permission_outside_parent")

	IncorrectPassword        = api.NewError(http.StatusUnprocessableEntity, "admin.password.incorrect")
	CurrentPasswordIncorrect = api.FieldError("current_password", "admin.password.incorrect")
	InvalidCaptcha           = api.FieldError("captcha", "admin.auth.invalid_captcha")

	CannotDisableSelf           = api.BusinessError("admin.account.cannot_disable_self")
	RouteAlreadyExists          = api.BusinessError("admin.menu.route_exists")
	NodeTypeOrKeyChanged        = api.BusinessError("admin.menu.identity_changed")
	ImportedNodeIdentityChanged = api.BusinessError("admin.menu.imported_identity_changed")
	RoleHasChildren             = api.BusinessError("admin.role.has_children")
	MenuHasChildren             = api.BusinessError("admin.menu.has_children")
	DepartmentHasChildren       = api.BusinessError("admin.department.has_children")
	DepartmentInUse             = api.BusinessError("admin.department.in_use")

	PasswordUnchanged = api.FieldError("password", "admin.password.unchanged")
	LoginThrottled    = api.NewError(http.StatusTooManyRequests, "admin.auth.throttled")
)

func InvalidMenuMeta(err error) error {
	key := "admin.menu.invalid_meta"
	switch {
	case errors.Is(err, plugin.ErrMenuLink):
		key = "admin.menu.invalid_url"
	case errors.Is(err, plugin.ErrMenuLinkPort):
		key = "admin.menu.invalid_port"
	case errors.Is(err, plugin.ErrMenuActivePath):
		key = "admin.menu.invalid_active_path"
	case errors.Is(err, plugin.ErrMenuTextBadge):
		key = "admin.menu.badge_too_long"
	}
	return errors.Join(api.NewError(http.StatusUnprocessableEntity, key), err)
}

func InvalidField(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)
	return &web.InputError{Fields: fields}
}
