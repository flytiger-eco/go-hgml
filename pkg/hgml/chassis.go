/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/host"
)

// Chassis is a handle to a chassis unit (C hgmlUnit_t). Obtain one from
// Library.Chassis. It is safe for concurrent use; after the final Library.Close
// its methods return ErrNotInitialized.
type Chassis struct {
	handle
	raw    abi.Chassis
	hostFS host.FS
}

// Info returns the chassis name, ID, serial and firmware version
// (hgmlUnitGetUnitInfo).
func (c *Chassis) Info() (ChassisInfo, error) {
	if err := c.check(); err != nil {
		return ChassisInfo{}, err
	}
	v, ret := c.raw.GetUnitInfo()
	return v, wrap("Chassis.Info", "", ret)
}

// LEDState returns the chassis identification LED state (hgmlUnitGetLedState).
func (c *Chassis) LEDState() (LEDState, error) {
	if err := c.check(); err != nil {
		return LEDState{}, err
	}
	v, ret := c.raw.GetLedState()
	return v, wrap("Chassis.LEDState", "", ret)
}

// SetLEDState sets the chassis identification LED color (hgmlUnitSetLedState).
func (c *Chassis) SetLEDState(color LEDColor) error {
	if err := c.check(); err != nil {
		return err
	}
	return wrap("Chassis.SetLEDState", "", c.raw.SetLedState(color))
}

// PSU returns the chassis power-supply information (hgmlUnitGetPsuInfo).
func (c *Chassis) PSU() (PSUInfo, error) {
	if err := c.check(); err != nil {
		return PSUInfo{}, err
	}
	v, ret := c.raw.GetPsuInfo()
	return v, wrap("Chassis.PSU", "", ret)
}

// Temperature returns a chassis temperature of the given type in degrees Celsius
// (hgmlUnitGetTemperature).
func (c *Chassis) Temperature(typ uint) (uint, error) {
	if err := c.check(); err != nil {
		return 0, err
	}
	v, ret := c.raw.GetTemperature(typ)
	return v, wrap("Chassis.Temperature", "", ret)
}

// FanSpeeds returns the chassis fan speeds and states (hgmlUnitGetFanSpeedInfo).
func (c *Chassis) FanSpeeds() (ChassisFanSpeeds, error) {
	if err := c.check(); err != nil {
		return ChassisFanSpeeds{}, err
	}
	v, ret := c.raw.GetFanSpeedInfo()
	return v, wrap("Chassis.FanSpeeds", "", ret)
}

// Devices returns the devices contained in the chassis (hgmlUnitGetDevices).
func (c *Chassis) Devices() ([]*Device, error) {
	if err := c.check(); err != nil {
		return nil, err
	}
	raws, ret := c.raw.GetDevices()
	if ret != OK {
		return nil, wrap("Chassis.Devices", "", ret)
	}
	devs := make([]*Device, 0, len(raws))
	for i, raw := range raws {
		devs = append(devs, &Device{handle: c.handle, raw: raw, label: Index(i).String(), hostFS: c.hostFS})
	}
	return devs, nil
}
