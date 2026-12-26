package server

import (
	"testing"

	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
)

func TestConfiguredResourceThresholds(t *testing.T) {
	cfg := options.Defaults()
	cpu, memory, disk := 30.0, 45.0, 60.0
	if status := assess(&cpu, &memory, &disk, cfg).Status; status != enums.ServerHealthy {
		t.Fatal(status)
	}
	cfg.CPUWarning, cfg.MemoryWarning, cfg.DiskWarning = 30, 45, 60
	if h := assess(&cpu, &memory, &disk, cfg); h.Status != enums.ServerWarning || len(h.Alerts) != 3 {
		t.Fatalf("warning thresholds: %+v", h)
	}
	cfg.CPUCritical, cfg.MemoryCritical, cfg.DiskCritical = 31, 46, 61
	cpu, memory, disk = 31, 46, 61
	if h := assess(&cpu, &memory, &disk, cfg); h.Status != enums.ServerCritical || len(h.Alerts) != 3 || *h.Score != 0 {
		t.Fatalf("critical thresholds: %+v", h)
	}
}
