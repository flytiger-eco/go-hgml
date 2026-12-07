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

// openSpy opens a local session against fake, counting init/shutdown/unload.
type lifecycleSpy struct {
	inits     int
	shutdowns int
	unloads   int
}

func (s *lifecycleSpy) session(fake *fakeInterface) *session {
	fake.initFn = func() abi.Status { s.inits++; return abi.OK }
	fake.shutdownFn = func() abi.Status { s.shutdowns++; return abi.OK }
	return &session{unload: func() { s.unloads++ }}
}

func (s *lifecycleSpy) open(sess *session, fake *fakeInterface) (*Library, error) {
	return sess.open(func() abi.Interface { return fake }, func(b abi.Interface) abi.Status { return b.Init() })
}

func TestLifecycleRefcountAndGeneration(t *testing.T) {
	var spy lifecycleSpy
	fake := &fakeInterface{}
	sess := spy.session(fake)

	l1, err := spy.open(sess, fake)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if spy.inits != 1 || sess.refs != 1 {
		t.Fatalf("after first open: inits=%d refs=%d, want 1/1", spy.inits, sess.refs)
	}
	dev := &Device{handle: handle{sess: sess, gen: l1.gen}, raw: &fakeDevice{indexFn: func() (int, abi.Status) { return 0, abi.OK }}}

	l2, err := spy.open(sess, fake)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	if spy.inits != 1 || sess.refs != 2 {
		t.Fatalf("second open must reuse session: inits=%d refs=%d, want 1/2", spy.inits, sess.refs)
	}

	// First Close decrements but does not shut down.
	if err := l1.Close(); err != nil {
		t.Fatalf("l1.Close: %v", err)
	}
	if spy.shutdowns != 0 || sess.refs != 1 {
		t.Fatalf("after l1.Close: shutdowns=%d refs=%d, want 0/1", spy.shutdowns, sess.refs)
	}
	// Double Close is a no-op.
	if err := l1.Close(); err != nil {
		t.Fatalf("l1 double Close: %v", err)
	}
	if sess.refs != 1 {
		t.Fatalf("double Close decremented refs to %d, want 1", sess.refs)
	}
	// Handle still valid: session alive.
	if _, err := dev.Index(); err != nil {
		t.Fatalf("handle valid while session alive: %v", err)
	}
	// Closed instance rejects calls even though session is alive.
	if _, err := l1.DeviceCount(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("closed instance DeviceCount = %v, want ErrNotInitialized", err)
	}

	// Final Close shuts down and unloads.
	if err := l2.Close(); err != nil {
		t.Fatalf("l2.Close: %v", err)
	}
	if spy.shutdowns != 1 || spy.unloads != 1 || sess.refs != 0 {
		t.Fatalf("final close: shutdowns=%d unloads=%d refs=%d, want 1/1/0", spy.shutdowns, spy.unloads, sess.refs)
	}
	if _, err := dev.Index(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("use after final Close = %v, want ErrNotInitialized", err)
	}

	// Reopen bumps the generation; the old handle stays invalid.
	l3, err := spy.open(sess, fake)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if spy.inits != 2 || l3.gen == l1.gen {
		t.Fatalf("reopen: inits=%d gen=%d (old %d), want inits=2 and new gen", spy.inits, l3.gen, l1.gen)
	}
	if _, err := dev.Index(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("stale-generation handle = %v, want ErrNotInitialized", err)
	}
	if err := l3.Close(); err != nil {
		t.Fatalf("l3.Close: %v", err)
	}
}

func TestOpenInitFailure(t *testing.T) {
	var unloads int
	fake := &fakeInterface{initFn: func() abi.Status { return abi.NotSupported }}
	sess := &session{unload: func() { unloads++ }}
	l, err := sess.open(func() abi.Interface { return fake }, func(b abi.Interface) abi.Status { return b.Init() })
	if l != nil {
		t.Fatalf("open returned non-nil library on init failure")
	}
	if !errors.Is(err, ErrNotSupported) {
		t.Fatalf("open error = %v, want ErrNotSupported", err)
	}
	if sess.refs != 0 || unloads != 1 {
		t.Fatalf("init failure: refs=%d unloads=%d, want 0/1", sess.refs, unloads)
	}
}

func TestOpenRealLibraryNotFound(t *testing.T) {
	// A bogus absolute path cannot be dlopen'd even on a PPU node, so this is
	// deterministic and hardware-free. Nothing else in these tests loads libhgml.
	l, err := Open(WithLibrary("/nonexistent/go-hgml-no-such-library.so"))
	if l != nil {
		t.Fatalf("Open returned non-nil library for a bogus path")
	}
	if !errors.Is(err, ErrLibraryNotFound) {
		t.Fatalf("Open error = %v, want ErrLibraryNotFound", err)
	}
}

func TestNewLibraryUseAfterClose(t *testing.T) {
	fd := &fakeDevice{indexFn: func() (int, abi.Status) { return 7, abi.OK }}
	fi := &fakeInterface{byIndexFn: func(int) (abi.Device, abi.Status) { return fd, abi.OK }}
	lib := newLibrary(fi)
	dev, err := lib.Device(Index(0))
	if err != nil {
		t.Fatalf("Device: %v", err)
	}
	if err := lib.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := dev.Index(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("use after Close = %v, want ErrNotInitialized", err)
	}
	if _, err := lib.DeviceCount(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("library use after Close = %v, want ErrNotInitialized", err)
	}
}

func TestOptionsParsing(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Option
		wantPath string
		wantFlag InitFlags
		wantHas  bool
	}{
		{"defaults", nil, DefaultLibraryPath, 0, false},
		{"with library", []Option{WithLibrary("/opt/libhgml.so")}, "/opt/libhgml.so", 0, false},
		{"empty library ignored", []Option{WithLibrary("")}, DefaultLibraryPath, 0, false},
		{"with flags", []Option{WithInitFlags(InitNoGPUs)}, DefaultLibraryPath, InitNoGPUs, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config{path: DefaultLibraryPath}
			for _, o := range tt.opts {
				o(&cfg)
			}
			if cfg.path != tt.wantPath || cfg.flags != tt.wantFlag || cfg.hasFlags != tt.wantHas {
				t.Fatalf("config = %+v, want path=%q flags=%d has=%v", cfg, tt.wantPath, tt.wantFlag, tt.wantHas)
			}
		})
	}
}

func TestDeviceIDResolve(t *testing.T) {
	fd := &fakeDevice{}
	tests := []struct {
		name   string
		id     DeviceID
		want   string // which raw constructor was hit
		status abi.Status
	}{
		{"index", Index(2), "index", abi.OK},
		{"uuid", UUID("GPU-abc"), "uuid", abi.OK},
		{"serial", Serial("SN123"), "serial", abi.OK},
		{"pci", PCI("0000:03:00.0"), "pci", abi.OK},
		{"negative index", Index(-1), "", abi.InvalidArgument},
		{"empty uuid", UUID(""), "", abi.InvalidArgument},
		{"empty serial", Serial(""), "", abi.InvalidArgument},
		{"empty pci", PCI(""), "", abi.InvalidArgument},
		{"zero value", DeviceID{}, "", abi.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hit string
			fi := &fakeInterface{
				byIndexFn:  func(int) (abi.Device, abi.Status) { hit = "index"; return fd, tt.status },
				byUUIDFn:   func(string) (abi.Device, abi.Status) { hit = "uuid"; return fd, tt.status },
				bySerialFn: func(string) (abi.Device, abi.Status) { hit = "serial"; return fd, tt.status },
				byPCIFn:    func(string) (abi.Device, abi.Status) { hit = "pci"; return fd, tt.status },
			}
			_, ret := tt.id.resolve(fi)
			if ret != tt.status {
				t.Fatalf("resolve status = %v, want %v", ret, tt.status)
			}
			if hit != tt.want {
				t.Fatalf("resolve hit %q, want %q", hit, tt.want)
			}
		})
	}
}

func TestDeviceIDString(t *testing.T) {
	tests := []struct {
		id   DeviceID
		want string
	}{
		{Index(0), "index 0"},
		{UUID("GPU-x"), "UUID GPU-x"},
		{Serial("SN1"), "serial SN1"},
		{PCI("0000:03:00.0"), "PCI 0000:03:00.0"},
		{DeviceID{}, "invalid device ID"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.id.String(); got != tt.want {
				t.Fatalf("String = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLibraryMethodsSuccess(t *testing.T) {
	fd := &fakeDevice{}
	fi := &fakeInterface{
		deviceCountFn:    func() (int, abi.Status) { return 2, abi.OK },
		byIndexFn:        func(int) (abi.Device, abi.Status) { return fd, abi.OK },
		driverVersionFn:  func() (string, abi.Status) { return "1.2.3", abi.OK },
		versionFn:        func() (string, abi.Status) { return "13.0", abi.OK },
		hggcVersionFn:    func() (int, abi.Status) { return 1002, abi.OK },
		hicVersionFn:     func() ([]abi.HwbcEntry, abi.Status) { return []abi.HwbcEntry{{HwbcID: 1}}, abi.OK },
		icnBwModeFn:      func() (uint, abi.Status) { return 3, abi.OK },
		setIcnBwModeFn:   func(uint) abi.Status { return abi.OK },
		topologyGpuSetFn: func(uint) ([]abi.Device, abi.Status) { return []abi.Device{fd}, abi.OK },
		chassisCountFn:   func() (uint, abi.Status) { return 1, abi.OK },
		chassisByIndexFn: func(uint) (abi.Chassis, abi.Status) { return &fakeChassis{}, abi.OK },
	}
	lib := newLibrary(fi)
	defer lib.Close()

	if n, err := lib.DeviceCount(); err != nil || n != 2 {
		t.Fatalf("DeviceCount = (%d, %v), want (2, nil)", n, err)
	}
	if devs, err := lib.Devices(); err != nil || len(devs) != 2 {
		t.Fatalf("Devices = (%d, %v), want (2, nil)", len(devs), err)
	}
	if v, err := lib.DriverVersion(); err != nil || v != "1.2.3" {
		t.Fatalf("DriverVersion = (%q, %v)", v, err)
	}
	if v, err := lib.Version(); err != nil || v != "13.0" {
		t.Fatalf("Version = (%q, %v)", v, err)
	}
	if v, err := lib.HGGCDriverVersion(); err != nil || v != 1002 {
		t.Fatalf("HGGCDriverVersion = (%d, %v)", v, err)
	}
	if e, err := lib.HICFirmware(); err != nil || len(e) != 1 {
		t.Fatalf("HICFirmware = (%d, %v)", len(e), err)
	}
	if m, err := lib.ICNBandwidthMode(); err != nil || m != 3 {
		t.Fatalf("ICNBandwidthMode = (%d, %v)", m, err)
	}
	if err := lib.SetICNBandwidthMode(3); err != nil {
		t.Fatalf("SetICNBandwidthMode = %v", err)
	}
	if d, err := lib.DevicesOnCPU(0); err != nil || len(d) != 1 {
		t.Fatalf("DevicesOnCPU = (%d, %v)", len(d), err)
	}
	if n, err := lib.ChassisCount(); err != nil || n != 1 {
		t.Fatalf("ChassisCount = (%d, %v)", n, err)
	}
	if c, err := lib.Chassis(0); err != nil || c == nil {
		t.Fatalf("Chassis = (%v, %v)", c, err)
	}
}

func TestLibraryMethodsErrorPropagation(t *testing.T) {
	fi := &fakeInterface{
		deviceCountFn:    func() (int, abi.Status) { return 0, abi.NotSupported },
		byIndexFn:        func(int) (abi.Device, abi.Status) { return nil, abi.NotSupported },
		byUUIDFn:         func(string) (abi.Device, abi.Status) { return nil, abi.NotSupported },
		driverVersionFn:  func() (string, abi.Status) { return "", abi.NotSupported },
		versionFn:        func() (string, abi.Status) { return "", abi.NotSupported },
		hggcVersionFn:    func() (int, abi.Status) { return 0, abi.NotSupported },
		hicVersionFn:     func() ([]abi.HwbcEntry, abi.Status) { return nil, abi.NotSupported },
		icnBwModeFn:      func() (uint, abi.Status) { return 0, abi.NotSupported },
		setIcnBwModeFn:   func(uint) abi.Status { return abi.NotSupported },
		topologyGpuSetFn: func(uint) ([]abi.Device, abi.Status) { return nil, abi.NotSupported },
		chassisCountFn:   func() (uint, abi.Status) { return 0, abi.NotSupported },
		chassisByIndexFn: func(uint) (abi.Chassis, abi.Status) { return nil, abi.NotSupported },
	}
	lib := newLibrary(fi)
	defer lib.Close()

	tests := []struct {
		name string
		call func() error
	}{
		{"DeviceCount", func() error { _, err := lib.DeviceCount(); return err }},
		{"Devices", func() error { _, err := lib.Devices(); return err }},
		{"Device", func() error { _, err := lib.Device(Index(0)); return err }},
		{"DriverVersion", func() error { _, err := lib.DriverVersion(); return err }},
		{"Version", func() error { _, err := lib.Version(); return err }},
		{"HGGCDriverVersion", func() error { _, err := lib.HGGCDriverVersion(); return err }},
		{"HICFirmware", func() error { _, err := lib.HICFirmware(); return err }},
		{"ICNBandwidthMode", func() error { _, err := lib.ICNBandwidthMode(); return err }},
		{"SetICNBandwidthMode", func() error { return lib.SetICNBandwidthMode(0) }},
		{"DevicesOnCPU", func() error { _, err := lib.DevicesOnCPU(0); return err }},
		{"ChassisCount", func() error { _, err := lib.ChassisCount(); return err }},
		{"Chassis", func() error { _, err := lib.Chassis(0); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrNotSupported) {
				t.Fatalf("%s error = %v, want ErrNotSupported", tt.name, err)
			}
		})
	}
}
