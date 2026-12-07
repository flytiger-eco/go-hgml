/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import "github.com/flytiger-eco/go-hgml/abi"

// Caller-allocated string buffer sizes for the raw queries. They follow the
// clean-room header conventions: UUID buffers use HGML_DEVICE_UUID_V2_BUFFER_SIZE
// (96), driver-version and VM-ID buffers use HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE
// (80), and the type license string uses the conventional 128-byte grid-license
// buffer. Larger buffers are always safe.
const (
	uuidBufferSize          = 96
	driverVersionBufferSize = 80
	vmIDBufferSize          = 80
	licenseBufferSize       = 128
)

// Instance is a handle to a running vGPU instance (C hgmlVgpuInstance_t). It
// wraps the 25 hgmlVgpuInstance* management symbols in an error-based API.
// Create one with NewInstance from a handle obtained via the abi raw layer or
// the hgml product layer. An Instance is immutable and safe for concurrent
// use; the underlying library must be loaded and initialized.
type Instance struct {
	h abi.VgpuInstanceHandle
	b backend
}

// NewInstance wraps an opaque vGPU instance handle. The handle must come from
// a constructor such as abi.DeviceCreateVgpuInstance or an enumeration such as
// abi.DeviceGetActiveVgpus; a zero handle is invalid.
func NewInstance(h abi.VgpuInstanceHandle) *Instance {
	return newInstance(h, realBackend)
}

func newInstance(h abi.VgpuInstanceHandle, b backend) *Instance {
	return &Instance{h: h, b: b}
}

// Handle returns the underlying opaque handle for use with the abi raw layer.
func (v *Instance) Handle() abi.VgpuInstanceHandle { return v.h }

// Metadata returns the vGPU guest metadata (hgmlVgpuInstanceGetMetadata).
func (v *Instance) Metadata() (abi.VgpuMetadata, error) {
	m, ret := v.b.vgpuInstanceGetMetadata(v.h)
	return m, wrap("Metadata", ret)
}

// LicenseInfo returns the vGPU license information. It prefers the modern
// hgmlVgpuInstanceGetLicenseInfo_v2 symbol and falls back to the legacy
// hgmlVgpuInstanceGetLicenseInfo when the library does not export v2.
func (v *Instance) LicenseInfo() (abi.VgpuLicenseInfo, error) {
	info, ret := v.b.vgpuInstanceGetLicenseInfoV2(v.h)
	if ret == abi.FunctionNotFound {
		info, ret = v.b.vgpuInstanceGetLicenseInfo(v.h)
	}
	return info, wrap("LicenseInfo", ret)
}

// ECCMode reports whether ECC is enabled on the instance
// (hgmlVgpuInstanceGetEccMode).
func (v *Instance) ECCMode() (abi.EnableState, error) {
	mode, ret := v.b.vgpuInstanceGetEccMode(v.h)
	return abi.EnableState(mode), wrap("ECCMode", ret)
}

// AccountingMode reports whether process accounting is enabled on the
// instance (hgmlVgpuInstanceGetAccountingMode).
func (v *Instance) AccountingMode() (abi.EnableState, error) {
	mode, ret := v.b.vgpuInstanceGetAccountingMode(v.h)
	return abi.EnableState(mode), wrap("AccountingMode", ret)
}

// AccountingPIDCount returns the number of processes with accounting records
// on the instance (hgmlVgpuInstanceGetAccountingPids). The raw binding exposes
// the count-query form of the symbol: the library reports the required PID
// buffer size (usually via abi.InsufficientSize, which is treated as success
// here) without filling a PID array. Use AccountingStats to query a known PID.
func (v *Instance) AccountingPIDCount() (int, error) {
	count, _, ret := v.b.vgpuInstanceGetAccountingPids(v.h)
	if ret != abi.OK && ret != abi.InsufficientSize {
		return 0, wrap("AccountingPIDCount", ret)
	}
	return int(count), nil
}

// AccountingStats returns the accounting statistics of a process on the
// instance (hgmlVgpuInstanceGetAccountingStats).
func (v *Instance) AccountingStats(pid uint) (abi.AccountingStats, error) {
	stats, ret := v.b.vgpuInstanceGetAccountingStats(v.h, pid)
	return stats, wrap("AccountingStats", ret)
}

// ClearAccountingPIDs clears the accounted process records of the instance
// (hgmlVgpuInstanceClearAccountingPids).
func (v *Instance) ClearAccountingPIDs() error {
	return wrap("ClearAccountingPIDs", v.b.vgpuInstanceClearAccountingPids(v.h))
}

// EncoderCapacity returns the encoder capacity of the instance in percent
// (hgmlVgpuInstanceGetEncoderCapacity).
func (v *Instance) EncoderCapacity() (uint, error) {
	capacity, ret := v.b.vgpuInstanceGetEncoderCapacity(v.h)
	return capacity, wrap("EncoderCapacity", ret)
}

// SetEncoderCapacity sets the encoder capacity of the instance in percent
// (hgmlVgpuInstanceSetEncoderCapacity).
func (v *Instance) SetEncoderCapacity(capacity uint) error {
	return wrap("SetEncoderCapacity", v.b.vgpuInstanceSetEncoderCapacity(v.h, capacity))
}

// EncoderStats aggregates the encoder session statistics of the instance.
type EncoderStats struct {
	// SessionCount is the number of active encoder sessions.
	SessionCount uint
	// AverageFPS is the average frames per second across sessions.
	AverageFPS uint
	// AverageLatency is the average encode latency in microseconds.
	AverageLatency uint
}

// EncoderStats returns the encoder session count, average FPS and average
// latency of the instance (hgmlVgpuInstanceGetEncoderStats).
func (v *Instance) EncoderStats() (EncoderStats, error) {
	count, fps, latency, ret := v.b.vgpuInstanceGetEncoderStats(v.h)
	return EncoderStats{SessionCount: count, AverageFPS: fps, AverageLatency: latency},
		wrap("EncoderStats", ret)
}

// EncoderSessions lists the active encoder sessions of the instance
// (hgmlVgpuInstanceGetEncoderSessions).
func (v *Instance) EncoderSessions() ([]abi.EncoderSessionInfo, error) {
	sessions, ret := v.b.vgpuInstanceGetEncoderSessions(v.h)
	return sessions, wrap("EncoderSessions", ret)
}

// FBCStats returns the frame-buffer capture statistics of the instance
// (hgmlVgpuInstanceGetFBCStats).
func (v *Instance) FBCStats() (abi.FBCStats, error) {
	stats, ret := v.b.vgpuInstanceGetFBCStats(v.h)
	return stats, wrap("FBCStats", ret)
}

// FBCSessions lists the active frame-buffer capture sessions of the instance
// (hgmlVgpuInstanceGetFBCSessions).
func (v *Instance) FBCSessions() ([]abi.FBCSessionInfo, error) {
	sessions, ret := v.b.vgpuInstanceGetFBCSessions(v.h)
	return sessions, wrap("FBCSessions", ret)
}

// FBUsage returns the frame-buffer usage of the instance in bytes
// (hgmlVgpuInstanceGetFbUsage).
func (v *Instance) FBUsage() (uint64, error) {
	usage, ret := v.b.vgpuInstanceGetFbUsage(v.h)
	return usage, wrap("FBUsage", ret)
}

// FrameRateLimit returns the frame-rate limit of the instance in frames per
// second (hgmlVgpuInstanceGetFrameRateLimit).
func (v *Instance) FrameRateLimit() (uint, error) {
	limit, ret := v.b.vgpuInstanceGetFrameRateLimit(v.h)
	return limit, wrap("FrameRateLimit", ret)
}

// GPUInstanceID returns the MIG GPU instance ID the vGPU instance runs on
// (hgmlVgpuInstanceGetGpuInstanceId).
func (v *Instance) GPUInstanceID() (uint, error) {
	id, ret := v.b.vgpuInstanceGetGpuInstanceID(v.h)
	return id, wrap("GPUInstanceID", ret)
}

// GPUPCIID returns the PCI ID of the physical GPU backing the instance
// (hgmlVgpuInstanceGetGpuPciId).
func (v *Instance) GPUPCIID() (string, error) {
	id, ret := v.b.vgpuInstanceGetGpuPciID(v.h)
	return id, wrap("GPUPCIID", ret)
}

// Licensed reports whether the instance is licensed
// (hgmlVgpuInstanceGetLicenseStatus).
func (v *Instance) Licensed() (bool, error) {
	licensed, ret := v.b.vgpuInstanceGetLicenseStatus(v.h)
	return licensed != 0, wrap("Licensed", ret)
}

// MdevUUID returns the mediated-device UUID of the instance
// (hgmlVgpuInstanceGetMdevUUID).
func (v *Instance) MdevUUID() (string, error) {
	uuid, ret := v.b.vgpuInstanceGetMdevUUID(v.h, uuidBufferSize)
	return uuid, wrap("MdevUUID", ret)
}

// Type returns the vGPU type of the instance (hgmlVgpuInstanceGetType) as a
// Type wrapper sharing this instance's backend.
func (v *Instance) Type() (*Type, error) {
	h, ret := v.b.vgpuInstanceGetType(v.h)
	if ret != abi.OK {
		return nil, wrap("Type", ret)
	}
	return newType(h, v.b), nil
}

// UUID returns the UUID of the instance (hgmlVgpuInstanceGetUUID).
func (v *Instance) UUID() (string, error) {
	uuid, ret := v.b.vgpuInstanceGetUUID(v.h, uuidBufferSize)
	return uuid, wrap("UUID", ret)
}

// VMDriverVersion returns the guest VM driver version of the instance
// (hgmlVgpuInstanceGetVmDriverVersion).
func (v *Instance) VMDriverVersion() (string, error) {
	version, ret := v.b.vgpuInstanceGetVMDriverVersion(v.h, driverVersionBufferSize)
	return version, wrap("VMDriverVersion", ret)
}

// VMID returns the guest VM identifier and its type
// (hgmlVgpuInstanceGetVmID). The idType value is the raw hgmlVgpuVmIdType_t
// code identifying how to interpret id.
func (v *Instance) VMID() (id string, idType uint32, err error) {
	id, idType, ret := v.b.vgpuInstanceGetVMID(v.h, vmIDBufferSize)
	return id, idType, wrap("VMID", ret)
}

// PCIInfo returns the PCI information of the instance
// (hgmlVgpuInstanceGetPciInfo).
func (v *Instance) PCIInfo() (abi.PciInfo, error) {
	info, ret := v.b.vgpuInstanceGetPciInfo(v.h)
	return info, wrap("PCIInfo", ret)
}
