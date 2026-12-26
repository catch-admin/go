package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/model"

	"plugins/admin/enums"
	"plugins/admin/models"
)

type LoginLogFilters struct {
	api.PageParams
	Account string            `json:"account" description:"登录账号"`
	IP      string            `json:"ip" description:"登录 IP"`
	Status  enums.LoginStatus `json:"status" description:"1 登录成功，2 登录失败"`
}

func (f LoginLogFilters) Apply(q *model.Builder[models.LoginLog]) *model.Builder[models.LoginLog] {
	return q.WhereContainsIf(f.Account != "", "account", f.Account).
		WhereEqIf(f.IP != "", "ip", f.IP).
		WhereEqIf(f.Status != 0, "status", f.Status)
}
