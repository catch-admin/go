package monitor_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"plugins/admin"
	"plugins/internal/plugintest"
	"plugins/monitor"
	"plugins/system"
)

func TestMonitorContracts(t *testing.T) {
	root := t.TempDir()
	c := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{catchadmin.ServiceProvider(admin.Entry(), system.Entry(), monitor.Entry())},
	}, laraveltest.Env(map[string]string{"APP_BASE_PATH": root, "DATABASE_URL": ""}))
	doc, err := catchadmin.From(c.Context()).OpenAPI()
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"预览审计规则", "不保存规则", "预览最近的小时数"} {
		if !strings.Contains(string(doc), text) {
			t.Errorf("missing OpenAPI description %q", text)
		}
	}
	result := c.Command("catch:gen:types --plugin=monitor --json").AssertSuccessful()
	var report struct {
		Data struct {
			Monitor struct {
				Routes   int `json:"routes"`
				Declared int `json:"declared_routes"`
			} `json:"monitor"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
		t.Fatal(err)
	}
	if counts := report.Data.Monitor; counts.Routes == 0 || counts.Declared != counts.Routes {
		t.Fatalf("missing monitor contracts: %s", result.Stdout)
	}
	c.Command("catch:inspect --route=monitor.audit.show --json").AssertSuccessful().
		AssertOutputContains("before_action_id").AssertOutputContains("evidence_total").
		AssertOutputContains(`"additionalProperties":{}`).AssertOutputMissing("open_key")
	data, err := os.ReadFile(filepath.Join(root, "plugins/monitor/web/types/api.generated.ts"))
	if err != nil {
		t.Fatal(err)
	}
	types := string(data)
	_, body, _ := strings.Cut(types, "MonitorSettingsUpdateBody = ")
	body, _, _ = strings.Cut(body, "export ")
	if strings.Count(body, ": number") != 17 || strings.Count(body, ": boolean") != 5 || strings.Count(body, ": string") != 1 || strings.Contains(body, "?") || strings.Contains(body, "limits") {
		t.Errorf("unexpected settings input: %s", body)
	}
	_, status, _ := strings.Cut(types, "export type MonitorAuditRulesEnableBody ")
	status, _, _ = strings.Cut(status, "export ")
	if !strings.Contains(status, "enabled: boolean") || strings.Contains(status, "null") {
		t.Errorf("expected required boolean enabled: %s", status)
	}
	if !strings.Contains(types, "payload: Record<string, unknown> | null") {
		t.Error("expected nullable evidence payload")
	}
	for _, field := range []string{"policy: {", "aggregate: {", "defaults: Record<string, {", "max_history_days: number"} {
		if strings.Count(types, field) < 2 {
			t.Errorf("expected %s in both rule responses", field)
		}
	}
}

func TestMonitorPluginDependencies(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	c := testapp.New(t, plugintest.Options(monitor.Entry()), laraveltest.Env(map[string]string{"APP_BASE_PATH": root}))
	c.Command("catch:inspect --plugin=monitor --json").AssertSuccessful().
		AssertOutputContains(`"entry":"plugins/monitor/plugin.go"`).AssertOutputMissing("unknown_operation")
	if info, err := os.Stat("../operations.go"); err != nil || !info.Mode().IsRegular() {
		t.Fatal("expected plugin contracts in monitor/operations.go")
	}
	row := db.Values{"plugin_id": "monitor"}
	c.Command("catch:plugin:list").AssertSuccessful().AssertOutputContains("系统监控")
	c.Command("catch:plugin:enable monitor").AssertFailed()
	c.AssertDatabaseMissing("catchadmin_plugins", row)
	c.Command("catch:plugin:enable admin").AssertSuccessful()
	c.Command("catch:plugin:enable monitor").AssertFailed()
	c.Command("catch:plugin:enable system").AssertSuccessful()
	c.Command("catch:plugin:enable monitor").AssertSuccessful()
	c.AssertDatabaseHas("catchadmin_plugins", row)
	c.Command("catch:plugin:disable monitor").AssertSuccessful()
	c.AssertDatabaseMissing("catchadmin_plugins", row)
}
