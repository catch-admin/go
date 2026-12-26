package storageconfig

import (
	"context"
	"time"

	"go.laravel.com/storage"
)

// Read back direct uploads before and after copying.
func probe(ctx context.Context, disk *storage.Disk, key, sample string, direct bool) (result string) {
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := disk.Delete(cleanup, key); err != nil && result == "passed" {
			result = "cleanup_failed"
		}
		if direct {
			if err := disk.Delete(cleanup, key+".copy"); err != nil && result == "passed" {
				result = "cleanup_failed"
			}
		}
	}()
	matches := func(path string) bool {
		b, err := disk.GetWithLimit(ctx, path, int64(len(sample)))
		return err == nil && string(b) == sample
	}
	if direct {
		if !matches(key) {
			return "direct_failed"
		}
		if err := disk.Copy(ctx, key, key+".copy"); err != nil || !matches(key+".copy") {
			return "copy_failed"
		}
	} else {
		if err := disk.Put(ctx, key, []byte(sample)); err != nil {
			return "write_failed"
		}
		if !matches(key) {
			return "read_failed"
		}
	}
	return "passed"
}
