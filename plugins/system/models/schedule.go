package models

import (
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
)

type Schedule struct {
	model.Model

	ID        int64                           `json:"id"`
	Name      string                          `json:"name"`
	Handler   string                          `json:"handler"`
	Cron      string                          `json:"cron"`
	Params    string                          `json:"params"`
	Options   db.JSON[plugin.ScheduleOptions] `json:"options"`
	Status    enums.Status                    `json:"status" db:",default"`
	CreatedAt *time.Time                      `json:"created_at"`
	UpdatedAt *time.Time                      `json:"updated_at"`
}

func (*Schedule) TableName() string { return "admin_schedules" }
