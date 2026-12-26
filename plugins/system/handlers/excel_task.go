package handlers

import (
	"net/http"

	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/exceltask"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	admin "plugins/admin/models"
	"plugins/system/enums"
	"plugins/system/files"
	"plugins/system/models"
)

type ExcelTask struct{}

func myTasks(r *web.Request) *model.Builder[models.ExcelTask] {
	return model.Query[models.ExcelTask]().WhereEq("creator_id", admin.CurrentAdmin(r).ID)
}

func (ExcelTask) Index(r *web.Request) *web.Response {
	f, err := r.Query[api.PageParams]()
	if err != nil {
		return api.Fail(err)
	}
	page, err := myTasks(r).OrderByDesc("id").Paginate(db.Writer(r), f.Page())
	if err != nil {
		return api.Fail(err)
	}
	items := page.Items()
	for i, task := range items {
		if task.Status != enums.ExcelCompleted {
			continue
		}
		items[i].CanDownload = task.Output != ""
		items[i].FileExpired = task.Output == "" && models.ExcelNeedsOutput(task.Type, task.Failed)
	}
	return api.Page(page, nil)
}

type ExcelDownload struct{}

func (ExcelDownload) Show(r *web.Request) *web.Response {
	task, err := myTasks(r).WhereEq("status", enums.ExcelCompleted).FromRoute(r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	if task.Output == "" {
		return web.Abort(http.StatusNotFound)
	}
	disk, err := files.ByCode(r, task.Disk)
	if err != nil {
		return api.Fail(lang.Get(r, "system.file.storage_unavailable"), http.StatusServiceUnavailable)
	}
	name := task.Name
	if task.Type == exceltask.TypeImport {
		name += "-纠错"
	}
	return web.DiskDownload(disk.Disk, task.Output, name+".xlsx").
		WithHeader("Content-Type", exceltask.XLSXContentType).
		WithHeader("Cache-Control", "private, no-store")
}
