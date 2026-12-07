/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest

import "github.com/flytiger-eco/go-hgml/abi"

// ICNLink is a function-field test double for abi.ICNLink (one ICN
// interconnect link on a device). Each FooFunc field supplies the
// implementation of method Foo; a nil field panics with a message naming the
// field. The zero value is ready to use: every method panics until its field
// is set.
type ICNLink struct {
	UpFunc                    func() (abi.EnableState, abi.Status)
	VersionFunc               func() (uint, abi.Status)
	SupportsFunc              func(abi.IcnLinkCapability) (bool, abi.Status)
	ErrorCountFunc            func(abi.IcnLinkErrorCounter) (uint64, abi.Status)
	ResetErrorsFunc           func() abi.Status
	RemotePCIFunc             func() (abi.PciInfo, abi.Status)
	RemoteTypeFunc            func() (abi.IcnLinkDeviceType, abi.Status)
	UtilizationFunc           func(uint) (uint64, uint64, abi.Status)
	UtilizationControlFunc    func(uint) (abi.IcnLinkUtilizationControl, abi.Status)
	SetUtilizationControlFunc func(uint, abi.IcnLinkUtilizationControl, bool) abi.Status
	SetLowPowerThresholdFunc  func(uint) abi.Status
}

// Compile-time interface compliance check.
var _ abi.ICNLink = (*ICNLink)(nil)

// NewICNLink returns an ICNLink with no fields set: every method panics until
// its Func field is wired. It exists for symmetry with the other doubles'
// constructors.
func NewICNLink() *ICNLink {
	return &ICNLink{}
}

// Up delegates to UpFunc.
func (l *ICNLink) Up() (abi.EnableState, abi.Status) {
	if l.UpFunc == nil {
		panic("hgmtest: ICNLink.UpFunc not set")
	}
	return l.UpFunc()
}

// Version delegates to VersionFunc.
func (l *ICNLink) Version() (uint, abi.Status) {
	if l.VersionFunc == nil {
		panic("hgmtest: ICNLink.VersionFunc not set")
	}
	return l.VersionFunc()
}

// Supports delegates to SupportsFunc.
func (l *ICNLink) Supports(capability abi.IcnLinkCapability) (bool, abi.Status) {
	if l.SupportsFunc == nil {
		panic("hgmtest: ICNLink.SupportsFunc not set")
	}
	return l.SupportsFunc(capability)
}

// ErrorCount delegates to ErrorCountFunc.
func (l *ICNLink) ErrorCount(counter abi.IcnLinkErrorCounter) (uint64, abi.Status) {
	if l.ErrorCountFunc == nil {
		panic("hgmtest: ICNLink.ErrorCountFunc not set")
	}
	return l.ErrorCountFunc(counter)
}

// ResetErrors delegates to ResetErrorsFunc.
func (l *ICNLink) ResetErrors() abi.Status {
	if l.ResetErrorsFunc == nil {
		panic("hgmtest: ICNLink.ResetErrorsFunc not set")
	}
	return l.ResetErrorsFunc()
}

// RemotePCI delegates to RemotePCIFunc.
func (l *ICNLink) RemotePCI() (abi.PciInfo, abi.Status) {
	if l.RemotePCIFunc == nil {
		panic("hgmtest: ICNLink.RemotePCIFunc not set")
	}
	return l.RemotePCIFunc()
}

// RemoteType delegates to RemoteTypeFunc.
func (l *ICNLink) RemoteType() (abi.IcnLinkDeviceType, abi.Status) {
	if l.RemoteTypeFunc == nil {
		panic("hgmtest: ICNLink.RemoteTypeFunc not set")
	}
	return l.RemoteTypeFunc()
}

// Utilization delegates to UtilizationFunc.
func (l *ICNLink) Utilization(counter uint) (rx, tx uint64, ret abi.Status) {
	if l.UtilizationFunc == nil {
		panic("hgmtest: ICNLink.UtilizationFunc not set")
	}
	return l.UtilizationFunc(counter)
}

// UtilizationControl delegates to UtilizationControlFunc.
func (l *ICNLink) UtilizationControl(counter uint) (abi.IcnLinkUtilizationControl, abi.Status) {
	if l.UtilizationControlFunc == nil {
		panic("hgmtest: ICNLink.UtilizationControlFunc not set")
	}
	return l.UtilizationControlFunc(counter)
}

// SetUtilizationControl delegates to SetUtilizationControlFunc.
func (l *ICNLink) SetUtilizationControl(counter uint, control abi.IcnLinkUtilizationControl, reset bool) abi.Status {
	if l.SetUtilizationControlFunc == nil {
		panic("hgmtest: ICNLink.SetUtilizationControlFunc not set")
	}
	return l.SetUtilizationControlFunc(counter, control, reset)
}

// SetLowPowerThreshold delegates to SetLowPowerThresholdFunc.
func (l *ICNLink) SetLowPowerThreshold(threshold uint) abi.Status {
	if l.SetLowPowerThresholdFunc == nil {
		panic("hgmtest: ICNLink.SetLowPowerThresholdFunc not set")
	}
	return l.SetLowPowerThresholdFunc(threshold)
}
