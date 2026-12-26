// Package events defines the admin plugin's public authentication events.
package events

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/event"
)

// AttemptingLogin follows form and captcha validation.
type AttemptingLogin struct {
	Account  string
	IP       string
	Remember bool
}

// LoginThrottled has an empty Account when the IP limit blocked the request before parsing.
type LoginThrottled struct {
	IP      string
	Account string
}

// CredentialsValidated precedes token creation, which can still fail.
type CredentialsValidated struct {
	AdminID int64
	IP      string
}

type LoggedIn struct {
	AdminID   int64
	Account   string
	IP        string
	UserAgent string
	Remember  bool
	LoginAt   time.Time
}

type LoginFailed struct {
	AdminID   *int64
	Account   string
	IP        string
	UserAgent string
	FailedAt  time.Time
}

// UserAuthenticated fires once per authenticated request, before authorization.
type UserAuthenticated struct {
	AdminID int64
	IP      string
	Route   string
}

type LoggedOut struct {
	AdminID  int64
	IP       string
	LogoutAt time.Time
}

// PasswordChanged includes both self-service changes and administrator resets.
type PasswordChanged struct {
	AdminID int64
	ActorID int64
}

// OtherDevicesLoggedOut counts active sessions revoked together, excluding the caller's.
type OtherDevicesLoggedOut struct {
	AdminID int64
	Count   int64
}

// Dispatch reports listener failures without changing the authentication result.
// Deliver after the outer commit so the recovery boundary surrounds the actual listeners.
func Dispatch(ctx context.Context, e any) {
	err := db.AfterCommit(ctx, func(ctx context.Context) error {
		defer func() {
			if p := recover(); p != nil {
				laravel.Report(ctx, fmt.Errorf("admin: listener for %T panicked: %v", e, p))
			}
		}()
		if err := event.Dispatch(ctx, e); err != nil {
			laravel.Report(ctx, err)
		}
		return nil
	})
	if err != nil {
		laravel.Report(ctx, err)
	}
}
