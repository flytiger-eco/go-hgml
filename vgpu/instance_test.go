/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// checkWrap asserts the shared error contract: nil on OK; otherwise an error
// that matches the code via errors.Is, round-trips through StatusOf and names
// the operation.
func checkWrap(t *testing.T, op string, st abi.Status, err error) {
	t.Helper()
	if st == abi.OK {
		if err != nil {
			t.Fatalf("OK: err = %v, want nil", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("%s: err = nil, want error", st)
	}
	if !errors.Is(err, &abi.StatusError{Code: st}) {
		t.Errorf("%s: errors.Is(%v, code %d) = false", st, err, st)
	}
	if code, ok := StatusOf(err); !ok || code != st {
		t.Errorf("StatusOf(%v) = (%v,%v), want (%v,true)", err, code, ok, st)
	}
	if !strings.Contains(err.Error(), "vgpu: "+op+":") {
		t.Errorf("error %q missing operation prefix %q", err, "vgpu: "+op+":")
	}
}

// TestInstanceErrorMapping walks every Instance method through the shared
// error contract for a representative set of status codes.
func TestInstanceErrorMapping(t *testing.T) {
	calls := []struct {
		op   string
		call func(b backend, st abi.Status) error
	}{
		{"Metadata", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetMetadata = func(abi.VgpuInstanceHandle) (abi.VgpuMetadata, abi.Status) { return abi.VgpuMetadata{}, st }
			_, err := newInstance(1, b).Metadata()
			return err
		}},
		{"LicenseInfo", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetLicenseInfoV2 = func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) { return abi.VgpuLicenseInfo{}, st }
			b.vgpuInstanceGetLicenseInfo = func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) { return abi.VgpuLicenseInfo{}, st }
			_, err := newInstance(1, b).LicenseInfo()
			return err
		}},
		{"ECCMode", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetEccMode = func(abi.VgpuInstanceHandle) (uint32, abi.Status) { return 0, st }
			_, err := newInstance(1, b).ECCMode()
			return err
		}},
		{"AccountingMode", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetAccountingMode = func(abi.VgpuInstanceHandle) (uint32, abi.Status) { return 0, st }
			_, err := newInstance(1, b).AccountingMode()
			return err
		}},
		{"AccountingPIDCount", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetAccountingPids = func(abi.VgpuInstanceHandle) (uint, uint, abi.Status) { return 0, 0, st }
			_, err := newInstance(1, b).AccountingPIDCount()
			return err
		}},
		{"AccountingStats", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetAccountingStats = func(abi.VgpuInstanceHandle, uint) (abi.AccountingStats, abi.Status) { return abi.AccountingStats{}, st }
			_, err := newInstance(1, b).AccountingStats(42)
			return err
		}},
		{"ClearAccountingPIDs", func(b backend, st abi.Status) error {
			b.vgpuInstanceClearAccountingPids = func(abi.VgpuInstanceHandle) abi.Status { return st }
			return newInstance(1, b).ClearAccountingPIDs()
		}},
		{"EncoderCapacity", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetEncoderCapacity = func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 0, st }
			_, err := newInstance(1, b).EncoderCapacity()
			return err
		}},
		{"SetEncoderCapacity", func(b backend, st abi.Status) error {
			b.vgpuInstanceSetEncoderCapacity = func(abi.VgpuInstanceHandle, uint) abi.Status { return st }
			return newInstance(1, b).SetEncoderCapacity(50)
		}},
		{"EncoderStats", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetEncoderStats = func(abi.VgpuInstanceHandle) (uint, uint, uint, abi.Status) { return 0, 0, 0, st }
			_, err := newInstance(1, b).EncoderStats()
			return err
		}},
		{"EncoderSessions", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetEncoderSessions = func(abi.VgpuInstanceHandle) ([]abi.EncoderSessionInfo, abi.Status) { return nil, st }
			_, err := newInstance(1, b).EncoderSessions()
			return err
		}},
		{"FBCStats", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetFBCStats = func(abi.VgpuInstanceHandle) (abi.FBCStats, abi.Status) { return abi.FBCStats{}, st }
			_, err := newInstance(1, b).FBCStats()
			return err
		}},
		{"FBCSessions", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetFBCSessions = func(abi.VgpuInstanceHandle) ([]abi.FBCSessionInfo, abi.Status) { return nil, st }
			_, err := newInstance(1, b).FBCSessions()
			return err
		}},
		{"FBUsage", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetFbUsage = func(abi.VgpuInstanceHandle) (uint64, abi.Status) { return 0, st }
			_, err := newInstance(1, b).FBUsage()
			return err
		}},
		{"FrameRateLimit", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetFrameRateLimit = func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 0, st }
			_, err := newInstance(1, b).FrameRateLimit()
			return err
		}},
		{"GPUInstanceID", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetGpuInstanceID = func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 0, st }
			_, err := newInstance(1, b).GPUInstanceID()
			return err
		}},
		{"GPUPCIID", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetGpuPciID = func(abi.VgpuInstanceHandle) (string, abi.Status) { return "", st }
			_, err := newInstance(1, b).GPUPCIID()
			return err
		}},
		{"Licensed", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetLicenseStatus = func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 0, st }
			_, err := newInstance(1, b).Licensed()
			return err
		}},
		{"MdevUUID", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetMdevUUID = func(abi.VgpuInstanceHandle, uint) (string, abi.Status) { return "", st }
			_, err := newInstance(1, b).MdevUUID()
			return err
		}},
		{"Type", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetType = func(abi.VgpuInstanceHandle) (abi.VgpuTypeHandle, abi.Status) { return 0, st }
			_, err := newInstance(1, b).Type()
			return err
		}},
		{"UUID", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetUUID = func(abi.VgpuInstanceHandle, uint) (string, abi.Status) { return "", st }
			_, err := newInstance(1, b).UUID()
			return err
		}},
		{"VMDriverVersion", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetVMDriverVersion = func(abi.VgpuInstanceHandle, uint) (string, abi.Status) { return "", st }
			_, err := newInstance(1, b).VMDriverVersion()
			return err
		}},
		{"VMID", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetVMID = func(abi.VgpuInstanceHandle, uint) (string, uint32, abi.Status) { return "", 0, st }
			_, _, err := newInstance(1, b).VMID()
			return err
		}},
		{"PCIInfo", func(b backend, st abi.Status) error {
			b.vgpuInstanceGetPciInfo = func(abi.VgpuInstanceHandle) (abi.PciInfo, abi.Status) { return abi.PciInfo{}, st }
			_, err := newInstance(1, b).PCIInfo()
			return err
		}},
	}
	if len(calls) != 24 {
		t.Fatalf("error table covers %d methods, want 24 (25 symbols; LicenseInfo covers 2)", len(calls))
	}
	statuses := []abi.Status{abi.OK, abi.NotSupported, abi.DeviceLost, abi.FunctionNotFound, abi.Uninitialized}
	for _, c := range calls {
		for _, st := range statuses {
			t.Run(fmt.Sprintf("%s/%s", c.op, st), func(t *testing.T) {
				checkWrap(t, c.op, st, c.call(backend{}, st))
			})
		}
	}
}

// TestInstanceValues checks the success-path value mapping and the buffer
// sizes passed to the raw string queries.
func TestInstanceValues(t *testing.T) {
	t.Run("string queries hide buffer sizes", func(t *testing.T) {
		var gotUUIDSize, gotMdevSize, gotVersionSize, gotVMIDSize uint
		b := backend{
			vgpuInstanceGetUUID: func(_ abi.VgpuInstanceHandle, n uint) (string, abi.Status) {
				gotUUIDSize = n
				return "GPU-vgpu-uuid", abi.OK
			},
			vgpuInstanceGetMdevUUID: func(_ abi.VgpuInstanceHandle, n uint) (string, abi.Status) {
				gotMdevSize = n
				return "mdev-uuid", abi.OK
			},
			vgpuInstanceGetVMDriverVersion: func(_ abi.VgpuInstanceHandle, n uint) (string, abi.Status) {
				gotVersionSize = n
				return "1.2.3", abi.OK
			},
			vgpuInstanceGetVMID: func(_ abi.VgpuInstanceHandle, n uint) (string, uint32, abi.Status) {
				gotVMIDSize = n
				return "vm-42", 7, abi.OK
			},
		}
		v := newInstance(1, b)
		if got, err := v.UUID(); err != nil || got != "GPU-vgpu-uuid" {
			t.Errorf("UUID = (%q,%v)", got, err)
		}
		if got, err := v.MdevUUID(); err != nil || got != "mdev-uuid" {
			t.Errorf("MdevUUID = (%q,%v)", got, err)
		}
		if got, err := v.VMDriverVersion(); err != nil || got != "1.2.3" {
			t.Errorf("VMDriverVersion = (%q,%v)", got, err)
		}
		id, typ, err := v.VMID()
		if err != nil || id != "vm-42" || typ != 7 {
			t.Errorf("VMID = (%q,%d,%v)", id, typ, err)
		}
		if gotUUIDSize != uuidBufferSize || gotMdevSize != uuidBufferSize ||
			gotVersionSize != driverVersionBufferSize || gotVMIDSize != vmIDBufferSize {
			t.Errorf("buffer sizes = %d/%d/%d/%d, want %d/%d/%d/%d",
				gotUUIDSize, gotMdevSize, gotVersionSize, gotVMIDSize,
				uuidBufferSize, uuidBufferSize, driverVersionBufferSize, vmIDBufferSize)
		}
	})

	t.Run("scalars and structs", func(t *testing.T) {
		meta := abi.VgpuMetadata{Version: 1, GuestDriverVersion: "gd"}
		stats := abi.AccountingStats{GPUUtilization: 80, IsRunning: true}
		fbc := abi.FBCStats{SessionsCount: 2, AverageFPS: 60}
		pci := abi.PciInfo{BusID: "0000:00:07.0"}
		enc := []abi.EncoderSessionInfo{{SessionID: 9}}
		fbcs := []abi.FBCSessionInfo{{SessionID: 10}}
		b := backend{
			vgpuInstanceGetMetadata: func(abi.VgpuInstanceHandle) (abi.VgpuMetadata, abi.Status) { return meta, abi.OK },
			vgpuInstanceGetAccountingStats: func(_ abi.VgpuInstanceHandle, pid uint) (abi.AccountingStats, abi.Status) {
				if pid != 42 {
					t.Errorf("AccountingStats pid = %d, want 42", pid)
				}
				return stats, abi.OK
			},
			vgpuInstanceGetFBCStats:        func(abi.VgpuInstanceHandle) (abi.FBCStats, abi.Status) { return fbc, abi.OK },
			vgpuInstanceGetPciInfo:         func(abi.VgpuInstanceHandle) (abi.PciInfo, abi.Status) { return pci, abi.OK },
			vgpuInstanceGetEncoderSessions: func(abi.VgpuInstanceHandle) ([]abi.EncoderSessionInfo, abi.Status) { return enc, abi.OK },
			vgpuInstanceGetFBCSessions:     func(abi.VgpuInstanceHandle) ([]abi.FBCSessionInfo, abi.Status) { return fbcs, abi.OK },
			vgpuInstanceGetEncoderStats: func(abi.VgpuInstanceHandle) (uint, uint, uint, abi.Status) {
				return 3, 60, 1200, abi.OK
			},
			vgpuInstanceGetFbUsage:         func(abi.VgpuInstanceHandle) (uint64, abi.Status) { return 1 << 30, abi.OK },
			vgpuInstanceGetFrameRateLimit:  func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 60, abi.OK },
			vgpuInstanceGetGpuInstanceID:   func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 5, abi.OK },
			vgpuInstanceGetGpuPciID:        func(abi.VgpuInstanceHandle) (string, abi.Status) { return "10DE:1234", abi.OK },
			vgpuInstanceGetEncoderCapacity: func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 100, abi.OK },
			vgpuInstanceGetEccMode:         func(abi.VgpuInstanceHandle) (uint32, abi.Status) { return 1, abi.OK },
			vgpuInstanceGetAccountingMode:  func(abi.VgpuInstanceHandle) (uint32, abi.Status) { return 0, abi.OK },
			vgpuInstanceGetLicenseStatus:   func(abi.VgpuInstanceHandle) (uint, abi.Status) { return 1, abi.OK },
		}
		v := newInstance(1, b)
		if got, err := v.Metadata(); err != nil || !reflect.DeepEqual(got, meta) {
			t.Errorf("Metadata = (%+v,%v)", got, err)
		}
		if got, err := v.AccountingStats(42); err != nil || got != stats {
			t.Errorf("AccountingStats = (%+v,%v)", got, err)
		}
		if got, err := v.FBCStats(); err != nil || got != fbc {
			t.Errorf("FBCStats = (%+v,%v)", got, err)
		}
		if got, err := v.PCIInfo(); err != nil || got != pci {
			t.Errorf("PCIInfo = (%+v,%v)", got, err)
		}
		if got, err := v.EncoderSessions(); err != nil || len(got) != 1 || got[0].SessionID != 9 {
			t.Errorf("EncoderSessions = (%+v,%v)", got, err)
		}
		if got, err := v.FBCSessions(); err != nil || len(got) != 1 || got[0].SessionID != 10 {
			t.Errorf("FBCSessions = (%+v,%v)", got, err)
		}
		if got, err := v.EncoderStats(); err != nil || got != (EncoderStats{SessionCount: 3, AverageFPS: 60, AverageLatency: 1200}) {
			t.Errorf("EncoderStats = (%+v,%v)", got, err)
		}
		if got, err := v.FBUsage(); err != nil || got != 1<<30 {
			t.Errorf("FBUsage = (%d,%v)", got, err)
		}
		if got, err := v.FrameRateLimit(); err != nil || got != 60 {
			t.Errorf("FrameRateLimit = (%d,%v)", got, err)
		}
		if got, err := v.GPUInstanceID(); err != nil || got != 5 {
			t.Errorf("GPUInstanceID = (%d,%v)", got, err)
		}
		if got, err := v.GPUPCIID(); err != nil || got != "10DE:1234" {
			t.Errorf("GPUPCIID = (%q,%v)", got, err)
		}
		if got, err := v.EncoderCapacity(); err != nil || got != 100 {
			t.Errorf("EncoderCapacity = (%d,%v)", got, err)
		}
		if got, err := v.ECCMode(); err != nil || got != abi.FeatureEnabled {
			t.Errorf("ECCMode = (%v,%v)", got, err)
		}
		if got, err := v.AccountingMode(); err != nil || got != abi.FeatureDisabled {
			t.Errorf("AccountingMode = (%v,%v)", got, err)
		}
		if got, err := v.Licensed(); err != nil || !got {
			t.Errorf("Licensed = (%v,%v)", got, err)
		}
	})

	t.Run("mutators pass arguments", func(t *testing.T) {
		var gotCapacity uint
		cleared := false
		b := backend{
			vgpuInstanceSetEncoderCapacity: func(h abi.VgpuInstanceHandle, c uint) abi.Status {
				if h != 7 {
					t.Errorf("SetEncoderCapacity handle = %d, want 7", h)
				}
				gotCapacity = c
				return abi.OK
			},
			vgpuInstanceClearAccountingPids: func(h abi.VgpuInstanceHandle) abi.Status {
				if h != 7 {
					t.Errorf("ClearAccountingPIDs handle = %d, want 7", h)
				}
				cleared = true
				return abi.OK
			},
		}
		v := newInstance(7, b)
		if err := v.SetEncoderCapacity(75); err != nil || gotCapacity != 75 {
			t.Errorf("SetEncoderCapacity = %v, capacity %d", err, gotCapacity)
		}
		if err := v.ClearAccountingPIDs(); err != nil || !cleared {
			t.Errorf("ClearAccountingPIDs = %v, cleared %v", err, cleared)
		}
	})

	t.Run("Type shares handle and backend", func(t *testing.T) {
		b := backend{
			vgpuInstanceGetType: func(abi.VgpuInstanceHandle) (abi.VgpuTypeHandle, abi.Status) { return 9, abi.OK },
			vgpuTypeGetName:     func(abi.VgpuTypeHandle) (string, abi.Status) { return "GRID T4-1Q", abi.OK },
		}
		typ, err := newInstance(1, b).Type()
		if err != nil {
			t.Fatal(err)
		}
		if typ.Handle() != 9 {
			t.Errorf("Type handle = %d, want 9", typ.Handle())
		}
		if name, err := typ.Name(); err != nil || name != "GRID T4-1Q" {
			t.Errorf("Type.Name = (%q,%v), want shared backend", name, err)
		}
	})
}

// TestLicenseInfoFallback guards the modern-symbol selection: v2 is preferred
// and the legacy symbol is used only when v2 is absent.
func TestLicenseInfoFallback(t *testing.T) {
	want := abi.VgpuLicenseInfo{IsLicensed: 1, CurrentState: 2}
	t.Run("v2 present", func(t *testing.T) {
		legacyCalls := 0
		b := backend{
			vgpuInstanceGetLicenseInfoV2: func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) { return want, abi.OK },
			vgpuInstanceGetLicenseInfo: func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) {
				legacyCalls++
				return abi.VgpuLicenseInfo{}, abi.OK
			},
		}
		got, err := newInstance(1, b).LicenseInfo()
		if err != nil || got != want || legacyCalls != 0 {
			t.Errorf("LicenseInfo = (%+v,%v), legacy calls %d", got, err, legacyCalls)
		}
	})
	t.Run("v2 absent falls back", func(t *testing.T) {
		b := backend{
			vgpuInstanceGetLicenseInfoV2: func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) {
				return abi.VgpuLicenseInfo{}, abi.FunctionNotFound
			},
			vgpuInstanceGetLicenseInfo: func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) { return want, abi.OK },
		}
		got, err := newInstance(1, b).LicenseInfo()
		if err != nil || got != want {
			t.Errorf("LicenseInfo fallback = (%+v,%v)", got, err)
		}
	})
	t.Run("v2 error does not fall back", func(t *testing.T) {
		legacyCalls := 0
		b := backend{
			vgpuInstanceGetLicenseInfoV2: func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) {
				return abi.VgpuLicenseInfo{}, abi.NotSupported
			},
			vgpuInstanceGetLicenseInfo: func(abi.VgpuInstanceHandle) (abi.VgpuLicenseInfo, abi.Status) {
				legacyCalls++
				return want, abi.OK
			},
		}
		_, err := newInstance(1, b).LicenseInfo()
		if !errors.Is(err, ErrNotSupported) || legacyCalls != 0 {
			t.Errorf("LicenseInfo = %v, legacy calls %d; want NotSupported without fallback", err, legacyCalls)
		}
	})
}

// TestAccountingPIDCount guards the count-query semantics: InsufficientSize is
// the expected success path carrying the required count.
func TestAccountingPIDCount(t *testing.T) {
	tests := []struct {
		name    string
		count   uint
		ret     abi.Status
		want    int
		wantErr bool
	}{
		{"ok", 3, abi.OK, 3, false},
		{"insufficient size reports count", 17, abi.InsufficientSize, 17, false},
		{"zero", 0, abi.InsufficientSize, 0, false},
		{"error", 99, abi.NotFound, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := backend{
				vgpuInstanceGetAccountingPids: func(abi.VgpuInstanceHandle) (uint, uint, abi.Status) { return tt.count, 0, tt.ret },
			}
			got, err := newInstance(1, b).AccountingPIDCount()
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("AccountingPIDCount = (%d,%v), want (%d,err=%v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
