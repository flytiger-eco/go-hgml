/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// MIG mode values (HGML_DEVICE_MIG_DISABLE / HGML_DEVICE_MIG_ENABLE).
const (
	MigDisable uint = 0
	MigEnable  uint = 1
)

// SliceProfile is a GPU instance (MIG slice) profile identifier. The values are
// the discrete profile set defined by hgml.h (API 13); there is no wildcard.
type SliceProfile uint

// GPU instance profile identifiers (header-parity values).
const (
	Slice1      SliceProfile = 0x0
	Slice2      SliceProfile = 0x1
	Slice3      SliceProfile = 0x2
	Slice4      SliceProfile = 0x3
	Slice7      SliceProfile = 0x4
	Slice8      SliceProfile = 0x5
	Slice6      SliceProfile = 0x6
	Slice1Rev1  SliceProfile = 0x7
	Slice2Rev1  SliceProfile = 0x8
	Slice1Rev2  SliceProfile = 0x9
	Slice1GFX   SliceProfile = 0x0A
	Slice2GFX   SliceProfile = 0x0B
	Slice4GFX   SliceProfile = 0x0C
	Slice1NoME  SliceProfile = 0x0D
	Slice2NoME  SliceProfile = 0x0E
	Slice1AllME SliceProfile = 0x0F
	Slice2AllME SliceProfile = 0x10
	Slice2CE    SliceProfile = 0x50
	Slice4CE    SliceProfile = 0x51
	Slice8CE    SliceProfile = 0x52
	Slice16CE   SliceProfile = 0x53
	Slice14CE   SliceProfile = 0x54

	// SliceProfileCount is HGML_GPU_INSTANCE_PROFILE_COUNT.
	SliceProfileCount SliceProfile = 0x55
)

// ComputeSliceProfile is a compute instance profile identifier (header parity).
type ComputeSliceProfile uint

// Compute instance profile identifiers.
const (
	ComputeSlice1     ComputeSliceProfile = 0x0
	ComputeSlice2     ComputeSliceProfile = 0x1
	ComputeSlice3     ComputeSliceProfile = 0x2
	ComputeSlice4     ComputeSliceProfile = 0x3
	ComputeSlice7     ComputeSliceProfile = 0x4
	ComputeSlice8     ComputeSliceProfile = 0x5
	ComputeSlice6     ComputeSliceProfile = 0x6
	ComputeSlice1Rev1 ComputeSliceProfile = 0x7
	ComputeSlice1CU   ComputeSliceProfile = 0x8
	ComputeSlice2CU   ComputeSliceProfile = 0x9
	ComputeSlice3CU   ComputeSliceProfile = 0xa
	ComputeSlice1CE   ComputeSliceProfile = 0xb
	ComputeSlice2CE   ComputeSliceProfile = 0xc
	ComputeSlice3CE   ComputeSliceProfile = 0xd
	ComputeSlice4CE   ComputeSliceProfile = 0xe
	ComputeSlice5CE   ComputeSliceProfile = 0xf
	ComputeSlice6CE   ComputeSliceProfile = 0x10
	ComputeSlice7CE   ComputeSliceProfile = 0x11
	ComputeSlice8CE   ComputeSliceProfile = 0x12
	ComputeSlice9CE   ComputeSliceProfile = 0x13
	ComputeSlice10CE  ComputeSliceProfile = 0x14
	ComputeSlice11CE  ComputeSliceProfile = 0x15
	ComputeSlice12CE  ComputeSliceProfile = 0x16
	ComputeSlice13CE  ComputeSliceProfile = 0x17
	ComputeSlice14CE  ComputeSliceProfile = 0x18
	ComputeSlice15CE  ComputeSliceProfile = 0x19
	ComputeSlice16CE  ComputeSliceProfile = 0x1a

	// ComputeSliceProfileCount is HGML_COMPUTE_INSTANCE_PROFILE_COUNT.
	ComputeSliceProfileCount ComputeSliceProfile = 0x1b
)

// GetMigMode returns the current and pending MIG mode (hgmlDeviceGetMigMode).
func (d *device) GetMigMode() (current, pending uint, ret Status) {
	var c, p C.uint
	ret = status(C.w_hgmlDeviceGetMigMode(cDevice(d.handle), &c, &p))
	return uint(c), uint(p), ret
}

// SetMigMode enables or disables MIG mode (hgmlDeviceSetMigMode).
// activationStatus reports whether the change took effect immediately.
func (d *device) SetMigMode(mode uint) (activationStatus, ret Status) {
	var st C.hgmlReturn_t
	ret = status(C.w_hgmlDeviceSetMigMode(cDevice(d.handle), C.uint(mode), &st))
	return Status(uint32(st)), ret
}

// GetMaxMigDeviceCount returns the maximum number of MIG devices
// (hgmlDeviceGetMaxMigDeviceCount).
func (d *device) GetMaxMigDeviceCount() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMaxMigDeviceCount(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetMigDeviceHandleByIndex returns a handle for the MIG device at index
// (hgmlDeviceGetMigDeviceHandleByIndex). Nil Device on any non-OK status (MF-6).
func (d *device) GetMigDeviceHandleByIndex(index uint) (Device, Status) {
	var h C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetMigDeviceHandleByIndex(cDevice(d.handle), C.uint(index), &h))
	if ret != OK {
		return nil, ret
	}
	return &device{handle: goDevice(h)}, ret
}

// IsMigDeviceHandle reports whether this handle refers to a MIG device
// (hgmlDeviceIsMigDeviceHandle).
func (d *device) IsMigDeviceHandle() (bool, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceIsMigDeviceHandle(cDevice(d.handle), &v))
	return v != 0, ret
}

// GetDeviceHandleFromMigDeviceHandle returns the parent physical device handle
// (hgmlDeviceGetDeviceHandleFromMigDeviceHandle). Nil Device on non-OK (MF-6).
func (d *device) GetDeviceHandleFromMigDeviceHandle() (Device, Status) {
	var h C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetDeviceHandleFromMigDeviceHandle(cDevice(d.handle), &h))
	if ret != OK {
		return nil, ret
	}
	return &device{handle: goDevice(h)}, ret
}

// GetGpuInstanceID returns the GPU instance ID of a MIG device handle
// (hgmlDeviceGetGpuInstanceId).
func (d *device) GetGpuInstanceID() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetGpuInstanceId(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetComputeInstanceID returns the compute instance ID of a MIG device handle
// (hgmlDeviceGetComputeInstanceId).
func (d *device) GetComputeInstanceID() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetComputeInstanceId(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetGpuInstanceProfileInfo describes a GPU instance profile
// (hgmlDeviceGetGpuInstanceProfileInfo).
func (d *device) GetGpuInstanceProfileInfo(profile uint) (GpuInstanceProfileInfo, Status) {
	var p C.hgmlGpuInstanceProfileInfo_t
	ret := status(C.w_hgmlDeviceGetGpuInstanceProfileInfo(cDevice(d.handle), C.uint(profile), &p))
	return GpuInstanceProfileInfo{
		ID:                  uint32(p.id),
		IsP2pSupported:      uint32(p.isP2pSupported),
		SliceCount:          uint32(p.sliceCount),
		InstanceCount:       uint32(p.instanceCount),
		MultiprocessorCount: uint32(p.multiprocessorCount),
		CopyEngineCount:     uint32(p.copyEngineCount),
		DecoderCount:        uint32(p.decoderCount),
		EncoderCount:        uint32(p.encoderCount),
		JpegCount:           uint32(p.jpegCount),
		OfaCount:            uint32(p.ofaCount),
		MemorySizeMB:        uint64(p.memorySizeMB),
	}, ret
}

// GetGpuInstanceRemainingCapacity returns how many instances of a profile can
// still be created (hgmlDeviceGetGpuInstanceRemainingCapacity).
func (d *device) GetGpuInstanceRemainingCapacity(profileID uint) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetGpuInstanceRemainingCapacity(cDevice(d.handle), C.uint(profileID), &v))
	return uint(v), ret
}

// CreateGpuInstance creates a GPU instance of the given profile
// (hgmlDeviceCreateGpuInstance). Nil Slice on any non-OK status (MF-6).
func (d *device) CreateGpuInstance(profileID uint) (Slice, Status) {
	var h C.hgmlGpuInstance_t
	ret := status(C.w_hgmlDeviceCreateGpuInstance(cDevice(d.handle), C.uint(profileID), &h))
	if ret != OK {
		return nil, ret
	}
	return &slice{handle: goSlice(h)}, ret
}

// CreateGpuInstanceWithPlacement creates a GPU instance at a specific placement
// (hgmlDeviceCreateGpuInstanceWithPlacement). Nil Slice on non-OK (MF-6).
func (d *device) CreateGpuInstanceWithPlacement(profileID uint, placement GpuInstancePlacement) (Slice, Status) {
	p := C.hgmlGpuInstancePlacement_t{start: C.uint(placement.Start), size: C.uint(placement.Size)}
	var h C.hgmlGpuInstance_t
	ret := status(C.w_hgmlDeviceCreateGpuInstanceWithPlacement(cDevice(d.handle), C.uint(profileID), &p, &h))
	if ret != OK {
		return nil, ret
	}
	return &slice{handle: goSlice(h)}, ret
}

// GetGpuInstances returns the GPU instances of a concrete profile
// (hgmlDeviceGetGpuInstances). A concrete profileID is required; there is no
// wildcard. Nil slice on any non-OK status.
func (d *device) GetGpuInstances(profileID uint) ([]Slice, Status) {
	handles, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGpuInstances(cDevice(d.handle), C.uint(profileID), nil, c)
		},
		func(p *C.hgmlGpuInstance_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGpuInstances(cDevice(d.handle), C.uint(profileID), p, c)
		},
	)
	if ret != OK {
		return nil, ret
	}
	out := make([]Slice, 0, len(handles))
	for _, h := range handles {
		out = append(out, &slice{handle: goSlice(h)})
	}
	return out, ret
}

// GetGpuInstanceByID returns the GPU instance with the given ID
// (hgmlDeviceGetGpuInstanceById). Nil Slice on any non-OK status (MF-6).
func (d *device) GetGpuInstanceByID(id uint) (Slice, Status) {
	var h C.hgmlGpuInstance_t
	ret := status(C.w_hgmlDeviceGetGpuInstanceById(cDevice(d.handle), C.uint(id), &h))
	if ret != OK {
		return nil, ret
	}
	return &slice{handle: goSlice(h)}, ret
}

// slice is the concrete Slice handle (C hgmlGpuInstance_t).
type slice struct {
	handle SliceHandle
}

// Handle returns the opaque slice handle.
func (g *slice) Handle() SliceHandle { return g.handle }

// GetInfo describes the GPU instance (hgmlGpuInstanceGetInfo).
func (g *slice) GetInfo() (GpuInstanceInfo, Status) {
	var info C.hgmlGpuInstanceInfo_t
	ret := status(C.w_hgmlGpuInstanceGetInfo(cSlice(g.handle), &info))
	return GpuInstanceInfo{
		ID:        uint32(info.id),
		ProfileID: uint32(info.profileId),
		Placement: GpuInstancePlacement{Start: uint32(info.placement.start), Size: uint32(info.placement.size)},
	}, ret
}

// Destroy destroys the GPU instance (hgmlGpuInstanceDestroy).
func (g *slice) Destroy() Status {
	return status(C.w_hgmlGpuInstanceDestroy(cSlice(g.handle)))
}

// GetComputeInstanceProfileInfo describes a compute instance profile
// (hgmlGpuInstanceGetComputeInstanceProfileInfo).
func (g *slice) GetComputeInstanceProfileInfo(profile, engProfile uint) (ComputeInstanceProfileInfo, Status) {
	var p C.hgmlComputeInstanceProfileInfo_t
	ret := status(C.w_hgmlGpuInstanceGetComputeInstanceProfileInfo(cSlice(g.handle), C.uint(profile), C.uint(engProfile), &p))
	return ComputeInstanceProfileInfo{
		ID:                  uint32(p.id),
		SliceCount:          uint32(p.sliceCount),
		InstanceCount:       uint32(p.instanceCount),
		MultiprocessorCount: uint32(p.multiprocessorCount),
		CopyEngineCount:     uint32(p.sharedCopyEngineCount),
		DecoderCount:        uint32(p.sharedDecoderCount),
		EncoderCount:        uint32(p.sharedEncoderCount),
		JpegCount:           uint32(p.sharedJpegCount),
		OfaCount:            uint32(p.sharedOfaCount),
	}, ret
}

// GetComputeInstanceRemainingCapacity returns remaining compute-instance capacity
// (hgmlGpuInstanceGetComputeInstanceRemainingCapacity).
func (g *slice) GetComputeInstanceRemainingCapacity(profileID uint) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlGpuInstanceGetComputeInstanceRemainingCapacity(cSlice(g.handle), C.uint(profileID), &v))
	return uint(v), ret
}

// CreateComputeInstance creates a compute instance of the given profile
// (hgmlGpuInstanceCreateComputeInstance). Nil ComputeSlice on non-OK (MF-6).
func (g *slice) CreateComputeInstance(profileID uint) (ComputeSlice, Status) {
	var h C.hgmlComputeInstance_t
	ret := status(C.w_hgmlGpuInstanceCreateComputeInstance(cSlice(g.handle), C.uint(profileID), &h))
	if ret != OK {
		return nil, ret
	}
	return &computeSlice{handle: goComputeSlice(h)}, ret
}

// GetComputeInstances returns the compute instances of a profile
// (hgmlGpuInstanceGetComputeInstances). Nil slice on any non-OK status.
func (g *slice) GetComputeInstances(profileID uint) ([]ComputeSlice, Status) {
	handles, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlGpuInstanceGetComputeInstances(cSlice(g.handle), C.uint(profileID), nil, c)
		},
		func(p *C.hgmlComputeInstance_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlGpuInstanceGetComputeInstances(cSlice(g.handle), C.uint(profileID), p, c)
		},
	)
	if ret != OK {
		return nil, ret
	}
	out := make([]ComputeSlice, 0, len(handles))
	for _, h := range handles {
		out = append(out, &computeSlice{handle: goComputeSlice(h)})
	}
	return out, ret
}

// GetComputeInstanceByID returns the compute instance with the given ID
// (hgmlGpuInstanceGetComputeInstanceById). Nil ComputeSlice on non-OK (MF-6).
func (g *slice) GetComputeInstanceByID(id uint) (ComputeSlice, Status) {
	var h C.hgmlComputeInstance_t
	ret := status(C.w_hgmlGpuInstanceGetComputeInstanceById(cSlice(g.handle), C.uint(id), &h))
	if ret != OK {
		return nil, ret
	}
	return &computeSlice{handle: goComputeSlice(h)}, ret
}

// computeSlice is the concrete ComputeSlice handle (C hgmlComputeInstance_t).
type computeSlice struct {
	handle ComputeSliceHandle
}

// Handle returns the opaque compute-slice handle.
func (c *computeSlice) Handle() ComputeSliceHandle { return c.handle }

// GetInfo describes the compute instance. It uses the modern
// hgmlComputeInstanceGetInfo_v2, which takes the same unversioned struct.
func (c *computeSlice) GetInfo() (ComputeInstanceInfo, Status) {
	var info C.hgmlComputeInstanceInfo_t
	ret := status(C.w_hgmlComputeInstanceGetInfo_v2(cComputeSlice(c.handle), &info))
	return ComputeInstanceInfo{
		ID:        uint32(info.id),
		ProfileID: uint32(info.profileId),
		Placement: ComputeInstancePlacement{Start: uint32(info.placement.start), Size: uint32(info.placement.size)},
	}, ret
}

// Destroy destroys the compute instance (hgmlComputeInstanceDestroy).
func (c *computeSlice) Destroy() Status {
	return status(C.w_hgmlComputeInstanceDestroy(cComputeSlice(c.handle)))
}
