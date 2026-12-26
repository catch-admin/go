//go:build darwin && cgo

package server

/*
#include <mach/mach.h>
#include <mach/host_info.h>

static kern_return_t read_cpu_load(host_cpu_load_info_data_t *sample) {
	mach_port_t host = mach_host_self();
	mach_msg_type_number_t size = HOST_CPU_LOAD_INFO_COUNT;
	kern_return_t status = host_statistics(host, HOST_CPU_LOAD_INFO, (host_info_t)sample, &size);
	mach_port_deallocate(mach_task_self(), host);
	return status;
}
*/
import "C"

import "context"

func darwinCPUUsage(ctx context.Context) *float64 {
	first, ok := darwinCPUTicks()
	if !ok || !waitCPUWindow(ctx) {
		return nil
	}
	second, ok := darwinCPUTicks()
	// Mach can return the same counters twice within a short sampling window.
	if ok && first == second && waitCPUWindow(ctx) {
		second, ok = darwinCPUTicks()
	}
	if !ok {
		return nil
	}
	var total, idle uint64
	for i, ticks := range second {
		delta := uint64(ticks - first[i])
		total += delta
		if i == C.CPU_STATE_IDLE {
			idle = delta
		}
	}
	return percent(total-idle, total)
}

func darwinCPUTicks() ([4]uint32, bool) {
	var result [4]uint32
	var sample C.host_cpu_load_info_data_t
	if C.read_cpu_load(&sample) != C.KERN_SUCCESS {
		return result, false
	}
	for i, ticks := range sample.cpu_ticks {
		result[i] = uint32(ticks)
	}
	return result, true
}
