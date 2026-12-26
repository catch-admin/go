package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/tree"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/enums"
	"plugins/system/handlers/requests"
	"plugins/system/internal/disks"
	"plugins/system/models"
)

type FileSummary struct{}

type folder struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Count    int64  `json:"count"`
}

type fileProvider struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type FileSummaryResponse struct {
	Total         int64                `json:"total"`
	TotalBytes    int64                `json:"total_bytes"`
	RootCount     int64                `json:"root_count"`
	Folders       []*tree.Node[folder] `json:"folders"`
	Providers     []fileProvider       `json:"providers"`
	WriteProvider *string              `json:"write_provider"`
	WriteName     string               `json:"write_name"`
}

func (FileSummary) Show(r *web.Request) *web.Response {
	f, err := r.Query[requests.FileSearch]()
	if err != nil {
		return api.Fail(err)
	}
	q, err := filteredFiles(r, f)
	if err != nil {
		return api.Fail(err)
	}
	ctx := db.Writer(r)
	groups, err := models.FileUsage(ctx, q)
	if err != nil {
		return api.Fail(err)
	}
	var total, size int64
	counts := make(map[int64]int64, len(groups))
	for _, g := range groups {
		total += g.Amount
		size += g.Bytes
		counts[g.FolderID] = g.Amount
	}
	rows, err := model.Query[models.FileFolder]().OrderBy("name").OrderBy("id").Select("id", "parent_id", "name").Get[folder](ctx)
	if err != nil {
		return api.Fail(err)
	}
	for i := range rows {
		rows[i].Count = counts[rows[i].ID]
	}
	folders, err := tree.Build(rows, int64(0), func(f folder) int64 { return f.ID }, func(f folder) int64 { return f.ParentID })
	if err != nil {
		return api.Fail(err)
	}

	storages, err := models.FileStorageMetadata().OrderBy("id").Get[models.FileStorage](ctx)
	if err != nil {
		return api.Fail(err)
	}
	labels := map[string]string{}
	for _, provider := range disks.Providers() {
		labels[provider.Code] = provider.Name
	}
	summary := FileSummaryResponse{
		Total: total, TotalBytes: size, RootCount: counts[0], Folders: folders, Providers: []fileProvider{},
	}
	for _, disk := range storages {
		if label, ok := labels[disk.Provider]; ok {
			summary.Providers = append(summary.Providers, fileProvider{Value: disk.Provider, Label: label})
			delete(labels, disk.Provider)
		}
		if disk.DefaultSlot != nil && *disk.DefaultSlot == 1 && disk.Status == enums.StatusEnabled {
			summary.WriteProvider = &disk.Provider
			summary.WriteName = disk.Name
		}
	}
	return api.OK(summary)
}
