/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import "github.com/flytiger-eco/go-hgml/abi"

// backend is the seam over the abi raw event functions. Each field mirrors
// one raw function with the identical signature; realBackend wires them to
// the abi package. Tests construct a backend with only the fields they
// exercise set, so the wrap logic is testable without cgo, libhgml or PPU
// hardware.
type backend struct {
	eventSetCreate               func() (abi.EventSetHandle, abi.Status)
	eventSetFree                 func(abi.EventSetHandle) abi.Status
	eventSetWait                 func(abi.EventSetHandle, uint) (abi.EventData, abi.Status)
	eventSetWaitV2               func(abi.EventSetHandle, uint) (abi.EventData, abi.Status)
	deviceRegisterEvents         func(abi.DeviceHandle, uint64, abi.EventSetHandle) abi.Status
	deviceGetSupportedEventTypes func(abi.DeviceHandle) (uint64, abi.Status)
}

// realBackend delegates every field to the abi raw layer.
var realBackend = backend{
	eventSetCreate:               abi.EventSetCreate,
	eventSetFree:                 abi.EventSetFree,
	eventSetWait:                 abi.EventSetWait,
	eventSetWaitV2:               abi.EventSetWaitV2,
	deviceRegisterEvents:         abi.DeviceRegisterEvents,
	deviceGetSupportedEventTypes: abi.DeviceGetSupportedEventTypes,
}
