package auth

import (
	"context"
	"crypto/rand"
	"time"

	"go.catchadmin.com/catchadmin/access"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/events"
	"plugins/admin/models"
	"plugins/internal/settings"
)

type LoginResult struct {
	Token string `json:"token"`
}

func CreateToken(ctx context.Context, admin VerifiedAdmin, ip string, remember bool) (string, error) {
	if admin.id == 0 {
		return "", rejected(0)
	}
	options, err := settings.LoginOptions(ctx)
	if err != nil {
		return "", err
	}
	expire := options.Expire
	if remember && options.RememberExpire > expire {
		expire = options.RememberExpire
	}

	token := rand.Text()
	err = db.Transaction(ctx, func(tx context.Context) error {
		now := date.Now(tx).UTC()
		if err := admin.updateLogin(tx, ip, now); err != nil {
			return err
		}
		if err := clearSessions(tx, admin.id, now, options.SingleSession); err != nil {
			return err
		}
		return model.Create(event.Muted(tx), &models.AdminSession{
			AdminID: admin.id, TokenHash: models.TokenHash(token),
			TokenExpiresAt: now.Add(time.Duration(expire) * time.Second),
			LoginAt:        &now, LoginIP: &ip,
		})
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// The conditional update serializes logins and rejects credentials changed since Validate.
func (a VerifiedAdmin) updateLogin(ctx context.Context, ip string, now time.Time) error {
	values := db.Values{"login_ip": ip, "login_at": now, "updated_at": now}
	if a.newHash != "" {
		values["password"] = a.newHash
	}
	n, err := models.ActiveAdmins().WhereEq("id", a.id).WhereEq("password", a.passwordHash).Update(ctx, values)
	if err != nil {
		return err
	}
	if n == 0 {
		return rejected(a.id)
	}
	return nil
}

type Token struct {
	adminID string
	hash    string
}

func CurrentToken(r *web.Request) *Token {
	subject := access.Current(r)
	token := r.BearerToken()
	if subject == nil || subject.ID == "" || subject.ID != auth.ID(r) || token == "" {
		return nil
	}
	return &Token{adminID: subject.ID, hash: models.TokenHash(token)}
}

func (t Token) Revoke(ctx context.Context) error {
	_, err := model.Query[models.AdminSession]().WhereEq("admin_id", t.adminID).
		WhereEq("token_hash", t.hash).Delete(ctx)
	return err
}

// RevokeAllTokens runs in the same transaction as a password change or account suspension.
func RevokeAllTokens(ctx context.Context, id int64) error {
	return clearSessions(ctx, id, date.Now(ctx).UTC(), true)
}

func clearSessions(ctx context.Context, id int64, now time.Time, revokeActive bool) error {
	sessions := model.Query[models.AdminSession]().WhereEq("admin_id", id)
	// Expired sessions must not count as devices signed out by this operation.
	if _, err := sessions.WhereLe("token_expires_at", now).Delete(ctx); err != nil || !revokeActive {
		return err
	}
	count, err := sessions.Delete(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		events.Dispatch(ctx, events.OtherDevicesLoggedOut{AdminID: id, Count: count})
	}
	return nil
}

func Identify(r *web.Request) (*models.Admin, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}
	account, err := models.FromToken(r, token)
	return auth.Found(&account, err)
}
