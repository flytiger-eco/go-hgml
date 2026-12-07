/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"slices"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// icnLinkFake returns a link double with the given state and deterministic
// detail values: version 3, P2P supported, remote switch at 00000002:04:00.0.
func icnLinkFake(active bool) *hgmtest.ICNLink {
	l := hgmtest.NewICNLink()
	state := abi.FeatureDisabled
	if active {
		state = abi.FeatureEnabled
	}
	l.UpFunc = func() (abi.EnableState, abi.Status) { return state, abi.OK }
	l.VersionFunc = func() (uint, abi.Status) { return 3, abi.OK }
	l.SupportsFunc = func(abi.IcnLinkCapability) (bool, abi.Status) { return true, abi.OK }
	l.RemoteTypeFunc = func() (abi.IcnLinkDeviceType, abi.Status) { return abi.IcnDeviceSwitch, abi.OK }
	l.RemotePCIFunc = func() (abi.PciInfo, abi.Status) {
		return abi.PciInfo{BusID: "00000002:04:00.0"}, abi.OK
	}
	return l
}

// icnDeviceFake returns a device double with an active link 0, an inactive
// link 2 and no other links.
func icnDeviceFake() *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.ICNLinkFunc = func(i uint) abi.ICNLink {
		switch i {
		case 0:
			return icnLinkFake(true)
		case 2:
			return icnLinkFake(false)
		default:
			l := hgmtest.NewICNLink()
			l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.NotSupported }
			return l
		}
	}
	return fd
}

func TestICNSummarySuccess(t *testing.T) {
	s, err := composedDevice(t, icnDeviceFake()).ICNSummary()
	if err != nil {
		t.Fatalf("ICNSummary: %v", err)
	}
	if s.TotalLinks != 2 || s.ActiveLinks != 1 {
		t.Errorf("counts = (%d, %d), want (2, 1)", s.TotalLinks, s.ActiveLinks)
	}
	want := []ICNLinkInfo{
		{Link: 0, Active: true, Version: 3, P2PSupported: true, RemoteDeviceType: IcnDeviceSwitch, RemoteBusID: "00000002:04:00.0"},
		{Link: 2, Active: false, Version: 3, P2PSupported: true, RemoteDeviceType: IcnDeviceSwitch, RemoteBusID: "00000002:04:00.0"},
	}
	if !slices.Equal(s.Links, want) {
		t.Errorf("Links = %+v, want %+v", s.Links, want)
	}
}

func TestICNSummaryNoLinks(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.ICNLinkFunc = func(uint) abi.ICNLink {
		l := hgmtest.NewICNLink()
		l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.NotSupported }
		return l
	}
	s, err := composedDevice(t, fd).ICNSummary()
	if err != nil {
		t.Fatalf("ICNSummary: %v", err)
	}
	if s.TotalLinks != 0 || s.ActiveLinks != 0 || len(s.Links) != 0 {
		t.Errorf("summary = %+v, want empty", s)
	}
}

func TestICNSummaryInvalidArgumentSkips(t *testing.T) {
	fd := icnDeviceFake()
	base := fd.ICNLinkFunc
	fd.ICNLinkFunc = func(i uint) abi.ICNLink {
		if i == 2 {
			l := hgmtest.NewICNLink()
			l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.InvalidArgument }
			return l
		}
		return base(i)
	}
	s, err := composedDevice(t, fd).ICNSummary()
	if err != nil {
		t.Fatalf("ICNSummary: %v", err)
	}
	if s.TotalLinks != 1 || s.ActiveLinks != 1 || s.Links[0].Link != 0 {
		t.Errorf("summary = %+v, want only link 0", s)
	}
}

func TestICNSummaryDetailsBestEffort(t *testing.T) {
	fd := icnDeviceFake()
	base := fd.ICNLinkFunc
	fd.ICNLinkFunc = func(i uint) abi.ICNLink {
		l := base(i)
		if i != 0 {
			return l
		}
		fake := l.(*hgmtest.ICNLink)
		fake.VersionFunc = func() (uint, abi.Status) { return 0, abi.NotSupported }
		fake.SupportsFunc = func(abi.IcnLinkCapability) (bool, abi.Status) { return false, abi.FunctionNotFound }
		fake.RemoteTypeFunc = func() (abi.IcnLinkDeviceType, abi.Status) { return 0, abi.NotSupported }
		// Per-link details degrade on any error, not just capability absence.
		fake.RemotePCIFunc = func() (abi.PciInfo, abi.Status) { return abi.PciInfo{}, abi.Unknown }
		return fake
	}
	s, err := composedDevice(t, fd).ICNSummary()
	if err != nil {
		t.Fatalf("ICNSummary: %v", err)
	}
	l0 := s.Links[0]
	if l0.Version != 0 || l0.P2PSupported || l0.RemoteDeviceType != IcnDeviceUnknown || l0.RemoteBusID != "" {
		t.Errorf("link 0 = %+v, want degraded details", l0)
	}
	if !l0.Active {
		t.Error("link 0 Active = false, want true")
	}
}

func TestICNSummaryHardError(t *testing.T) {
	fd := icnDeviceFake()
	base := fd.ICNLinkFunc
	fd.ICNLinkFunc = func(i uint) abi.ICNLink {
		if i == 1 {
			l := hgmtest.NewICNLink()
			l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.DeviceLost }
			return l
		}
		return base(i)
	}
	if _, err := composedDevice(t, fd).ICNSummary(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("ICNSummary error = %v, want ErrDeviceLost", err)
	}
}

func TestICNSummaryAfterClose(t *testing.T) {
	lib := composedLibrary(t, icnDeviceFake())
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := devs[0].ICNSummary(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("ICNSummary after Close = %v, want ErrNotInitialized", err)
	}
}

func TestDescribeICNLinks(t *testing.T) {
	fd := snapshotFake()
	fd.ICNLinkFunc = icnDeviceFake().ICNLinkFunc
	info, err := composedDevice(t, fd).Describe()
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if len(info.ICNLinks) != 2 || info.ICNLinks[0].Link != 0 || !info.ICNLinks[0].Active || info.ICNLinks[1].Link != 2 {
		t.Errorf("ICNLinks = %+v", info.ICNLinks)
	}
	if slices.Contains(info.Unsupported, "ICNLinks") {
		t.Errorf("Unsupported = %v, want no ICNLinks entry", info.Unsupported)
	}
}

func TestDescribeICNLinksDegrades(t *testing.T) {
	fd := snapshotFake()
	fd.ICNLinkFunc = func(uint) abi.ICNLink {
		l := hgmtest.NewICNLink()
		l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.FunctionNotFound }
		return l
	}
	info, err := composedDevice(t, fd).Describe()
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if len(info.ICNLinks) != 0 || !slices.Contains(info.Unsupported, "ICNLinks") {
		t.Errorf("ICNLinks = %+v, Unsupported = %v", info.ICNLinks, info.Unsupported)
	}
}

func TestDescribeICNLinksHardError(t *testing.T) {
	fd := snapshotFake()
	fd.ICNLinkFunc = func(uint) abi.ICNLink {
		l := hgmtest.NewICNLink()
		l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.DeviceLost }
		return l
	}
	if _, err := composedDevice(t, fd).Describe(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("Describe error = %v, want ErrDeviceLost", err)
	}
}
