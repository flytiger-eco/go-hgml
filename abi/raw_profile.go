/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GpuInstanceProfileInfoV2 is the versioned GPU instance profile info
// (hgmlGpuInstanceProfileInfo_v2_t), adding the profile name.
type GpuInstanceProfileInfoV2 struct {
	Version             uint32
	ID                  uint32
	IsP2pSupported      uint32
	SliceCount          uint32
	InstanceCount       uint32
	MultiprocessorCount uint32
	CopyEngineCount     uint32
	DecoderCount        uint32
	EncoderCount        uint32
	JpegCount           uint32
	OfaCount            uint32
	MemorySizeMB        uint64
	Name                string
}

// ComputeInstanceProfileInfoV2 is the versioned compute instance profile info
// (hgmlComputeInstanceProfileInfo_v2_t), adding the profile name.
type ComputeInstanceProfileInfoV2 struct {
	Version               uint32
	ID                    uint32
	SliceCount            uint32
	InstanceCount         uint32
	MultiprocessorCount   uint32
	SharedCopyEngineCount uint32
	SharedDecoderCount    uint32
	SharedEncoderCount    uint32
	SharedJpegCount       uint32
	SharedOfaCount        uint32
	Name                  string
}

// DeviceGetGpuInstanceProfileInfoV queries a GPU instance profile with the modern
// versioned symbol (hgmlDeviceGetGpuInstanceProfileInfoV). The version word is
// sizeof|2<<24 (hgmlGpuInstanceProfileInfo_v2).
func DeviceGetGpuInstanceProfileInfoV(d DeviceHandle, profile uint) (GpuInstanceProfileInfoV2, Status) {
	var c C.hgmlGpuInstanceProfileInfo_v2_t
	c.version = C.uint(C.hgmlGpuInstanceProfileInfo_v2)
	ret := status(C.w_hgmlDeviceGetGpuInstanceProfileInfoV(cDevice(d), C.uint(profile), &c))
	return GpuInstanceProfileInfoV2{
		Version:             uint32(c.version),
		ID:                  uint32(c.id),
		IsP2pSupported:      uint32(c.isP2pSupported),
		SliceCount:          uint32(c.sliceCount),
		InstanceCount:       uint32(c.instanceCount),
		MultiprocessorCount: uint32(c.multiprocessorCount),
		CopyEngineCount:     uint32(c.copyEngineCount),
		DecoderCount:        uint32(c.decoderCount),
		EncoderCount:        uint32(c.encoderCount),
		JpegCount:           uint32(c.jpegCount),
		OfaCount:            uint32(c.ofaCount),
		MemorySizeMB:        uint64(c.memorySizeMB),
		Name:                C.GoString(&c.name[0]),
	}, ret
}

// GpuInstanceGetComputeInstanceProfileInfoV queries a compute instance profile
// with the modern versioned symbol (hgmlGpuInstanceGetComputeInstanceProfileInfoV).
// The version word is sizeof|2<<24 (hgmlComputeInstanceProfileInfo_v2).
func GpuInstanceGetComputeInstanceProfileInfoV(g SliceHandle, profile, engProfile uint) (ComputeInstanceProfileInfoV2, Status) {
	var c C.hgmlComputeInstanceProfileInfo_v2_t
	c.version = C.uint(C.hgmlComputeInstanceProfileInfo_v2)
	ret := status(C.w_hgmlGpuInstanceGetComputeInstanceProfileInfoV(cSlice(g), C.uint(profile), C.uint(engProfile), &c))
	return ComputeInstanceProfileInfoV2{
		Version:               uint32(c.version),
		ID:                    uint32(c.id),
		SliceCount:            uint32(c.sliceCount),
		InstanceCount:         uint32(c.instanceCount),
		MultiprocessorCount:   uint32(c.multiprocessorCount),
		SharedCopyEngineCount: uint32(c.sharedCopyEngineCount),
		SharedDecoderCount:    uint32(c.sharedDecoderCount),
		SharedEncoderCount:    uint32(c.sharedEncoderCount),
		SharedJpegCount:       uint32(c.sharedJpegCount),
		SharedOfaCount:        uint32(c.sharedOfaCount),
		Name:                  C.GoString(&c.name[0]),
	}, ret
}
