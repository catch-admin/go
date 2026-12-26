// Package tasks stores Excel jobs and their private files for all plugins.
package tasks

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"go.catchadmin.com/catchadmin/access"
	"go.catchadmin.com/catchadmin/events"
	"go.catchadmin.com/catchadmin/excel"
	"go.catchadmin.com/catchadmin/exceltask"
	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/internal/uploads"
	"plugins/system/enums"
	"plugins/system/files"
	"plugins/system/models"
)

type Store struct{}

func (Store) Create(ctx context.Context, req exceltask.Request, src io.Reader) (int64, error) {
	actor, err := auth.Current(ctx)
	if err != nil {
		return 0, err
	}
	disk, err := files.Default(ctx)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx).UTC()
	task := models.ExcelTask{
		CreatedAt: &now,
		Name:      req.Name, Type: req.Type, Action: req.Action, Params: string(req.Params),
		Status: enums.ExcelPending, CreatorID: actor.ID, Disk: disk.Code,
	}
	if src != nil {
		task.Source = uploads.Directory(ctx, uploads.Excel, now) + rand.Text() + ".xlsx"
		if err := disk.WriteStream(ctx, task.Source, src); err != nil {
			return 0, err
		}
	}
	if err := model.Create(ctx, &task); err != nil {
		if task.Source != "" {
			err = errors.Join(err, disk.Delete(ctx, task.Source))
		}
		return 0, err
	}
	return task.ID, nil
}

var errClaimed = errors.New("excel task already claimed")

func (Store) Start(ctx context.Context, id int64) (exceltask.Work, error) {
	var work exceltask.Work
	q := model.Query[models.ExcelTask]().WhereEq("id", id)
	n, err := q.WhereEq("status", enums.ExcelPending).Update(ctx, db.Values{"status": enums.ExcelRunning})
	if err != nil {
		return work, err
	}
	if n == 0 {
		return work, errClaimed
	}
	task, err := q.First(db.Writer(ctx))
	if err != nil {
		return work, err
	}
	work.Subject = access.Subject{ID: strconv.FormatInt(task.CreatorID, 10)}
	if err := auth.Authorize(access.WithSubject(ctx, &work.Subject), task.Action); err != nil {
		return work, err
	}
	disk, err := files.ByCode(ctx, task.Disk)
	if err != nil {
		return work, err
	}
	if task.Type == exceltask.TypeImport {
		work.Source, err = disk.ReadStream(ctx, task.Source)
		if err != nil {
			return work, err
		}
	}
	work.Request = exceltask.Request{Type: task.Type, Name: task.Name, Action: task.Action, Params: []byte(task.Params)}
	work.Output = &output{ctx: ctx, save: func(r io.Reader) error {
		return disk.WriteStream(ctx, outputPath(ctx, task), r)
	}}
	work.Progress = func(result excel.Result) {
		writeCtx := ctx
		if ctx.Err() != nil {
			// The worker reports committed rows once more after cancellation.
			var cancel context.CancelFunc
			writeCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
		}
		if _, err := q.WhereEq("status", enums.ExcelRunning).Update(writeCtx, counts(result)); err != nil {
			laravel.Report(writeCtx, err)
		}
	}
	return work, nil
}

type output struct {
	ctx    context.Context
	save   func(io.Reader) error
	writer *io.PipeWriter
	done   chan error
}

func (o *output) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if err := o.ctx.Err(); err != nil {
		return 0, err
	}
	// Successful imports without rejected rows produce no file.
	if o.writer == nil {
		r, w := io.Pipe()
		o.writer = w
		o.done = make(chan error, 1)
		stop := context.AfterFunc(o.ctx, func() {
			w.CloseWithError(o.ctx.Err())
		})
		go func() {
			err := o.save(r)
			stop()
			r.CloseWithError(err)
			o.done <- err
			close(o.done)
		}()
	}
	n, err := o.writer.Write(p)
	if errors.Is(err, io.ErrClosedPipe) && o.ctx.Err() != nil {
		return n, o.ctx.Err()
	}
	return n, err
}

func (o *output) Close() error {
	if o.writer == nil {
		return nil
	}
	o.writer.CloseWithError(o.ctx.Err())
	return <-o.done
}

// The worker may finish on another day. Always use the task's creation date.
func outputPath(ctx context.Context, task models.ExcelTask) string {
	dir := uploads.Directory(ctx, uploads.Excel, *task.CreatedAt)
	return dir + "result-" + strconv.FormatInt(task.ID, 10) + ".xlsx"
}

func counts(r excel.Result) db.Values {
	return db.Values{"total": r.Total, "succeeded": r.Succeeded, "failed": r.Failed}
}

func (Store) Complete(ctx context.Context, id int64, r excel.Result) error {
	task, err := model.Query[models.ExcelTask]().Find(db.Writer(ctx), id)
	if err != nil {
		return err
	}
	values := counts(r)
	values["status"] = enums.ExcelCompleted
	if models.ExcelNeedsOutput(task.Type, r.Failed) {
		values["output"] = outputPath(ctx, task)
	}
	n, err := model.Query[models.ExcelTask]().WhereEq("id", id).WhereEq("status", enums.ExcelRunning).Update(ctx, values)
	if err != nil || n == 0 {
		return err
	}
	task.Status = enums.ExcelCompleted
	task.Total, task.Succeeded, task.Failed = r.Total, r.Succeeded, r.Failed
	notifyResult(ctx, task)
	return nil
}

func (Store) Fail(ctx context.Context, id int64, cause error) error {
	if errors.Is(cause, errClaimed) {
		return nil
	}
	message := lang.Get(ctx, "system.excel.failed")
	if header, ok := errors.AsType[*excel.HeaderError](cause); ok {
		message = exceltask.HeaderMessage(ctx, header)
	} else if excel.IsFormatError(cause) {
		message = lang.Get(ctx, "core.excel.invalid_workbook")
	} else if web.StatusOf(cause) == http.StatusForbidden {
		message = lang.Get(ctx, "system.excel.forbidden")
	}
	n, err := model.Query[models.ExcelTask]().WhereEq("id", id).WhereIn("status", []enums.ExcelStatus{enums.ExcelPending, enums.ExcelRunning}).
		Update(ctx, db.Values{"status": enums.ExcelFailed, "error": message})
	if err != nil || n == 0 {
		return err
	}
	task, err := model.Query[models.ExcelTask]().Find(db.Writer(ctx), id)
	if err != nil {
		laravel.Report(ctx, err)
		return nil
	}
	notifyResult(ctx, task)
	return nil
}

func notifyResult(ctx context.Context, task models.ExcelTask) {
	var result, titleKey, content string
	switch {
	case task.Status == enums.ExcelFailed:
		result, titleKey, content = "failed", "system.excel.export_failed", task.Error
		if task.Type == exceltask.TypeImport {
			titleKey = "system.excel.import_failed"
		}
	case task.Type == exceltask.TypeExport:
		result, titleKey = "completed", "system.excel.export_completed"
		content = lang.Choice(ctx, task.Total, "system.excel.export_total", "system.excel.export_total")
	case task.Failed == 0:
		result, titleKey = "completed", "system.excel.import_completed"
		content = lang.Choice(ctx, task.Succeeded, "system.excel.import_total", "system.excel.import_total")
	case task.Succeeded == 0:
		result, titleKey = "rejected", "system.excel.import_empty"
		content = lang.Choice(ctx, task.Failed, "system.excel.import_errors", "system.excel.import_errors")
	default:
		result, titleKey = "rejected", "system.excel.import_partial"
		content = lang.Get(ctx, "system.excel.import_counts", "succeeded", task.Succeeded, "failed", task.Failed)
	}
	if err := event.Dispatch(ctx, events.Notify{
		Type:    "excel." + string(task.Type) + "." + result,
		To:      []int64{task.CreatorID},
		Title:   lang.Get(ctx, titleKey, "name", task.Name),
		Content: content,
		Key:     fmt.Sprintf("excel:%d:terminal", task.ID),
		Data:    map[string]any{"task_id": task.ID},
	}); err != nil {
		laravel.Report(ctx, err)
	}
}
