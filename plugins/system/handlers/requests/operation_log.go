package requests

import (
	"strings"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/model"

	"plugins/admin/models"
)

type OperationLogFilters struct {
	api.PageParams
	Scope    string `json:"scope" description:"默认本人，all 表示全部可见记录"`
	Username string `json:"username" description:"用户名关键词"`
	Action   string `json:"action" description:"操作标识关键词"`
	Method   string `json:"method" description:"HTTP 请求方法"`
	IP       string `json:"ip" description:"客户端 IP"`
}

func (f OperationLogFilters) Apply(q *model.Builder[models.OperationLog]) *model.Builder[models.OperationLog] {
	return q.WhereContainsIf(f.Username != "", "username", f.Username).
		WhereContainsIf(f.Action != "", "action", f.Action).
		WhereEqIf(f.Method != "", "method", strings.ToUpper(f.Method)).
		WhereEqIf(f.IP != "", "ip", f.IP)
}
