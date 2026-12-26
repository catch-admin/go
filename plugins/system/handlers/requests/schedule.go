package requests

import (
	"context"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/model"
	"go.laravel.com/schedule"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/system/models"
)

type ScheduleFilters struct {
	StatusFilters
	Keyword string `json:"keyword" description:"任务名称关键词"`
	Handler string `json:"handler" description:"处理器标识"`
}

func (f ScheduleFilters) Apply(q *model.Builder[models.Schedule]) *model.Builder[models.Schedule] {
	return q.WhereContainsIf(f.Keyword != "", "name", f.Keyword).
		WhereEqIf(f.Handler != "", "handler", f.Handler).
		WhereEqIf(f.Status != "", "status", f.status())
}

type ScheduleForm struct {
	Name    string                        `json:"name" description:"任务名称"`
	Handler string                        `json:"handler" description:"已注册的处理器标识"`
	Cron    string                        `json:"cron" description:"执行周期的 Cron 表达式"`
	Params  validation.Sometimes[*string] `json:"params,omitzero" description:"传给处理器的 JSON 字符串"`
	Options *plugin.ScheduleOptions       `json:"options,omitempty" description:"调度和并发选项"`
}

func (f *ScheduleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(128)),
		rule.Field(&f.Handler, rule.Bail, rule.Required, rule.Max(255), rule.Func(scheduleHandler)),
		rule.Field(&f.Cron, rule.Bail, rule.Required, rule.Max(255), rule.Func(scheduleCron)),
		rule.Field(&f.Params, rule.Bail, rule.Max(16000), rule.JSON.Message("system.schedule.invalid_params")),
		rule.Field(&f.Options, rule.Func(func(ctx context.Context, field validation.Field) error {
			if f.Options != nil && f.Options.Validate() != nil {
				return field.Fail("system.schedule.invalid_options")
			}
			return nil
		})),
	)
}

func scheduleHandler(ctx context.Context, field validation.Field) error {
	runtime := catchadmin.From(ctx)
	ids, err := runtime.ActiveIDs(ctx)
	if err != nil {
		return err
	}
	if _, ok := runtime.Catalog().TaskHandlers(ids)[field.String()]; !ok {
		return field.Fail("system.schedule.invalid_handler")
	}
	return nil
}

func scheduleCron(ctx context.Context, field validation.Field) error {
	s := schedule.New(schedule.Config{})
	s.Call("check", func(context.Context) error { return nil }).Cron(field.String())
	if s.Check() != nil {
		return field.Fail("system.schedule.invalid_cron")
	}
	return nil
}
