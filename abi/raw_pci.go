/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// ccharCopy copies a Go string into a fixed C char buffer, NUL-terminating.
func ccharCopy(dst []C.char, s string) {
	n := len(s)
	if n >= len(dst) {
		n = len(dst) - 1
	}
	for i := 0; i < n; i++ {
		dst[i] = C.char(s[i])
	}
	dst[n] = 0
}

// pciInfoFromC converts a C hgmlPciInfo_t (reading the anonymous union members
// via the clean-room accessors).
func pciInfoFromC(p *C.hgmlPciInfo_t) PciInfo {
	return PciInfo{
		BusIDLegacy:   C.GoString(&p.busIdLegacy[0]),
		Domain:        uint32(p.domain),
		Bus:           uint32(p.bus),
		Device:        uint32(p.device),
		DeviceID:      uint32(p.pciDeviceId),
		SubSystemID:   uint32(p.pciSubSystemId),
		BusID:         C.GoString(&p.busId[0]),
		GlobalPpuID:   uint32(C.hgml_bind_pci_global_ppu_id(p)),
		SnicProtoType: uint32(C.hgml_bind_pci_snic_proto_type(p)),
	}
}

// DeviceGetPciInfo wraps the legacy hgmlDeviceGetPciInfo.
func DeviceGetPciInfo(d DeviceHandle) (PciInfo, Status) {
	var p C.hgmlPciInfo_t
	ret := status(C.w_hgmlDeviceGetPciInfo(cDevice(d), &p))
	return pciInfoFromC(&p), ret
}

// DeviceGetPciInfoV2 wraps hgmlDeviceGetPciInfo_v2.
func DeviceGetPciInfoV2(d DeviceHandle) (PciInfo, Status) {
	var p C.hgmlPciInfo_t
	ret := status(C.w_hgmlDeviceGetPciInfo_v2(cDevice(d), &p))
	return pciInfoFromC(&p), ret
}

// DeviceGetIcnLinkRemotePciInfo wraps the legacy hgmlDeviceGetIcnLinkRemotePciInfo.
func DeviceGetIcnLinkRemotePciInfo(d DeviceHandle, link uint) (PciInfo, Status) {
	var p C.hgmlPciInfo_t
	ret := status(C.w_hgmlDeviceGetIcnLinkRemotePciInfo(cDevice(d), C.uint(link), &p))
	return pciInfoFromC(&p), ret
}

// VgpuInstanceGetPciInfo wraps hgmlVgpuInstanceGetPciInfo.
func VgpuInstanceGetPciInfo(vi VgpuInstanceHandle) (PciInfo, Status) {
	var p C.hgmlPciInfo_t
	ret := status(C.w_hgmlVgpuInstanceGetPciInfo(C.hgmlVgpuInstance_t(vi), &p))
	return pciInfoFromC(&p), ret
}

// DeviceDiscoverGpus wraps hgmlDeviceDiscoverGpus.
func DeviceDiscoverGpus(p PciInfo) Status {
	var c C.hgmlPciInfo_t
	ccharCopy(c.busIdLegacy[:], p.BusIDLegacy)
	c.domain = C.uint(p.Domain)
	c.bus = C.uint(p.Bus)
	c.device = C.uint(p.Device)
	c.pciDeviceId = C.uint(p.DeviceID)
	c.pciSubSystemId = C.uint(p.SubSystemID)
	ccharCopy(c.busId[:], p.BusID)
	return status(C.w_hgmlDeviceDiscoverGpus(&c))
}

// DeviceRemoveGpu wraps the legacy hgmlDeviceRemoveGpu.
func DeviceRemoveGpu(p PciInfo) Status {
	var c C.hgmlPciInfo_t
	ccharCopy(c.busId[:], p.BusID)
	c.domain = C.uint(p.Domain)
	c.bus = C.uint(p.Bus)
	c.device = C.uint(p.Device)
	return status(C.w_hgmlDeviceRemoveGpu(&c))
}

// DeviceRemoveGpuV2 wraps hgmlDeviceRemoveGpu_v2.
func DeviceRemoveGpuV2(p PciInfo, gpuState, linkState uint32) Status {
	var c C.hgmlPciInfo_t
	ccharCopy(c.busId[:], p.BusID)
	c.domain = C.uint(p.Domain)
	c.bus = C.uint(p.Bus)
	c.device = C.uint(p.Device)
	return status(C.w_hgmlDeviceRemoveGpu_v2(&c, C.hgmlDetachGpuState_t(gpuState), C.hgmlPcieLinkState_t(linkState)))
}

// DeviceModifyDrainState wraps hgmlDeviceModifyDrainState.
func DeviceModifyDrainState(p PciInfo, enable bool) Status {
	var c C.hgmlPciInfo_t
	ccharCopy(c.busId[:], p.BusID)
	c.domain = C.uint(p.Domain)
	c.bus = C.uint(p.Bus)
	c.device = C.uint(p.Device)
	var e C.hgmlEnableState_t
	if enable {
		e = 1
	}
	return status(C.w_hgmlDeviceModifyDrainState(&c, e))
}

// DeviceQueryDrainState wraps hgmlDeviceQueryDrainState.
func DeviceQueryDrainState(p PciInfo) (PciInfo, bool, Status) {
	var c C.hgmlPciInfo_t
	ccharCopy(c.busId[:], p.BusID)
	c.domain = C.uint(p.Domain)
	c.bus = C.uint(p.Bus)
	c.device = C.uint(p.Device)
	var e C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceQueryDrainState(&c, &e))
	return pciInfoFromC(&c), e != 0, ret
}
