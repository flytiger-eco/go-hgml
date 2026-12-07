/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import "github.com/flytiger-eco/go-hgml/abi"

// backend is the seam over the abi raw vGPU functions. Each field mirrors one
// raw function with the identical signature; realBackend wires them to the abi
// package. Tests construct a backend with only the fields they exercise set,
// so the wrap logic is testable without cgo, libhgml or PPU hardware.
type backend struct {
	// vGPU instance symbols (hgmlVgpuInstance*).
	vgpuInstanceGetMetadata         func(abi.VgpuInstanceHandle) (abi.VgpuMetadata, abi.Status)
	vgpuInstanceGetLicenseInfo      func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status)
	vgpuInstanceGetLicenseInfoV2    func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status)
	vgpuInstanceGetEccMode          func(abi.VgpuInstanceHandle) (uint32, abi.Status)
	vgpuInstanceGetAccountingMode   func(abi.VgpuInstanceHandle) (uint32, abi.Status)
	vgpuInstanceGetAccountingPids   func(abi.VgpuInstanceHandle) (uint, uint, abi.Status)
	vgpuInstanceGetAccountingStats  func(abi.VgpuInstanceHandle, uint) (abi.AccountingStats, abi.Status)
	vgpuInstanceClearAccountingPids func(abi.VgpuInstanceHandle) abi.Status
	vgpuInstanceGetEncoderCapacity  func(abi.VgpuInstanceHandle) (uint, abi.Status)
	vgpuInstanceSetEncoderCapacity  func(abi.VgpuInstanceHandle, uint) abi.Status
	vgpuInstanceGetEncoderStats     func(abi.VgpuInstanceHandle) (uint, uint, uint, abi.Status)
	vgpuInstanceGetEncoderSessions  func(abi.VgpuInstanceHandle) ([]abi.EncoderSessionInfo, abi.Status)
	vgpuInstanceGetFBCStats         func(abi.VgpuInstanceHandle) (abi.FBCStats, abi.Status)
	vgpuInstanceGetFBCSessions      func(abi.VgpuInstanceHandle) ([]abi.FBCSessionInfo, abi.Status)
	vgpuInstanceGetFbUsage          func(abi.VgpuInstanceHandle) (uint64, abi.Status)
	vgpuInstanceGetFrameRateLimit   func(abi.VgpuInstanceHandle) (uint, abi.Status)
	vgpuInstanceGetGpuInstanceID    func(abi.VgpuInstanceHandle) (uint, abi.Status)
	vgpuInstanceGetGpuPciID         func(abi.VgpuInstanceHandle) (string, abi.Status)
	vgpuInstanceGetLicenseStatus    func(abi.VgpuInstanceHandle) (uint, abi.Status)
	vgpuInstanceGetMdevUUID         func(abi.VgpuInstanceHandle, uint) (string, abi.Status)
	vgpuInstanceGetType             func(abi.VgpuInstanceHandle) (abi.VgpuTypeHandle, abi.Status)
	vgpuInstanceGetUUID             func(abi.VgpuInstanceHandle, uint) (string, abi.Status)
	vgpuInstanceGetVMDriverVersion  func(abi.VgpuInstanceHandle, uint) (string, abi.Status)
	vgpuInstanceGetVMID             func(abi.VgpuInstanceHandle, uint) (string, uint32, abi.Status)
	vgpuInstanceGetPciInfo          func(abi.VgpuInstanceHandle) (abi.PciInfo, abi.Status)

	// vGPU type symbols (hgmlVgpuType*).
	vgpuTypeGetCapabilities         func(abi.VgpuTypeHandle, uint32) (uint, abi.Status)
	vgpuTypeGetClass                func(abi.VgpuTypeHandle) (string, abi.Status)
	vgpuTypeGetDeviceID             func(abi.VgpuTypeHandle) (uint64, uint64, abi.Status)
	vgpuTypeGetFrameRateLimit       func(abi.VgpuTypeHandle) (uint, abi.Status)
	vgpuTypeGetFramebufferSize      func(abi.VgpuTypeHandle) (uint64, abi.Status)
	vgpuTypeGetGpuInstanceProfileID func(abi.VgpuTypeHandle) (uint, abi.Status)
	vgpuTypeGetLicense              func(abi.VgpuTypeHandle, uint) (string, abi.Status)
	vgpuTypeGetMaxInstances         func(abi.DeviceHandle, abi.VgpuTypeHandle) (uint, abi.Status)
	vgpuTypeGetMaxInstancesPerVM    func(abi.VgpuTypeHandle) (uint, abi.Status)
	vgpuTypeGetName                 func(abi.VgpuTypeHandle) (string, abi.Status)
	vgpuTypeGetNumDisplayHeads      func(abi.VgpuTypeHandle) (uint, abi.Status)
	vgpuTypeGetRemainingCapacity    func(abi.VgpuTypeHandle) (uint, abi.Status)
	vgpuTypeGetResolution           func(abi.VgpuTypeHandle, uint) (uint, uint, abi.Status)
	vgpuTypeGetVgpuProfileID        func(abi.VgpuTypeHandle) (uint32, abi.Status)

	// Capability canary (hgmlGetVgpuVersion): a handle-free domain query.
	getVgpuVersion func() (abi.VgpuVersion, abi.VgpuVersion, abi.Status)
}

// realBackend delegates every field to the abi raw layer.
var realBackend = backend{
	vgpuInstanceGetMetadata:         abi.VgpuInstanceGetMetadata,
	vgpuInstanceGetLicenseInfo:      abi.VgpuInstanceGetLicenseInfo,
	vgpuInstanceGetLicenseInfoV2:    abi.VgpuInstanceGetLicenseInfoV2,
	vgpuInstanceGetEccMode:          abi.VgpuInstanceGetEccMode,
	vgpuInstanceGetAccountingMode:   abi.VgpuInstanceGetAccountingMode,
	vgpuInstanceGetAccountingPids:   abi.VgpuInstanceGetAccountingPids,
	vgpuInstanceGetAccountingStats:  abi.VgpuInstanceGetAccountingStats,
	vgpuInstanceClearAccountingPids: abi.VgpuInstanceClearAccountingPids,
	vgpuInstanceGetEncoderCapacity:  abi.VgpuInstanceGetEncoderCapacity,
	vgpuInstanceSetEncoderCapacity:  abi.VgpuInstanceSetEncoderCapacity,
	vgpuInstanceGetEncoderStats:     abi.VgpuInstanceGetEncoderStats,
	vgpuInstanceGetEncoderSessions:  abi.VgpuInstanceGetEncoderSessions,
	vgpuInstanceGetFBCStats:         abi.VgpuInstanceGetFBCStats,
	vgpuInstanceGetFBCSessions:      abi.VgpuInstanceGetFBCSessions,
	vgpuInstanceGetFbUsage:          abi.VgpuInstanceGetFbUsage,
	vgpuInstanceGetFrameRateLimit:   abi.VgpuInstanceGetFrameRateLimit,
	vgpuInstanceGetGpuInstanceID:    abi.VgpuInstanceGetGpuInstanceID,
	vgpuInstanceGetGpuPciID:         abi.VgpuInstanceGetGpuPciID,
	vgpuInstanceGetLicenseStatus:    abi.VgpuInstanceGetLicenseStatus,
	vgpuInstanceGetMdevUUID:         abi.VgpuInstanceGetMdevUUID,
	vgpuInstanceGetType:             abi.VgpuInstanceGetType,
	vgpuInstanceGetUUID:             abi.VgpuInstanceGetUUID,
	vgpuInstanceGetVMDriverVersion:  abi.VgpuInstanceGetVMDriverVersion,
	vgpuInstanceGetVMID:             abi.VgpuInstanceGetVMID,
	vgpuInstanceGetPciInfo:          abi.VgpuInstanceGetPciInfo,

	vgpuTypeGetCapabilities:         abi.VgpuTypeGetCapabilities,
	vgpuTypeGetClass:                abi.VgpuTypeGetClass,
	vgpuTypeGetDeviceID:             abi.VgpuTypeGetDeviceID,
	vgpuTypeGetFrameRateLimit:       abi.VgpuTypeGetFrameRateLimit,
	vgpuTypeGetFramebufferSize:      abi.VgpuTypeGetFramebufferSize,
	vgpuTypeGetGpuInstanceProfileID: abi.VgpuTypeGetGpuInstanceProfileID,
	vgpuTypeGetLicense:              abi.VgpuTypeGetLicense,
	vgpuTypeGetMaxInstances:         abi.VgpuTypeGetMaxInstances,
	vgpuTypeGetMaxInstancesPerVM:    abi.VgpuTypeGetMaxInstancesPerVM,
	vgpuTypeGetName:                 abi.VgpuTypeGetName,
	vgpuTypeGetNumDisplayHeads:      abi.VgpuTypeGetNumDisplayHeads,
	vgpuTypeGetRemainingCapacity:    abi.VgpuTypeGetRemainingCapacity,
	vgpuTypeGetResolution:           abi.VgpuTypeGetResolution,
	vgpuTypeGetVgpuProfileID:        abi.VgpuTypeGetVgpuProfileID,

	getVgpuVersion: abi.GetVgpuVersion,
}
