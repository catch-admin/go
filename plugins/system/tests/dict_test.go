package system_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"plugins/internal/plugintest"
)

const (
	dictsURL     = "/admin/dicts"
	levelOptions = "/admin/dict-options/member_level"
)

func createDict(t *testing.T, manager *laraveltest.Client, code string) string {
	t.Helper()
	id := plugintest.SavedID(t, manager.PostJSON(dictsURL, map[string]string{"name": "会员等级", "code": code}))
	return fmt.Sprintf("%s/%d", dictsURL, id)
}

func TestDictListsAndOptionValues(t *testing.T) {
	client, manager := plugintest.Manager(t)
	level := createDict(t, manager, "member_level")
	items := level + "/items"
	other := createDict(t, manager, "Member_level")
	for _, list := range []string{dictsURL, items} {
		manager.GetJSON(list).AssertOK().AssertJSONPath("current", 1).AssertJSONPath("size", 20)
		manager.GetJSON(list+"?current=bad&size=10").AssertOK().AssertJSONPath("current", 1).AssertJSONPath("size", 10)
	}
	manager.PutJSON(other, map[string]any{"name": "来源"}).AssertOK()
	manager.PutJSON(other+"/status", map[string]int{"status": 2}).AssertOK()
	manager.GetJSON(dictsURL+"?keyword=member&status=1").AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.code", "member_level")
	manager.GetJSON(dictsURL+"?keyword=来源").AssertOK().AssertJSONPath("total", 1).
		AssertJSONPath("data.0.code", "Member_level")
	manager.GetJSON(dictsURL+"?current=2&size=1").AssertOK().AssertJSONPath("total", 2).
		AssertJSONPath("size", 1).AssertJSONPath("current", 2).AssertJSONPath("data.0.code", "member_level")

	for _, value := range []string{"01", "1", "Gold", "gold"} {
		manager.PostJSON(items, map[string]string{"label": "等级" + value, "value": value}).
			AssertOK().AssertJSONPath("data.sort", 1).AssertJSONPath("data.status", 1)
	}
	first := plugintest.SavedID(t, manager.PostJSON(items, map[string]any{
		"label": "普通", "value": "0", "sort": 0, "tag_type": "info", "description": "后台备注",
	}))
	client.AssertDatabaseHas("admin_dict_items", db.Values{
		"id": first, "sort": 0, "creator_id": plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager")),
	})
	manager.GetJSON(items+"?label=等级&status=1&size=1&current=2").AssertOK().
		AssertJSONPath("total", 4).AssertJSONPath("data.0.value", "1")
	manager.GetJSON(items+"?value=Gold").AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.value", "Gold")
	manager.GetJSON(levelOptions).AssertOK().AssertJSONCount("data", 5).
		AssertJSONPath("data.0", map[string]any{"label": "普通", "value": "0", "tag_type": "info", "disabled": false}).
		AssertJSONPath("data.1.value", "01").AssertJSONPath("data.2.value", "1").
		AssertJSONPath("data.3.value", "Gold").AssertJSONPath("data.4.value", "gold")
	manager.PostJSON(other+"/items", map[string]string{"label": "其他", "value": "01"}).AssertOK()
	manager.GetJSON("/admin/dict-options/Member_level").AssertOK().AssertJSONPath("data", []any{})
	manager.GetJSON("/admin/dict-options/unknown").AssertNotFound()
}

func TestDictSearchTreatsWildcardsAsText(t *testing.T) {
	_, manager := plugintest.Manager(t)
	items := createDict(t, manager, "member_level") + "/items"
	createDict(t, manager, "memberXlevel")
	manager.GetJSON(dictsURL+"?keyword=member_level").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.code", "member_level")

	manager.PostJSON(items, map[string]string{"label": "50%", "value": "half"}).AssertOK()
	manager.PostJSON(items, map[string]string{"label": "500", "value": "full"}).AssertOK()
	manager.GetJSON(items+"?label=50%25").AssertOK().
		AssertJSONPath("total", 1).AssertJSONPath("data.0.value", "half")
}

func TestDictCreateAndPartialUpdate(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PostJSON(dictsURL, map[string]string{}).AssertUnprocessable().
		AssertJSONPath("data.name.0", "请输入字典名称").AssertJSONPath("data.code.0", "请输入字典编码")
	level := createDict(t, manager, "level")
	manager.PutJSON(level, map[string]string{"code": "level"}).AssertUnprocessable().AssertJSONCount("data.code", 1)
	manager.PutJSON(level, map[string]string{"description": "备注"}).AssertOK().
		AssertJSONPath("data.name", "会员等级")
	manager.PutJSON(level, map[string]any{"description": nil}).AssertOK().
		AssertJSONPath("data.description", nil).AssertJSONPath("data.code", "level")
	items := level + "/items"
	manager.PostJSON(items, map[string]string{}).AssertUnprocessable().
		AssertJSONPath("data.label.0", "请输入标签名称").AssertJSONPath("data.value.0", "请输入字典键值")
	id := plugintest.SavedID(t, manager.PostJSON(items, map[string]string{"label": "黄金", "value": "01"}))
	url := fmt.Sprintf("%s/%d", items, id)
	dictID := plugintest.RowID(t, client, db.Table("admin_dicts").WhereEq("code", "level"))
	manager.PutJSON(url, map[string]int64{"dict_id": dictID}).AssertUnprocessable().AssertJSONCount("data.dict_id", 1)
	manager.PutJSON(url, map[string]string{"value": "01"}).AssertUnprocessable().AssertJSONCount("data.value", 1)
	manager.PutJSON(url, map[string]string{"description": "备注"}).AssertOK().
		AssertJSONPath("data.sort", 1).AssertJSONPath("data.label", "黄金")
}

func TestDictValidationAndItemOwnership(t *testing.T) {
	client, manager := plugintest.Manager(t)
	level := createDict(t, manager, "001")
	other := createDict(t, manager, "source")
	otherID := plugintest.RowID(t, client, db.Table("admin_dicts").WhereEq("code", "source"))
	levelID := plugintest.RowID(t, client, db.Table("admin_dicts").WhereEq("code", "001"))
	items := level + "/items"
	for _, id := range []any{levelID, otherID, nil} {
		manager.PostJSON(items, map[string]any{"label": "黄金", "value": "01", "dict_id": id}).
			AssertUnprocessable().AssertJSONCount("data.dict_id", 1)
	}
	manager.PostJSON(dictsURL, map[string]string{"code": "new"}).AssertUnprocessable().AssertJSONCount("data.name", 1)
	manager.PostJSON(items, map[string]string{"label": "黄金"}).AssertUnprocessable().AssertJSONCount("data.value", 1)
	for _, code := range []string{"", strings.Repeat("a", 65), "001"} {
		manager.PostJSON(dictsURL, map[string]string{"name": "重复", "code": code}).
			AssertUnprocessable().AssertJSONCount("data.code", 1)
	}
	manager.PutJSON(level, map[string]string{"name": "等级", "code": "002"}).
		AssertUnprocessable().AssertJSONCount("data.code", 1)
	manager.PutJSON(level+"/status", map[string]int{"status": 3}).AssertUnprocessable()
	manager.GetJSON(dictsURL + "?status=bad").AssertUnprocessable()
	manager.GetJSON(items+"?size=bad").AssertOK().AssertJSONPath("size", 20)
	manager.GetJSON(items+"?size=101").AssertUnprocessable().AssertJSONCount("data.size", 1)
	manager.PostJSON(items, map[string]string{"label": "黄金", "value": " ", "tag_type": strings.Repeat("x", 13)}).
		AssertUnprocessable().AssertJSONCount("data.value", 1).AssertJSONCount("data.tag_type", 1)
	manager.PostJSON(items, map[string]any{"label": "黄金", "value": "01", "sort": nil}).
		AssertUnprocessable().AssertJSONCount("data.sort", 1)

	item := map[string]string{"label": "黄金", "value": "01"}
	id := plugintest.SavedID(t, manager.PostJSON(items, item).AssertJSONPath("data.dict_id", levelID))
	url := fmt.Sprintf("%s/%d", items, id)
	mismatch := fmt.Sprintf("%s/items/%d", other, id)
	manager.PostJSON(items, item).AssertUnprocessable().AssertJSONCount("data.value", 1)
	manager.PutJSON(url, map[string]string{"label": "黄金", "value": "02"}).
		AssertUnprocessable().AssertJSONCount("data.value", 1)
	manager.PutJSON(url, map[string]any{"label": "黄金", "dict_id": otherID}).
		AssertUnprocessable().AssertJSONCount("data.dict_id", 1)
	manager.PutJSON(mismatch, map[string]string{"label": "其他"}).AssertNotFound()
	manager.PutJSON(mismatch+"/status", map[string]int{"status": 2}).AssertNotFound()
	manager.DeleteJSON(mismatch).AssertNotFound()
	manager.GetJSON("/admin/dict-options/001").AssertOK().AssertJSONPath("data.0.label", "黄金")
}

func TestDictDisabledValues(t *testing.T) {
	_, manager := plugintest.Manager(t)
	level := createDict(t, manager, "member_level")
	items := level + "/items"
	entry := map[string]string{"label": "黄金", "value": "01"}
	id := plugintest.SavedID(t, manager.PostJSON(items, entry))
	url := fmt.Sprintf("%s/%d", items, id)
	disabled := map[string]int{"status": 2}
	for range 2 {
		manager.PutJSON(url+"/status", disabled).AssertOK().AssertJSONPath("code", 200).AssertJSONPath("data", nil)
	}
	manager.PutJSON(url, map[string]string{"label": "金牌"}).AssertOK().AssertJSONPath("data.status", 2)
	manager.GetJSON(levelOptions).AssertOK().AssertJSONPath("data", []any{})
	manager.GetJSON(levelOptions+"?current_value=01").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.label", "金牌").AssertJSONPath("data.0.disabled", true)
	manager.GetJSON(levelOptions+"?current_value=1").AssertOK().AssertJSONCount("data", 0)
	manager.GetJSON(levelOptions+"?current_values[]=01&current_values[]=1").AssertOK().
		AssertJSONCount("data", 1).AssertJSONCount("data.0", 4).AssertJSONPath("data.0.disabled", true).
		AssertJSONPath("data.0.value", "01").AssertJSONPath("data.0.tag_type", nil)
	manager.PutJSON(level+"/status", disabled).AssertOK().AssertJSONPath("data", nil)
	manager.PutJSON(url+"/status", map[string]int{"status": 1}).AssertOK()
	manager.GetJSON(levelOptions).AssertOK().AssertJSONCount("data", 0)
	manager.GetJSON(levelOptions+"?current_value=01").AssertOK().AssertJSONPath("data.0.disabled", true)
	manager.PutJSON(url+"/status", disabled).AssertOK()
	manager.PutJSON(level+"/status", map[string]int{"status": 1}).AssertOK()
	manager.GetJSON(items+"?status=2").AssertOK().AssertJSONPath("data.0.value", "01")
	manager.GetJSON(levelOptions).AssertOK().AssertJSONCount("data", 0)
}

func TestDictDeleteAndReuse(t *testing.T) {
	client, manager := plugintest.Manager(t)
	level := createDict(t, manager, "member_level")
	items := level + "/items"
	entry := map[string]string{"label": "黄金", "value": "01"}
	id := plugintest.SavedID(t, manager.PostJSON(items, entry))
	url := fmt.Sprintf("%s/%d", items, id)
	manager.DeleteJSON(url).AssertOK().AssertJSONPath("code", 200)
	manager.DeleteJSON(url).AssertNotFound()
	client.AssertDatabaseMissing("admin_dict_items", db.Values{"id": id})
	manager.GetJSON(levelOptions+"?current_value=01").AssertOK().AssertJSONCount("data", 0)
	first := plugintest.SavedID(t, manager.PostJSON(items, entry))
	second := plugintest.SavedID(t, manager.PostJSON(items, map[string]any{"label": "普通", "value": "0"}))
	manager.PutJSON(fmt.Sprintf("%s/%d/status", items, second), map[string]int{"status": 2}).AssertOK()
	other := createDict(t, manager, "source")
	manager.PostJSON(other+"/items", entry).AssertOK()

	manager.DeleteJSON(level).AssertStatus(409)
	client.AssertDatabaseCount("admin_dict_items", 3)
	for _, itemID := range []int64{first, second} {
		manager.DeleteJSON(fmt.Sprintf("%s/%d", items, itemID)).AssertOK()
	}
	manager.DeleteJSON(level).AssertOK()
	client.AssertDatabaseMissing("admin_dicts", db.Values{"code": "member_level"})
	client.AssertDatabaseCount("admin_dict_items", 1)
	manager.GetJSON(other+"/items").AssertOK().AssertJSONPath("data.0.value", "01")
	manager.GetJSON(levelOptions).AssertNotFound()
	manager.GetJSON(items).AssertNotFound()
	manager.PostJSON(items, entry).AssertNotFound()

	recreated := createDict(t, manager, "member_level")
	manager.GetJSON(recreated+"/items").AssertOK().AssertJSONPath("total", 0)
	manager.PostJSON(recreated+"/items", map[string]string{"label": "新等级", "value": "01"}).AssertOK()
	manager.GetJSON(levelOptions).AssertOK().AssertJSONPath("data.0.label", "新等级")
}

func TestDictDeletionRequiresEmptyDictionary(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	node := db.Table("admin_permissions").WhereEq("permission_key", "permission.dicts.destroy")
	plugintest.GrantMemberPermissions(t, manager, plugintest.RowID(t, client, node))
	level := createDict(t, manager, "member_level")
	manager.PostJSON(level+"/items", map[string]string{"label": "黄金", "value": "01"}).AssertOK()
	member.DeleteJSON(level).AssertStatus(409)
	manager.GetJSON(levelOptions).AssertOK().AssertJSONPath("data.0.label", "黄金")
	member.DeleteJSON(createDict(t, manager, "empty")).AssertOK()
}

func TestDictOptionsAccessWithoutManagement(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	items := createDict(t, manager, "member_level") + "/items"
	manager.PostJSON(items, map[string]string{"label": "黄金", "value": "01"}).AssertOK()
	client.GetJSON(levelOptions).AssertUnauthorized()
	manager.GetJSON("/admin/user/info").AssertOK().AssertJSONFragment(map[string]any{
		"name": "Dict", "path": "/system/dict", "component": "/plugins/system/dict",
	})
	member.GetJSON("/admin/user/info").AssertOK().AssertJSONCount("data.actions", 0).AssertJSONCount("data.menus", 0)
	member.GetJSON(levelOptions).AssertOK().AssertJSONPath("data.0.value", "01")
	member.GetJSON(dictsURL).AssertForbidden()
	member.GetJSON(items).AssertForbidden()
	member.PostJSON(items, nil).AssertForbidden()
}

func TestDictEditingDoesNotGrantStatusChanges(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	var grants []int64
	for _, action := range []string{"dicts.store", "dicts.update", "dict-items.store", "dict-items.update"} {
		grants = append(grants, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission."+action)))
	}
	plugintest.GrantMemberPermissions(t, manager, grants...)
	id := plugintest.SavedID(t, member.PostJSON(dictsURL, map[string]any{
		"name": "等级", "code": "member_level", "status": 2,
	}).AssertJSONPath("data.status", 1))
	level := fmt.Sprintf("%s/%d", dictsURL, id)
	member.PutJSON(level, map[string]any{"name": "会员等级", "status": 2}).AssertOK().AssertJSONPath("data.status", 1)
	member.PutJSON(level+"/status", map[string]int{"status": 2}).AssertForbidden()
	items := level + "/items"
	itemID := plugintest.SavedID(t, member.PostJSON(items, map[string]any{
		"label": "金牌", "value": "01", "status": 2,
	}).AssertJSONPath("data.status", 1))
	url := fmt.Sprintf("%s/%d", items, itemID)
	member.PutJSON(url, map[string]any{"label": "黄金", "status": 2}).AssertOK().AssertJSONPath("data.status", 1)
	member.PutJSON(url+"/status", map[string]int{"status": 2}).AssertForbidden()
	member.DeleteJSON(url).AssertForbidden()
	member.DeleteJSON(level).AssertForbidden()
	manager.GetJSON(levelOptions).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.label", "黄金")
}

func TestDictErrorLocales(t *testing.T) {
	_, manager := plugintest.Manager(t)
	level := createDict(t, manager, "level")
	en := manager.WithHeader("Accept-Language", "en")
	en.PostJSON(dictsURL, map[string]string{}).AssertUnprocessable().
		AssertJSONPath("msg", "Enter a dictionary name.").AssertJSONPath("data.code.0", "Enter a dictionary code.")
	en.PutJSON(level, map[string]string{"code": "other"}).AssertUnprocessable().
		AssertJSONPath("data.code.0", "The dictionary code cannot be changed after creation.")
}
