/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// ChassisGetCount returns the number of chassis units in the system
// (hgmlUnitGetCount).
func (l *library) ChassisGetCount() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlUnitGetCount(&v))
	return uint(v), ret
}

// ChassisGetHandleByIndex returns a handle for the unit at index
// (hgmlUnitGetHandleByIndex). Nil Chassis on any non-OK status (MF-6).
func (l *library) ChassisGetHandleByIndex(index uint) (Chassis, Status) {
	var h C.hgmlUnit_t
	ret := status(C.w_hgmlUnitGetHandleByIndex(C.uint(index), &h))
	if ret != OK {
		return nil, ret
	}
	return &chassis{handle: goChassis(h)}, ret
}

// chassis is the concrete Chassis handle (C hgmlUnit_t).
type chassis struct {
	handle ChassisHandle
}

// Handle returns the opaque chassis handle.
func (u *chassis) Handle() ChassisHandle { return u.handle }

// GetUnitInfo returns the unit name, id, serial and firmware version
// (hgmlUnitGetUnitInfo).
func (u *chassis) GetUnitInfo() (UnitInfo, Status) {
	var info C.hgmlUnitInfo_t
	ret := status(C.w_hgmlUnitGetUnitInfo(cChassis(u.handle), &info))
	return UnitInfo{
		Name:            C.GoString(&info.name[0]),
		ID:              C.GoString(&info.id[0]),
		Serial:          C.GoString(&info.serial[0]),
		FirmwareVersion: C.GoString(&info.firmwareVersion[0]),
	}, ret
}

// GetLedState returns the unit identification LED state (hgmlUnitGetLedState).
func (u *chassis) GetLedState() (LedState, Status) {
	var s C.hgmlLedState_t
	ret := status(C.w_hgmlUnitGetLedState(cChassis(u.handle), &s))
	return LedState{Cause: C.GoString(&s.cause[0]), Color: LedColor(s.color)}, ret
}

// SetLedState sets the unit identification LED color (hgmlUnitSetLedState).
func (u *chassis) SetLedState(color LedColor) Status {
	return status(C.w_hgmlUnitSetLedState(cChassis(u.handle), C.hgmlLedColor_t(color)))
}

// GetPsuInfo returns the unit power-supply information (hgmlUnitGetPsuInfo).
func (u *chassis) GetPsuInfo() (PSUInfo, Status) {
	var p C.hgmlPSUInfo_t
	ret := status(C.w_hgmlUnitGetPsuInfo(cChassis(u.handle), &p))
	return PSUInfo{
		State:   C.GoString(&p.state[0]),
		Current: uint32(p.current),
		Voltage: uint32(p.voltage),
		Power:   uint32(p.power),
	}, ret
}

// GetTemperature returns a unit temperature (Celsius) of the given type
// (hgmlUnitGetTemperature).
func (u *chassis) GetTemperature(typ uint) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlUnitGetTemperature(cChassis(u.handle), C.uint(typ), &v))
	return uint(v), ret
}

// GetFanSpeedInfo returns the unit fan speeds (hgmlUnitGetFanSpeedInfo).
func (u *chassis) GetFanSpeedInfo() (UnitFanSpeeds, Status) {
	var fs C.hgmlUnitFanSpeeds_t
	ret := status(C.w_hgmlUnitGetFanSpeedInfo(cChassis(u.handle), &fs))
	out := UnitFanSpeeds{}
	n := int(fs.count)
	if n > len(fs.fans) {
		n = len(fs.fans)
	}
	for i := 0; i < n; i++ {
		out.Fans = append(out.Fans, UnitFanInfo{
			Speed: uint32(fs.fans[i].speed),
			State: FanState(fs.fans[i].state),
		})
	}
	return out, ret
}

// GetDevices returns the devices contained in the unit (hgmlUnitGetDevices).
func (u *chassis) GetDevices() ([]Device, Status) {
	handles, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlUnitGetDevices(cChassis(u.handle), c, nil) },
		func(p *C.hgmlDevice_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlUnitGetDevices(cChassis(u.handle), c, p)
		},
	)
	return devicesFromHandles(handles), ret
}
