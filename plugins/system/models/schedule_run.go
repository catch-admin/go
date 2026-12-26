package models

import (
	"time"

	"go.laravel.com/model"
)

type ScheduleRun struct {
	model.Model

	ID         int64      `json:"id"`
	ScheduleID int64      `json:"schedule_id"`
	Name       string     `json:"name"`
	Handler    string     `json:"handler"`
	Trigger    string     `json:"trigger"`
	Status     string     `json:"status"`
	AdminID    *int64     `json:"admin_id"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	Duration   int64      `json:"duration" db:",default"`
	Error      string     `json:"error" db:",default"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

func (*ScheduleRun) TableName() string { return "admin_schedule_runs" }
