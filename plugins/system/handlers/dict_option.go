package handlers

import (
	"unicode/utf8"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/system/handlers/requests"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type DictOption struct{}

func (DictOption) Index(r *web.Request) *web.Response {
	in, err := r.Query[requests.DictOptionFilters]()
	if err != nil {
		return api.Fail(err)
	}
	if in.Value != "" {
		in.Values = append(in.Values, in.Value)
	}
	if len(in.Values) > 50 {
		return api.Fail(systemerr.DictTooManyValues)
	}
	for _, value := range in.Values {
		if utf8.RuneCountInString(value) > 128 {
			return api.Fail(systemerr.DictValueTooLong)
		}
	}
	options, err := models.DictOptions(r, r.PathValue("code"), in.Values...)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(options)
}
