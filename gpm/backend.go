/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package gpm

import "github.com/flytiger-eco/go-hgml/abi"

// backend is the seam over the abi raw GPM functions. Each field mirrors one
// raw function with the identical signature; realBackend wires them to the abi
// package. Tests construct a backend with only the fields they exercise set,
// so the wrap logic is testable without cgo, libhgml or PPU hardware.
type backend struct {
	gpmMetricsGet              func(*abi.GpmMetricsGetRequest) abi.Status
	gpmSampleAlloc             func() (abi.GpmSampleHandle, abi.Status)
	gpmSampleFree              func(abi.GpmSampleHandle) abi.Status
	gpmSampleGet               func(abi.DeviceHandle, abi.GpmSampleHandle) abi.Status
	gpmMigSampleGet            func(abi.DeviceHandle, uint, abi.GpmSampleHandle) abi.Status
	gpmQueryDeviceSupport      func(abi.DeviceHandle) (abi.GpmSupport, abi.Status)
	gpmQueryIfStreamingEnabled func(abi.DeviceHandle) (uint, abi.Status)
	gpmSetStreamingEnabled     func(abi.DeviceHandle, uint) abi.Status
}

// realBackend delegates every field to the abi raw layer.
var realBackend = backend{
	gpmMetricsGet:              abi.GpmMetricsGet,
	gpmSampleAlloc:             abi.GpmSampleAlloc,
	gpmSampleFree:              abi.GpmSampleFree,
	gpmSampleGet:               abi.GpmSampleGet,
	gpmMigSampleGet:            abi.GpmMigSampleGet,
	gpmQueryDeviceSupport:      abi.GpmQueryDeviceSupport,
	gpmQueryIfStreamingEnabled: abi.GpmQueryIfStreamingEnabled,
	gpmSetStreamingEnabled:     abi.GpmSetStreamingEnabled,
}
