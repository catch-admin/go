package requests

import (
	"context"
	"strconv"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/monitor/enums"
	"plugins/monitor/internal/clock"
	"plugins/monitor/internal/options"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type AuditQuery struct {
	PageQuery
	Keyword string            `json:"keyword" description:"事件编号或标题关键词"`
	Level   enums.AuditLevel  `json:"level" description:"风险等级：low、medium、high、critical"`
	Status  enums.AuditStatus `json:"status" description:"事件状态：pending、acknowledged、resolved、ignored"`
	Type    enums.AuditType   `json:"type" description:"事件类型：brute_force、new_ip、access_denied、operation"`
	Scope   enums.AuditScope  `json:"scope" description:"all 全部，open 仅待处理和已确认"`
	From    string            `json:"from" description:"最后发生时间下限，含边界，RFC3339 或本地 YYYY-MM-DDTHH:mm"`
	To      string            `json:"to" description:"最后发生时间上限，不含边界，格式同 from"`
	Start   *time.Time        `json:"-"`
	End     *time.Time        `json:"-"`
}

func (f *AuditQuery) Check(ctx context.Context) error {
	statuses := enums.AuditStatuses()
	if f.Scope == enums.AuditScopeOpen {
		statuses = enums.OpenAuditStatuses()
	}
	invalid, err := validation.Validate(ctx, f,
		keywordField(&f.Keyword),
		rule.Field(&f.Level, rule.In(enums.AuditLevels()...).Message(monitorerr.InvalidEventLevel)),
		rule.Field(&f.Status, rule.In(statuses...).Message(monitorerr.InvalidEventStatus)),
		rule.Field(&f.Type, rule.In(enums.AuditTypes()...).Message(monitorerr.InvalidEventType)),
		rule.Field(&f.Scope, rule.In(enums.AuditScopeAll, enums.AuditScopeOpen).Message(monitorerr.InvalidAuditScope)),
	)
	if err != nil {
		return err
	}
	f.validatePage(ctx, &invalid)
	location := clock.Location(ctx)
	if f.From != "" {
		start, ok := auditTime(f.From, location)
		if !ok {
			invalid.Add("from", lang.Get(ctx, monitorerr.InvalidAuditStart))
		} else {
			f.Start = &start
		}
	}
	if f.To != "" {
		end, ok := auditTime(f.To, location)
		if !ok || f.Start != nil && !end.After(*f.Start) {
			invalid.Add("to", lang.Get(ctx, monitorerr.InvalidAuditEnd))
		} else {
			f.End = &end
		}
	}
	return monitorerr.InvalidFields(invalid)
}

func (f AuditQuery) Apply(q *model.Builder[models.AuditEvent]) *model.Builder[models.AuditEvent] {
	q = q.WhereEqIf(f.Level != "", "level", f.Level).
		WhereEqIf(f.Type != "", "type", f.Type)
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	} else if f.Scope == enums.AuditScopeOpen {
		q = q.WhereIn("status", enums.OpenAuditStatuses())
	}
	if f.Start != nil {
		q = q.WhereGe("last_at", *f.Start)
	}
	if f.End != nil {
		q = q.WhereLt("last_at", *f.End)
	}
	if f.Keyword != "" {
		q = q.WhereGroup(func(q *model.Builder[models.AuditEvent]) *model.Builder[models.AuditEvent] {
			return q.WhereContains("event_no", f.Keyword).OrWhereGroup(func(q *model.Builder[models.AuditEvent]) *model.Builder[models.AuditEvent] {
				return q.WhereContains("title", f.Keyword)
			})
		})
	}
	return q
}

func auditTime(value string, location *time.Location) (time.Time, bool) {
	const minute = "2006-01-02T15:04"
	if len(value) == len(minute) {
		t, err := time.ParseInLocation(minute, value, location)
		// A skipped minute at a daylight saving transition can parse as a different time.
		return t.UTC(), err == nil && t.Format(minute) == value
	}
	t, err := time.Parse(time.RFC3339, value)
	return t.UTC(), err == nil
}

type AuditHistoryQuery struct {
	BeforeActionID string `json:"before_action_id" description:"查询此操作 ID 之前的处理记录，续页用 next_before"`
}

func BeforeActionID(r *web.Request) (int64, error) {
	f, err := r.Query[AuditHistoryQuery]()
	if err != nil || f.BeforeActionID == "" {
		return 0, err
	}
	id, err := strconv.ParseInt(f.BeforeActionID, 10, 64)
	if err != nil || id <= 0 {
		return 0, api.FieldError("before_action_id", monitorerr.InvalidBeforeActionID)
	}
	return id, nil
}

type AuditAction struct {
	Action  enums.AuditAction `json:"action" description:"acknowledge 确认，resolve 解决，ignore 忽略，reopen 重新打开"`
	Remark  string            `json:"remark,omitempty" description:"处理备注，除确认外必填"`
	Version int               `json:"version" description:"从事件详情读取的当前版本号"`
}

func (f *AuditAction) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Bail,
			rule.Required.Message(monitorerr.InvalidAction),
			rule.In(enums.AuditActions()...).Message(monitorerr.InvalidAction),
		),
		rule.Field(&f.Remark, rule.Bail,
			rule.When(f.Action.RequiresRemark(), rule.Required.Message(monitorerr.RemarkRequired)),
			rule.Max(options.MaxRemarkLength).Message(monitorerr.RemarkTooLong),
		),
		rule.Field(&f.Version, rule.Bail,
			rule.Required.Message(monitorerr.InvalidEventVersion),
			rule.Min(1).Message(monitorerr.InvalidEventVersion),
		).Invalid(monitorerr.InvalidEventVersion),
	)
}
