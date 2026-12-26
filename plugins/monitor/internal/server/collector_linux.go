package server

import (
	"cmp"
	"context"
	"io"
	"math"
	"os"
	"slices"
	"strings"

	"golang.org/x/sys/unix"

	"plugins/monitor/enums"
)

func collectSystem(context.Context) (system, []enums.ProbeIssue) {
	result := basicSystem()
	var platform unix.Utsname
	if unix.Uname(&platform) == nil {
		result.KernelVersion = textValue(unix.ByteSliceToString(platform.Release[:]))
		result.Architecture = unix.ByteSliceToString(platform.Machine[:])
	}
	release := localFile("/etc/os-release", 1)
	if release == "" {
		release = localFile("/usr/lib/os-release", 1)
	}
	result.OSName = textValue(fileValue(release, "NAME", "="))
	result.OSVersion = textValue(fileValue(release, "VERSION_ID", "="))
	if seconds := uptime(); seconds != nil {
		result.UptimeSeconds = new(uint64(*seconds))
	}
	return result, unavailableIf(result.UptimeSeconds == nil || result.KernelVersion == nil)
}

type cpuTicks struct {
	cores int
	ticks [8]uint64
	valid bool
}

func collectCPU(ctx context.Context) (cpu, []enums.ProbeIssue) {
	first := readCPUTicks(localFile("/proc/stat", 1))
	result := cpu{}
	info := localFile("/proc/cpuinfo", 4)
	model := fileValue(info, "model name", ":")
	if model == "" {
		model = fileValue(info, "Hardware", ":")
	}
	result.Model = textValue(model)
	assignLoad(&result, strings.Fields(localFile("/proc/loadavg", 1)))
	if waitCPUWindow(ctx) {
		second := readCPUTicks(localFile("/proc/stat", 1))
		if second.cores > 0 {
			result.LogicalCores = new(second.cores)
		}
		result.UsagePercent = cpuUsage(first, second)
	}
	return result, unavailableIf(result.UsagePercent == nil || result.Load15 == nil)
}

func readCPUTicks(raw string) cpuTicks {
	result := cpuTicks{}
	fields := strings.Fields(strings.SplitN(raw, "\n", 2)[0])
	if len(fields) < 9 || fields[0] != "cpu" {
		return result
	}
	result.valid = true
	for i, field := range fields[1:9] {
		tick := uintValue(field)
		if tick == nil {
			result.valid = false
			break
		}
		result.ticks[i] = *tick
	}
	for line := range strings.SplitSeq(raw, "\n") {
		if len(line) >= 4 && strings.HasPrefix(line, "cpu") && line[3] >= '0' && line[3] <= '9' {
			result.cores++
		}
	}
	return result
}

func cpuUsage(first, second cpuTicks) *float64 {
	if !first.valid || !second.valid || first.cores == 0 || first.cores != second.cores {
		return nil
	}
	var total, idle uint64
	for i, current := range second.ticks {
		previous := first.ticks[i]
		if current < previous || math.MaxUint64-total < current-previous {
			return nil
		}
		delta := current - previous
		total += delta
		if i == 3 || i == 4 {
			idle += delta
		}
	}
	return percent(total-idle, total)
}

func collectMemory(context.Context) (memory, []enums.ProbeIssue) {
	raw := localFile("/proc/meminfo", 1)
	value := memorySpace(kibibytes(raw, "MemTotal"), kibibytes(raw, "MemAvailable"))
	return value, unavailableIf(value.UsagePercent == nil)
}

var mountEscape = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

type mountEntry struct {
	id         uint64
	deviceID   string
	name       string
	device     string
	filesystem string
}

func collectDisk(ctx context.Context) (disk, []enums.ProbeIssue) {
	raw := localFile("/proc/self/mountinfo", 4)
	if raw == "" {
		return disk{}, []enums.ProbeIssue{enums.ProbeUnavailable}
	}
	entries := parseMounts(raw)
	value := disk{Mounts: []mount{}}
	seen := map[[2]string]bool{}
	unavailable, limited := false, false
	for start := 0; start < len(entries) && ctx.Err() == nil; {
		end := start + 1
		for end < len(entries) && entries[start].name == entries[end].name {
			end++
		}
		entry, visible := visibleMount(entries[start:end])
		start = end
		if !visible {
			unavailable = true
			continue
		}
		key := [2]string{entry.deviceID, entry.filesystem}
		if !localFilesystem(entry) || seen[key] {
			continue
		}
		if len(value.Mounts) >= maxMounts {
			limited = true
			break
		}
		seen[key] = true
		var info unix.Statfs_t
		var blockSize uint64
		if unix.Statfs(entry.name, &info) == nil {
			size := cmp.Or(info.Frsize, info.Bsize)
			blockSize = uint64(max(0, size))
		}
		row := diskMount(entry.name, entry.device, entry.filesystem, blockSize, info.Blocks, info.Bfree, info.Bavail)
		if row.IsRoot {
			value.spaceSummary = row.spaceSummary
		}
		unavailable = unavailable || row.TotalBytes == nil
		value.Mounts = append(value.Mounts, row)
	}
	codes := unavailableIf(unavailable || value.TotalBytes == nil)
	if limited {
		codes = append(codes, enums.ProbeLimitReached)
	}
	return value, codes
}

func parseMounts(raw string) []mountEntry {
	var entries []mountEntry
	for line := range strings.SplitSeq(raw, "\n") {
		left, right, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		mountFields, filesystemFields := strings.Fields(left), strings.Fields(right)
		if len(mountFields) < 5 || len(filesystemFields) < 2 {
			continue
		}
		id := uintValue(mountFields[0])
		if id == nil {
			continue
		}
		entries = append(entries, mountEntry{
			id: *id, deviceID: mountFields[2], name: mountEscape.Replace(mountFields[4]),
			device: mountEscape.Replace(filesystemFields[1]), filesystem: filesystemFields[0],
		})
	}
	slices.SortFunc(entries, func(a, b mountEntry) int { return strings.Compare(a.name, b.name) })
	return entries
}

func visibleMount(entries []mountEntry) (mountEntry, bool) {
	if len(entries) == 1 {
		return entries[0], true
	}
	var info unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, entries[0].name, unix.AT_NO_AUTOMOUNT, unix.STATX_MNT_ID, &info) != nil || info.Mask&unix.STATX_MNT_ID == 0 {
		return mountEntry{}, false
	}
	for _, entry := range entries {
		if entry.id == info.Mnt_id {
			return entry, true
		}
	}
	return mountEntry{}, false
}

func localFilesystem(entry mountEntry) bool {
	switch entry.filesystem {
	case "ext2", "ext3", "ext4", "xfs", "btrfs", "f2fs", "zfs":
		return true
	case "overlay":
		return entry.name == "/"
	default:
		return false
	}
}

func collectProcess(context.Context) (process, []enums.ProbeIssue) {
	value := basicProcess()
	value.RSSBytes = kibibytes(localFile("/proc/self/status", 1), "VmRSS")
	raw := localFile("/proc/self/stat", 1)
	end := strings.LastIndexByte(raw, ')')
	if end >= 0 {
		fields := strings.Fields(raw[end+1:])
		if len(fields) > 19 {
			start := uintValue(fields[19])
			ticks := clockTicks()
			if seconds := uptime(); start != nil && ticks > 0 && seconds != nil {
				elapsed := *seconds - float64(*start)/float64(ticks)
				if elapsed >= 0 {
					value.UptimeSeconds = new(uint64(elapsed))
				}
			}
		}
	}
	return value, unavailableIf(value.RSSBytes == nil || value.UptimeSeconds == nil)
}

func clockTicks() uint64 {
	const atClockTicks = 17 // AT_CLKTCK
	auxv, err := unix.Auxv()
	if err != nil {
		return 0
	}
	for _, pair := range auxv {
		if pair[0] == atClockTicks {
			return uint64(pair[1])
		}
	}
	return 0
}

func collectNetwork(context.Context) (network, []enums.ProbeIssue) {
	counts := make(map[string]interfaceCounters)
	for line := range strings.SplitSeq(localFile("/proc/net/dev", 1), "\n") {
		name, raw, found := strings.Cut(line, ":")
		fields := strings.Fields(raw)
		if found && len(fields) >= 16 {
			counts[strings.TrimSpace(name)] = interfaceCounters{rx: uintValue(fields[0]), tx: uintValue(fields[8])}
		}
	}
	return readNetwork(counts)
}

func uptime() *float64 {
	fields := strings.Fields(localFile("/proc/uptime", 1))
	if len(fields) == 0 {
		return nil
	}
	seconds := positiveFloat(fields[0])
	if seconds == nil || *seconds > maxSafeBytes {
		return nil
	}
	return seconds
}

func kibibytes(raw, key string) *uint64 {
	fields := strings.Fields(fileValue(raw, key, ":"))
	if len(fields) != 2 || fields[1] != "kB" {
		return nil
	}
	value := uintValue(fields[0])
	if value == nil || *value > maxSafeBytes/1024 {
		return nil
	}
	return new(*value * 1024)
}

func fileValue(raw, key, separator string) string {
	for line := range strings.SplitSeq(raw, "\n") {
		name, value, found := strings.Cut(line, separator)
		if found && strings.TrimSpace(name) == key {
			return strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return ""
}

func localFile(name string, mebibytes int64) string {
	file, err := os.Open(name)
	if err != nil {
		return ""
	}
	defer file.Close()
	limit := mebibytes << 20
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return ""
	}
	return string(raw)
}
