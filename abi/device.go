/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// device is the concrete implementation of Device, wrapping an hgmlDevice_t as
// an opaque DeviceHandle. The zero value is not usable; obtain instances from
// Interface enumeration.
type device struct {
	handle DeviceHandle
}

// Handle returns the opaque device handle.
func (d *device) Handle() DeviceHandle { return d.handle }

// handleOf extracts the concrete handle from a Device, failing for foreign
// implementations so cross-device queries never pass a bogus pointer.
func handleOf(d Device) (C.hgmlDevice_t, bool) {
	dd, ok := d.(*device)
	if !ok || dd == nil {
		return nil, false
	}
	return cDevice(dd.handle), true
}

// GetIndex returns the device index (hgmlDeviceGetIndex).
func (d *device) GetIndex() (int, Status) {
	var idx C.uint
	ret := status(C.w_hgmlDeviceGetIndex(cDevice(d.handle), &idx))
	return int(idx), ret
}

// GetUUID returns the device UUID (hgmlDeviceGetUUID).
func (d *device) GetUUID() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetUUID(cDevice(d.handle), buf, n)
	}, uuidBufferSize)
}

// GetName returns the device product name (hgmlDeviceGetName).
func (d *device) GetName() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetName(cDevice(d.handle), buf, n)
	}, nameBufferSize)
}

// GetSerial returns the device serial number (hgmlDeviceGetSerial).
func (d *device) GetSerial() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetSerial(cDevice(d.handle), buf, n)
	}, serialBufferSize)
}

// GetMinorNumber returns the device node minor number (hgmlDeviceGetMinorNumber).
func (d *device) GetMinorNumber() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMinorNumber(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetBoardID returns a unique board identifier (hgmlDeviceGetBoardId).
func (d *device) GetBoardID() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetBoardId(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetBoardPartNumber returns the board part number (hgmlDeviceGetBoardPartNumber).
func (d *device) GetBoardPartNumber() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetBoardPartNumber(cDevice(d.handle), buf, n)
	}, nameBufferSize)
}

// GetModuleID returns the module identifier on a multi-GPU board
// (hgmlDeviceGetModuleId).
func (d *device) GetModuleID() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetModuleId(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetBrand returns the device brand family (hgmlDeviceGetBrand).
func (d *device) GetBrand() (Brand, Status) {
	var v C.hgmlBrandType_t
	ret := status(C.w_hgmlDeviceGetBrand(cDevice(d.handle), &v))
	return Brand(v), ret
}

// GetArchitecture returns the device architecture family
// (hgmlDeviceGetArchitecture).
func (d *device) GetArchitecture() (DeviceArchitecture, Status) {
	var v C.hgmlDeviceArchitecture_t
	ret := status(C.w_hgmlDeviceGetArchitecture(cDevice(d.handle), &v))
	return DeviceArchitecture(v), ret
}

// GetAttributes returns the resource slices of the (MIG) device. It uses the
// modern hgmlDeviceGetAttributes_v2, which takes the same unversioned struct.
func (d *device) GetAttributes() (DeviceAttributes, Status) {
	var a C.hgmlDeviceAttributes_t
	ret := status(C.w_hgmlDeviceGetAttributes_v2(cDevice(d.handle), &a))
	return DeviceAttributes{
		MultiprocessorCount:       uint32(a.multiprocessorCount),
		SharedCopyEngineCount:     uint32(a.sharedCopyEngineCount),
		SharedDecoderCount:        uint32(a.sharedDecoderCount),
		SharedEncoderCount:        uint32(a.sharedEncoderCount),
		SharedJpegCount:           uint32(a.sharedJpegCount),
		SharedOfaCount:            uint32(a.sharedOfaCount),
		GpuInstanceSliceCount:     uint32(a.gpuInstanceSliceCount),
		ComputeInstanceSliceCount: uint32(a.computeInstanceSliceCount),
		MemorySizeMB:              uint64(a.memorySizeMB),
	}, ret
}

// GetNumGpuCores returns the number of GPU cores (hgmlDeviceGetNumGpuCores).
func (d *device) GetNumGpuCores() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetNumGpuCores(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetMemoryBusWidth returns the memory bus width in bits
// (hgmlDeviceGetMemoryBusWidth).
func (d *device) GetMemoryBusWidth() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMemoryBusWidth(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetVbiosVersion returns the video BIOS version string
// (hgmlDeviceGetVbiosVersion).
func (d *device) GetVbiosVersion() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetVbiosVersion(cDevice(d.handle), buf, n)
	}, versionBufferSize)
}

// GetInforomVersion returns the version of the given inforom object
// (hgmlDeviceGetInforomVersion).
func (d *device) GetInforomVersion(object InforomObject) (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetInforomVersion(cDevice(d.handle), C.hgmlInforomObject_t(object), buf, n)
	}, versionBufferSize)
}

// GetInforomImageVersion returns the inforom image version string
// (hgmlDeviceGetInforomImageVersion).
func (d *device) GetInforomImageVersion() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlDeviceGetInforomImageVersion(cDevice(d.handle), buf, n)
	}, versionBufferSize)
}

// GetMultiGpuBoard reports whether the device is on a multi-GPU board
// (hgmlDeviceGetMultiGpuBoard).
func (d *device) GetMultiGpuBoard() (bool, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMultiGpuBoard(cDevice(d.handle), &v))
	return v != 0, ret
}

// GetIrqNum returns the interrupt number used by the device
// (hgmlDeviceGetIrqNum).
func (d *device) GetIrqNum() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetIrqNum(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetDisplayMode reports whether display output is enabled
// (hgmlDeviceGetDisplayMode).
func (d *device) GetDisplayMode() (EnableState, Status) {
	var v C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetDisplayMode(cDevice(d.handle), &v))
	return EnableState(v), ret
}

// GetDisplayActive reports whether display output is active
// (hgmlDeviceGetDisplayActive).
func (d *device) GetDisplayActive() (EnableState, Status) {
	var v C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetDisplayActive(cDevice(d.handle), &v))
	return EnableState(v), ret
}

// GetPersistenceMode reports whether persistence mode is enabled
// (hgmlDeviceGetPersistenceMode).
func (d *device) GetPersistenceMode() (EnableState, Status) {
	var v C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetPersistenceMode(cDevice(d.handle), &v))
	return EnableState(v), ret
}

// SetPersistenceMode enables or disables persistence mode
// (hgmlDeviceSetPersistenceMode).
func (d *device) SetPersistenceMode(mode EnableState) Status {
	return status(C.w_hgmlDeviceSetPersistenceMode(cDevice(d.handle), C.hgmlEnableState_t(mode)))
}

// GetComputeMode returns the device compute mode (hgmlDeviceGetComputeMode).
func (d *device) GetComputeMode() (ComputeMode, Status) {
	var v C.hgmlComputeMode_t
	ret := status(C.w_hgmlDeviceGetComputeMode(cDevice(d.handle), &v))
	return ComputeMode(v), ret
}

// SetComputeMode sets the device compute mode (hgmlDeviceSetComputeMode).
func (d *device) SetComputeMode(mode ComputeMode) Status {
	return status(C.w_hgmlDeviceSetComputeMode(cDevice(d.handle), C.hgmlComputeMode_t(mode)))
}

// GetDriverModel returns the current and pending driver model
// (hgmlDeviceGetDriverModel).
func (d *device) GetDriverModel() (current, pending DriverModel, ret Status) {
	var c, p C.hgmlDriverModel_t
	ret = status(C.w_hgmlDeviceGetDriverModel(cDevice(d.handle), &c, &p))
	return DriverModel(c), DriverModel(p), ret
}

// GetGpuOperationMode returns the current and pending GPU operation mode
// (hgmlDeviceGetGpuOperationMode).
func (d *device) GetGpuOperationMode() (current, pending GpuOperationMode, ret Status) {
	var c, p C.hgmlGpuOperationMode_t
	ret = status(C.w_hgmlDeviceGetGpuOperationMode(cDevice(d.handle), &c, &p))
	return GpuOperationMode(c), GpuOperationMode(p), ret
}

// GetBridgeChipInfo returns the bridge chip hierarchy between device and host
// (hgmlDeviceGetBridgeChipInfo).
func (d *device) GetBridgeChipInfo() (BridgeChipHierarchy, Status) {
	var h C.hgmlBridgeChipHierarchy_t
	ret := status(C.w_hgmlDeviceGetBridgeChipInfo(cDevice(d.handle), &h))
	out := BridgeChipHierarchy{BridgeCount: uint8(h.bridgeCount)}
	n := int(h.bridgeCount)
	if n > len(h.bridgeChipInfo) {
		n = len(h.bridgeChipInfo)
	}
	for i := 0; i < n; i++ {
		out.Bridges = append(out.Bridges, BridgeChipInfo{
			Type:      uint32(h.bridgeChipInfo[i]._type),
			FwVersion: uint32(h.bridgeChipInfo[i].fwVersion),
		})
	}
	return out, ret
}

// GetPgpuMetadataString returns the physical-GPU metadata string
// (hgmlDeviceGetPgpuMetadataString). The HGML API uses an in/out buffer size;
// this starts with a fixed buffer and grows it only on InsufficientSize.
func (d *device) GetPgpuMetadataString() (string, Status) {
	buf := make([]C.char, 4096)
	size := C.uint(len(buf))
	ret := status(C.w_hgmlDeviceGetPgpuMetadataString(cDevice(d.handle), &buf[0], &size))
	if ret == InsufficientSize && int(size) > len(buf) {
		buf = make([]C.char, int(size))
		size = C.uint(len(buf))
		ret = status(C.w_hgmlDeviceGetPgpuMetadataString(cDevice(d.handle), &buf[0], &size))
	}
	if ret != OK {
		return "", ret
	}
	return C.GoString(&buf[0]), ret
}

// GetC2cModeInfo reports whether chip-to-chip (C2C) mode is enabled
// (hgmlDeviceGetC2cModeInfoV).
func (d *device) GetC2cModeInfo() (bool, Status) {
	var info C.hgmlC2cModeInfo_v1_t
	ret := status(C.w_hgmlDeviceGetC2cModeInfoV(cDevice(d.handle), &info))
	return info.isC2cEnabled != 0, ret
}

// GetHggcComputeCapability returns the HGGC compute capability (major, minor)
// (hgmlDeviceGetHggcComputeCapability).
func (d *device) GetHggcComputeCapability() (major, minor int, ret Status) {
	var cmaj, cmin C.int
	ret = status(C.w_hgmlDeviceGetHggcComputeCapability(cDevice(d.handle), &cmaj, &cmin))
	return int(cmaj), int(cmin), ret
}
