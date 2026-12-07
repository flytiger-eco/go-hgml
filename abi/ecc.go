/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GetEccMode returns the current and pending ECC mode.
func (d *device) GetEccMode() (current, pending EnableState, ret Status) {
	var c, p C.hgmlEnableState_t
	ret = status(C.w_hgmlDeviceGetEccMode(cDevice(d.handle), &c, &p))
	return EnableState(c), EnableState(p), ret
}

// SetEccMode enables or disables ECC (takes effect after reset).
func (d *device) SetEccMode(mode EnableState) Status {
	return status(C.w_hgmlDeviceSetEccMode(cDevice(d.handle), C.hgmlEnableState_t(mode)))
}

// GetTotalEccErrors returns the total ECC error count for an error/counter type.
func (d *device) GetTotalEccErrors(errorType MemoryErrorType, counterType EccCounterType) (uint64, Status) {
	var v C.ulonglong
	ret := status(C.w_hgmlDeviceGetTotalEccErrors(cDevice(d.handle), C.hgmlMemoryErrorType_t(errorType), C.hgmlEccCounterType_t(counterType), &v))
	return uint64(v), ret
}

// GetDetailedEccErrors returns per-location ECC error counts.
func (d *device) GetDetailedEccErrors(errorType MemoryErrorType, counterType EccCounterType) (EccErrorCounts, Status) {
	var v C.hgmlEccErrorCounts_t
	ret := status(C.w_hgmlDeviceGetDetailedEccErrors(cDevice(d.handle), C.hgmlMemoryErrorType_t(errorType), C.hgmlEccCounterType_t(counterType), &v))
	return EccErrorCounts{
		L1Cache:      uint64(v.l1Cache),
		L2Cache:      uint64(v.l2Cache),
		DeviceMemory: uint64(v.deviceMemory),
		RegisterFile: uint64(v.registerFile),
	}, ret
}

// GetMemoryErrorCounter returns the ECC error count for a specific memory location.
func (d *device) GetMemoryErrorCounter(errorType MemoryErrorType, counterType EccCounterType, location MemoryLocation) (uint64, Status) {
	var v C.ulonglong
	ret := status(C.w_hgmlDeviceGetMemoryErrorCounter(cDevice(d.handle), C.hgmlMemoryErrorType_t(errorType), C.hgmlEccCounterType_t(counterType), C.hgmlMemoryLocation_t(location), &v))
	return uint64(v), ret
}

// ClearEccErrorCounts clears ECC error counts for the given counter type.
func (d *device) ClearEccErrorCounts(counterType EccCounterType) Status {
	return status(C.w_hgmlDeviceClearEccErrorCounts(cDevice(d.handle), C.hgmlEccCounterType_t(counterType)))
}
