package handlers

import (
	"context"
	"path"
	"strings"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/system/handlers/requests"
	"plugins/system/internal/files"
	"plugins/system/models"
	"plugins/system/systemerr"
)

func (File) Update(r *web.Request) *web.Response {
	var form requests.RenameFile
	if err := r.ValidateInto(&form, rule.Field(&form.DisplayName, rule.Bail, rule.Required, rule.Max(255),
		rule.Regex(`^[^/\\\p{Cc}]+$`).Message("system.file.invalid_characters"))); err != nil {
		return api.Fail(err)
	}
	q, err := visibleFiles(r, false)
	if err != nil {
		return api.Fail(err)
	}
	file, err := q.FromRoute(r.WithContext(db.Writer(r)), "id")
	if err != nil {
		return api.Fail(err)
	}
	ext := path.Ext(file.OriginalName)
	if path.Ext(form.DisplayName) != ext || strings.Trim(strings.TrimSuffix(form.DisplayName, ext), " .") == "" {
		return api.Fail(systemerr.FileInvalidName)
	}
	if err := updateFiles(r, q.WhereEq("id", file.ID), 1, db.Values{"display_name": form.DisplayName}); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

type FileMove struct{}
type FileDeletion struct{}

type FileChangeResult struct {
	Count int `json:"count"`
}

func (FileMove) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.MoveFiles]()
	if err != nil {
		return api.Fail(err)
	}
	return changeFiles(r, form.IDs, func(tx context.Context, batch *model.Builder[models.File]) error {
		if form.FolderID != 0 {
			if _, err := model.Find[models.FileFolder](tx, form.FolderID); err != nil {
				return err
			}
		}
		return updateFiles(tx, batch, len(form.IDs), db.Values{"folder_id": form.FolderID})
	})
}

func (FileDeletion) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.FileIDs]()
	if err != nil {
		return api.Fail(err)
	}
	return changeFiles(r, form.IDs, func(tx context.Context, batch *model.Builder[models.File]) error {
		rows, err := batch.Select("id", "disk", "object_key").Get[models.File](tx)
		if err != nil {
			return err
		}
		if len(rows) != len(form.IDs) {
			return systemerr.FileNotFound
		}
		if err := updateFiles(tx, batch, len(form.IDs), db.Values{"deleted_at": date.Now(tx).UTC()}); err != nil {
			return err
		}
		r.WithContext(tx).Background(files.BackgroundPurge(rows))
		return nil
	})
}

func changeFiles(r *web.Request, ids []int64, change func(context.Context, *model.Builder[models.File]) error) *web.Response {
	q, err := visibleFiles(r, false)
	if err != nil {
		return api.Fail(err)
	}
	err = db.Transaction(r, func(tx context.Context) error {
		return change(tx, q.WhereIn("id", ids))
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(FileChangeResult{Count: len(ids)})
}

func updateFiles(ctx context.Context, q *model.Builder[models.File], count int, values db.Values) error {
	n, err := q.Update(ctx, values)
	if err == nil && n != int64(count) {
		return systemerr.FileNotFound
	}
	return err
}
