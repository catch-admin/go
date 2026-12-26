package requests

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/validation"

	"plugins/monitor/enums"
	"plugins/monitor/monitorerr"
)

type SessionQuery struct {
	PageQuery
	Keyword string             `json:"keyword" description:"用户名、部门名称或完整登录 IP"`
	State   enums.SessionState `json:"state" description:"active 活跃，idle 空闲，unknown 未知"`
}

func (f *SessionQuery) Check(ctx context.Context) error {
	invalid, err := validation.Validate(ctx, f, keywordField(&f.Keyword))
	if err != nil {
		return err
	}
	f.validatePage(ctx, &invalid)
	if f.State != "" && !f.State.Valid() {
		invalid.Add("state", lang.Get(ctx, monitorerr.InvalidSessionState))
	}
	return monitorerr.InvalidFields(invalid)
}
