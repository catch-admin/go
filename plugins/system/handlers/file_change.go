package handlers

import (
	"context"
	"path"
	"strings"
	"time"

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
	changed, err := q.WhereEq("id", file.ID).Update(r, db.Values{"display_name": form.DisplayName})
	if err != nil {
		return api.Fail(err)
	}
	if changed == 0 {
		return api.Fail(systemerr.FileNotFound)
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
	return changeFiles(r, form.IDs, &form.FolderID)
}

func (FileDeletion) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.FileIDs]()
	if err != nil {
		return api.Fail(err)
	}
	return changeFiles(r, form.IDs, nil)
}

var purgeSlots = make(chan struct{}, 4)

// A nil folderID deletes the files. Zero moves them to the root folder.
func changeFiles(r *web.Request, ids []int64, folderID *int64) *web.Response {
	q, err := visibleFiles(r, false)
	if err != nil {
		return api.Fail(err)
	}
	err = db.Transaction(r, func(tx context.Context) error {
		if folderID != nil && *folderID != 0 {
			if _, err := model.Find[models.FileFolder](tx, *folderID); err != nil {
				return err
			}
		}
		batch := q.WhereIn("id", ids)
		update := func(values db.Values) error {
			n, err := batch.Update(tx, values)
			if err == nil && n != int64(len(ids)) {
				return systemerr.FileNotFound
			}
			return err
		}
		if folderID != nil {
			return update(db.Values{"folder_id": *folderID})
		}

		rows, err := batch.Select("id", "disk", "object_key").Get[models.File](tx)
		if err != nil {
			return err
		}
		if len(rows) != len(ids) {
			return systemerr.FileNotFound
		}
		if err := update(db.Values{"deleted_at": date.Now(tx).UTC()}); err != nil {
			return err
		}
		r.WithContext(tx).Background(func(ctx context.Context) error {
			select {
			case purgeSlots <- struct{}{}:
				defer func() { <-purgeSlots }()
			default:
				// system.files.prune picks up the marked rows on its next run.
				return nil
			}
			ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			return files.Purge(ctx, rows)
		})
		return nil
	})
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(FileChangeResult{Count: len(ids)})
}
