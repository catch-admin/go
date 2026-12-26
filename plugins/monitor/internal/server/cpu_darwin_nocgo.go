//go:build darwin && !cgo

package server

import (
	"context"
	"strings"
)

func darwinCPUUsage(ctx context.Context) *float64 {
	for line := range strings.SplitSeq(runDarwin(ctx, "/usr/bin/top", "-l", "1", "-s", "0", "-n", "0"), "\n") {
		if !strings.HasPrefix(line, "CPU usage:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 8 {
			idle := positiveFloat(strings.TrimSuffix(fields[6], "%"))
			if idle != nil && *idle <= 100 {
				return new(100 - *idle)
			}
		}
	}
	return nil
}
