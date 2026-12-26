package storageconfig

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/str"

	admin "plugins/admin/models"
	"plugins/system/internal/disks"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type CheckResult struct {
	Result  string        `json:"result,omitempty" description:"检测结论"`
	CheckID string        `json:"check_id" description:"用于保存配置的检测凭证"`
	Upload  *directUpload `json:"upload,omitempty" description:"直传检测参数"`
}

type directUpload struct {
	URL     string      `json:"url"`
	Headers http.Header `json:"headers"`
	Sample  string      `json:"sample"`
}

func Check(ctx context.Context, input CheckInput) (CheckResult, error) {
	return runCheck(ctx, input, "", false)
}

func Complete(ctx context.Context, id string, uploaded bool) (CheckResult, error) {
	return runCheck(ctx, CheckInput{}, id, uploaded)
}

func runCheck(ctx context.Context, input CheckInput, completion string, uploaded bool) (CheckResult, error) {
	actor := admin.CurrentAdmin(ctx)
	key := fmt.Sprintf("admin:storage:probe:%d", actor.ID)
	if _, err := rate.Attempt(ctx, key, rate.PerMinute(20)); err != nil {
		return CheckResult{}, err
	}
	var result CheckResult
	acquired, err := cache.Lock(key+":lock", 45*time.Second).Run(ctx, func(ctx context.Context) error {
		c := Probe{Actor: actor.ID, Input: input}
		if completion != "" {
			pending, err := takeCandidate(ctx, actor.ID, "pending", completion)
			if err != nil {
				return err
			}
			c = pending
		}
		row, err := c.configuration(ctx)
		if err != nil {
			return err
		}
		result, err = c.check(ctx, row, uploaded)
		return err
	})
	if err != nil {
		return CheckResult{}, err
	}
	if !acquired {
		return CheckResult{}, systemerr.StorageCheckBusy
	}
	return result, nil
}

func (c Probe) check(ctx context.Context, row models.FileStorage, uploaded bool) (CheckResult, error) {
	completion := c.Object != ""
	if row.Provider != disks.Local && row.AccessKey == nil {
		saved, err := model.Query[models.FileStorage]().WhereEq("id", row.ID).WhereEq("version", row.Version).
			Select("access_key", "secret_key").First[models.FileStorage](db.Writer(ctx))
		if db.IsNotFound(err) {
			return CheckResult{}, systemerr.StorageConflict
		}
		if err != nil {
			return CheckResult{}, err
		}
		row.AccessKey, row.SecretKey = saved.AccessKey, saved.SecretKey
	}
	disk, err := disks.Open(ctx, row)
	if err != nil {
		return CheckResult{}, systemerr.StorageOpenFailed
	}
	ioCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if !completion {
		c.Object = "storage-checks/" + str.Random(40)
		c.Sample = str.Random(64)
	}
	result := probe(ioCtx, disk, c.Object, c.Sample, completion)
	if completion && !uploaded && result == "passed" {
		result = "direct_failed"
	}
	if !completion && result == "passed" && row.DirectEnabled {
		c.Object = "storage-checks/" + str.Random(40)
		signed, err := disk.TemporaryUploadURL(ioCtx, c.Object, time.Minute)
		if err == nil {
			id, err := c.cache(ctx, "pending")
			if err != nil {
				return CheckResult{}, err
			}
			return CheckResult{
				CheckID: id,
				Upload:  &directUpload{URL: signed.URL, Headers: signed.Header, Sample: c.Sample},
			}, nil
		}
		result = "sign_failed"
	}
	return c.finish(ctx, row, result)
}

func (c Probe) finish(ctx context.Context, row models.FileStorage, result string) (CheckResult, error) {
	c.CheckedAt = date.Now(ctx).UTC()
	out := CheckResult{Result: result}
	if c.Input.Action == "check" {
		affected, err := models.RecordStorageCheck(ctx, row, c.CheckedAt, result)
		if err != nil {
			return CheckResult{}, err
		}
		if affected == 0 {
			if _, err := models.FileStorageVersion(ctx, row.ID, row.Version); err != nil {
				return CheckResult{}, err
			}
		}
	} else if result == "passed" {
		id, err := c.cache(ctx, "verified")
		if err != nil {
			return CheckResult{}, err
		}
		out.CheckID = id
	}
	return out, nil
}
