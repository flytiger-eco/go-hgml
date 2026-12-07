/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

func TestICNLinksIncludeOnStateSuccess(t *testing.T) {
	fd := &fakeDevice{
		icnLinkStateFn: func(i uint) (abi.EnableState, abi.Status) {
			if i < 2 {
				return abi.FeatureEnabled, abi.OK
			}
			return 0, abi.NotSupported
		},
		icnLinkFn: func(uint) abi.ICNLink {
			return &fakeICNLink{upFn: func() (abi.EnableState, abi.Status) { return abi.FeatureEnabled, abi.OK }}
		},
	}
	d := newTestDevice(fd)
	links, err := d.ICNLinks()
	if err != nil || len(links) != 2 {
		t.Fatalf("ICNLinks = (%d, %v), want 2 present links", len(links), err)
	}
	if up, err := links[0].Up(); err != nil || !up {
		t.Fatalf("link.Up = (%v, %v)", up, err)
	}
}

func TestICNLinksAbortsOnUnexpectedError(t *testing.T) {
	fd := &fakeDevice{
		icnLinkStateFn: func(i uint) (abi.EnableState, abi.Status) {
			if i == 0 {
				return 0, abi.DeviceLost
			}
			return 0, abi.NotSupported
		},
	}
	d := newTestDevice(fd)
	if _, err := d.ICNLinks(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("ICNLinks error = %v, want ErrDeviceLost", err)
	}
}

func TestICNLinkBounds(t *testing.T) {
	fd := &fakeDevice{icnLinkFn: func(uint) abi.ICNLink { return &fakeICNLink{} }}
	d := newTestDevice(fd)
	if _, err := d.ICNLink(0); err != nil {
		t.Fatalf("ICNLink(0) = %v", err)
	}
	if _, err := d.ICNLink(IcnLinkMaxLinks); !errors.Is(err, &Error{Code: InvalidArgument}) {
		t.Fatalf("ICNLink(%d) = %v, want InvalidArgument", IcnLinkMaxLinks, err)
	}
}

func TestICNLinkHandleMethods(t *testing.T) {
	fl := &fakeICNLink{
		upFn:         func() (abi.EnableState, abi.Status) { return abi.FeatureEnabled, abi.OK },
		versionFn:    func() (uint, abi.Status) { return 3, abi.OK },
		supportsFn:   func(abi.IcnLinkCapability) (bool, abi.Status) { return true, abi.OK },
		errorCountFn: func(abi.IcnLinkErrorCounter) (uint64, abi.Status) { return 17, abi.OK },
		resetErrFn:   func() abi.Status { return abi.OK },
		remotePCIFn:  func() (abi.PciInfo, abi.Status) { return abi.PciInfo{BusID: "0000:04:00.0"}, abi.OK },
		remoteTypeFn: func() (abi.IcnLinkDeviceType, abi.Status) { return abi.IcnDeviceSwitch, abi.OK },
		utilFn:       func(uint) (uint64, uint64, abi.Status) { return 100, 200, abi.OK },
		utilCtrlFn: func(uint) (abi.IcnLinkUtilizationControl, abi.Status) {
			return abi.IcnLinkUtilizationControl{Units: abi.IcnUnitBytes}, abi.OK
		},
		setUtilFn:  func(uint, abi.IcnLinkUtilizationControl, bool) abi.Status { return abi.OK },
		lowPowerFn: func(uint) abi.Status { return abi.OK },
	}
	fd := &fakeDevice{icnLinkFn: func(uint) abi.ICNLink { return fl }}
	d := newTestDevice(fd)
	l, err := d.ICNLink(0)
	if err != nil {
		t.Fatalf("ICNLink = %v", err)
	}
	if up, err := l.Up(); err != nil || !up {
		t.Fatalf("Up = (%v, %v)", up, err)
	}
	if v, err := l.Version(); err != nil || v != 3 {
		t.Fatalf("Version = (%d, %v)", v, err)
	}
	if v, err := l.Supports(IcnCapP2PSupported); err != nil || !v {
		t.Fatalf("Supports = (%v, %v)", v, err)
	}
	if v, err := l.ErrorCount(IcnErrorDLReplay); err != nil || v != 17 {
		t.Fatalf("ErrorCount = (%d, %v)", v, err)
	}
	if err := l.ResetErrors(); err != nil {
		t.Fatalf("ResetErrors = %v", err)
	}
	if p, err := l.RemotePCI(); err != nil || p.BusID != "0000:04:00.0" {
		t.Fatalf("RemotePCI = (%+v, %v)", p, err)
	}
	if rt, err := l.RemoteType(); err != nil || rt != IcnDeviceSwitch {
		t.Fatalf("RemoteType = (%v, %v)", rt, err)
	}
	if rx, tx, err := l.Utilization(0); err != nil || rx != 100 || tx != 200 {
		t.Fatalf("Utilization = (%d, %d, %v)", rx, tx, err)
	}
	if c, err := l.UtilizationControl(0); err != nil || c.Units != IcnUnitBytes {
		t.Fatalf("UtilizationControl = (%+v, %v)", c, err)
	}
	if err := l.SetUtilizationControl(0, IcnLinkUtilizationControl{}, true); err != nil {
		t.Fatalf("SetUtilizationControl = %v", err)
	}
	if err := l.SetLowPowerThreshold(5); err != nil {
		t.Fatalf("SetLowPowerThreshold = %v", err)
	}
}

func TestChassisMethods(t *testing.T) {
	fc := &fakeChassis{
		unitInfoFn: func() (abi.UnitInfo, abi.Status) { return abi.UnitInfo{Name: " chassis-0", Serial: "CS1"}, abi.OK },
		ledStateFn: func() (abi.LedState, abi.Status) { return abi.LedState{Color: abi.LedGreen}, abi.OK },
		setLedFn:   func(abi.LedColor) abi.Status { return abi.OK },
		psuInfoFn:  func() (abi.PSUInfo, abi.Status) { return abi.PSUInfo{Power: 500}, abi.OK },
		tempFn:     func(uint) (uint, abi.Status) { return 40, abi.OK },
		fanSpeedsFn: func() (abi.UnitFanSpeeds, abi.Status) {
			return abi.UnitFanSpeeds{Fans: []abi.UnitFanInfo{{Speed: 1000, State: abi.FanNormal}}}, abi.OK
		},
		devicesFn: func() ([]abi.Device, abi.Status) {
			return []abi.Device{&fakeDevice{indexFn: func() (int, abi.Status) { return 0, abi.OK }}}, abi.OK
		},
	}
	fi := &fakeInterface{chassisByIndexFn: func(uint) (abi.Chassis, abi.Status) { return fc, abi.OK }}
	lib := newLibrary(fi)
	defer lib.Close()
	c, err := lib.Chassis(0)
	if err != nil {
		t.Fatalf("Chassis = %v", err)
	}
	if info, err := c.Info(); err != nil || info.Serial != "CS1" {
		t.Fatalf("Info = (%+v, %v)", info, err)
	}
	if led, err := c.LEDState(); err != nil || led.Color != LEDGreen {
		t.Fatalf("LEDState = (%+v, %v)", led, err)
	}
	if err := c.SetLEDState(LEDAmber); err != nil {
		t.Fatalf("SetLEDState = %v", err)
	}
	if psu, err := c.PSU(); err != nil || psu.Power != 500 {
		t.Fatalf("PSU = (%+v, %v)", psu, err)
	}
	if temp, err := c.Temperature(0); err != nil || temp != 40 {
		t.Fatalf("Temperature = (%d, %v)", temp, err)
	}
	if fans, err := c.FanSpeeds(); err != nil || len(fans.Fans) != 1 {
		t.Fatalf("FanSpeeds = (%+v, %v)", fans, err)
	}
	if devs, err := c.Devices(); err != nil || len(devs) != 1 {
		t.Fatalf("Devices = (%d, %v)", len(devs), err)
	}
}

func TestICNChassisErrorPropagation(t *testing.T) {
	ns := abi.NotSupported
	fl := &fakeICNLink{
		upFn:         func() (abi.EnableState, abi.Status) { return 0, ns },
		versionFn:    func() (uint, abi.Status) { return 0, ns },
		supportsFn:   func(abi.IcnLinkCapability) (bool, abi.Status) { return false, ns },
		errorCountFn: func(abi.IcnLinkErrorCounter) (uint64, abi.Status) { return 0, ns },
		resetErrFn:   func() abi.Status { return ns },
		remotePCIFn:  func() (abi.PciInfo, abi.Status) { return abi.PciInfo{}, ns },
		remoteTypeFn: func() (abi.IcnLinkDeviceType, abi.Status) { return 0, ns },
		utilFn:       func(uint) (uint64, uint64, abi.Status) { return 0, 0, ns },
		utilCtrlFn:   func(uint) (abi.IcnLinkUtilizationControl, abi.Status) { return abi.IcnLinkUtilizationControl{}, ns },
		setUtilFn:    func(uint, abi.IcnLinkUtilizationControl, bool) abi.Status { return ns },
		lowPowerFn:   func(uint) abi.Status { return ns },
	}
	fd := &fakeDevice{icnLinkFn: func(uint) abi.ICNLink { return fl }}
	d := newTestDevice(fd)
	l, err := d.ICNLink(0)
	if err != nil {
		t.Fatalf("ICNLink = %v", err)
	}
	tests := []struct {
		name string
		call func() error
	}{
		{"Up", func() error { _, err := l.Up(); return err }},
		{"Version", func() error { _, err := l.Version(); return err }},
		{"Supports", func() error { _, err := l.Supports(IcnCapValid); return err }},
		{"ErrorCount", func() error { _, err := l.ErrorCount(IcnErrorDLReplay); return err }},
		{"ResetErrors", func() error { return l.ResetErrors() }},
		{"RemotePCI", func() error { _, err := l.RemotePCI(); return err }},
		{"RemoteType", func() error { _, err := l.RemoteType(); return err }},
		{"Utilization", func() error { _, _, err := l.Utilization(0); return err }},
		{"UtilizationControl", func() error { _, err := l.UtilizationControl(0); return err }},
		{"SetUtilizationControl", func() error { return l.SetUtilizationControl(0, IcnLinkUtilizationControl{}, false) }},
		{"SetLowPowerThreshold", func() error { return l.SetLowPowerThreshold(0) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrNotSupported) {
				t.Fatalf("%s error = %v, want ErrNotSupported", tt.name, err)
			}
		})
	}
}
