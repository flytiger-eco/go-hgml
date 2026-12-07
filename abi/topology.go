/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// P2PCapsIndex selects a peer-to-peer capability to query. The vendored header
// documents only Read (0); the remaining indices follow the library's runtime
// behavior, where Read/Write/IcnLink/Atomics (0-3) are honored and higher indices
// may return ErrorNotSupported. IcnLink (2) is verified on PPU hardware.
type P2PCapsIndex int32

// P2PCapsIndex values.
const (
	P2PCapsRead    P2PCapsIndex = 0
	P2PCapsWrite   P2PCapsIndex = 1
	P2PCapsIcnLink P2PCapsIndex = 2
	P2PCapsAtomics P2PCapsIndex = 3
	P2PCapsProp    P2PCapsIndex = 4
	P2PCapsUnknown P2PCapsIndex = 5
)

// P2PStatus is the result of a peer-to-peer capability query. The vendored
// header documents only OK (0); the other values mirror the library's status
// codes and may not all be produced on every platform.
type P2PStatus int32

// P2PStatus values.
const (
	P2PStatusOK                      P2PStatus = 0
	P2PStatusChipsetNotSupported     P2PStatus = 1
	P2PStatusGpuNotSupported         P2PStatus = 2
	P2PStatusIohTopologyNotSupported P2PStatus = 3
	P2PStatusDisabledByRegkey        P2PStatus = 4
	P2PStatusNotSupported            P2PStatus = 5
	P2PStatusUnknown                 P2PStatus = 6
)

// String returns the P2P status name.
func (s P2PStatus) String() string {
	switch s {
	case P2PStatusOK:
		return "OK"
	case P2PStatusChipsetNotSupported:
		return "ChipsetNotSupported"
	case P2PStatusGpuNotSupported:
		return "GpuNotSupported"
	case P2PStatusIohTopologyNotSupported:
		return "IohTopologyNotSupported"
	case P2PStatusDisabledByRegkey:
		return "DisabledByRegkey"
	case P2PStatusNotSupported:
		return "NotSupported"
	default:
		return "Unknown"
	}
}

// GetTopologyCommonAncestor returns the topology path level between d and other.
func (d *device) GetTopologyCommonAncestor(other Device) (TopologyLevel, Status) {
	h, ok := handleOf(other)
	if !ok {
		return TopologySystem, InvalidArgument
	}
	var level C.hgmlGpuTopologyLevel_t
	ret := status(C.w_hgmlDeviceGetTopologyCommonAncestor(cDevice(d.handle), h, &level))
	return TopologyLevel(level), ret
}

// GetTopologyNearestGpus returns the devices whose common ancestor with d is at
// the given topology level.
func (d *device) GetTopologyNearestGpus(level TopologyLevel) ([]Device, Status) {
	handles, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetTopologyNearestGpus(cDevice(d.handle), C.hgmlGpuTopologyLevel_t(level), c, nil)
		},
		func(p *C.hgmlDevice_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetTopologyNearestGpus(cDevice(d.handle), C.hgmlGpuTopologyLevel_t(level), c, p)
		},
	)
	return devicesFromHandles(handles), ret
}

// GetP2PStatus returns the peer-to-peer status between d and other for a capability.
func (d *device) GetP2PStatus(other Device, index P2PCapsIndex) (P2PStatus, Status) {
	h, ok := handleOf(other)
	if !ok {
		return P2PStatusUnknown, InvalidArgument
	}
	var v C.hgmlGpuP2PStatus_t
	ret := status(C.w_hgmlDeviceGetP2PStatus(cDevice(d.handle), h, C.hgmlGpuP2PCapsIndex_t(index), &v))
	return P2PStatus(v), ret
}
