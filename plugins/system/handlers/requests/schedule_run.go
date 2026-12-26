package requests

import (
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/model"

	"plugins/system/models"
	"plugins/system/systemerr"
)

type ScheduleRunFilters struct {
	api.PageParams
	ScheduleID  int64  `json:"schedule_id" description:"任务 ID"`
	Trigger     string `json:"trigger" description:"manual 手动，auto 自动"`
	Status      string `json:"status" description:"running 执行中，success 成功，failed 失败"`
	StartedFrom int64  `json:"started_from" description:"开始时间下限，Unix 秒，含边界"`
	StartedTo   int64  `json:"started_to" description:"开始时间上限，Unix 秒，不含边界"`
}

func (f ScheduleRunFilters) Check() error {
	if err := checkPageSize(f.Size); err != nil {
		return err
	}
	if f.ScheduleID < 0 {
		return systemerr.ScheduleInvalidID
	}
	if f.StartedFrom < 0 || f.StartedTo < 0 || f.StartedTo != 0 && f.StartedFrom >= f.StartedTo {
		return systemerr.ScheduleInvalidRange
	}
	switch f.Status {
	case "", "running", "success", "failed":
	default:
		return systemerr.ScheduleInvalidStatus
	}
	switch f.Trigger {
	case "", "manual", "auto":
		return nil
	default:
		return systemerr.ScheduleInvalidTrigger
	}
}

func (f ScheduleRunFilters) Apply(q *model.Builder[models.ScheduleRun]) *model.Builder[models.ScheduleRun] {
	q = q.WhereEqIf(f.ScheduleID > 0, "schedule_id", f.ScheduleID).
		WhereEqIf(f.Status != "", "status", f.Status).
		WhereEqIf(f.Trigger != "", "trigger", f.Trigger)
	if f.StartedFrom != 0 {
		q = q.WhereGe("started_at", time.Unix(f.StartedFrom, 0).UTC())
	}
	if f.StartedTo != 0 {
		q = q.WhereLt("started_at", time.Unix(f.StartedTo, 0).UTC())
	}
	return q
}
