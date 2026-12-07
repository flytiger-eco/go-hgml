/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"strconv"

	"github.com/flytiger-eco/go-hgml/abi"
)

// DeviceID identifies a device by exactly one of index, UUID, serial number or
// PCI bus ID. Construct one with Index, UUID, Serial or PCI and pass it to
// Library.Device. The zero DeviceID is invalid and resolves to InvalidArgument.
type DeviceID struct {
	kind  deviceIDKind
	index int
	text  string
}

// deviceIDKind discriminates the DeviceID alternatives.
type deviceIDKind uint8

const (
	idInvalid deviceIDKind = iota
	idIndex
	idUUID
	idSerial
	idPCI
)

// Index returns a DeviceID selecting the device at the given enumeration index
// (hgmlDeviceGetHandleByIndex_v2). A negative index is invalid.
func Index(index int) DeviceID { return DeviceID{kind: idIndex, index: index} }

// UUID returns a DeviceID selecting the device with the given UUID
// (hgmlDeviceGetHandleByUUID). An empty UUID is invalid.
func UUID(uuid string) DeviceID { return DeviceID{kind: idUUID, text: uuid} }

// Serial returns a DeviceID selecting the device with the given serial number
// (hgmlDeviceGetHandleBySerial). An empty serial is invalid.
func Serial(serial string) DeviceID { return DeviceID{kind: idSerial, text: serial} }

// PCI returns a DeviceID selecting the device at the given PCI bus ID
// (hgmlDeviceGetHandleByPciBusId_v2). Both the 8-hex-digit domain form
// ("00000001:03:00.0") and the 4-digit form ("0001:03:00.0") are accepted by the
// library. An empty bus ID is invalid.
func PCI(busID string) DeviceID { return DeviceID{kind: idPCI, text: busID} }

// String returns a human-readable descriptor of the identifier, used in error
// messages.
func (id DeviceID) String() string {
	switch id.kind {
	case idIndex:
		return "index " + strconv.Itoa(id.index)
	case idUUID:
		return "UUID " + id.text
	case idSerial:
		return "serial " + id.text
	case idPCI:
		return "PCI " + id.text
	default:
		return "invalid device ID"
	}
}

// resolve dispatches the identifier to the matching raw constructor. It returns
// a nil Device and InvalidArgument for an invalid identifier, and otherwise
// propagates the raw status (nil Device on any non-OK status).
func (id DeviceID) resolve(b abi.Interface) (abi.Device, Status) {
	switch id.kind {
	case idIndex:
		if id.index < 0 {
			return nil, InvalidArgument
		}
		return b.DeviceGetHandleByIndex(id.index)
	case idUUID:
		if id.text == "" {
			return nil, InvalidArgument
		}
		return b.DeviceGetHandleByUUID(id.text)
	case idSerial:
		if id.text == "" {
			return nil, InvalidArgument
		}
		return b.DeviceGetHandleBySerial(id.text)
	case idPCI:
		if id.text == "" {
			return nil, InvalidArgument
		}
		return b.DeviceGetHandleByPciBusID(id.text)
	default:
		return nil, InvalidArgument
	}
}
