package plugintest

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func AssertTableIndexes(t *testing.T, ctx context.Context, table string, want ...[]string) {
	t.Helper()
	indexes, err := schema.Indexes(ctx, table)
	if err != nil {
		t.Fatal(err)
	}
	if len(indexes) != len(want) {
		t.Errorf("%s indexes = %v, want %v", table, indexes, want)
	}
	for i, columns := range want {
		if !slices.ContainsFunc(indexes, func(idx db.IndexInfo) bool {
			return idx.Primary == (i == 0) && (idx.Primary || !idx.Unique) && slices.Equal(idx.Columns, columns)
		}) {
			t.Errorf("%s missing index %v", table, columns)
		}
	}
	keys, err := schema.ForeignKeys(ctx, table)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 0 {
		t.Errorf("%s has unexpected foreign keys: %v", table, keys)
	}
}
