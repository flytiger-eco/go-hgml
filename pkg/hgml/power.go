/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// PowerUsage returns the current power draw in milliwatts
// (hgmlDeviceGetPowerUsage).
func (d *Device) PowerUsage() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetPowerUsage()
	return v, wrap("PowerUsage", d.label, ret)
}

// PowerLimit returns the configured power management limit in milliwatts
// (hgmlDeviceGetPowerManagementLimit).
func (d *Device) PowerLimit() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetPowerManagementLimit()
	return v, wrap("PowerLimit", d.label, ret)
}

// DefaultPowerLimit returns the default power management limit in milliwatts
// (hgmlDeviceGetPowerManagementDefaultLimit).
func (d *Device) DefaultPowerLimit() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetPowerManagementDefaultLimit()
	return v, wrap("DefaultPowerLimit", d.label, ret)
}

// EnforcedPowerLimit returns the enforced power limit in milliwatts, accounting
// for all limiting factors (hgmlDeviceGetEnforcedPowerLimit).
func (d *Device) EnforcedPowerLimit() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetEnforcedPowerLimit()
	return v, wrap("EnforcedPowerLimit", d.label, ret)
}

// PowerLimitConstraints returns the minimum and maximum configurable power
// limits in milliwatts (hgmlDeviceGetPowerManagementLimitConstraints).
func (d *Device) PowerLimitConstraints() (minimum, maximum uint, err error) {
	if err := d.check(); err != nil {
		return 0, 0, err
	}
	minimum, maximum, ret := d.raw.GetPowerManagementLimitConstraints()
	return minimum, maximum, wrap("PowerLimitConstraints", d.label, ret)
}

// SetPowerLimit sets the power management limit in milliwatts
// (hgmlDeviceSetPowerManagementLimit).
func (d *Device) SetPowerLimit(limit uint) error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("SetPowerLimit", d.label, d.raw.SetPowerManagementLimit(limit))
}

// EnergyConsumption returns the total energy consumed in millijoules since the
// driver was loaded (hgmlDeviceGetTotalEnergyConsumption).
func (d *Device) EnergyConsumption() (uint64, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetTotalEnergyConsumption()
	return v, wrap("EnergyConsumption", d.label, ret)
}
