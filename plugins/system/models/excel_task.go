package models

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/exceltask"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/system/enums"
)

type ExcelTask struct {
	model.Model

	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Type        exceltask.Type    `json:"type"`
	Action      string            `json:"-"`
	Params      string            `json:"-"`
	Status      enums.ExcelStatus `json:"status"`
	Total       int               `json:"total"`
	Succeeded   int               `json:"succeeded"`
	Failed      int               `json:"failed"`
	Disk        string            `json:"-"`
	Source      string            `json:"-"`
	Output      string            `json:"-"`
	Error       string            `json:"error"`
	CreatorID   int64             `json:"-"`
	CreatedAt   *time.Time        `json:"created_at"`
	UpdatedAt   *time.Time        `json:"-"`
	CanDownload bool              `json:"can_download" db:"-"`
	FileExpired bool              `json:"file_expired" db:"-"`
}

func (*ExcelTask) TableName() string { return "admin_excel_tasks" }

// Removing expired files must not move the task completion timestamp.
type excelTaskPaths struct {
	model.Model
	ID     int64
	Source string
	Output string
}

func (excelTaskPaths) TableName() string { return (&ExcelTask{}).TableName() }

func ClearExcelTaskPaths(ctx context.Context, ids []int64) error {
	_, err := model.Query[excelTaskPaths]().WhereIn("id", ids).Update(ctx, db.Values{"source": "", "output": ""})
	return err
}

func ExcelNeedsOutput(kind exceltask.Type, failed int) bool {
	return kind == exceltask.TypeExport || failed > 0
}
