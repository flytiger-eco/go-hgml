/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// Clock returns the current clock frequency of the given domain in MHz
// (hgmlDeviceGetClockInfo).
func (d *Device) Clock(domain ClockDomain) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetClockInfo(domain)
	return v, wrap("Clock", d.label, ret)
}

// MaxClock returns the maximum clock frequency of the given domain in MHz
// (hgmlDeviceGetMaxClockInfo).
func (d *Device) MaxClock(domain ClockDomain) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetMaxClockInfo(domain)
	return v, wrap("MaxClock", d.label, ret)
}

// ApplicationsClock returns the applications clock frequency of the given domain
// in MHz (hgmlDeviceGetApplicationsClock).
func (d *Device) ApplicationsClock(domain ClockDomain) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetApplicationsClock(domain)
	return v, wrap("ApplicationsClock", d.label, ret)
}

// ClockAt returns a specific clock value of the given domain in MHz
// (hgmlDeviceGetClock).
func (d *Device) ClockAt(domain ClockDomain, id ClockID) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetClock(domain, id)
	return v, wrap("ClockAt", d.label, ret)
}

// MinMaxClockOfPState returns the minimum and maximum clock frequencies of the
// given domain at a performance state, in MHz (hgmlDeviceGetMinMaxClockOfPState).
func (d *Device) MinMaxClockOfPState(domain ClockDomain, pstate PerfState) (minimum, maximum uint, err error) {
	if err := d.check(); err != nil {
		return 0, 0, err
	}
	minimum, maximum, ret := d.raw.GetMinMaxClockOfPState(domain, pstate)
	return minimum, maximum, wrap("MinMaxClockOfPState", d.label, ret)
}

// ClockEventReasons returns the bitmask of current clock event (throttling)
// reasons (hgmlDeviceGetCurrentClocksEventReasons).
func (d *Device) ClockEventReasons() (uint64, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetCurrentClocksEventReasons()
	return v, wrap("ClockEventReasons", d.label, ret)
}

// SupportedMemoryClocks returns the supported memory clock frequencies in MHz
// (hgmlDeviceGetSupportedMemoryClocks).
func (d *Device) SupportedMemoryClocks() ([]uint, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetSupportedMemoryClocks()
	return v, wrap("SupportedMemoryClocks", d.label, ret)
}

// SupportedGraphicsClocks returns the supported graphics clock frequencies in
// MHz for the given memory clock (hgmlDeviceGetSupportedGraphicsClocks).
func (d *Device) SupportedGraphicsClocks(memoryClockMHz uint) ([]uint, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetSupportedGraphicsClocks(memoryClockMHz)
	return v, wrap("SupportedGraphicsClocks", d.label, ret)
}

// ViolationStatus returns the accumulated violation time for the given
// performance policy (hgmlDeviceGetViolationStatus).
func (d *Device) ViolationStatus(policy PerfPolicyType) (ViolationTime, error) {
	if err := d.check(); err != nil {
		return ViolationTime{}, err
	}
	v, ret := d.raw.GetViolationStatus(policy)
	return v, wrap("ViolationStatus", d.label, ret)
}
