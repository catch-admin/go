//go:build !linux && !darwin

package server

import (
	"context"

	"plugins/monitor/enums"
)

func collectSystem(context.Context) (system, []enums.ProbeIssue) {
	return basicSystem(), []enums.ProbeIssue{enums.ProbeUnsupported}
}

func collectCPU(context.Context) (cpu, []enums.ProbeIssue) {
	return cpu{}, []enums.ProbeIssue{enums.ProbeUnsupported}
}

func collectMemory(context.Context) (memory, []enums.ProbeIssue) {
	return memory{}, []enums.ProbeIssue{enums.ProbeUnsupported}
}

func collectDisk(context.Context) (disk, []enums.ProbeIssue) {
	return disk{}, []enums.ProbeIssue{enums.ProbeUnsupported}
}

func collectProcess(context.Context) (process, []enums.ProbeIssue) {
	return basicProcess(), []enums.ProbeIssue{enums.ProbeUnsupported}
}

func collectNetwork(context.Context) (network, []enums.ProbeIssue) {
	value, _ := readNetwork(nil)
	return value, []enums.ProbeIssue{enums.ProbeUnsupported}
}
