/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import (
	"fmt"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// TestTypeErrorMapping walks every Type method through the shared error
// contract.
func TestTypeErrorMapping(t *testing.T) {
	calls := []struct {
		op   string
		call func(b backend, st abi.Status) error
	}{
		{"Supports", func(b backend, st abi.Status) error {
			b.vgpuTypeGetCapabilities = func(abi.VgpuTypeHandle, uint32) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).Supports(1)
			return err
		}},
		{"Class", func(b backend, st abi.Status) error {
			b.vgpuTypeGetClass = func(abi.VgpuTypeHandle) (string, abi.Status) { return "", st }
			_, err := newType(1, b).Class()
			return err
		}},
		{"DeviceID", func(b backend, st abi.Status) error {
			b.vgpuTypeGetDeviceID = func(abi.VgpuTypeHandle) (uint64, uint64, abi.Status) { return 0, 0, st }
			_, _, err := newType(1, b).DeviceID()
			return err
		}},
		{"FrameRateLimit", func(b backend, st abi.Status) error {
			b.vgpuTypeGetFrameRateLimit = func(abi.VgpuTypeHandle) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).FrameRateLimit()
			return err
		}},
		{"FramebufferSize", func(b backend, st abi.Status) error {
			b.vgpuTypeGetFramebufferSize = func(abi.VgpuTypeHandle) (uint64, abi.Status) { return 0, st }
			_, err := newType(1, b).FramebufferSize()
			return err
		}},
		{"GPUInstanceProfileID", func(b backend, st abi.Status) error {
			b.vgpuTypeGetGpuInstanceProfileID = func(abi.VgpuTypeHandle) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).GPUInstanceProfileID()
			return err
		}},
		{"License", func(b backend, st abi.Status) error {
			b.vgpuTypeGetLicense = func(abi.VgpuTypeHandle, uint) (string, abi.Status) { return "", st }
			_, err := newType(1, b).License()
			return err
		}},
		{"MaxInstances", func(b backend, st abi.Status) error {
			b.vgpuTypeGetMaxInstances = func(abi.DeviceHandle, abi.VgpuTypeHandle) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).MaxInstances(abi.DeviceHandle(2))
			return err
		}},
		{"MaxInstancesPerVM", func(b backend, st abi.Status) error {
			b.vgpuTypeGetMaxInstancesPerVM = func(abi.VgpuTypeHandle) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).MaxInstancesPerVM()
			return err
		}},
		{"Name", func(b backend, st abi.Status) error {
			b.vgpuTypeGetName = func(abi.VgpuTypeHandle) (string, abi.Status) { return "", st }
			_, err := newType(1, b).Name()
			return err
		}},
		{"NumDisplayHeads", func(b backend, st abi.Status) error {
			b.vgpuTypeGetNumDisplayHeads = func(abi.VgpuTypeHandle) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).NumDisplayHeads()
			return err
		}},
		{"RemainingCapacity", func(b backend, st abi.Status) error {
			b.vgpuTypeGetRemainingCapacity = func(abi.VgpuTypeHandle) (uint, abi.Status) { return 0, st }
			_, err := newType(1, b).RemainingCapacity()
			return err
		}},
		{"Resolution", func(b backend, st abi.Status) error {
			b.vgpuTypeGetResolution = func(abi.VgpuTypeHandle, uint) (uint, uint, abi.Status) { return 0, 0, st }
			_, _, err := newType(1, b).Resolution(0)
			return err
		}},
		{"VGPUProfileID", func(b backend, st abi.Status) error {
			b.vgpuTypeGetVgpuProfileID = func(abi.VgpuTypeHandle) (uint32, abi.Status) { return 0, st }
			_, err := newType(1, b).VGPUProfileID()
			return err
		}},
	}
	if len(calls) != 14 {
		t.Fatalf("error table covers %d methods, want 14", len(calls))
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

// TestTypeValues checks the success-path value mapping, argument passing and
// the license buffer size.
func TestTypeValues(t *testing.T) {
	var gotLicenseSize uint
	var gotCap uint32
	var gotDevice abi.DeviceHandle
	var gotHead uint
	b := backend{
		vgpuTypeGetCapabilities: func(_ abi.VgpuTypeHandle, c uint32) (uint, abi.Status) {
			gotCap = c
			return 1, abi.OK
		},
		vgpuTypeGetClass: func(abi.VgpuTypeHandle) (string, abi.Status) { return "GRID", abi.OK },
		vgpuTypeGetDeviceID: func(abi.VgpuTypeHandle) (uint64, uint64, abi.Status) {
			return 0x10DE1234, 0x10DE5678, abi.OK
		},
		vgpuTypeGetFrameRateLimit:       func(abi.VgpuTypeHandle) (uint, abi.Status) { return 60, abi.OK },
		vgpuTypeGetFramebufferSize:      func(abi.VgpuTypeHandle) (uint64, abi.Status) { return 1 << 30, abi.OK },
		vgpuTypeGetGpuInstanceProfileID: func(abi.VgpuTypeHandle) (uint, abi.Status) { return 3, abi.OK },
		vgpuTypeGetLicense: func(_ abi.VgpuTypeHandle, n uint) (string, abi.Status) {
			gotLicenseSize = n
			return "GRID-vGPU", abi.OK
		},
		vgpuTypeGetMaxInstances: func(d abi.DeviceHandle, _ abi.VgpuTypeHandle) (uint, abi.Status) {
			gotDevice = d
			return 4, abi.OK
		},
		vgpuTypeGetMaxInstancesPerVM: func(abi.VgpuTypeHandle) (uint, abi.Status) { return 1, abi.OK },
		vgpuTypeGetName:              func(abi.VgpuTypeHandle) (string, abi.Status) { return "GRID T4-1Q", abi.OK },
		vgpuTypeGetNumDisplayHeads:   func(abi.VgpuTypeHandle) (uint, abi.Status) { return 2, abi.OK },
		vgpuTypeGetRemainingCapacity: func(abi.VgpuTypeHandle) (uint, abi.Status) { return 3, abi.OK },
		vgpuTypeGetResolution: func(_ abi.VgpuTypeHandle, head uint) (uint, uint, abi.Status) {
			gotHead = head
			return 1920, 1080, abi.OK
		},
		vgpuTypeGetVgpuProfileID: func(abi.VgpuTypeHandle) (uint32, abi.Status) { return 0x55, abi.OK },
	}
	typ := newType(1, b)
	if got, err := typ.Supports(3); err != nil || !got || gotCap != 3 {
		t.Errorf("Supports = (%v,%v), capability %d", got, err, gotCap)
	}
	if got, err := typ.Class(); err != nil || got != "GRID" {
		t.Errorf("Class = (%q,%v)", got, err)
	}
	id, sub, err := typ.DeviceID()
	if err != nil || id != 0x10DE1234 || sub != 0x10DE5678 {
		t.Errorf("DeviceID = (%#x,%#x,%v)", id, sub, err)
	}
	if got, err := typ.FrameRateLimit(); err != nil || got != 60 {
		t.Errorf("FrameRateLimit = (%d,%v)", got, err)
	}
	if got, err := typ.FramebufferSize(); err != nil || got != 1<<30 {
		t.Errorf("FramebufferSize = (%d,%v)", got, err)
	}
	if got, err := typ.GPUInstanceProfileID(); err != nil || got != 3 {
		t.Errorf("GPUInstanceProfileID = (%d,%v)", got, err)
	}
	if got, err := typ.License(); err != nil || got != "GRID-vGPU" || gotLicenseSize != licenseBufferSize {
		t.Errorf("License = (%q,%v), buffer %d", got, err, gotLicenseSize)
	}
	if got, err := typ.MaxInstances(abi.DeviceHandle(8)); err != nil || got != 4 || gotDevice != 8 {
		t.Errorf("MaxInstances = (%d,%v), device %d", got, err, gotDevice)
	}
	if got, err := typ.MaxInstancesPerVM(); err != nil || got != 1 {
		t.Errorf("MaxInstancesPerVM = (%d,%v)", got, err)
	}
	if got, err := typ.Name(); err != nil || got != "GRID T4-1Q" {
		t.Errorf("Name = (%q,%v)", got, err)
	}
	if got, err := typ.NumDisplayHeads(); err != nil || got != 2 {
		t.Errorf("NumDisplayHeads = (%d,%v)", got, err)
	}
	if got, err := typ.RemainingCapacity(); err != nil || got != 3 {
		t.Errorf("RemainingCapacity = (%d,%v)", got, err)
	}
	x, y, err := typ.Resolution(1)
	if err != nil || x != 1920 || y != 1080 || gotHead != 1 {
		t.Errorf("Resolution = (%d,%d,%v), head %d", x, y, err, gotHead)
	}
	if got, err := typ.VGPUProfileID(); err != nil || got != 0x55 {
		t.Errorf("VGPUProfileID = (%d,%v)", got, err)
	}
}
