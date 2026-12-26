package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/admin/enums"
	"plugins/system/systemerr"
)

type StatusForm struct {
	Status enums.Status `json:"status" description:"1 启用，2 禁用"`
}

func (f *StatusForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(enums.StatusEnabled, enums.StatusDisabled)))
}

type StatusFilters struct {
	api.PageParams
	Status string `json:"status" description:"1 启用，2 禁用"`
}

func (f StatusFilters) status() enums.Status {
	switch f.Status {
	case "1":
		return enums.StatusEnabled
	case "2":
		return enums.StatusDisabled
	}
	return 0
}

func (f StatusFilters) Check() error {
	if err := checkPageSize(f.Size); err != nil {
		return err
	}
	if f.Status != "" && f.status() == 0 {
		return systemerr.FilterInvalidStatus
	}
	return nil
}

func checkPageSize(size int) error {
	if size < 0 || size > 100 {
		return systemerr.FilterInvalidSize
	}
	return nil
}
