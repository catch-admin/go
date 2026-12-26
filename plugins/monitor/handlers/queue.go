package handlers

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/monitor/handlers/requests"
	"plugins/monitor/internal/queue"
	"plugins/monitor/models"
)

type Queue struct{}
type FailedJob struct{}

func (Queue) Show(r *web.Request) *web.Response {
	ctx, cancel := context.WithTimeout(r, 5*time.Second)
	defer cancel()
	return api.OK(queue.Read(ctx))
}

func (FailedJob) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.PageQuery]()
	if err != nil {
		return api.Fail(err)
	}
	if err := f.Check(r); err != nil {
		return api.Fail(err)
	}
	return api.Page(models.FailedJobs(r, f.Page))
}
