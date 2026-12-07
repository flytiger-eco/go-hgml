/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// ComputeProcesses returns the processes holding a compute context on the device
// (hgmlDeviceGetComputeRunningProcesses).
func (d *Device) ComputeProcesses() ([]ProcessInfo, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetComputeRunningProcesses()
	return processInfosFromABI(v), wrap("ComputeProcesses", d.label, ret)
}

// GraphicsProcesses returns the processes holding a graphics context on the
// device (hgmlDeviceGetGraphicsRunningProcesses).
func (d *Device) GraphicsProcesses() ([]ProcessInfo, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetGraphicsRunningProcesses()
	return processInfosFromABI(v), wrap("GraphicsProcesses", d.label, ret)
}

// MPSProcesses returns the processes running under MPS on the device
// (hgmlDeviceGetMPSComputeRunningProcesses).
func (d *Device) MPSProcesses() ([]ProcessInfo, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetMPSComputeRunningProcesses()
	return processInfosFromABI(v), wrap("MPSProcesses", d.label, ret)
}

// AccountingStats returns the accounting statistics for the given PID
// (hgmlDeviceGetAccountingStats).
func (d *Device) AccountingStats(pid uint) (AccountingStats, error) {
	if err := d.check(); err != nil {
		return AccountingStats{}, err
	}
	v, ret := d.raw.GetAccountingStats(pid)
	return v, wrap("AccountingStats", d.label, ret)
}

// AccountingPids returns the PIDs with accounting records on the device
// (hgmlDeviceGetAccountingPids).
func (d *Device) AccountingPids() ([]uint, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetAccountingPids()
	return v, wrap("AccountingPids", d.label, ret)
}

// AccountingMode reports whether process accounting is enabled
// (hgmlDeviceGetAccountingMode).
func (d *Device) AccountingMode() (EnableState, error) {
	if err := d.check(); err != nil {
		return FeatureDisabled, err
	}
	v, ret := d.raw.GetAccountingMode()
	return v, wrap("AccountingMode", d.label, ret)
}

// SetAccountingMode enables or disables process accounting
// (hgmlDeviceSetAccountingMode).
func (d *Device) SetAccountingMode(mode EnableState) error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("SetAccountingMode", d.label, d.raw.SetAccountingMode(mode))
}
