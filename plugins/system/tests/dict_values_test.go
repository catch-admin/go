package system_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"plugins/internal/plugintest"
	"plugins/system/models"
)

func TestDictBusinessValues(t *testing.T) {
	client, manager := plugintest.Manager(t)
	ctx := client.Context()
	const code = "member_level"
	level := createDict(t, manager, code)
	items := level + "/items"
	first := plugintest.SavedID(t, manager.PostJSON(items, map[string]any{"label": "普通", "value": "01", "tag_type": "info"}))
	manager.PostJSON(items, map[string]string{"label": "黄金", "value": "1"}).AssertOK()
	url := fmt.Sprintf("%s/%d", items, first)

	assertValid := func(value string, want bool) {
		t.Helper()
		if valid, err := models.ValidDictValue(ctx, code, value); err != nil || valid != want {
			t.Fatalf("valid %q = %t, want %t, err = %v", value, valid, want, err)
		}
	}
	assertValid("01", true)
	assertValid("1", true)
	assertValid("001", false)
	manager.PutJSON(level+"/status", map[string]int{"status": 2}).AssertOK()
	assertValid("01", false)
	manager.GetJSON(levelOptions+"?current_values%5B%5D=01&current_values%5B%5D=1").AssertOK().
		AssertJSONCount("data", 2).AssertJSONPath("data.0.value", "01").AssertJSONPath("data.1.value", "1").
		AssertJSONPath("data.0.disabled", true).AssertJSONPath("data.1.disabled", true)
	manager.PutJSON(level+"/status", map[string]int{"status": 1}).AssertOK()
	manager.PutJSON(url+"/status", map[string]int{"status": 2}).AssertOK()
	manager.PutJSON(url, map[string]any{"label": "旧等级", "tag_type": nil, "sort": 0}).
		AssertOK().AssertJSONPath("data.sort", 0).AssertJSONPath("data.tag_type", nil)
	assertValid("01", false)
	assertValid("1", true)
	item, err := models.FindDictItem(ctx, code, "01")
	if err != nil || item.ID != first || item.Label != "旧等级" || item.TagType != nil {
		t.Fatalf("historical item = %+v, err = %v", item, err)
	}
	manager.GetJSON(levelOptions+"?current_value=01").AssertOK().AssertJSONCount("data", 2)
	if allowed, err := models.ValidDictChange(ctx, code, "1", "01"); err != nil || allowed {
		t.Fatalf("cannot select inactive value, allowed = %t, err = %v", allowed, err)
	}
	manager.DeleteJSON(url).AssertOK()
	if _, err := models.FindDictItem(ctx, code, "01"); !db.IsNotFound(err) {
		t.Fatalf("expected deleted item to be missing, err = %v", err)
	}
	if allowed, err := models.ValidDictChange(ctx, code, "01", "01"); err != nil || !allowed {
		t.Fatalf("unchanged deleted value should survive edit, allowed = %t, err = %v", allowed, err)
	}
}

func TestDictInputBoundaries(t *testing.T) {
	_, manager := plugintest.Manager(t)
	items := createDict(t, manager, "custom code") + "/items"
	for _, test := range []struct {
		field string
		value any
	}{
		{"sort", nil}, {"sort", 2147483648},
		{"value", "a\nb"}, {"value", 1}, {"label", ""},
	} {
		payload := map[string]any{"label": "黄金", "value": "01"}
		payload[test.field] = test.value
		manager.PostJSON(items, payload).AssertUnprocessable().AssertJSONCount("data."+test.field, 1)
	}
	manager.GetJSON(items).AssertOK().AssertJSONPath("total", 0)
	manager.PostJSON(items, map[string]any{"label": "黄金", "value": "01", "tag_type": "other", "sort": -1}).
		AssertOK().AssertJSONPath("data.tag_type", "other").AssertJSONPath("data.sort", -1)
}
