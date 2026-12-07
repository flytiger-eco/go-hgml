/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest

import "github.com/flytiger-eco/go-hgml/abi"

// Chassis is a function-field test double for abi.Chassis (a chassis
// unit). Each FooFunc field supplies the implementation of method Foo; a nil
// field panics with a message naming the field. The zero value is ready to
// use: every method panics until its field is set.
type Chassis struct {
	HandleFunc          func() abi.ChassisHandle
	GetUnitInfoFunc     func() (abi.UnitInfo, abi.Status)
	GetLedStateFunc     func() (abi.LedState, abi.Status)
	SetLedStateFunc     func(abi.LedColor) abi.Status
	GetPsuInfoFunc      func() (abi.PSUInfo, abi.Status)
	GetTemperatureFunc  func(uint) (uint, abi.Status)
	GetFanSpeedInfoFunc func() (abi.UnitFanSpeeds, abi.Status)
	GetDevicesFunc      func() ([]abi.Device, abi.Status)
}

// Compile-time interface compliance check.
var _ abi.Chassis = (*Chassis)(nil)

// NewChassis returns a Chassis whose Handle returns the nonzero fake handle
// 1. All other fields are nil and panic when called.
func NewChassis() *Chassis {
	return &Chassis{HandleFunc: func() abi.ChassisHandle { return 1 }}
}

// Handle delegates to HandleFunc.
func (c *Chassis) Handle() abi.ChassisHandle {
	if c.HandleFunc == nil {
		panic("hgmtest: Chassis.HandleFunc not set")
	}
	return c.HandleFunc()
}

// GetUnitInfo delegates to GetUnitInfoFunc.
func (c *Chassis) GetUnitInfo() (abi.UnitInfo, abi.Status) {
	if c.GetUnitInfoFunc == nil {
		panic("hgmtest: Chassis.GetUnitInfoFunc not set")
	}
	return c.GetUnitInfoFunc()
}

// GetLedState delegates to GetLedStateFunc.
func (c *Chassis) GetLedState() (abi.LedState, abi.Status) {
	if c.GetLedStateFunc == nil {
		panic("hgmtest: Chassis.GetLedStateFunc not set")
	}
	return c.GetLedStateFunc()
}

// SetLedState delegates to SetLedStateFunc.
func (c *Chassis) SetLedState(color abi.LedColor) abi.Status {
	if c.SetLedStateFunc == nil {
		panic("hgmtest: Chassis.SetLedStateFunc not set")
	}
	return c.SetLedStateFunc(color)
}

// GetPsuInfo delegates to GetPsuInfoFunc.
func (c *Chassis) GetPsuInfo() (abi.PSUInfo, abi.Status) {
	if c.GetPsuInfoFunc == nil {
		panic("hgmtest: Chassis.GetPsuInfoFunc not set")
	}
	return c.GetPsuInfoFunc()
}

// GetTemperature delegates to GetTemperatureFunc.
func (c *Chassis) GetTemperature(typ uint) (uint, abi.Status) {
	if c.GetTemperatureFunc == nil {
		panic("hgmtest: Chassis.GetTemperatureFunc not set")
	}
	return c.GetTemperatureFunc(typ)
}

// GetFanSpeedInfo delegates to GetFanSpeedInfoFunc.
func (c *Chassis) GetFanSpeedInfo() (abi.UnitFanSpeeds, abi.Status) {
	if c.GetFanSpeedInfoFunc == nil {
		panic("hgmtest: Chassis.GetFanSpeedInfoFunc not set")
	}
	return c.GetFanSpeedInfoFunc()
}

// GetDevices delegates to GetDevicesFunc.
func (c *Chassis) GetDevices() ([]abi.Device, abi.Status) {
	if c.GetDevicesFunc == nil {
		panic("hgmtest: Chassis.GetDevicesFunc not set")
	}
	return c.GetDevicesFunc()
}
