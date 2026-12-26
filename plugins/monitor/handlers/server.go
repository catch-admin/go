package handlers

import (
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/monitor/internal/server"
	"plugins/monitor/models"
)

type Server struct{}

type serverOverview struct {
	server.Summary
	History *[]models.ServerSample `json:"history"`
}

type ServerDetail struct {
	server.Snapshot
	History *[]models.ServerSample `json:"history"`
}

func (Server) Show(r *web.Request) *web.Response {
	snapshot, err := readSnapshot(r, server.Read)
	if err != nil {
		return api.Fail(err)
	}
	snapshot.IdentifiersVisible = true
	rows, err := models.ServerHistory(r, snapshot.InstanceID, snapshot.SampledAt, detailHistorySpan)
	return api.OK(ServerDetail{Snapshot: snapshot, History: history(r, rows, err)})
}

func serverSummary(r *web.Request, now time.Time) (*serverOverview, error) {
	snapshot, err := readSnapshot(r, server.Read)
	if err != nil {
		return nil, err
	}
	rows, err := models.ServerHistory(r, snapshot.InstanceID, now, overviewHistorySpan)
	return &serverOverview{
		Summary: snapshot.Summary(),
		History: history(r, rows, err),
	}, nil
}
