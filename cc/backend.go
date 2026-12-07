/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package cc

import "github.com/flytiger-eco/go-hgml/abi"

// backend is the seam over the abi raw confidential-compute functions. Each
// field mirrors one raw function with the identical signature; realBackend
// wires them to the abi package. Tests construct a backend with only the
// fields they exercise set, so the wrap logic is testable without cgo,
// libhgml or PPU hardware.
type backend struct {
	systemGetConfComputeCapabilities         func() (abi.ConfComputeSystemCaps, abi.Status)
	systemGetConfComputeState                func() (abi.ConfComputeSystemState, abi.Status)
	systemGetConfComputeGpusReadyState       func() (uint, abi.Status)
	systemSetConfComputeGpusReadyState       func(uint) abi.Status
	deviceGetConfComputeMemSizeInfo          func(abi.DeviceHandle) (abi.ConfComputeMemSizeInfo, abi.Status)
	deviceGetConfComputeProtectedMemoryUsage func(abi.DeviceHandle) (abi.MemoryInfo, abi.Status)
	deviceSetConfComputeUnprotectedMemSize   func(abi.DeviceHandle, uint64) abi.Status
	deviceGetConfComputeGpuCertificate       func(abi.DeviceHandle) (abi.ConfComputeGpuCertificate, abi.Status)
	deviceGetConfComputeGpuAttestationReport func(abi.DeviceHandle) (abi.ConfComputeGpuAttestationReport, abi.Status)
}

// realBackend delegates every field to the abi raw layer.
var realBackend = backend{
	systemGetConfComputeCapabilities:         abi.SystemGetConfComputeCapabilities,
	systemGetConfComputeState:                abi.SystemGetConfComputeState,
	systemGetConfComputeGpusReadyState:       abi.SystemGetConfComputeGpusReadyState,
	systemSetConfComputeGpusReadyState:       abi.SystemSetConfComputeGpusReadyState,
	deviceGetConfComputeMemSizeInfo:          abi.DeviceGetConfComputeMemSizeInfo,
	deviceGetConfComputeProtectedMemoryUsage: abi.DeviceGetConfComputeProtectedMemoryUsage,
	deviceSetConfComputeUnprotectedMemSize:   abi.DeviceSetConfComputeUnprotectedMemSize,
	deviceGetConfComputeGpuCertificate:       abi.DeviceGetConfComputeGpuCertificate,
	deviceGetConfComputeGpuAttestationReport: abi.DeviceGetConfComputeGpuAttestationReport,
}
