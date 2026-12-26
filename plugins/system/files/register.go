package files

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"plugins/system/models"
)

func register(ctx context.Context, input models.File) (models.File, error) {
	file, err := db.TransactionValue(ctx, func(tx context.Context) (models.File, error) {
		if input.FolderID != 0 {
			// The folder can disappear while the upload is streaming to storage.
			exists, err := model.Query[models.FileFolder]().WhereEq("id", input.FolderID).Exists(tx)
			if err != nil {
				return models.File{}, err
			}
			if !exists {
				laravel.Report(tx, fmt.Errorf("upload %s/%s: folder %d disappeared, using root", input.Disk, input.ObjectKey, input.FolderID))
				input.FolderID = 0
			}
		}
		input = registration(input)
		file, _, err := model.FirstOrCreate[models.File](tx,
			db.Values{"disk": input.Disk, "object_key": input.ObjectKey}, db.Values{
				"creator_id": input.CreatorID, "folder_id": input.FolderID,
				"original_name": input.OriginalName, "display_name": input.DisplayName, "kind": input.Kind,
				"mime_type": input.MimeType, "size_bytes": input.SizeBytes,
			})
		return file, err
	})
	if err != nil {
		return models.File{}, fmt.Errorf("register upload %s/%s (creator %d): %w", input.Disk, input.ObjectKey, input.CreatorID, err)
	}
	return file, nil
}

func registration(file models.File) models.File {
	name := path.Base(strings.ReplaceAll(file.OriginalName, "\\", "/"))
	return models.File{
		CreatorID: file.CreatorID, FolderID: file.FolderID, Disk: file.Disk, ObjectKey: file.ObjectKey,
		OriginalName: name, DisplayName: name, Kind: fileKind(name, file.MimeType),
		MimeType: file.MimeType, SizeBytes: file.SizeBytes,
	}
}

func fileKind(name, mime string) string {
	media, _, _ := strings.Cut(mime, "/")
	switch media {
	case "image", "video", "audio":
		return media
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".pdf", ".txt", ".csv", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".md", ".rtf", ".odt":
		return models.FileKindDocument
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz":
		return models.FileKindArchive
	}
	return models.FileKindOther
}

// A lost commit acknowledgement may leave a registered file. Never remove its object.
func discard(ctx context.Context, file models.File, disk *storage.Disk) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	exists, err := model.Query[models.File]().WhereEq("disk", file.Disk).WhereEq("object_key", file.ObjectKey).Exists(db.Writer(cleanup))
	if err != nil || exists {
		return err
	}
	if err := disk.Delete(cleanup, file.ObjectKey); err != nil {
		// Reuse the scheduled purge without running the registration hooks a second time.
		retry, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer stop()
		now := date.Now(retry).UTC()
		row := registration(file)
		row.FolderID = 0
		row.CreatedAt, row.UpdatedAt, row.DeletedAt = &now, &now, &now
		pending := model.InsertMany(retry, []models.File{row})
		return errors.Join(fmt.Errorf("discard %s/%s: %w", file.Disk, file.ObjectKey, err), pending)
	}
	return nil
}
