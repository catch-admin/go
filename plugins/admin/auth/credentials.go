package auth

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
	"plugins/internal/settings"
)

// VerifiedAdmin binds a successful password check to the exact hash read at login.
type VerifiedAdmin struct {
	id           int64
	passwordHash string
	newHash      string
}

func (a VerifiedAdmin) ID() int64 { return a.id }

// LoginFailure keeps the matched ID for auditing without disclosing it in the response.
type LoginFailure struct {
	AdminID *int64
}

func (e *LoginFailure) Error() string { return adminerr.InvalidCredentials.Error() }
func (e *LoginFailure) Unwrap() error { return adminerr.InvalidCredentials }

func rejected(id int64) error {
	if id == 0 {
		return &LoginFailure{}
	}
	return &LoginFailure{AdminID: &id}
}

func Validate(ctx context.Context, identifier, password string) (VerifiedAdmin, error) {
	options, err := settings.LoginOptions(ctx)
	if err != nil {
		return VerifiedAdmin{}, err
	}
	security, err := settings.SecurityOptions(ctx)
	if err != nil {
		return VerifiedAdmin{}, err
	}

	account, err := models.MatchingAccounts(identifier, options.Methods).
		Select("id", "password", "status").Sole[models.Admin](db.Writer(ctx))
	if err != nil {
		if _, ambiguous := errors.AsType[*db.MultipleRowsError](err); !db.IsNotFound(err) && !ambiguous {
			return VerifiedAdmin{}, err
		}
		account = models.Admin{}
	}

	attempts := attemptsFor(account.ID, identifier, security)
	if err := attempts.checkLocked(ctx); err != nil {
		return VerifiedAdmin{}, err
	}
	hasher := hash.From(ctx)
	if !hasher.CheckLogin(password, account.Password) || account.Status != enums.StatusEnabled {
		if err := attempts.recordFailure(ctx); err != nil {
			return VerifiedAdmin{}, err
		}
		return VerifiedAdmin{}, rejected(account.ID)
	}
	if err := attempts.clear(ctx); err != nil {
		return VerifiedAdmin{}, err
	}

	admin := VerifiedAdmin{id: account.ID, passwordHash: account.Password}
	if hasher.NeedsRehash(account.Password) {
		admin.newHash, err = hasher.Make(password)
		if err != nil {
			return VerifiedAdmin{}, err
		}
	}
	return admin, nil
}
