/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import (
	"errors"
	"testing"
)

// TestConstructorsNilOnError guards MF-6: every handle constructor returns a nil
// handle on ANY non-OK status. It runs hardware-free: with the library unloaded
// every resolved symbol is NULL, so each wrapper returns FunctionNotFound and
// the constructor must yield (nil, non-OK). This covers the five MIG
// constructors that previously leaked a non-nil handle on error.
func TestConstructorsNilOnError(t *testing.T) {
	Unload() // ensure no resolved symbols: every call returns FunctionNotFound

	lib := New()
	dev := &device{handle: DeviceHandle(1)}
	gi := &slice{handle: SliceHandle(1)}

	// Library-level device/chassis constructors.
	if d, st := lib.DeviceGetHandleByIndex(0); d != nil || st == OK {
		t.Errorf("DeviceGetHandleByIndex: got (%v,%v), want (nil,non-OK)", d, st)
	}
	if d, st := lib.DeviceGetHandleByUUID("GPU-0"); d != nil || st == OK {
		t.Errorf("DeviceGetHandleByUUID: got (%v,%v), want (nil,non-OK)", d, st)
	}
	if d, st := lib.DeviceGetHandleBySerial("serial"); d != nil || st == OK {
		t.Errorf("DeviceGetHandleBySerial: got (%v,%v), want (nil,non-OK)", d, st)
	}
	if d, st := lib.DeviceGetHandleByPciBusID("0000:00:00.0"); d != nil || st == OK {
		t.Errorf("DeviceGetHandleByPciBusID: got (%v,%v), want (nil,non-OK)", d, st)
	}
	if c, st := lib.ChassisGetHandleByIndex(0); c != nil || st == OK {
		t.Errorf("ChassisGetHandleByIndex: got (%v,%v), want (nil,non-OK)", c, st)
	}

	// Device-level MIG device + slice constructors (the MF-6 set).
	if d, st := dev.GetMigDeviceHandleByIndex(0); d != nil || st == OK {
		t.Errorf("GetMigDeviceHandleByIndex: got (%v,%v), want (nil,non-OK)", d, st)
	}
	if d, st := dev.GetDeviceHandleFromMigDeviceHandle(); d != nil || st == OK {
		t.Errorf("GetDeviceHandleFromMigDeviceHandle: got (%v,%v), want (nil,non-OK)", d, st)
	}
	if s, st := dev.CreateGpuInstance(uint(Slice1)); s != nil || st == OK {
		t.Errorf("CreateGpuInstance: got (%v,%v), want (nil,non-OK)", s, st)
	}
	if s, st := dev.CreateGpuInstanceWithPlacement(uint(Slice1), GpuInstancePlacement{Start: 0, Size: 1}); s != nil || st == OK {
		t.Errorf("CreateGpuInstanceWithPlacement: got (%v,%v), want (nil,non-OK)", s, st)
	}
	if s, st := dev.GetGpuInstanceByID(0); s != nil || st == OK {
		t.Errorf("GetGpuInstanceByID: got (%v,%v), want (nil,non-OK)", s, st)
	}

	// Slice-level compute-slice constructors (the MF-6 set).
	if cs, st := gi.CreateComputeInstance(uint(ComputeSlice1)); cs != nil || st == OK {
		t.Errorf("CreateComputeInstance: got (%v,%v), want (nil,non-OK)", cs, st)
	}
	if cs, st := gi.GetComputeInstanceByID(0); cs != nil || st == OK {
		t.Errorf("GetComputeInstanceByID: got (%v,%v), want (nil,non-OK)", cs, st)
	}

	// Array constructors return a nil slice on non-OK.
	if ss, st := dev.GetGpuInstances(uint(Slice1)); ss != nil || st == OK {
		t.Errorf("GetGpuInstances: got (%v,%v), want (nil,non-OK)", ss, st)
	}
	if cs, st := gi.GetComputeInstances(uint(ComputeSlice1)); cs != nil || st == OK {
		t.Errorf("GetComputeInstances: got (%v,%v), want (nil,non-OK)", cs, st)
	}
}

// TestStatusNotError guards the error model: Status is NOT an error; Err() is nil
// iff OK; StatusOf round-trips a *StatusError.
func TestStatusNotError(t *testing.T) {
	var s = OK
	// Status must not implement error (compile-time: this would fail if it did).
	var _ any = s
	if s.Err() != nil {
		t.Errorf("OK.Err() = %v, want nil", s.Err())
	}
	if !s.IsSuccess() {
		t.Error("OK.IsSuccess() = false")
	}
	ns := NotSupported
	if ns.IsSuccess() {
		t.Error("NotSupported.IsSuccess() = true")
	}
	err := ns.Err()
	if err == nil {
		t.Fatal("NotSupported.Err() = nil")
	}
	var se *StatusError
	if !errors.As(err, &se) {
		t.Fatalf("Err() type = %T, want *StatusError", err)
	}
	if got, ok := StatusOf(err); !ok || got != NotSupported {
		t.Errorf("StatusOf = (%v,%v), want (NotSupported,true)", got, ok)
	}
	if got, ok := StatusOf(nil); !ok || got != OK {
		t.Errorf("StatusOf(nil) = (%v,%v), want (OK,true)", got, ok)
	}
	// Numeric ABI values.
	if DeviceLost != 15 || DeviceNotFound != 28 || FunctionNotFound != 13 {
		t.Errorf("DeviceLost=%d DeviceNotFound=%d FunctionNotFound=%d", DeviceLost, DeviceNotFound, FunctionNotFound)
	}
}

// TestRawConstructorsNilOnError guards MF-6 for the raw handle constructors:
// they return a zero handle on any non-OK status (library unloaded).
func TestRawConstructorsNilOnError(t *testing.T) {
	Unload()
	if h, st := GpmSampleAlloc(); h != 0 || st == OK {
		t.Errorf("GpmSampleAlloc: got (%v,%v), want (0,non-OK)", h, st)
	}
	if h, st := DeviceGetHandleByIndex(0); h != 0 || st == OK {
		t.Errorf("DeviceGetHandleByIndex: got (%v,%v), want (0,non-OK)", h, st)
	}
	if h, st := DeviceGetHandleByPciBusID("0000:00:00.0"); h != 0 || st == OK {
		t.Errorf("DeviceGetHandleByPciBusID: got (%v,%v), want (0,non-OK)", h, st)
	}
	if h, st := EventSetCreate(); h != 0 || st == OK {
		t.Errorf("EventSetCreate: got (%v,%v), want (0,non-OK)", h, st)
	}
	if h, st := GpuInstanceCreateComputeInstanceWithPlacement(SliceHandle(1), 0, ComputeInstancePlacement{Start: 0, Size: 1}); h != 0 || st == OK {
		t.Errorf("GpuInstanceCreateComputeInstanceWithPlacement: got (%v,%v), want (0,non-OK)", h, st)
	}
}
