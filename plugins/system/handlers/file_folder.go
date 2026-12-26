package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	admin "plugins/admin/models"
	"plugins/system/handlers/requests"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type FileFolder struct{}

func (FileFolder) Store(r *web.Request) *web.Response {
	return saveFolder(r, models.FileFolder{CreatorID: admin.CurrentAdmin(r).ID})
}

func (FileFolder) Update(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.FileFolder](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	return saveFolder(r, folder)
}

func saveFolder(r *web.Request, folder models.FileFolder) *web.Response {
	form, err := r.Validate[requests.FileFolder]()
	if err != nil {
		return api.Fail(err)
	}
	parentID, sent := form.ParentID.Get()
	if !sent {
		parentID = folder.ParentID
	}
	if err := folder.CheckParent(db.Writer(r), parentID); err != nil {
		return api.Fail(err)
	}
	if folder.ID == 0 {
		folder.ParentID, folder.Name = parentID, form.Name
		err = model.Create(r, &folder)
	} else {
		err = model.Update(r, &folder, db.Values{"parent_id": parentID, "name": form.Name})
	}
	if db.IsUniqueViolation(err) {
		return api.Fail(systemerr.FolderNameTaken)
	}
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(folder)
}

func (FileFolder) Destroy(r *web.Request) *web.Response {
	folder, err := model.FromRoute[models.FileFolder](r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	used, err := model.Query[models.FileFolder]().WhereEq("id", folder.ID).
		WhereGroup(func(q *model.Builder[models.FileFolder]) *model.Builder[models.FileFolder] {
			return q.Has("children").OrHasWhere("files", func(files *model.Builder[models.File]) *model.Builder[models.File] {
				return files.WhereNull("deleted_at")
			})
		}).Exists(db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	if used {
		return api.Fail(systemerr.FolderNotEmpty)
	}
	if err := model.Delete(r, &folder); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}
