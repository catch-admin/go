package handlers

import (
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	monitorcache "plugins/monitor/internal/cache"
	"plugins/monitor/models"
)

type Cache struct{}

type cacheOverview struct {
	monitorcache.Summary
	History *[]models.CacheSample `json:"history"`
}

type CacheDetail struct {
	monitorcache.Snapshot
	History *[]models.CacheSample `json:"history"`
}

func (Cache) Show(r *web.Request) *web.Response {
	snapshot, err := readSnapshot(r, monitorcache.Read)
	if err != nil {
		return api.Fail(err)
	}
	rows, err := models.CacheHistory(r, snapshot.Store, snapshot.SampledAt, detailHistorySpan)
	return api.OK(CacheDetail{Snapshot: snapshot, History: history(r, rows, err)})
}

func cacheSummary(r *web.Request, now time.Time, withHistory bool) (*cacheOverview, error) {
	snapshot, err := readSnapshot(r, monitorcache.Read)
	if err != nil {
		return nil, err
	}
	if !withHistory {
		return &cacheOverview{Summary: snapshot.Summary}, nil
	}
	rows, err := models.CacheHistory(r, snapshot.Store, now, overviewHistorySpan)
	return &cacheOverview{
		Summary: snapshot.Summary,
		History: history(r, rows, err),
	}, nil
}
