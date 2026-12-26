package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/str"

	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
)

const (
	cacheTTL      = 5 * time.Second
	sampleTimeout = 750 * time.Millisecond
	maxSafeBytes  = 1<<53 - 1
)

type Sample struct {
	options.Sampling
	SampledAt  time.Time `json:"sampled_at"`
	InstanceID string    `json:"instance_id"`
	Health     Health    `json:"health"`
}

type Snapshot struct {
	Sample
	IdentifiersVisible bool    `json:"identifiers_visible"`
	System             system  `json:"system"`
	CPU                cpu     `json:"cpu"`
	Memory             memory  `json:"memory"`
	Disk               disk    `json:"disk"`
	Process            process `json:"process"`
	Network            network `json:"network"`
	Issues             []issue `json:"issues"`
}

type Summary struct {
	Sample
	CPU     cpuSummary     `json:"cpu"`
	Memory  spaceSummary   `json:"memory"`
	Disk    spaceSummary   `json:"disk"`
	Process processSummary `json:"process"`
	Network networkSummary `json:"network"`
}

type system struct {
	Hostname      *string `json:"hostname"`
	Platform      string  `json:"platform"`
	OSName        *string `json:"os_name"`
	OSVersion     *string `json:"os_version"`
	KernelVersion *string `json:"kernel_version"`
	Architecture  string  `json:"architecture"`
	UptimeSeconds *uint64 `json:"uptime_seconds"`
}

type cpuSummary struct {
	UsagePercent *float64 `json:"usage_percent"`
	LogicalCores *int     `json:"logical_cores"`
	Load1        *float64 `json:"load_1"`
	Load5        *float64 `json:"load_5"`
	Load15       *float64 `json:"load_15"`
}

type cpu struct {
	cpuSummary
	Model *string `json:"model"`
}

type spaceSummary struct {
	TotalBytes     *uint64  `json:"total_bytes"`
	AvailableBytes *uint64  `json:"available_bytes"`
	UsagePercent   *float64 `json:"usage_percent"`
}

type memory struct {
	spaceSummary
	UsedBytes *uint64 `json:"used_bytes"`
}

type disk struct {
	spaceSummary
	Mounts []mount `json:"mounts"`
}

type mount struct {
	spaceSummary
	IsRoot        bool    `json:"is_root"`
	MountPoint    *string `json:"mount_point"`
	Device        *string `json:"device"`
	Filesystem    string  `json:"filesystem"`
	UsedBytes     *uint64 `json:"used_bytes"`
	ReservedBytes *uint64 `json:"reserved_bytes"`
}

type processSummary struct {
	UptimeSeconds  *uint64 `json:"uptime_seconds"`
	RSSBytes       *uint64 `json:"rss_bytes"`
	HeapAllocBytes *uint64 `json:"heap_alloc_bytes"`
}

type process struct {
	processSummary
	PID          *int    `json:"pid"`
	GoVersion    string  `json:"go_version"`
	HeapSysBytes *uint64 `json:"heap_sys_bytes"`
}

type networkSummary struct {
	InterfaceCount *int    `json:"interface_count"`
	UpCount        *int    `json:"up_count"`
	RxBytes        *string `json:"rx_bytes"`
	TxBytes        *string `json:"tx_bytes"`
}

type network struct {
	networkSummary
	InternalAddresses []string           `json:"internal_addresses"`
	ExternalAddresses []string           `json:"external_addresses"`
	Interfaces        []networkInterface `json:"interfaces"`
}

type networkInterface struct {
	Name      *string          `json:"name"`
	Up        bool             `json:"up"`
	MAC       *string          `json:"mac"`
	Addresses []networkAddress `json:"addresses"`
	RxBytes   *string          `json:"rx_bytes"`
	TxBytes   *string          `json:"tx_bytes"`
}

type networkAddress struct {
	Family  enums.AddressFamily `json:"family"`
	Address *string             `json:"address"`
	Scope   enums.AddressScope  `json:"scope"`
}

type issue struct {
	Section string           `json:"section"`
	Code    enums.ProbeIssue `json:"code"`
}

type Health struct {
	Status enums.ServerHealthStatus `json:"status"`
	Score  *int                     `json:"score"`
	Alerts []Alert                  `json:"alerts"`
}

type Alert struct {
	Code       string              `json:"code"`
	Severity   enums.AlertSeverity `json:"severity"`
	Message    string              `json:"message"`
	Suggestion string              `json:"suggestion"`
}

func (s Snapshot) Summary() Summary {
	return Summary{
		Sample: s.Sample, CPU: s.CPU.cpuSummary, Memory: s.Memory.spaceSummary,
		Disk: s.Disk.spaceSummary, Process: s.Process.processSummary, Network: s.Network.networkSummary,
	}
}

type sampler struct {
	instanceID string
	probes     []probe
	mu         sync.Mutex
	pending    *sampleRun
	cached     Snapshot
}

type sampleRun struct {
	done   chan struct{}
	result Snapshot
	err    error
}

type probe struct {
	section string
	slot    chan struct{}
	read    func(context.Context) probeResult
}

type probeResult struct {
	apply func(*Snapshot)
	codes []enums.ProbeIssue
}

func collectMetric[T any](section string, collect func(context.Context) (T, []enums.ProbeIssue), apply func(*Snapshot, T)) probe {
	return probe{section: section, slot: make(chan struct{}, 1), read: func(ctx context.Context) probeResult {
		metric, codes := collect(ctx)
		return probeResult{apply: func(s *Snapshot) { apply(s, metric) }, codes: codes}
	}}
}

var local = sampler{instanceID: str.UUID(), probes: []probe{
	collectMetric("system", collectSystem, func(s *Snapshot, v system) { s.System = v }),
	collectMetric("cpu", collectCPU, func(s *Snapshot, v cpu) { s.CPU = v }),
	collectMetric("memory", collectMemory, func(s *Snapshot, v memory) { s.Memory = v }),
	collectMetric("disk", collectDisk, func(s *Snapshot, v disk) { s.Disk = v }),
	collectMetric("process", collectProcess, func(s *Snapshot, v process) { s.Process = v }),
	collectMetric("network", collectNetwork, func(s *Snapshot, v network) { s.Network = v }),
}}

func Read(ctx context.Context, cfg options.Settings) (Snapshot, error) {
	snapshot, err := rawSnapshot(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	snapshot.Sampling = cfg.Sampling(cfg.SampleServer)
	snapshot.Health = assess(snapshot.CPU.UsagePercent, snapshot.Memory.UsagePercent, snapshot.Disk.UsagePercent, cfg)
	return snapshot, nil
}

func rawSnapshot(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	now := date.Now(ctx)
	local.mu.Lock()
	age := now.Sub(local.cached.SampledAt)
	if local.cached.InstanceID != "" && age >= 0 && age < cacheTTL {
		cached := local.cached
		local.mu.Unlock()
		return cached, nil
	}

	run := local.pending
	if run == nil {
		run = &sampleRun{done: make(chan struct{})}
		local.pending = run
		go local.sample(context.WithoutCancel(ctx), run)
	}
	local.mu.Unlock()

	select {
	case <-ctx.Done():
		return Snapshot{}, ctx.Err()
	case <-run.done:
		return run.result, run.err
	}
}

func (s *sampler) sample(parent context.Context, run *sampleRun) {
	defer func() {
		cause := recover()
		if cause != nil {
			run.err = errors.New("server sampling failed")
		}

		s.mu.Lock()
		if run.err == nil {
			s.cached = run.result
		}
		s.pending = nil
		close(run.done)
		s.mu.Unlock()

		if cause != nil {
			logPanic(parent, "sampler", cause)
		}
	}()

	ctx, cancel := context.WithTimeout(parent, sampleTimeout)
	defer cancel()

	type completedProbe struct {
		index int
		probeResult
	}
	completed := make(chan completedProbe, len(s.probes))
	pending := len(s.probes)
	for index, metric := range s.probes {
		select {
		case metric.slot <- struct{}{}:
			go func() {
				var result probeResult
				defer func() {
					cause := recover()
					<-metric.slot
					if cause != nil {
						result = probeResult{codes: []enums.ProbeIssue{enums.ProbeUnavailable}}
					}
					if ctx.Err() == nil {
						completed <- completedProbe{index, result}
					}
					if cause != nil {
						logPanic(ctx, metric.section, cause)
					}
				}()
				result = metric.read(ctx)
			}()
		default:
			pending--
		}
	}

	results := make([]probeResult, len(s.probes))
wait:
	for range pending {
		select {
		case result := <-completed:
			results[result.index] = result.probeResult
		case <-ctx.Done():
			// Drain already published data before marking unfinished probes.
			for len(completed) > 0 {
				result := <-completed
				results[result.index] = result.probeResult
			}
			break wait
		}
	}

	snapshot := Snapshot{
		Sample: Sample{SampledAt: date.Now(ctx).UTC(), InstanceID: s.instanceID},
		System: defaultSystem(), Process: defaultProcess(), Issues: []issue{},
	}
	for i, metric := range s.probes {
		result := results[i]
		if result.apply != nil {
			result.apply(&snapshot)
		} else if len(result.codes) == 0 {
			snapshot.Issues = append(snapshot.Issues, issue{metric.section, enums.ProbeTimeout})
		}
		for _, code := range result.codes {
			snapshot.Issues = append(snapshot.Issues, issue{metric.section, code})
		}
	}
	run.result = snapshot
}

var panicLogMu sync.Mutex

func logPanic(ctx context.Context, section string, cause any) {
	// A blocked log sink must not accumulate sampling goroutines.
	if !panicLogMu.TryLock() {
		return
	}
	defer panicLogMu.Unlock()
	defer func() { _ = recover() }()
	slog.ErrorContext(ctx, "Server sampling panic", "section", section,
		"panic_type", fmt.Sprintf("%T", cause), "stack", string(debug.Stack()))
}

func assess(cpu, memory, disk *float64, cfg options.Settings) Health {
	type rule struct {
		value             *float64
		warning, critical int
		code, label, tip  string
	}
	rules := [...]rule{
		{cpu, cfg.CPUWarning, cfg.CPUCritical, "cpu_usage", "CPU 使用率", "检查高 CPU 进程与近期负载。"},
		{memory, cfg.MemoryWarning, cfg.MemoryCritical, "memory_usage", "内存使用率", "检查高内存进程与可用内存变化。"},
		{disk, cfg.DiskWarning, cfg.DiskCritical, "disk_usage", "根文件系统使用率", "检查占用较大的目录及日志保留策略。"},
	}
	health := Health{Status: enums.ServerHealthy, Alerts: []Alert{}}
	score, unknown := 100, false
	warnings := []Alert{}
	for _, rule := range rules {
		switch {
		case rule.value == nil:
			unknown = true
		case *rule.value >= float64(rule.critical):
			score -= 35
			health.Alerts = append(health.Alerts, Alert{rule.code, enums.AlertCritical, rule.label + "达到严重阈值", rule.tip})
		case *rule.value >= float64(rule.warning):
			score -= 15
			warnings = append(warnings, Alert{rule.code, enums.AlertWarning, rule.label + "达到警告阈值", rule.tip})
		}
	}
	switch {
	case len(health.Alerts) > 0:
		health.Status = enums.ServerCritical
	case len(warnings) > 0:
		health.Status = enums.ServerWarning
	case unknown:
		health.Status = enums.ServerUnknown
	}
	health.Alerts = append(health.Alerts, warnings...)
	if !unknown {
		health.Score = new(max(0, score))
	}
	return health
}
