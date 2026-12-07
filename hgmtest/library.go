/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest

import "github.com/flytiger-eco/go-hgml/abi"

// Library is a function-field test double for abi.Interface (library
// lifecycle, system queries, device and chassis enumeration). Each FooFunc
// field supplies the implementation of method Foo; a nil field panics with a
// message naming the field. The zero value is ready to use: every method
// panics until its field is set. NewLibrary presets harmless lifecycle and
// empty-enumeration defaults.
type Library struct {
	InitFunc                         func() abi.Status
	InitWithFlagsFunc                func(uint32) abi.Status
	ShutdownFunc                     func() abi.Status
	ErrorStringFunc                  func(abi.Status) string
	SystemGetDriverVersionFunc       func() (string, abi.Status)
	SystemGetHGMLVersionFunc         func() (string, abi.Status)
	SystemGetHggcDriverVersionFunc   func() (int, abi.Status)
	SystemGetHggcDriverVersionV2Func func() (int, abi.Status)
	SystemGetHicVersionFunc          func() ([]abi.HwbcEntry, abi.Status)
	SystemGetProcessNameFunc         func(uint) (string, abi.Status)
	SystemGetTopologyGpuSetFunc      func(uint) ([]abi.Device, abi.Status)
	SystemGetIcnLinkBwModeFunc       func() (uint, abi.Status)
	SystemSetIcnLinkBwModeFunc       func(uint) abi.Status
	DeviceGetCountFunc               func() (int, abi.Status)
	DeviceGetHandleByIndexFunc       func(int) (abi.Device, abi.Status)
	DeviceGetHandleByUUIDFunc        func(string) (abi.Device, abi.Status)
	DeviceGetHandleBySerialFunc      func(string) (abi.Device, abi.Status)
	DeviceGetHandleByPciBusIDFunc    func(string) (abi.Device, abi.Status)
	ChassisGetCountFunc              func() (uint, abi.Status)
	ChassisGetHandleByIndexFunc      func(uint) (abi.Chassis, abi.Status)
}

// Compile-time interface compliance check.
var _ abi.Interface = (*Library)(nil)

// NewLibrary returns a Library with harmless defaults: Init, InitWithFlags
// and Shutdown return abi.OK; ErrorString uses abi.Status.String;
// DeviceGetCount and ChassisGetCount report an empty machine (0, abi.OK).
// All other fields are nil and panic when called.
func NewLibrary() *Library {
	return &Library{
		InitFunc:            func() abi.Status { return abi.OK },
		InitWithFlagsFunc:   func(uint32) abi.Status { return abi.OK },
		ShutdownFunc:        func() abi.Status { return abi.OK },
		ErrorStringFunc:     func(s abi.Status) string { return s.String() },
		DeviceGetCountFunc:  func() (int, abi.Status) { return 0, abi.OK },
		ChassisGetCountFunc: func() (uint, abi.Status) { return 0, abi.OK },
	}
}

// Init delegates to InitFunc.
func (l *Library) Init() abi.Status {
	if l.InitFunc == nil {
		panic("hgmtest: Library.InitFunc not set")
	}
	return l.InitFunc()
}

// InitWithFlags delegates to InitWithFlagsFunc.
func (l *Library) InitWithFlags(flags uint32) abi.Status {
	if l.InitWithFlagsFunc == nil {
		panic("hgmtest: Library.InitWithFlagsFunc not set")
	}
	return l.InitWithFlagsFunc(flags)
}

// Shutdown delegates to ShutdownFunc.
func (l *Library) Shutdown() abi.Status {
	if l.ShutdownFunc == nil {
		panic("hgmtest: Library.ShutdownFunc not set")
	}
	return l.ShutdownFunc()
}

// ErrorString delegates to ErrorStringFunc.
func (l *Library) ErrorString(s abi.Status) string {
	if l.ErrorStringFunc == nil {
		panic("hgmtest: Library.ErrorStringFunc not set")
	}
	return l.ErrorStringFunc(s)
}

// SystemGetDriverVersion delegates to SystemGetDriverVersionFunc.
func (l *Library) SystemGetDriverVersion() (string, abi.Status) {
	if l.SystemGetDriverVersionFunc == nil {
		panic("hgmtest: Library.SystemGetDriverVersionFunc not set")
	}
	return l.SystemGetDriverVersionFunc()
}

// SystemGetHGMLVersion delegates to SystemGetHGMLVersionFunc.
func (l *Library) SystemGetHGMLVersion() (string, abi.Status) {
	if l.SystemGetHGMLVersionFunc == nil {
		panic("hgmtest: Library.SystemGetHGMLVersionFunc not set")
	}
	return l.SystemGetHGMLVersionFunc()
}

// SystemGetHggcDriverVersion delegates to SystemGetHggcDriverVersionFunc.
func (l *Library) SystemGetHggcDriverVersion() (int, abi.Status) {
	if l.SystemGetHggcDriverVersionFunc == nil {
		panic("hgmtest: Library.SystemGetHggcDriverVersionFunc not set")
	}
	return l.SystemGetHggcDriverVersionFunc()
}

// SystemGetHggcDriverVersionV2 delegates to SystemGetHggcDriverVersionV2Func.
func (l *Library) SystemGetHggcDriverVersionV2() (int, abi.Status) {
	if l.SystemGetHggcDriverVersionV2Func == nil {
		panic("hgmtest: Library.SystemGetHggcDriverVersionV2Func not set")
	}
	return l.SystemGetHggcDriverVersionV2Func()
}

// SystemGetHicVersion delegates to SystemGetHicVersionFunc.
func (l *Library) SystemGetHicVersion() ([]abi.HwbcEntry, abi.Status) {
	if l.SystemGetHicVersionFunc == nil {
		panic("hgmtest: Library.SystemGetHicVersionFunc not set")
	}
	return l.SystemGetHicVersionFunc()
}

// SystemGetProcessName delegates to SystemGetProcessNameFunc.
func (l *Library) SystemGetProcessName(pid uint) (string, abi.Status) {
	if l.SystemGetProcessNameFunc == nil {
		panic("hgmtest: Library.SystemGetProcessNameFunc not set")
	}
	return l.SystemGetProcessNameFunc(pid)
}

// SystemGetTopologyGpuSet delegates to SystemGetTopologyGpuSetFunc.
func (l *Library) SystemGetTopologyGpuSet(cpuNumber uint) ([]abi.Device, abi.Status) {
	if l.SystemGetTopologyGpuSetFunc == nil {
		panic("hgmtest: Library.SystemGetTopologyGpuSetFunc not set")
	}
	return l.SystemGetTopologyGpuSetFunc(cpuNumber)
}

// SystemGetIcnLinkBwMode delegates to SystemGetIcnLinkBwModeFunc.
func (l *Library) SystemGetIcnLinkBwMode() (uint, abi.Status) {
	if l.SystemGetIcnLinkBwModeFunc == nil {
		panic("hgmtest: Library.SystemGetIcnLinkBwModeFunc not set")
	}
	return l.SystemGetIcnLinkBwModeFunc()
}

// SystemSetIcnLinkBwMode delegates to SystemSetIcnLinkBwModeFunc.
func (l *Library) SystemSetIcnLinkBwMode(mode uint) abi.Status {
	if l.SystemSetIcnLinkBwModeFunc == nil {
		panic("hgmtest: Library.SystemSetIcnLinkBwModeFunc not set")
	}
	return l.SystemSetIcnLinkBwModeFunc(mode)
}

// DeviceGetCount delegates to DeviceGetCountFunc.
func (l *Library) DeviceGetCount() (int, abi.Status) {
	if l.DeviceGetCountFunc == nil {
		panic("hgmtest: Library.DeviceGetCountFunc not set")
	}
	return l.DeviceGetCountFunc()
}

// DeviceGetHandleByIndex delegates to DeviceGetHandleByIndexFunc.
func (l *Library) DeviceGetHandleByIndex(index int) (abi.Device, abi.Status) {
	if l.DeviceGetHandleByIndexFunc == nil {
		panic("hgmtest: Library.DeviceGetHandleByIndexFunc not set")
	}
	return l.DeviceGetHandleByIndexFunc(index)
}

// DeviceGetHandleByUUID delegates to DeviceGetHandleByUUIDFunc.
func (l *Library) DeviceGetHandleByUUID(uuid string) (abi.Device, abi.Status) {
	if l.DeviceGetHandleByUUIDFunc == nil {
		panic("hgmtest: Library.DeviceGetHandleByUUIDFunc not set")
	}
	return l.DeviceGetHandleByUUIDFunc(uuid)
}

// DeviceGetHandleBySerial delegates to DeviceGetHandleBySerialFunc.
func (l *Library) DeviceGetHandleBySerial(serial string) (abi.Device, abi.Status) {
	if l.DeviceGetHandleBySerialFunc == nil {
		panic("hgmtest: Library.DeviceGetHandleBySerialFunc not set")
	}
	return l.DeviceGetHandleBySerialFunc(serial)
}

// DeviceGetHandleByPciBusID delegates to DeviceGetHandleByPciBusIDFunc.
func (l *Library) DeviceGetHandleByPciBusID(busID string) (abi.Device, abi.Status) {
	if l.DeviceGetHandleByPciBusIDFunc == nil {
		panic("hgmtest: Library.DeviceGetHandleByPciBusIDFunc not set")
	}
	return l.DeviceGetHandleByPciBusIDFunc(busID)
}

// ChassisGetCount delegates to ChassisGetCountFunc.
func (l *Library) ChassisGetCount() (uint, abi.Status) {
	if l.ChassisGetCountFunc == nil {
		panic("hgmtest: Library.ChassisGetCountFunc not set")
	}
	return l.ChassisGetCountFunc()
}

// ChassisGetHandleByIndex delegates to ChassisGetHandleByIndexFunc.
func (l *Library) ChassisGetHandleByIndex(index uint) (abi.Chassis, abi.Status) {
	if l.ChassisGetHandleByIndexFunc == nil {
		panic("hgmtest: Library.ChassisGetHandleByIndexFunc not set")
	}
	return l.ChassisGetHandleByIndexFunc(index)
}
