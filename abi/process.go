/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GetComputeRunningProcesses returns processes with a compute context on the device.
func (d *device) GetComputeRunningProcesses() ([]ProcessInfo, Status) {
	infos, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetComputeRunningProcesses_v3(cDevice(d.handle), c, nil)
		},
		func(p *C.hgmlProcessInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetComputeRunningProcesses_v3(cDevice(d.handle), c, p)
		},
	)
	return processInfos(infos), ret
}

// GetGraphicsRunningProcesses returns processes with a graphics context on the device.
func (d *device) GetGraphicsRunningProcesses() ([]ProcessInfo, Status) {
	infos, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGraphicsRunningProcesses_v3(cDevice(d.handle), c, nil)
		},
		func(p *C.hgmlProcessInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGraphicsRunningProcesses_v3(cDevice(d.handle), c, p)
		},
	)
	return processInfos(infos), ret
}

// GetMPSComputeRunningProcesses returns MPS compute processes on the device.
func (d *device) GetMPSComputeRunningProcesses() ([]ProcessInfo, Status) {
	infos, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetMPSComputeRunningProcesses_v3(cDevice(d.handle), c, nil)
		},
		func(p *C.hgmlProcessInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetMPSComputeRunningProcesses_v3(cDevice(d.handle), c, p)
		},
	)
	return processInfos(infos), ret
}

// processInfos converts a C process-info array to Go ProcessInfo values.
func processInfos(in []C.hgmlProcessInfo_t) []ProcessInfo {
	out := make([]ProcessInfo, len(in))
	for i, p := range in {
		out[i] = ProcessInfo{
			PID:               uint32(p.pid),
			UsedGpuMemory:     uint64(p.usedGpuMemory),
			GpuInstanceID:     uint32(p.gpuInstanceId),
			ComputeInstanceID: uint32(p.computeInstanceId),
		}
	}
	return out
}

// GetAccountingMode reports whether per-process accounting is enabled.
func (d *device) GetAccountingMode() (EnableState, Status) {
	var v C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetAccountingMode(cDevice(d.handle), &v))
	return EnableState(v), ret
}

// SetAccountingMode enables or disables per-process accounting.
func (d *device) SetAccountingMode(mode EnableState) Status {
	return status(C.w_hgmlDeviceSetAccountingMode(cDevice(d.handle), C.hgmlEnableState_t(mode)))
}

// GetAccountingPids returns the PIDs with accounting statistics available.
func (d *device) GetAccountingPids() ([]uint, Status) {
	pids, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetAccountingPids(cDevice(d.handle), c, nil) },
		func(p *C.uint, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetAccountingPids(cDevice(d.handle), c, p)
		},
	)
	return uintSlice(pids), ret
}

// GetAccountingStats returns accounting statistics for a process.
func (d *device) GetAccountingStats(pid uint) (AccountingStats, Status) {
	var s C.hgmlAccountingStats_t
	ret := status(C.w_hgmlDeviceGetAccountingStats(cDevice(d.handle), C.uint(pid), &s))
	return AccountingStats{
		GPUUtilization:    uint32(s.gpuUtilization),
		MemoryUtilization: uint32(s.memoryUtilization),
		MaxMemoryUsage:    uint64(s.maxMemoryUsage),
		Time:              uint64(s.time),
		StartTime:         uint64(s.startTime),
		IsRunning:         s.isRunning != 0,
	}, ret
}

// GetAccountingBufferSize returns the accounting circular-buffer size.
func (d *device) GetAccountingBufferSize() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetAccountingBufferSize(cDevice(d.handle), &v))
	return uint(v), ret
}

// ClearAccountingPids clears the accounting statistics buffer.
func (d *device) ClearAccountingPids() Status {
	return status(C.w_hgmlDeviceClearAccountingPids(cDevice(d.handle)))
}
