package storageconfig

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"plugins/admin/enums"
	"plugins/system/internal/disks"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type CheckInput struct {
	Action    string `json:"action" description:"create 新增，edit 编辑，check 检测，enable 启用"`
	ID        int64  `json:"id" request:"optional" description:"存储 ID"`
	Version   int64  `json:"version" request:"optional" description:"当前版本号"`
	Name      string `json:"name" request:"optional" description:"存储名称"`
	Provider  string `json:"provider" request:"optional" description:"存储厂商标识"`
	Region    string `json:"region" request:"optional" description:"存储地域"`
	Bucket    string `json:"bucket" request:"optional" description:"存储桶名称"`
	AccessKey string `json:"access_key" request:"optional" description:"访问密钥标识"`
	Secret    string `json:"secret" request:"optional" description:"访问密钥"`
	IsPublic  *bool  `json:"is_public" request:"optional" description:"是否公开访问"`
	Direct    bool   `json:"direct" request:"optional" description:"是否启用直传"`
}

// Probe holds one actor's input. Only encrypted values are cached and the
// browser receives a one-use reference for completion or saving.
type Probe struct {
	Input     CheckInput `json:"input"`
	Actor     int64      `json:"actor"`
	Object    string     `json:"object"`
	Sample    string     `json:"sample"`
	CheckedAt time.Time  `json:"checked_at"`
}

func (c Probe) cache(ctx context.Context, stage string) (string, error) {
	payload, err := crypt.Encrypt(ctx, c)
	if err != nil {
		return "", err
	}
	id := str.Random(40)
	return id, cache.Put(ctx, fmt.Sprintf("admin:storage:%d:%s:%s", c.Actor, stage, id), payload, 5*time.Minute)
}

func takeCandidate(ctx context.Context, actor int64, stage, id string) (Probe, error) {
	var c Probe
	if len(id) != 40 {
		return c, systemerr.StorageCheckRequired
	}
	key := fmt.Sprintf("admin:storage:%d:%s:%s", actor, stage, id)
	acquired, err := cache.Lock(key+":lock", 10*time.Second).Run(ctx, func(ctx context.Context) error {
		raw, ok, err := cache.Pull[string](ctx, key)
		if err != nil || !ok {
			return err
		}
		c, err = crypt.Decrypt[Probe](ctx, raw)
		return err
	})
	if err != nil {
		return c, err
	}
	if !acquired || c.Actor != actor || c.Input.Action == "" {
		return c, systemerr.StorageCheckExpired
	}
	return c, nil
}

func (c Probe) configuration(ctx context.Context) (models.FileStorage, error) {
	f := c.Input
	var row models.FileStorage
	if f.Action == "create" {
		if f.ID != 0 || f.Version != 0 {
			return row, systemerr.StorageUnexpectedID
		}
		row = models.FileStorage{CreatorID: c.Actor, Provider: f.Provider, Status: enums.StatusEnabled, Version: 1}
		if f.Provider != disks.Local {
			if disks.Endpoint(f.Provider, f.Region, f.Bucket) == "" {
				return row, systemerr.StorageInvalidProvider
			}
			row.Region, row.Bucket = &f.Region, &f.Bucket
		}
	} else {
		var err error
		row, err = models.FileStorageVersion(ctx, f.ID, f.Version)
		if err != nil {
			return row, err
		}
		if f.Action == "enable" && row.Status != enums.StatusDisabled {
			return row, systemerr.StorageConflict
		}
		if f.Action == "check" || f.Action == "enable" {
			return row, nil
		}
		if row.Provider == disks.Local && f.IsPublic != nil {
			return row, systemerr.StorageVisibilityLocked
		}
		if f.Provider != "" && f.Provider != row.Provider {
			return row, systemerr.StorageProviderLocked
		}
	}
	row.Name = strings.TrimSpace(f.Name)
	if row.Name == "" {
		return row, systemerr.StorageNameRequired
	}
	if f.IsPublic != nil {
		row.IsPublic = *f.IsPublic
	}
	row.DirectEnabled = f.Direct
	if row.Provider == disks.Local {
		if f.Region != "" || f.Bucket != "" || f.AccessKey != "" || f.Secret != "" || f.Direct {
			return row, systemerr.StorageLocalOnly
		}
	} else if f.Action == "create" || f.AccessKey != "" || f.Secret != "" {
		if strings.TrimSpace(f.AccessKey) == "" || strings.TrimSpace(f.Secret) == "" {
			return row, systemerr.StorageCredentialsRequired
		}
		row.AccessKey, row.SecretKey = &f.AccessKey, &f.Secret
	}
	existing := model.Query[models.FileStorage]().WhereNe("id", f.ID)
	if found, err := existing.WhereEq("name", row.Name).Exists(db.Writer(ctx)); err != nil {
		return row, err
	} else if found {
		return row, systemerr.StorageNameTaken
	}
	if f.Action == "create" && row.Provider != disks.Local {
		found, err := model.Query[models.FileStorage]().WhereEq("provider", f.Provider).WhereEq("region", f.Region).WhereEq("bucket", f.Bucket).Exists(db.Writer(ctx))
		if err != nil {
			return row, err
		}
		if found {
			return row, systemerr.StorageBucketTaken
		}
	}
	return row, nil
}
