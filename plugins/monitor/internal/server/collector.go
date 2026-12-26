package server

import (
	"context"
	"math"
	"net"
	"net/netip"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"plugins/monitor/enums"
)

const maxMounts = 32

func defaultSystem() system {
	return system{Platform: runtime.GOOS, Architecture: runtime.GOARCH}
}

func basicSystem() system {
	value := defaultSystem()
	hostname, _ := os.Hostname()
	value.Hostname = textValue(hostname)
	return value
}

func defaultProcess() process {
	return process{PID: new(os.Getpid()), GoVersion: runtime.Version()}
}

func basicProcess() process {
	value := defaultProcess()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	value.HeapAllocBytes = bytesValue(stats.HeapAlloc)
	value.HeapSysBytes = bytesValue(stats.HeapSys)
	return value
}

func memorySpace(total, available *uint64) memory {
	result := memory{spaceSummary: spaceSummary{TotalBytes: total}}
	if total != nil && *total > 0 && available != nil && *available <= *total {
		result.AvailableBytes = available
		result.UsedBytes = new(*total - *available)
		result.UsagePercent = percent(*result.UsedBytes, *total)
	}
	return result
}

func diskMount(name, device, filesystem string, blockSize, blocks, free, available uint64) mount {
	result := mount{IsRoot: name == "/", MountPoint: textValue(name), Device: textValue(device), Filesystem: filesystem}
	if blockSize == 0 || blocks < free || free < available || blocks > math.MaxUint64/blockSize {
		return result
	}

	used := blocks - free
	result.TotalBytes = bytesValue(blocks * blockSize)
	result.AvailableBytes = bytesValue(available * blockSize)
	result.UsedBytes = bytesValue(used * blockSize)
	result.ReservedBytes = bytesValue((free - available) * blockSize)
	result.UsagePercent = percent(used, used+available)
	return result
}

type interfaceCounters struct {
	rx *uint64
	tx *uint64
}

func readNetwork(counters map[string]interfaceCounters) (network, []enums.ProbeIssue) {
	var value network
	interfaces, err := net.Interfaces()
	if err != nil {
		return value, []enums.ProbeIssue{enums.ProbeUnavailable}
	}

	var up int
	rx, tx := new(uint64), new(uint64)
	addressesValid, unavailable := true, false
	value.Interfaces = []networkInterface{}
	var internal []netip.Addr
	var external []netip.Addr
	slices.SortFunc(interfaces, func(a, b net.Interface) int { return a.Index - b.Index })
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		row := networkInterface{Up: iface.Flags&net.FlagUp != 0, Name: new(iface.Name), MAC: textValue(iface.HardwareAddr.String())}
		if row.Up {
			up++
		}
		count := counters[iface.Name]
		row.RxBytes = counterString(count.rx)
		row.TxBytes = counterString(count.tx)
		rx = addCounter(rx, count.rx)
		tx = addCounter(tx, count.tx)

		addresses, err := iface.Addrs()
		if err != nil {
			unavailable = true
			if row.Up {
				addressesValid = false
			}
		} else {
			row.Addresses = []networkAddress{}
			for _, address := range addresses {
				host, _, _ := strings.Cut(address.String(), "/")
				ip, err := netip.ParseAddr(host)
				if err != nil {
					continue
				}
				ip = ip.WithZone("").Unmap()
				info := classifyAddress(ip)
				row.Addresses = append(row.Addresses, info)
				if row.Up {
					switch info.Scope {
					case enums.AddressInternal:
						internal = append(internal, ip)
					case enums.AddressExternalCandidate:
						external = append(external, ip)
					}
				}
			}
		}
		value.Interfaces = append(value.Interfaces, row)
	}
	value.InterfaceCount = new(len(value.Interfaces))
	value.UpCount = &up
	value.RxBytes = counterString(rx)
	value.TxBytes = counterString(tx)
	if addressesValid {
		value.InternalAddresses = addressStrings(internal)
		value.ExternalAddresses = addressStrings(external)
	}
	return value, unavailableIf(unavailable || rx == nil || tx == nil)
}

var privateShared = netip.MustParsePrefix("100.64.0.0/10")
var externalV6 = netip.MustParsePrefix("2000::/3")
var reservedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

func classifyAddress(ip netip.Addr) networkAddress {
	family := enums.IPv6
	if ip.Is4() {
		family = enums.IPv4
	}
	info := networkAddress{Family: family, Address: new(ip.String()), Scope: enums.AddressOther}
	if ip.IsPrivate() || ip.IsLinkLocalUnicast() || privateShared.Contains(ip) {
		info.Scope = enums.AddressInternal
		return info
	}
	if !ip.IsGlobalUnicast() || (!ip.Is4() && !externalV6.Contains(ip)) {
		return info
	}
	for _, prefix := range reservedPrefixes {
		if prefix.Contains(ip) {
			return info
		}
	}
	info.Scope = enums.AddressExternalCandidate
	return info
}

func addressStrings(addresses []netip.Addr) []string {
	slices.SortFunc(addresses, netip.Addr.Compare)
	addresses = slices.Compact(addresses)
	result := make([]string, len(addresses))
	for i, address := range addresses {
		result[i] = address.String()
	}
	return result
}

func bytesValue(bytes uint64) *uint64 {
	if bytes > maxSafeBytes {
		return nil
	}
	return &bytes
}

func addCounter(total, value *uint64) *uint64 {
	if total == nil || value == nil || math.MaxUint64-*total < *value {
		return nil
	}
	*total += *value
	return total
}

func counterString(value *uint64) *string {
	if value == nil {
		return nil
	}
	return new(strconv.FormatUint(*value, 10))
}

func textValue(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func uintValue(value string) *uint64 {
	count, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return nil
	}
	return &count
}

func positiveFloat(value string) *float64 {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 {
		return nil
	}
	return &number
}

func assignLoad(result *cpu, fields []string) {
	if len(fields) >= 3 {
		result.Load1 = positiveFloat(fields[0])
		result.Load5 = positiveFloat(fields[1])
		result.Load15 = positiveFloat(fields[2])
	}
}

func percent(used, total uint64) *float64 {
	if total == 0 {
		return nil
	}
	return new(100 * float64(used) / float64(total))
}

func unavailableIf(condition bool) []enums.ProbeIssue {
	if condition {
		return []enums.ProbeIssue{enums.ProbeUnavailable}
	}
	return nil
}

func waitCPUWindow(ctx context.Context) bool {
	timer := time.NewTimer(150 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
