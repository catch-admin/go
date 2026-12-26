package commands

import (
	"context"
	"errors"
	"flag"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/validation"

	"plugins/admin/enums"
	"plugins/admin/handlers/requests"
	"plugins/admin/models"
	"plugins/internal/settings"
)

type createAdminCommand struct {
	email      string
	mobile     string
	superAdmin bool
}

func (*createAdminCommand) Name() string { return "admin:create" }
func (*createAdminCommand) Description() string {
	return "Interactively create a regular administrator"
}

func (cmd *createAdminCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.email, "email", "", "Administrator email address")
	flags.StringVar(&cmd.mobile, "mobile", "", "Administrator mobile number")
}

func (cmd *createAdminCommand) Run(ctx context.Context, cli *console.Console) error {
	username, password, err := askAdminCredentials(ctx, cli, "", false)
	if err != nil {
		return err
	}
	if err := cmd.create(ctx, username, password); err != nil {
		return err
	}
	cli.Successf("已创建普通管理员 %s，请在后台分配角色后访问相应菜单", username)
	return nil
}

func (cmd *createAdminCommand) create(ctx context.Context, username, password string) error {
	form := requests.StoreAdmin{Password: password}
	form.Username = username
	form.Status = enums.StatusEnabled
	if email := strings.TrimSpace(cmd.email); email != "" {
		form.Email = validation.Sometimes[*string]{Value: &email, Present: true}
	}
	if mobile := strings.TrimSpace(cmd.mobile); mobile != "" {
		form.Mobile = validation.Sometimes[*string]{Value: &mobile, Present: true}
	}
	invalid, err := validation.Validate(ctx, &form)
	if err != nil {
		return err
	}
	if len(invalid) > 0 {
		return errors.New(invalid[0].Messages[0])
	}

	account := form.Admin()
	account.IsSuperAdmin = cmd.superAdmin
	return models.CreateAdmin(ctx, &account)
}

func askAdminCredentials(ctx context.Context, cli *console.Console, password string, firstInstall bool) (string, string, error) {
	options := []console.Option{console.Required()}
	if firstInstall {
		options = append(options, console.Default(defaultAdminUsername))
	}
	username, err := cli.Ask(ctx, lang.Get(ctx, "admin.install.username"), options...)
	if err != nil {
		return "", "", err
	}
	username = strings.TrimSpace(username)
	if password != "" {
		return username, password, nil
	}

	policy, err := settings.SecurityOptions(ctx)
	if err != nil {
		return "", "", err
	}
	hint := lang.Get(ctx, "admin.install.password_hint", "min", policy.MinLength, "max", hash.MaxBytes)
	var required []string
	if policy.RequireDigit {
		required = append(required, lang.Get(ctx, "admin.password.number"))
	}
	if policy.RequireUppercase {
		required = append(required, lang.Get(ctx, "admin.password.uppercase"))
	}
	if policy.RequireLowercase {
		required = append(required, lang.Get(ctx, "admin.password.lowercase"))
	}
	if policy.RequireSymbol {
		required = append(required, lang.Get(ctx, "admin.password.special"))
	}
	if len(required) > 0 {
		requirements := strings.Join(required, lang.Get(ctx, "admin.common.separator"))
		hint = lang.Get(ctx, "admin.install.requirements", "hint", hint, "requirements", requirements)
	}
	validate := console.Validate(func(value string) error {
		invalid, err := (validation.Validator{}).Validate(ctx, validation.Input{
			Target: &requests.StoreAdmin{Password: value},
			Filter: func(path string) bool { return path == "password" },
		})
		if err != nil {
			return err
		}
		if len(invalid) > 0 {
			return errors.New(lang.Get(ctx, "admin.install.retry", "hint", hint))
		}
		return nil
	})
	for {
		password, err = cli.Ask(ctx, lang.Get(ctx, "admin.install.password"), console.Hint(hint), validate)
		if err != nil {
			return "", "", err
		}
		if firstInstall {
			return username, password, nil
		}
		confirmed, err := cli.Confirm(ctx, "确认使用该密码吗？", false)
		if err != nil {
			return "", "", err
		}
		if confirmed {
			return username, password, nil
		}
	}
}
