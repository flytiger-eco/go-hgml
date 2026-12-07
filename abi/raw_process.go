/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// ProcessDetail describes a running process with protected-memory accounting
// (hgmlProcessDetail_v1_t).
type ProcessDetail struct {
	PID                      uint32
	UsedGpuMemory            uint64
	GpuInstanceID            uint32
	ComputeInstanceID        uint32
	UsedGpuCcProtectedMemory uint64
}

// DeviceGetRunningProcessDetailList queries the running-process detail list
// (hgmlDeviceGetRunningProcessDetailList). The version word is sizeof|1<<24
// (hgmlProcessDetailList_v1). buf is the caller-allocated process array; the
// returned int is the number of entries the library wrote (clamped to len(buf)).
func DeviceGetRunningProcessDetailList(d DeviceHandle, mode uint, buf []ProcessDetail) (int, Status) {
	var c C.hgmlProcessDetailList_t
	c.version = C.uint(C.hgmlProcessDetailList_v1)
	c.mode = C.uint(mode)
	n := len(buf)
	c.numProcArrayEntries = C.uint(n)
	var carr []C.hgmlProcessDetail_v1_t
	if n > 0 {
		carr = make([]C.hgmlProcessDetail_v1_t, n)
		c.procArray = &carr[0]
	}
	ret := status(C.w_hgmlDeviceGetRunningProcessDetailList(cDevice(d), &c))
	written := int(c.numProcArrayEntries)
	if written > n {
		written = n
	}
	for i := 0; i < written; i++ {
		buf[i] = ProcessDetail{
			PID:                      uint32(carr[i].pid),
			UsedGpuMemory:            uint64(carr[i].usedGpuMemory),
			GpuInstanceID:            uint32(carr[i].gpuInstanceId),
			ComputeInstanceID:        uint32(carr[i].computeInstanceId),
			UsedGpuCcProtectedMemory: uint64(carr[i].usedGpuCcProtectedMemory),
		}
	}
	return written, ret
}
