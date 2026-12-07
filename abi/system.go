/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include <stdlib.h>
#include "binding.h"
*/
import "C"

// SystemGetHggcDriverVersionV2 returns the HGGC driver version using the v2 query.
func (l *library) SystemGetHggcDriverVersionV2() (int, Status) {
	var v C.int
	ret := status(C.w_hgmlSystemGetHggcDriverVersion_v2(&v))
	return int(v), ret
}

// SystemGetHicVersion returns the firmware versions of the hardware bridge
// controllers (HIC) in the system.
func (l *library) SystemGetHicVersion() ([]HwbcEntry, Status) {
	entries, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlSystemGetHicVersion(c, nil) },
		func(p *C.hgmlHwbcEntry_t, c *C.uint) C.hgmlReturn_t { return C.w_hgmlSystemGetHicVersion(c, p) },
	)
	out := make([]HwbcEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, HwbcEntry{
			HwbcID:          uint32(e.hwbcId),
			FirmwareVersion: C.GoString(&e.firmwareVersion[0]),
		})
	}
	return out, ret
}

// SystemGetProcessName returns the process name for a PID.
func (l *library) SystemGetProcessName(pid uint) (string, Status) {
	buf := make([]C.char, nameBufferSize)
	ret := status(C.w_hgmlSystemGetProcessName(C.uint(pid), &buf[0], C.uint(len(buf))))
	return C.GoString(&buf[0]), ret
}

// SystemGetTopologyGpuSet returns the devices associated with a CPU number.
func (l *library) SystemGetTopologyGpuSet(cpuNumber uint) ([]Device, Status) {
	handles, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlSystemGetTopologyGpuSet(C.uint(cpuNumber), c, nil) },
		func(p *C.hgmlDevice_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlSystemGetTopologyGpuSet(C.uint(cpuNumber), c, p)
		},
	)
	return devicesFromHandles(handles), ret
}

// SystemGetIcnLinkBwMode returns the system ICN link bandwidth mode.
func (l *library) SystemGetIcnLinkBwMode() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlSystemGetIcnLinkBwMode(&v))
	return uint(v), ret
}

// SystemSetIcnLinkBwMode sets the system ICN link bandwidth mode.
func (l *library) SystemSetIcnLinkBwMode(mode uint) Status {
	return status(C.w_hgmlSystemSetIcnLinkBwMode(C.uint(mode)))
}
