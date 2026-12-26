package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"go.catchadmin.com/catchadmin/access"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"plugins/admin/enums"
)

type Admin struct {
	model.Model

	ID           int64        `json:"id"`
	Username     string       `json:"username"`
	Email        *string      `json:"email"`
	Mobile       *string      `json:"mobile"`
	Avatar       *string      `json:"avatar"`
	DepartmentID int64        `json:"department_id" db:",default"`
	CreatorID    int64        `json:"creator_id" db:",default"`
	Status       enums.Status `json:"status" db:",default"`
	IsSuperAdmin bool         `json:"is_super_admin" db:",default"`
	LoginIP      *string      `json:"login_ip"`
	LoginAt      *time.Time   `json:"login_at"`
	Password     string       `json:"-"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    *time.Time   `json:"-"`

	Department    *Department    `json:"-" model:"belongs_to"`
	Positions     []Position     `json:"-" model:"belongs_to_many,table=admin_has_positions"`
	PositionIDs   []int64        `json:"position_ids,omitzero" db:"-"`
	LoginLogs     []LoginLog     `json:"-" model:"has_many"`
	OperationLogs []OperationLog `json:"-" model:"has_many"`
	Roles         []Role         `json:"-" model:"belongs_to_many,table=admin_has_roles"`
	RoleIDs       []int64        `json:"role_ids,omitzero" db:"-"`
}

func (*Admin) TableName() string { return "admin" }

func (a Admin) AuthIdentifier() string {
	if a.ID <= 0 {
		return ""
	}
	return strconv.FormatInt(a.ID, 10)
}

func (a Admin) AuthPassword() string { return a.Password }

func (Admin) AuthRememberToken() string { return "" }

// CurrentAdmin requires the admin guard or auth.WithUser with an Admin.
func CurrentAdmin(ctx context.Context) *Admin {
	return auth.User[Admin](ctx)
}

func CreateAdmin(ctx context.Context, account *Admin) error {
	password, err := hash.Make(ctx, account.Password)
	if err != nil {
		return err
	}
	account.Password = password
	return model.Create(ctx, account)
}

func MatchingAccounts(identifier string, methods []string) *model.Builder[Admin] {
	return model.Query[Admin]().WhereGroup(func(q *model.Builder[Admin]) *model.Builder[Admin] {
		matched := false
		for _, method := range methods {
			switch method {
			case "username", "email", "mobile":
				q = q.OrWhereEq(method, identifier)
				matched = true
			}
		}
		if !matched {
			return q.WhereIn("id", []int64{})
		}
		return q
	})
}

func MatchIdentifier(q *model.Builder[Admin], identifier string) *model.Builder[Admin] {
	return q.WhereEq("username", identifier).OrWhereEq("email", identifier).OrWhereEq("mobile", identifier)
}

func IdentifierTaken(ctx context.Context, id int64, value string) (bool, error) {
	q := model.Query[Admin]().WhereGroup(func(q *model.Builder[Admin]) *model.Builder[Admin] {
		return MatchIdentifier(q, value)
	})
	if id != 0 {
		q = q.WhereNe("id", id)
	}
	return q.Exists(db.Writer(ctx))
}

func ActiveAdmins() *model.Builder[Admin] {
	return model.Query[Admin]().WhereEq("status", enums.StatusEnabled)
}

func TokenHash(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func FromToken(ctx context.Context, token string) (Admin, error) {
	session := model.Query[AdminSession]().WhereEq("token_hash", TokenHash(token)).
		WhereGt("token_expires_at", date.Now(ctx).UTC()).Select("admin_id")
	return ActiveAdmins().WhereIn("id", session).
		Select("id", "username", "email", "mobile", "avatar", "department_id", "is_super_admin").
		First[Admin](db.Writer(ctx))
}

// Queue workers restore the subject without an HTTP guard and must recheck the account.
func ForSubject(ctx context.Context, id string) (Admin, error) {
	current := auth.ID(ctx)
	if current == "" {
		return ActiveAdmins().Find(db.Writer(ctx), id)
	}
	// A host session can have the same numeric ID as an admin.
	if subject := access.Current(ctx); subject == nil || subject.ID != id || current != id {
		return Admin{}, &db.NotFoundError{Table: "admin"}
	}
	return *CurrentAdmin(ctx), nil
}
