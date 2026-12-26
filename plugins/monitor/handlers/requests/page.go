package requests

import (
	"cmp"
	"context"
	"math"
	"strconv"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/lang"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/monitor/internal/options"
	"plugins/monitor/monitorerr"
)

func keywordField(keyword *string) rule.FieldRules {
	return rule.Field(keyword, rule.Max(options.MaxKeywordLength).Message(monitorerr.KeywordTooLong))
}

// Query drops malformed optional numbers. Bind text so invalid values produce field errors.
type PageQuery struct {
	Current string          `json:"current" description:"当前页码"`
	Size    string          `json:"size" description:"每页条数"`
	Page    pagination.Page `json:"-"`
}

func (q *PageQuery) Check(ctx context.Context) error {
	var invalid validation.Errors
	q.validatePage(ctx, &invalid)
	return monitorerr.InvalidFields(invalid)
}

func (q *PageQuery) validatePage(ctx context.Context, invalid *validation.Errors) {
	current, err := strconv.Atoi(cmp.Or(q.Current, "0"))
	if err != nil || current < 0 || current > math.MaxInt32 {
		invalid.Add("current", lang.Get(ctx, monitorerr.InvalidCurrent))
	}
	size, err := strconv.Atoi(cmp.Or(q.Size, "0"))
	if err != nil || size < 0 || size > 100 {
		invalid.Add("size", lang.Get(ctx, monitorerr.InvalidSize))
	}
	q.Page = api.PageParams{Current: current, Size: size}.Page()
}
