package requests

import (
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/internal/uploads"
)

type ExcelUpload struct {
	File *web.Upload `json:"file" description:"岗位导入工作簿"`
}

func ExcelFile(r *web.Request) (*web.Upload, error) {
	form, err := r.Bind[ExcelUpload]()
	if err != nil {
		return nil, err
	}
	if err := uploads.Validate(r, form.File, false, rule.Extensions("xlsx").Message("admin.upload.xlsx")); err != nil {
		return nil, err
	}
	return form.File, nil
}
