// Package monitorerr defines shared errors for the monitor plugin.
package monitorerr

import (
	"errors"
	"fmt"
	"net/http"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"plugins/monitor/internal/options"
)

var (
	JobStorageDisabled      = api.NewError(http.StatusConflict, "monitor.queue.storage_disabled")
	SessionNotFound         = api.NewError(http.StatusNotFound, "monitor.session.not_found")
	EventChanged            = api.NewError(http.StatusConflict, "monitor.event.changed")
	OpenEventExists         = api.NewError(http.StatusConflict, "monitor.event.open_exists")
	CannotDeleteBuiltinRule = api.NewError(http.StatusUnprocessableEntity, "monitor.rule.builtin")

	InvalidReplayInterval = fmt.Errorf("interval must be positive and at most %d days", options.MaxReplayDays)
	InvalidAuditLevel     = errors.New("invalid audit level")
	AuditKeyRequired      = errors.New("audit requires APP_KEY for anonymous account grouping")
	CursorChanged         = errors.New("audit scan progress changed concurrently")
)

func InvalidFields(fields validation.Errors) error {
	if len(fields) == 0 {
		return nil
	}
	return &web.InputError{Fields: fields}
}

// A broken stored rule is a server fault even when the same check returns 422 for a draft.
func InvalidStoredRule(key string, reason error) error {
	return web.Errorf(http.StatusInternalServerError, "invalid audit rule %q: %w", key, reason)
}
