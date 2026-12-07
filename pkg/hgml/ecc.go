/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "github.com/flytiger-eco/go-hgml/abi"

// ECCMode returns the current and pending ECC mode (hgmlDeviceGetEccMode). The
// pending mode takes effect after the next reset.
func (d *Device) ECCMode() (current, pending EnableState, err error) {
	if err := d.check(); err != nil {
		return FeatureDisabled, FeatureDisabled, err
	}
	current, pending, ret := d.raw.GetEccMode()
	return current, pending, wrap("ECCMode", d.label, ret)
}

// SetECCMode enables or disables ECC (hgmlDeviceSetEccMode). The change takes
// effect after the next reset.
func (d *Device) SetECCMode(mode EnableState) error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("SetECCMode", d.label, d.raw.SetEccMode(mode))
}

// DefaultECCMode returns the default ECC mode of the device
// (hgmlDeviceGetDefaultEccMode). It calls the raw symbol directly.
func (d *Device) DefaultECCMode() (EnableState, error) {
	if err := d.check(); err != nil {
		return FeatureDisabled, err
	}
	v, ret := abi.DeviceGetDefaultEccMode(d.raw.Handle())
	return EnableState(v), wrap("DefaultECCMode", d.label, ret)
}

// ECCErrors returns the total ECC error count for the given error kind and
// counter scope (hgmlDeviceGetTotalEccErrors).
func (d *Device) ECCErrors(kind ECCErrorKind, scope ECCScope) (uint64, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetTotalEccErrors(kind, scope)
	return v, wrap("ECCErrors", d.label, ret)
}

// ECCErrorsByLocation returns per-location ECC error counts for the given error
// kind and counter scope (hgmlDeviceGetDetailedEccErrors).
func (d *Device) ECCErrorsByLocation(kind ECCErrorKind, scope ECCScope) (ECCErrorCounts, error) {
	if err := d.check(); err != nil {
		return ECCErrorCounts{}, err
	}
	v, ret := d.raw.GetDetailedEccErrors(kind, scope)
	return v, wrap("ECCErrorsByLocation", d.label, ret)
}
