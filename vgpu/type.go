/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import "github.com/flytiger-eco/go-hgml/abi"

// Type is a handle to a vGPU type (C hgmlVgpuTypeId_t), the profile a vGPU
// instance is created from. It wraps the 14 hgmlVgpuType* query symbols in an
// error-based API. Create one with NewType from a handle obtained via the abi
// raw layer (for example abi.DeviceGetSupportedVgpus or
// abi.DeviceGetCreatableVgpus) or from Instance.Type. A Type is immutable and
// safe for concurrent use.
type Type struct {
	h abi.VgpuTypeHandle
	b backend
}

// NewType wraps an opaque vGPU type handle. A zero handle is invalid.
func NewType(h abi.VgpuTypeHandle) *Type {
	return newType(h, realBackend)
}

func newType(h abi.VgpuTypeHandle, b backend) *Type {
	return &Type{h: h, b: b}
}

// Handle returns the underlying opaque handle for use with the abi raw layer.
func (t *Type) Handle() abi.VgpuTypeHandle { return t.h }

// Supports reports whether the type has the given capability
// (hgmlVgpuTypeGetCapabilities). capability is a raw hgmlVgpuCapability_t
// code.
func (t *Type) Supports(capability uint32) (bool, error) {
	supported, ret := t.b.vgpuTypeGetCapabilities(t.h, capability)
	return supported != 0, wrap("Supports", ret)
}

// Class returns the vGPU class of the type, for example "NVS" or "GRID"
// (hgmlVgpuTypeGetClass).
func (t *Type) Class() (string, error) {
	class, ret := t.b.vgpuTypeGetClass(t.h)
	return class, wrap("Class", ret)
}

// DeviceID returns the PCI device ID and subsystem ID the type presents to
// the guest (hgmlVgpuTypeGetDeviceID).
func (t *Type) DeviceID() (deviceID, subsystemID uint64, err error) {
	deviceID, subsystemID, ret := t.b.vgpuTypeGetDeviceID(t.h)
	return deviceID, subsystemID, wrap("DeviceID", ret)
}

// FrameRateLimit returns the frame-rate limit of the type in frames per
// second (hgmlVgpuTypeGetFrameRateLimit).
func (t *Type) FrameRateLimit() (uint, error) {
	limit, ret := t.b.vgpuTypeGetFrameRateLimit(t.h)
	return limit, wrap("FrameRateLimit", ret)
}

// FramebufferSize returns the frame-buffer size of the type in bytes
// (hgmlVgpuTypeGetFramebufferSize).
func (t *Type) FramebufferSize() (uint64, error) {
	size, ret := t.b.vgpuTypeGetFramebufferSize(t.h)
	return size, wrap("FramebufferSize", ret)
}

// GPUInstanceProfileID returns the MIG GPU instance profile ID of the type
// (hgmlVgpuTypeGetGpuInstanceProfileId).
func (t *Type) GPUInstanceProfileID() (uint, error) {
	id, ret := t.b.vgpuTypeGetGpuInstanceProfileID(t.h)
	return id, wrap("GPUInstanceProfileID", ret)
}

// License returns the license string required by the type
// (hgmlVgpuTypeGetLicense).
func (t *Type) License() (string, error) {
	license, ret := t.b.vgpuTypeGetLicense(t.h, licenseBufferSize)
	return license, wrap("License", ret)
}

// MaxInstances returns the maximum number of instances of this type that can
// run on the given device (hgmlVgpuTypeGetMaxInstances).
func (t *Type) MaxInstances(d abi.DeviceHandle) (uint, error) {
	n, ret := t.b.vgpuTypeGetMaxInstances(d, t.h)
	return n, wrap("MaxInstances", ret)
}

// MaxInstancesPerVM returns the maximum number of instances of this type
// allowed per guest VM (hgmlVgpuTypeGetMaxInstancesPerVm).
func (t *Type) MaxInstancesPerVM() (uint, error) {
	n, ret := t.b.vgpuTypeGetMaxInstancesPerVM(t.h)
	return n, wrap("MaxInstancesPerVM", ret)
}

// Name returns the name of the type (hgmlVgpuTypeGetName).
func (t *Type) Name() (string, error) {
	name, ret := t.b.vgpuTypeGetName(t.h)
	return name, wrap("Name", ret)
}

// NumDisplayHeads returns the number of display heads of the type
// (hgmlVgpuTypeGetNumDisplayHeads).
func (t *Type) NumDisplayHeads() (uint, error) {
	n, ret := t.b.vgpuTypeGetNumDisplayHeads(t.h)
	return n, wrap("NumDisplayHeads", ret)
}

// RemainingCapacity returns how many more instances of this type can be
// created (hgmlVgpuTypeGetRemainingCapacity).
func (t *Type) RemainingCapacity() (uint, error) {
	n, ret := t.b.vgpuTypeGetRemainingCapacity(t.h)
	return n, wrap("RemainingCapacity", ret)
}

// Resolution returns the maximum X and Y dimensions of a display head
// (hgmlVgpuTypeGetResolution). displayHead indexes the heads reported by
// NumDisplayHeads.
func (t *Type) Resolution(displayHead uint) (x, y uint, err error) {
	x, y, ret := t.b.vgpuTypeGetResolution(t.h, displayHead)
	return x, y, wrap("Resolution", ret)
}

// VGPUProfileID returns the vGPU profile ID of the type
// (hgmlVgpuTypeGetVgpuProfileId).
func (t *Type) VGPUProfileID() (uint32, error) {
	id, ret := t.b.vgpuTypeGetVgpuProfileID(t.h)
	return id, wrap("VGPUProfileID", ret)
}
