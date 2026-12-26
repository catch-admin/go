package models

import (
	"context"
	"maps"
	"slices"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	adminenums "plugins/admin/enums"
	admin "plugins/admin/models"
	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
)

type AuditEvent struct {
	model.Model

	ID           int64             `json:"-"`
	EventNo      string            `json:"event_no"`
	Type         enums.AuditType   `json:"type"`
	Title        string            `json:"title"`
	Level        enums.AuditLevel  `json:"level"`
	Score        int               `json:"score"`
	Status       enums.AuditStatus `json:"status"`
	AdminID      *int64            `json:"admin_id"`
	Username     *string           `json:"username"`
	IP           *string           `json:"ip"`
	Module       *string           `json:"module"`
	Method       *string           `json:"method"`
	Path         *string           `json:"path"`
	OpenKey      *string           `json:"-"`
	GroupKey     string            `json:"-"`
	TriggerCount int               `json:"trigger_count"`
	FirstAt      time.Time         `json:"first_at"`
	LastAt       time.Time         `json:"last_at"`
	Version      int               `json:"version"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (*AuditEvent) TableName() string { return "monitor_audit_events" }

type AuditEvidence struct {
	model.Model

	ID         int64                    `json:"-"`
	EventID    int64                    `json:"-"`
	Source     enums.AuditSource        `json:"source"`
	SourceID   int64                    `json:"-"`
	Rule       string                   `json:"rule"`
	Score      int                      `json:"score"`
	IP         *string                  `json:"ip"`
	OccurredAt time.Time                `json:"occurred_at"`
	Payload    *db.JSON[map[string]any] `json:"payload"`
}

func (*AuditEvidence) TableName() string { return "monitor_audit_evidence" }

type AuditAction struct {
	model.Model

	ID           int64             `json:"id"`
	EventID      int64             `json:"-"`
	FromStatus   enums.AuditStatus `json:"from_status"`
	ToStatus     enums.AuditStatus `json:"to_status"`
	Action       enums.AuditAction `json:"action"`
	OperatorID   int64             `json:"operator_id"`
	OperatorName string            `json:"operator_name"`
	Remark       *string           `json:"remark"`
	CreatedAt    time.Time         `json:"created_at"`
}

func (*AuditAction) TableName() string { return "monitor_audit_actions" }

type AuditDetail struct {
	AuditEvent
	Evidence        []AuditEvidence            `json:"evidence" description:"事件证据"`
	EvidenceTotal   int                        `json:"evidence_total" description:"证据总数"`
	Actions         []AuditAction              `json:"actions" description:"处理记录"`
	NextBefore      *int64                     `json:"next_before" description:"读取更早处理记录的游标"`
	AllowedActions  []enums.AuditAction        `json:"allowed_actions" description:"当前允许的操作"`
	RemarkMaxLength int                        `json:"remark_max_length" description:"备注长度上限"`
	RemarkRequired  map[enums.AuditAction]bool `json:"remark_required" description:"各操作是否要求备注"`
	RelatedLogs     []relatedLog               `json:"related_logs" description:"关联日志"`
}

func GetAuditDetail(ctx context.Context, no string, before int64, actor admin.Admin) (*AuditDetail, error) {
	ctx = db.Writer(ctx)
	event, err := model.Query[AuditEvent]().WhereEq("event_no", no).First(ctx)
	if err != nil {
		return nil, err
	}

	const evidenceLimit = 20
	evidenceQuery := model.Query[AuditEvidence]().WhereEq("event_id", event.ID)
	evidence, err := evidenceQuery.OrderByDesc("occurred_at").OrderByDesc("id").Limit(evidenceLimit).Get(ctx)
	if err != nil {
		return nil, err
	}
	total := len(evidence)
	if total == evidenceLimit {
		total, err = evidenceQuery.Count(ctx)
		if err != nil {
			return nil, err
		}
	}

	actionQuery := model.Query[AuditAction]().WhereEq("event_id", event.ID)
	if before > 0 {
		actionQuery = actionQuery.WhereLt("id", before)
	}
	page, err := actionQuery.OrderByDesc("id").SimplePaginate(ctx, pagination.Page{Size: api.DefaultPageSize})
	if err != nil {
		return nil, err
	}
	actions := page.Items()
	var nextBefore *int64
	if page.HasMorePages() {
		nextBefore = &actions[len(actions)-1].ID
	}
	logs, err := relatedLogs(ctx, evidence, actor)
	if err != nil {
		return nil, err
	}
	allowed := event.Status.AllowedActions()
	required := make(map[enums.AuditAction]bool, len(allowed))
	for _, action := range allowed {
		required[action] = action.RequiresRemark()
	}
	return &AuditDetail{
		AuditEvent:      event,
		Evidence:        evidence,
		EvidenceTotal:   total,
		Actions:         actions,
		NextBefore:      nextBefore,
		AllowedActions:  allowed,
		RemarkMaxLength: options.MaxRemarkLength,
		RemarkRequired:  required,
		RelatedLogs:     logs,
	}, nil
}

// An evidence entry can point to a login, an operation or a notice in place of a log.
type relatedLog interface {
	isRelatedLog()
}

type logNotice string

type loginLog struct {
	AdminID  *int64                 `json:"-"`
	ID       int64                  `json:"id"`
	Account  string                 `json:"account"`
	Status   adminenums.LoginStatus `json:"status"`
	LoginAt  time.Time              `json:"login_at"`
	Browser  *string                `json:"browser"`
	Platform *string                `json:"platform"`
}

type operationLog struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	HTTPCode  int       `json:"http_code"`
	Code      *int      `json:"code"`
	CreatedAt time.Time `json:"created_at"`
}

func (logNotice) isRelatedLog()    {}
func (loginLog) isRelatedLog()     {}
func (operationLog) isRelatedLog() {}

func relatedLogs(ctx context.Context, evidence []AuditEvidence, actor admin.Admin) ([]relatedLog, error) {
	unavailable := logNotice(lang.Get(ctx, "monitor.event.unavailable"))
	restricted := logNotice(lang.Get(ctx, "monitor.event.restricted"))

	logs := make([]relatedLog, 0, len(evidence))
	login := make(map[int64]int)
	operation := make(map[int64]int)

	for _, ev := range evidence {
		switch ev.Source {
		case enums.SourceLogin:
			login[ev.SourceID] = len(logs)
		case enums.SourceOperation:
			operation[ev.SourceID] = len(logs)
		default:
			continue
		}
		logs = append(logs, unavailable)
	}

	if len(login) > 0 {
		rows, err := model.Query[admin.LoginLog]().
			WhereIn("id", slices.Collect(maps.Keys(login))).
			Select("id", "admin_id", "account", "status", "login_at", "browser", "platform").
			Get[loginLog](ctx)
		if err != nil {
			return nil, err
		}

		for _, row := range rows {
			var item relatedLog = restricted
			if actor.IsSuperAdmin || (row.AdminID != nil && *row.AdminID == actor.ID) {
				item = row
			}
			logs[login[row.ID]] = item
		}
	}

	if len(operation) > 0 {
		rows, err := model.Query[admin.OperationLog]().
			WhereIn("id", slices.Collect(maps.Keys(operation))).
			Select("id", "username", "action", "http_code", "code", "created_at").
			Get[operationLog](ctx)
		if err != nil {
			return nil, err
		}

		for _, row := range rows {
			logs[operation[row.ID]] = row
		}
	}

	return logs, nil
}
