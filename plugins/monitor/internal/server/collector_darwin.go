package server

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"plugins/monitor/enums"
)

func collectSystem(context.Context) (system, []enums.ProbeIssue) {
	value := basicSystem()
	value.OSName = new("macOS")
	version, _ := unix.Sysctl("kern.osproductversion")
	value.OSVersion = textValue(version)
	kernel, _ := unix.Sysctl("kern.osrelease")
	value.KernelVersion = textValue(kernel)
	if boot, err := unix.SysctlTimeval("kern.boottime"); err == nil {
		if elapsed := time.Since(time.Unix(int64(boot.Sec), int64(boot.Usec)*1_000)); elapsed >= 0 {
			value.UptimeSeconds = new(uint64(elapsed / time.Second))
		}
	}
	return value, unavailableIf(value.OSVersion == nil || value.KernelVersion == nil || value.UptimeSeconds == nil)
}

func collectCPU(ctx context.Context) (cpu, []enums.ProbeIssue) {
	result := cpu{}
	if count, err := unix.SysctlUint32("hw.logicalcpu"); err == nil && count > 0 {
		result.LogicalCores = new(int(count))
	}
	brand, _ := unix.Sysctl("machdep.cpu.brand_string")
	result.Model = textValue(brand)
	load := runDarwin(ctx, "/usr/sbin/sysctl", "-n", "vm.loadavg")
	assignLoad(&result, strings.Fields(strings.Trim(strings.TrimSpace(load), "{}")))
	result.UsagePercent = darwinCPUUsage(ctx)
	return result, unavailableIf(result.UsagePercent == nil || result.LogicalCores == nil || result.Load15 == nil)
}

func collectMemory(ctx context.Context) (memory, []enums.ProbeIssue) {
	total, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return memory{}, []enums.ProbeIssue{enums.ProbeUnavailable}
	}
	var free, inactive *uint64
	for line := range strings.SplitSeq(runDarwin(ctx, "/usr/bin/vm_stat"), "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		switch key {
		case "Pages free":
			free = uintValue(strings.TrimSuffix(strings.TrimSpace(value), "."))
		case "Pages inactive":
			inactive = uintValue(strings.TrimSuffix(strings.TrimSpace(value), "."))
		}
	}
	var available *uint64
	pages := total / uint64(os.Getpagesize())
	if free != nil && inactive != nil && *free <= pages && *inactive <= pages-*free {
		available = bytesValue((*free + *inactive) * uint64(os.Getpagesize()))
	}
	result := memorySpace(bytesValue(total), available)
	return result, unavailableIf(result.UsagePercent == nil)
}

func collectDisk(context.Context) (disk, []enums.ProbeIssue) {
	count, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || count <= 0 {
		return disk{}, []enums.ProbeIssue{enums.ProbeUnavailable}
	}
	stats := make([]unix.Statfs_t, min(count, 64))
	size, err := unix.Getfsstat(stats, unix.MNT_NOWAIT)
	if err != nil || size < 0 {
		return disk{}, []enums.ProbeIssue{enums.ProbeUnavailable}
	}
	value := disk{Mounts: []mount{}}
	for _, info := range stats[:min(size, len(stats))] {
		name := unix.ByteSliceToString(info.Mntonname[:])
		filesystem := unix.ByteSliceToString(info.Fstypename[:])
		if name == "" || (name != "/" && (info.Flags&unix.MNT_LOCAL == 0 || filesystem == "devfs" || filesystem == "autofs")) {
			continue
		}
		entry := diskMount(name, unix.ByteSliceToString(info.Mntfromname[:]), filesystem, uint64(info.Bsize), info.Blocks, info.Bfree, info.Bavail)
		if entry.IsRoot {
			value.spaceSummary = entry.spaceSummary
		}
		value.Mounts = append(value.Mounts, entry)
	}
	slices.SortFunc(value.Mounts, func(a, b mount) int { return strings.Compare(*a.MountPoint, *b.MountPoint) })
	codes := unavailableIf(value.TotalBytes == nil)
	if len(value.Mounts) > maxMounts || count > len(stats) {
		value.Mounts = value.Mounts[:min(len(value.Mounts), maxMounts)]
		codes = append(codes, enums.ProbeLimitReached)
	}
	return value, codes
}

func collectProcess(ctx context.Context) (process, []enums.ProbeIssue) {
	value := basicProcess()
	fields := strings.Fields(runDarwin(ctx, "/bin/ps", "-o", "rss=,etime=", "-p", strconv.Itoa(os.Getpid())))
	if len(fields) == 2 {
		if rss := uintValue(fields[0]); rss != nil && *rss <= maxSafeBytes/1024 {
			value.RSSBytes = new(*rss * 1024)
		}
		value.UptimeSeconds = parseElapsed(fields[1])
	}
	return value, unavailableIf(value.RSSBytes == nil || value.UptimeSeconds == nil)
}

func parseElapsed(value string) *uint64 {
	var seconds uint64
	if days, remaining, found := strings.Cut(value, "-"); found {
		parsed := uintValue(days)
		if parsed == nil || *parsed > maxSafeBytes/86400 {
			return nil
		}
		seconds = *parsed * 86400
		value = remaining
	}
	var clock uint64
	fields := strings.Split(value, ":")
	if len(fields) < 2 || len(fields) > 3 {
		return nil
	}
	for _, field := range fields {
		number := uintValue(field)
		if number == nil || *number >= 60 {
			return nil
		}
		clock = clock*60 + *number
	}
	return new(seconds + clock)
}

func collectNetwork(ctx context.Context) (network, []enums.ProbeIssue) {
	counts := make(map[string]interfaceCounters)
	for line := range strings.SplitSeq(runDarwin(ctx, "/usr/sbin/netstat", "-ibn"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 10 || !strings.HasPrefix(fields[2], "<Link#") {
			continue
		}
		name := strings.TrimSuffix(fields[0], "*")
		counts[name] = interfaceCounters{rx: uintValue(fields[len(fields)-5]), tx: uintValue(fields[len(fields)-2])}
	}
	return readNetwork(counts)
}

func runDarwin(ctx context.Context, path string, args ...string) string {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"LC_ALL=C"}
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(output)
}
