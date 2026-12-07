/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// Temperature returns the reading of the given sensor in degrees Celsius
// (hgmlDeviceGetTemperature).
func (d *Device) Temperature(sensor TempSensor) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetTemperature(sensor)
	return v, wrap("Temperature", d.label, ret)
}

// TemperatureLimit returns the given temperature threshold in degrees Celsius
// (hgmlDeviceGetTemperatureThreshold).
func (d *Device) TemperatureLimit(limit TempLimit) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetTemperatureThreshold(limit)
	return v, wrap("TemperatureLimit", d.label, ret)
}

// ThermalSettings returns the thermal sensor readings for the given sensor
// index (hgmlDeviceGetThermalSettings). Pass 0 for the first sensor.
func (d *Device) ThermalSettings(sensorIndex uint) (ThermalSettings, error) {
	if err := d.check(); err != nil {
		return ThermalSettings{}, err
	}
	v, ret := d.raw.GetThermalSettings(sensorIndex)
	return v, wrap("ThermalSettings", d.label, ret)
}

// FanSpeed returns the intended fan speed as a percentage of full speed
// (hgmlDeviceGetFanSpeed).
func (d *Device) FanSpeed() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetFanSpeed()
	return v, wrap("FanSpeed", d.label, ret)
}

// FanSpeedAt returns the intended speed of the given fan as a percentage
// (hgmlDeviceGetFanSpeed_v2).
func (d *Device) FanSpeedAt(fan uint) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetFanSpeedV2(fan)
	return v, wrap("FanSpeedAt", d.label, ret)
}

// NumFans returns the number of fans on the device (hgmlDeviceGetNumFans).
func (d *Device) NumFans() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetNumFans()
	return v, wrap("NumFans", d.label, ret)
}

// TargetFanSpeed returns the target speed of the given fan as a percentage
// (hgmlDeviceGetTargetFanSpeed).
func (d *Device) TargetFanSpeed(fan uint) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetTargetFanSpeed(fan)
	return v, wrap("TargetFanSpeed", d.label, ret)
}

// MinMaxFanSpeed returns the minimum and maximum fan speeds as percentages
// (hgmlDeviceGetMinMaxFanSpeed).
func (d *Device) MinMaxFanSpeed() (minimum, maximum uint, err error) {
	if err := d.check(); err != nil {
		return 0, 0, err
	}
	minimum, maximum, ret := d.raw.GetMinMaxFanSpeed()
	return minimum, maximum, wrap("MinMaxFanSpeed", d.label, ret)
}

// PerformanceState returns the current performance state
// (hgmlDeviceGetPerformanceState).
func (d *Device) PerformanceState() (PerfState, error) {
	if err := d.check(); err != nil {
		return PerfStateUnknown, err
	}
	v, ret := d.raw.GetPerformanceState()
	return v, wrap("PerformanceState", d.label, ret)
}
