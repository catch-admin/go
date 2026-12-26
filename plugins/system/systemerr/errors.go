// Package systemerr defines public errors for the system plugin.
package systemerr

import (
	"net/http"
	"strings"

	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
)

var (
	UnknownPlugin = api.NewError(http.StatusNotFound, "system.plugin.unknown")

	DictNotEmpty      = api.NewError(http.StatusConflict, "system.dict.not_empty")
	DictCodeLocked    = api.FieldError("code", "system.dict.code_locked")
	DictCodeTaken     = api.FieldError("code", "system.dict.code_taken")
	DictOwnerInPath   = api.FieldError("dict_id", "system.dict.owner_in_path")
	DictOwnerLocked   = api.FieldError("dict_id", "system.dict.owner_locked")
	DictTooManyValues = api.FieldError("current_value", "system.dict.too_many_values")
	DictValueLocked   = api.FieldError("value", "system.dict.value_locked")
	DictValueTaken    = api.FieldError("value", "system.dict.value_taken")
	DictValueTooLong  = api.FieldError("current_value", "system.dict.value_too_long")

	FileInvalidExpiry  = api.NewError(http.StatusUnprocessableEntity, "system.file.invalid_expiry")
	FileInvalidFolder  = api.NewError(http.StatusUnprocessableEntity, "system.file.invalid_folder")
	FileInvalidName    = api.NewError(http.StatusUnprocessableEntity, "system.file.invalid_name")
	FileKeywordTooLong = api.NewError(http.StatusUnprocessableEntity, "system.file.keyword_too_long")
	FileNotFound       = api.NewError(http.StatusNotFound, "system.file.not_found")
	FilePrivateOnly    = api.NewError(http.StatusUnprocessableEntity, "system.file.private_only")

	FilterInvalidSize   = api.FieldError("size", "system.filter.invalid_size")
	FilterInvalidStatus = api.FieldError("status", "system.filter.invalid_status")

	FolderNameTaken = api.NewError(http.StatusUnprocessableEntity, "system.folder.name_taken")
	FolderNotEmpty  = api.NewError(http.StatusConflict, "system.folder.not_empty")

	ScheduleBusy           = api.NewError(http.StatusConflict, "system.schedule.busy")
	ScheduleInvalidID      = api.FieldError("schedule_id", "system.schedule.invalid_id")
	ScheduleInvalidRange   = api.FieldError("started_from", "system.schedule.invalid_range")
	ScheduleInvalidStatus  = api.FieldError("status", "system.schedule.invalid_status")
	ScheduleInvalidTrigger = api.FieldError("trigger", "system.schedule.invalid_trigger")

	SettingsAllowlistArray = api.NewError(http.StatusUnprocessableEntity, "system.settings.allowlist_array")
	SettingsInvalidIP      = api.NewError(http.StatusUnprocessableEntity, "system.settings.invalid_ip")
	SettingsActionsArray   = api.FieldError("exclude_actions", "system.settings.actions_array")
	SettingsFieldsArray    = api.FieldError("exclude_fields", "system.settings.fields_array")
	SettingsInvalidAction  = api.FieldError("exclude_actions", "system.settings.invalid_action")
	SettingsLoginRequired  = api.NewError(http.StatusUnprocessableEntity, "system.settings.login_required")

	StorageBucketTaken         = api.NewError(http.StatusUnprocessableEntity, "system.storage.bucket_taken")
	StorageCheckBusy           = api.NewError(http.StatusTooManyRequests, "system.storage.check_busy")
	StorageCheckExpired        = api.NewError(http.StatusConflict, "system.storage.check_expired")
	StorageCheckFailed         = api.NewError(http.StatusUnprocessableEntity, "system.storage.check_failed")
	StorageCheckRequired       = api.NewError(http.StatusUnprocessableEntity, "system.storage.check_required")
	StorageConflict            = api.NewError(http.StatusConflict, "system.storage.conflict")
	StorageCredentialsRequired = api.NewError(http.StatusUnprocessableEntity, "system.storage.credentials_required")
	StorageDefaultRequired     = api.NewError(http.StatusConflict, "system.storage.default_required")
	StorageDuplicate           = api.NewError(http.StatusUnprocessableEntity, "system.storage.duplicate")
	StorageInvalidProvider     = api.NewError(http.StatusUnprocessableEntity, "system.storage.invalid_provider")
	StorageLocalOnly           = api.NewError(http.StatusUnprocessableEntity, "system.storage.local_only")
	StorageNameRequired        = api.NewError(http.StatusUnprocessableEntity, "system.storage.name_required")
	StorageNameTaken           = api.NewError(http.StatusUnprocessableEntity, "system.storage.name_taken")
	StorageNotReady            = api.NewError(http.StatusConflict, "system.storage.not_ready")
	StorageOpenFailed          = api.NewError(http.StatusUnprocessableEntity, "system.storage.open_failed")
	StorageProviderLocked      = api.NewError(http.StatusUnprocessableEntity, "system.storage.provider_locked")
	StorageUnexpectedID        = api.NewError(http.StatusUnprocessableEntity, "system.storage.unexpected_id")
	StorageVisibilityLocked    = api.NewError(http.StatusUnprocessableEntity, "system.storage.visibility_locked")
)

func IPRequired(ip string) error {
	return api.NewError(http.StatusUnprocessableEntity, "system.settings.ip_required", "ip", ip)
}

func AccountsWithoutLogin(count int) error {
	return api.NewError(http.StatusUnprocessableEntity, "system.settings.login_blocked").WithCount(count)
}

func PluginConflict(conflict *plugin.ConflictError) error {
	switch conflict.Code {
	case plugin.MissingDependencies, plugin.ActiveDependents:
		return api.BusinessError("system.plugin."+conflict.Code, "plugins", strings.Join(conflict.Plugins, ", "))
	case plugin.SetupRequired, plugin.Permanent:
		return api.BusinessError("system.plugin." + conflict.Code)
	default:
		return api.BusinessError("system.plugin.conflict")
	}
}
