/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"fmt"

	"github.com/flytiger-eco/go-hgml/abi"
)

// ICNLinks enumerates the ICN interconnect links present on the device. It
// probes indices 0..IcnLinkMaxLinks-1 (hgmlDeviceGetIcnLinkState) and includes a
// link when its state query succeeds; NotSupported and InvalidArgument mean the
// index is absent and are skipped. Any other failure aborts enumeration.
func (d *Device) ICNLinks() ([]*ICNLink, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	var links []*ICNLink
	for i := uint(0); i < IcnLinkMaxLinks; i++ {
		_, ret := d.raw.GetIcnLinkState(i)
		switch ret {
		case OK:
			links = append(links, d.icnLink(i))
		case NotSupported, InvalidArgument:
			// Link index absent on this device.
		default:
			return nil, wrap("ICNLinks", d.label, ret)
		}
	}
	return links, nil
}

// ICNLink returns the ICN link object for the given link index
// (0..IcnLinkMaxLinks-1). It validates the index but does not probe the link; use
// ICNLinks to discover present links. Out-of-range indices return InvalidArgument.
func (d *Device) ICNLink(link uint) (*ICNLink, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	if link >= IcnLinkMaxLinks {
		return nil, wrap("ICNLink", d.label, InvalidArgument)
	}
	return d.icnLink(link), nil
}

// icnLink wraps the raw link object for a validated index.
func (d *Device) icnLink(link uint) *ICNLink {
	return &ICNLink{handle: d.handle, raw: d.raw.ICNLink(link), label: fmt.Sprintf("%s link %d", d.label, link)}
}

// ICNLink is a single ICN interconnect link on a device. Obtain one from
// Device.ICNLink or Device.ICNLinks. It is safe for concurrent use; after the
// final Library.Close its methods return ErrNotInitialized.
type ICNLink struct {
	handle
	raw   abi.ICNLink
	label string
}

// Up reports whether the link is active (hgmlDeviceGetIcnLinkState).
func (l *ICNLink) Up() (bool, error) {
	if err := l.check(); err != nil {
		return false, err
	}
	state, ret := l.raw.Up()
	return state == FeatureEnabled, wrap("ICNLink.Up", l.label, ret)
}

// Version returns the link version (hgmlDeviceGetIcnLinkVersion).
func (l *ICNLink) Version() (uint, error) {
	if err := l.check(); err != nil {
		return 0, err
	}
	v, ret := l.raw.Version()
	return v, wrap("ICNLink.Version", l.label, ret)
}

// Supports reports whether the link supports the given capability
// (hgmlDeviceGetIcnLinkCapability).
func (l *ICNLink) Supports(capability IcnLinkCapability) (bool, error) {
	if err := l.check(); err != nil {
		return false, err
	}
	v, ret := l.raw.Supports(capability)
	return v, wrap("ICNLink.Supports", l.label, ret)
}

// ErrorCount returns the value of the given link error counter
// (hgmlDeviceGetIcnLinkErrorCounter).
func (l *ICNLink) ErrorCount(counter IcnLinkErrorCounter) (uint64, error) {
	if err := l.check(); err != nil {
		return 0, err
	}
	v, ret := l.raw.ErrorCount(counter)
	return v, wrap("ICNLink.ErrorCount", l.label, ret)
}

// ResetErrors resets all error counters on the link
// (hgmlDeviceResetIcnLinkErrorCounters).
func (l *ICNLink) ResetErrors() error {
	if err := l.check(); err != nil {
		return err
	}
	return wrap("ICNLink.ResetErrors", l.label, l.raw.ResetErrors())
}

// RemotePCI returns the PCI info of the device at the remote end of the link
// (hgmlDeviceGetIcnLinkRemotePciInfo_v2).
func (l *ICNLink) RemotePCI() (PCIInfo, error) {
	if err := l.check(); err != nil {
		return PCIInfo{}, err
	}
	v, ret := l.raw.RemotePCI()
	return v, wrap("ICNLink.RemotePCI", l.label, ret)
}

// RemoteType returns the device type at the remote end of the link
// (hgmlDeviceGetIcnLinkRemoteDeviceType).
func (l *ICNLink) RemoteType() (IcnLinkDeviceType, error) {
	if err := l.check(); err != nil {
		return IcnDeviceUnknown, err
	}
	v, ret := l.raw.RemoteType()
	return v, wrap("ICNLink.RemoteType", l.label, ret)
}

// Utilization returns the RX and TX utilization counters for the given counter
// index (hgmlDeviceGetIcnLinkUtilizationCounter).
func (l *ICNLink) Utilization(counter uint) (rx, tx uint64, err error) {
	if err := l.check(); err != nil {
		return 0, 0, err
	}
	rx, tx, ret := l.raw.Utilization(counter)
	return rx, tx, wrap("ICNLink.Utilization", l.label, ret)
}

// UtilizationControl returns the configuration of the given utilization counter
// (hgmlDeviceGetIcnLinkUtilizationControl).
func (l *ICNLink) UtilizationControl(counter uint) (IcnLinkUtilizationControl, error) {
	if err := l.check(); err != nil {
		return IcnLinkUtilizationControl{}, err
	}
	v, ret := l.raw.UtilizationControl(counter)
	return v, wrap("ICNLink.UtilizationControl", l.label, ret)
}

// SetUtilizationControl configures the given utilization counter, optionally
// resetting it (hgmlDeviceSetIcnLinkUtilizationControl).
func (l *ICNLink) SetUtilizationControl(counter uint, control IcnLinkUtilizationControl, reset bool) error {
	if err := l.check(); err != nil {
		return err
	}
	return wrap("ICNLink.SetUtilizationControl", l.label, l.raw.SetUtilizationControl(counter, control, reset))
}

// SetLowPowerThreshold sets the device's ICN link low-power threshold
// (hgmlDeviceSetIcnLinkDeviceLowPowerThreshold).
func (l *ICNLink) SetLowPowerThreshold(threshold uint) error {
	if err := l.check(); err != nil {
		return err
	}
	return wrap("ICNLink.SetLowPowerThreshold", l.label, l.raw.SetLowPowerThreshold(threshold))
}
