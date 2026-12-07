/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GetMemoryInfo returns framebuffer memory usage in bytes.
func (d *device) GetMemoryInfo() (MemoryInfo, Status) {
	var m C.hgmlMemory_t
	ret := status(C.w_hgmlDeviceGetMemoryInfo(cDevice(d.handle), &m))
	return MemoryInfo{Total: uint64(m.total), Free: uint64(m.free), Used: uint64(m.used)}, ret
}

// GetMemoryInfoV2 returns the versioned memory query, including reserved bytes.
func (d *device) GetMemoryInfoV2() (MemoryInfoV2, Status) {
	var m C.hgmlMemory_v2_t
	m.version = C.uint(C.sizeof_hgmlMemory_v2_t | (2 << 24))
	ret := status(C.w_hgmlDeviceGetMemoryInfo_v2(cDevice(d.handle), &m))
	return MemoryInfoV2{
		Total: uint64(m.total), Reserved: uint64(m.reserved),
		Free: uint64(m.free), Used: uint64(m.used),
	}, ret
}

// GetBAR1MemoryInfo returns BAR1 memory usage in bytes.
func (d *device) GetBAR1MemoryInfo() (BAR1MemoryInfo, Status) {
	var m C.hgmlBAR1Memory_t
	ret := status(C.w_hgmlDeviceGetBAR1MemoryInfo(cDevice(d.handle), &m))
	return BAR1MemoryInfo{Total: uint64(m.bar1Total), Free: uint64(m.bar1Free), Used: uint64(m.bar1Used)}, ret
}

// GetUtilizationRates returns GPU and memory utilization percentages.
func (d *device) GetUtilizationRates() (Utilization, Status) {
	var u C.hgmlUtilization_t
	ret := status(C.w_hgmlDeviceGetUtilizationRates(cDevice(d.handle), &u))
	return Utilization{GPU: uint32(u.gpu), Memory: uint32(u.memory)}, ret
}

// GetEncoderUtilization returns encoder utilization and its sampling period (us).
func (d *device) GetEncoderUtilization() (utilization, samplingPeriodUs uint, ret Status) {
	var u, s C.uint
	ret = status(C.w_hgmlDeviceGetEncoderUtilization(cDevice(d.handle), &u, &s))
	return uint(u), uint(s), ret
}

// GetDecoderUtilization returns decoder utilization and its sampling period (us).
func (d *device) GetDecoderUtilization() (utilization, samplingPeriodUs uint, ret Status) {
	var u, s C.uint
	ret = status(C.w_hgmlDeviceGetDecoderUtilization(cDevice(d.handle), &u, &s))
	return uint(u), uint(s), ret
}

// GetTemperature returns the temperature (Celsius) of the given sensor.
func (d *device) GetTemperature(sensor TemperatureSensors) (uint, Status) {
	var t C.uint
	ret := status(C.w_hgmlDeviceGetTemperature(cDevice(d.handle), C.hgmlTemperatureSensors_t(sensor), &t))
	return uint(t), ret
}

// GetTemperatureThreshold returns the temperature (Celsius) of a threshold.
func (d *device) GetTemperatureThreshold(threshold TemperatureThreshold) (uint, Status) {
	var t C.uint
	ret := status(C.w_hgmlDeviceGetTemperatureThreshold(cDevice(d.handle), C.hgmlTemperatureThresholds_t(threshold), &t))
	return uint(t), ret
}

// GetThermalSettings returns the thermal sensor readings for a sensor index
// (use 0 to query all sensors).
func (d *device) GetThermalSettings(sensorIndex uint) (ThermalSettings, Status) {
	var ts C.hgmlGpuThermalSettings_t
	ret := status(C.w_hgmlDeviceGetThermalSettings(cDevice(d.handle), C.uint(sensorIndex), &ts))
	out := ThermalSettings{}
	n := int(ts.count)
	if n > len(ts.sensor) {
		n = len(ts.sensor)
	}
	for i := 0; i < n; i++ {
		s := ts.sensor[i]
		out.Sensors = append(out.Sensors, ThermalSensor{
			Controller:     int32(s.controller),
			DefaultMinTemp: int32(s.defaultMinTemp),
			DefaultMaxTemp: int32(s.defaultMaxTemp),
			CurrentTemp:    int32(s.currentTemp),
			Target:         int32(s.target),
		})
	}
	return out, ret
}

// GetFanSpeed returns the fan speed as a percentage of full speed.
func (d *device) GetFanSpeed() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetFanSpeed(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetFanSpeedV2 returns the speed (percent) of a specific fan.
func (d *device) GetFanSpeedV2(fan uint) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetFanSpeed_v2(cDevice(d.handle), C.uint(fan), &v))
	return uint(v), ret
}

// GetNumFans returns the number of fans on the device.
func (d *device) GetNumFans() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetNumFans(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetTargetFanSpeed returns the target speed (percent) of a specific fan.
func (d *device) GetTargetFanSpeed(fan uint) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetTargetFanSpeed(cDevice(d.handle), C.uint(fan), &v))
	return uint(v), ret
}

// GetMinMaxFanSpeed returns the minimum and maximum controllable fan speeds.
func (d *device) GetMinMaxFanSpeed() (minimum, maximum uint, ret Status) {
	var lo, hi C.uint
	ret = status(C.w_hgmlDeviceGetMinMaxFanSpeed(cDevice(d.handle), &lo, &hi))
	return uint(lo), uint(hi), ret
}

// GetPerformanceState returns the current performance state.
func (d *device) GetPerformanceState() (PState, Status) {
	var v C.hgmlPstates_t
	ret := status(C.w_hgmlDeviceGetPerformanceState(cDevice(d.handle), &v))
	return PState(v), ret
}

// GetPowerUsage returns the current power draw in milliwatts.
func (d *device) GetPowerUsage() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPowerUsage(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetPowerManagementLimit returns the configured power limit in milliwatts.
func (d *device) GetPowerManagementLimit() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPowerManagementLimit(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetPowerManagementDefaultLimit returns the default power limit in milliwatts.
func (d *device) GetPowerManagementDefaultLimit() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPowerManagementDefaultLimit(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetEnforcedPowerLimit returns the effective enforced power limit in milliwatts.
func (d *device) GetEnforcedPowerLimit() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetEnforcedPowerLimit(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetPowerManagementLimitConstraints returns the allowed power-limit range (mW).
func (d *device) GetPowerManagementLimitConstraints() (minimum, maximum uint, ret Status) {
	var lo, hi C.uint
	ret = status(C.w_hgmlDeviceGetPowerManagementLimitConstraints(cDevice(d.handle), &lo, &hi))
	return uint(lo), uint(hi), ret
}

// SetPowerManagementLimit sets the power limit in milliwatts. It uses the modern
// hgmlDeviceSetPowerManagementLimit_v2 with powerScope=0 (whole device), setting
// the version word sizeof|ver<<24.
func (d *device) SetPowerManagementLimit(limit uint) Status {
	var pv C.hgmlPowerValue_v2_t
	pv.version = C.uint(C.sizeof_hgmlPowerValue_v2_t | (2 << 24))
	pv.powerScope = 0 // HGML_POWER_SCOPE_GPU: whole device
	pv.powerValueMw = C.uint(limit)
	return status(C.w_hgmlDeviceSetPowerManagementLimit_v2(cDevice(d.handle), &pv))
}

// GetTotalEnergyConsumption returns accumulated energy consumption in millijoules.
func (d *device) GetTotalEnergyConsumption() (uint64, Status) {
	var v C.ulonglong
	ret := status(C.w_hgmlDeviceGetTotalEnergyConsumption(cDevice(d.handle), &v))
	return uint64(v), ret
}

// GetClockInfo returns the current clock (MHz) of a clock domain.
func (d *device) GetClockInfo(clockType ClockType) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetClockInfo(cDevice(d.handle), C.hgmlClockType_t(clockType), &v))
	return uint(v), ret
}

// GetMaxClockInfo returns the maximum clock (MHz) of a clock domain.
func (d *device) GetMaxClockInfo(clockType ClockType) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMaxClockInfo(cDevice(d.handle), C.hgmlClockType_t(clockType), &v))
	return uint(v), ret
}

// GetApplicationsClock returns the applications clock (MHz) of a clock domain.
func (d *device) GetApplicationsClock(clockType ClockType) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetApplicationsClock(cDevice(d.handle), C.hgmlClockType_t(clockType), &v))
	return uint(v), ret
}

// GetClock returns a specific clock value (MHz) within a domain.
func (d *device) GetClock(clockType ClockType, id ClockID) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetClock(cDevice(d.handle), C.hgmlClockType_t(clockType), C.hgmlClockId_t(id), &v))
	return uint(v), ret
}

// GetMinMaxClockOfPState returns the min/max clock (MHz) of a domain at a P-state.
func (d *device) GetMinMaxClockOfPState(clockType ClockType, pstate PState) (minimum, maximum uint, ret Status) {
	var lo, hi C.uint
	ret = status(C.w_hgmlDeviceGetMinMaxClockOfPState(cDevice(d.handle), C.hgmlClockType_t(clockType), C.hgmlPstates_t(pstate), &lo, &hi))
	return uint(lo), uint(hi), ret
}

// GetCurrentClocksEventReasons returns the bitmask of current clock-event reasons.
func (d *device) GetCurrentClocksEventReasons() (uint64, Status) {
	var v C.ulonglong
	ret := status(C.w_hgmlDeviceGetCurrentClocksEventReasons(cDevice(d.handle), &v))
	return uint64(v), ret
}

// GetSupportedMemoryClocks returns the supported memory clocks (MHz).
func (d *device) GetSupportedMemoryClocks() ([]uint, Status) {
	clocks, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetSupportedMemoryClocks(cDevice(d.handle), c, nil)
		},
		func(p *C.uint, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetSupportedMemoryClocks(cDevice(d.handle), c, p)
		},
	)
	return uintSlice(clocks), ret
}

// GetSupportedGraphicsClocks returns the supported graphics clocks (MHz) for a
// given memory clock.
func (d *device) GetSupportedGraphicsClocks(memoryClockMHz uint) ([]uint, Status) {
	clocks, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetSupportedGraphicsClocks(cDevice(d.handle), C.uint(memoryClockMHz), c, nil)
		},
		func(p *C.uint, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetSupportedGraphicsClocks(cDevice(d.handle), C.uint(memoryClockMHz), c, p)
		},
	)
	return uintSlice(clocks), ret
}

// GetViolationStatus returns accumulated violation time for a performance policy.
func (d *device) GetViolationStatus(policy PerfPolicyType) (ViolationTime, Status) {
	var v C.hgmlViolationTime_t
	ret := status(C.w_hgmlDeviceGetViolationStatus(cDevice(d.handle), C.hgmlPerfPolicyType_t(policy), &v))
	return ViolationTime{ReferenceTime: uint64(v.referenceTime), ViolationTime: uint64(v.violationTime)}, ret
}
