package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type OperationLog struct {
	model.Model

	ID        int64                    `json:"id"`
	AdminID   int64                    `json:"admin_id"`
	Username  string                   `json:"username"`
	PluginID  string                   `json:"plugin_id"`
	Action    string                   `json:"action"`
	Path      string                   `json:"path"`
	Method    string                   `json:"method"`
	Params    *db.JSON[map[string]any] `json:"params"`
	IP        string                   `json:"ip"`
	HTTPCode  int                      `json:"http_code"`
	Code      *int                     `json:"code"`
	Duration  int                      `json:"duration" db:",default"`
	CreatedAt time.Time                `json:"created_at"`
	Admin     *Admin                   `json:"-" model:"belongs_to"`
}

func (*OperationLog) TableName() string { return "admin_operation_logs" }

// OperationLogsInRange selects operations in [from, to).
func OperationLogsInRange(from, to time.Time) *model.Builder[OperationLog] {
	return model.Query[OperationLog]().WhereGe("created_at", from).WhereLt("created_at", to)
}
