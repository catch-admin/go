package models

import (
	"time"

	"go.laravel.com/model"

	"plugins/admin/enums"
)

type LoginLog struct {
	model.Model

	ID       int64             `json:"id"`
	AdminID  *int64            `json:"admin_id"`
	Account  string            `json:"account"`
	IP       string            `json:"ip"`
	Location *string           `json:"location"`
	Browser  *string           `json:"browser"`
	Platform *string           `json:"platform"`
	Status   enums.LoginStatus `json:"status"`
	Message  *string           `json:"message"`
	LoginAt  time.Time         `json:"login_at"`
	Admin    *Admin            `json:"-" model:"belongs_to"`
}

func (*LoginLog) TableName() string { return "admin_login_logs" }

func VisibleLoginLogs(actor Admin) *model.Builder[LoginLog] {
	return model.Query[LoginLog]().WhereEqIf(!actor.IsSuperAdmin, "admin_id", actor.ID)
}

// LoginLogsInRange selects logins in [from, to).
func LoginLogsInRange(from, to time.Time) *model.Builder[LoginLog] {
	return model.Query[LoginLog]().WhereGe("login_at", from).WhereLt("login_at", to)
}
