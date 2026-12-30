package requests

import (
	"context"
	"slices"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
	"plugins/internal/settings"
)

type AdminFilters struct {
	api.PageParams
	Keyword      string       `json:"keyword" description:"用户名、邮箱或手机号关键词"`
	DepartmentID int64        `json:"department_id" description:"所属部门 ID，包含下级"`
	Status       enums.Status `json:"status" description:"1 启用，2 禁用"`
}

func (f AdminFilters) Apply(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
	q = q.WhereEqIf(f.Status != 0, "status", f.Status)
	if f.Keyword == "" {
		return q
	}

	return q.WhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
		return q.WhereContains("username", f.Keyword).OrWhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
			return q.WhereContains("email", f.Keyword)
		}).OrWhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
			return q.WhereContains("mobile", f.Keyword)
		})
	})
}

type AdminFields struct {
	id           int64
	Username     string                        `json:"username" description:"管理员用户名"`
	Email        validation.Sometimes[*string] `json:"email,omitzero" description:"邮箱"`
	Mobile       validation.Sometimes[*string] `json:"mobile,omitzero" description:"手机号"`
	DepartmentID validation.Sometimes[int64]   `json:"department_id" description:"所属部门 ID"`
	PositionIDs  validation.Sometimes[[]int64] `json:"position_ids" description:"岗位 ID 列表，空数组清空岗位"`
	Status       enums.Status                  `json:"status" description:"1 启用，2 禁用"`
	RoleIDs      validation.Sometimes[[]int64] `json:"role_ids" description:"角色 ID 列表，空数组清空角色"`
}

type StoreAdmin struct {
	AdminFields
	Password string `json:"password" description:"初始密码"`
}

type UpdateAdmin struct {
	AdminFields
	Password string `json:"password,omitzero" description:"新密码，留空保留原密码"`
}

func ValidateAdminStore(r *web.Request) (StoreAdmin, error) {
	f, err := r.Validate[StoreAdmin]()
	if err == nil {
		err = f.checkAssignments(r)
	}
	return f, err
}

func ValidateAdminUpdate(r *web.Request, id int64) (UpdateAdmin, error) {
	var f UpdateAdmin
	f.id = id
	err := r.ValidateInto(&f)
	if err == nil {
		err = f.checkAssignments(r)
	}
	return f, err
}

func (f *AdminFields) checkAssignments(ctx context.Context) error {
	if err := validateIDs(ctx, &f.PositionIDs, model.Query[models.Position](), adminerr.PositionNotFound); err != nil {
		return err
	}
	return validateIDs(ctx, &f.RoleIDs, model.Query[models.Role](), adminerr.RoleNotFound)
}

func validateIDs[T any](ctx context.Context, field *validation.Sometimes[[]int64], q *model.Builder[T], missing error) error {
	if len(field.Value) == 0 {
		return nil
	}
	slices.Sort(field.Value)
	field.Value = slices.Compact(field.Value)
	count, err := q.WhereIn("id", field.Value).Count(db.Writer(ctx))
	if err != nil {
		return err
	}
	if count != len(field.Value) {
		return missing
	}
	return nil
}

func (f *StoreAdmin) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Bail, rule.Required, passwordBytes, newPassword).Label("admin.auth.password"))
}

func (f *UpdateAdmin) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Bail, rule.When(f.Password != "", rule.Required), passwordBytes, newPassword).Label("admin.auth.password"))
}

func (f *AdminFields) Rules() validation.Rules {
	// Updates validate the saved account before the transaction commits.
	checkLogin := rule.When(f.id == 0 && f.Status == enums.StatusEnabled, loginIdentifier(f.Email.Value, f.Mobile.Value))
	fields := accountFields(f.id, &f.Username, &f.Email, &f.Mobile, checkLogin)
	fields = append(fields,
		rule.Field(&f.DepartmentID, rule.When(f.DepartmentID.Value != 0, model.Exists[models.Department]().Message("core.validation.exists"))),
		rule.Field(&f.PositionIDs, rule.When(f.PositionIDs.Value == nil, rule.Required), rule.Each(rule.Required, rule.Min(1))),
		rule.Field(&f.Status, rule.Bail, rule.Required, rule.In(enums.StatusEnabled, enums.StatusDisabled)),
		rule.Field(&f.RoleIDs, rule.When(f.RoleIDs.Value == nil, rule.Required), rule.Each(rule.Required, rule.Min(1))),
	)
	return validation.For(f, fields...)
}

func accountFields[T *string | validation.Sometimes[*string]](
	id int64, username *string, email, mobile *T, checkLogin validation.Rule,
) []validation.FieldRules {
	unique := uniqueIdentifier(id)
	return []validation.FieldRules{
		rule.Field(username, rule.Bail, rule.Required, rule.Max(255), unique, checkLogin),
		rule.Field(email, rule.Bail, rule.Email, rule.Max(255), unique),
		rule.Field(mobile, rule.Bail, rule.Regex(`^1[0-9]{10}$`), unique),
	}
}

// CheckLogin checks the saved contacts, including fields omitted from the request.
func (f *UpdateAdmin) CheckLogin(ctx context.Context, current models.Admin) error {
	if f.Status != enums.StatusEnabled {
		return nil
	}
	login, err := settings.LoginOptions(ctx)
	if err != nil {
		return err
	}
	if !login.Supports(current.Email, current.Mobile) {
		return api.FieldError("username", adminerr.MissingLoginIdentifier)
	}
	return nil
}

// Account edits must preserve a sign-in method when username login is disabled.
func loginIdentifier(email, mobile *string) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		login, err := settings.LoginOptions(ctx)
		if err != nil {
			return err
		}
		if !login.Supports(email, mobile) {
			return field.Fail(adminerr.MissingLoginIdentifier)
		}
		return nil
	})
}

func uniqueIdentifier(id int64) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		exists, err := models.IdentifierTaken(ctx, id, field.String())
		if err != nil || !exists {
			return err
		}
		switch field.Path {
		case "email":
			return field.Fail(adminerr.EmailTaken)
		case "mobile":
			return field.Fail(adminerr.MobileTaken)
		default:
			return field.Fail(adminerr.UsernameTaken)
		}
	})
}

func (f *StoreAdmin) Admin() models.Admin {
	return models.Admin{
		Username: f.Username, Email: f.Email.Value, Mobile: f.Mobile.Value, DepartmentID: f.DepartmentID.Value,
		Status: f.Status, Password: f.Password,
	}
}
