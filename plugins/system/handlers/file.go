package handlers

import (
	"strconv"
	"time"
	"unicode/utf8"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/system/files"
	"plugins/system/handlers/requests"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type File struct{}
type FileContent struct{}

func visibleFiles(r *web.Request, self bool) (*model.Builder[models.File], error) {
	scope, err := auth.VisibleAdmins(r, r.Route().Name)
	if err != nil {
		return nil, err
	}
	return files.Visible(scope).WhereEqIf(self, "creator_id", scope.ActorID), nil
}

func filteredFiles(r *web.Request, f requests.FileSearch) (*model.Builder[models.File], error) {
	q, err := visibleFiles(r, f.Scope != "all")
	if err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(f.Keyword) > 128 {
		return nil, systemerr.FileKeywordTooLong
	}
	return q.Scope(f.Apply), nil
}

type FileRow struct {
	ID           int64     `json:"id"`
	CreatorID    int64     `json:"creator_id"`
	CreatorName  string    `json:"creator_name"`
	FolderID     int64     `json:"folder_id"`
	FolderName   string    `json:"folder_name"`
	OriginalName string    `json:"original_name"`
	DisplayName  string    `json:"display_name"`
	Kind         string    `json:"kind"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Provider     string    `json:"provider"`
	StorageName  string    `json:"storage_name"`
	IsPublic     bool      `json:"is_public"`
	CreatedAt    time.Time `json:"created_at"`
}

type FileDetail struct {
	FileRow
	Disk      string `json:"disk"`
	ObjectKey string `json:"object_key"`
}

type fileRecord struct {
	FileDetail
	OwnerName     *string
	DirectoryName *string
	Public        *bool
	DiskProvider  *string
	DiskName      *string
}

func (r fileRecord) detail() FileDetail {
	r.FolderName = "根目录"
	if r.DirectoryName != nil {
		r.FolderName = *r.DirectoryName
	}
	if r.OwnerName != nil {
		r.CreatorName = *r.OwnerName
	}
	if r.DiskProvider != nil {
		r.Provider = *r.DiskProvider
	}
	if r.DiskName != nil {
		r.StorageName = *r.DiskName
	}
	r.IsPublic = r.Public != nil && *r.Public
	return r.FileDetail
}

func (File) Index(r *web.Request) *web.Response {
	f, err := r.Query[requests.FileFilters]()
	if err != nil {
		return api.Fail(err)
	}
	q, err := filteredFiles(r, f.FileSearch)
	if err != nil {
		return api.Fail(err)
	}
	if f.FolderID != "" {
		id, err := strconv.ParseInt(f.FolderID, 10, 64)
		if err != nil || id < 0 {
			return api.Fail(systemerr.FileInvalidFolder)
		}
		q = q.WhereEq("folder_id", id)
	}
	if f.Size < 0 || f.Size > 100 {
		return api.Fail(api.PageSizeLimit(100))
	}
	page, err := models.FileRows(q.OrderByDesc("id")).Paginate[fileRecord](db.Writer(r), f.Page())
	if err != nil {
		return api.Fail(err)
	}
	return api.Page(page.Map(func(r fileRecord) FileRow { return r.detail().FileRow }), nil)
}

func (File) Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	q, err := visibleFiles(r, false)
	if err != nil {
		return api.Fail(err)
	}
	row, err := models.FileRows(q.WhereEq("id", id)).Select("admin_files.disk", "admin_files.object_key").First[fileRecord](db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(row.detail())
}

func (FileContent) Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return api.Fail(err)
	}
	q, err := visibleFiles(r, false)
	if err != nil {
		return api.Fail(err)
	}
	file, err := q.Find(db.Writer(r), id)
	if err != nil {
		return api.Fail(err)
	}
	// Only an exact first value of "inline" requests a preview.
	query := requests.FileContentQuery{Disposition: r.URL.Query().Get("disposition")}
	if query.Disposition == "inline" {
		return files.Preview(r, file)
	}
	return files.Download(r, file)
}
