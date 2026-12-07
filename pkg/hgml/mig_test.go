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

func TestMIGModeAndSet(t *testing.T) {
	fd := &fakeDevice{
		migModeFn: func() (uint, uint, abi.Status) { return 1, 0, abi.OK },
		setMigModeFn: func(uint) (abi.Status, abi.Status) {
			return abi.ResetRequired, abi.OK
		},
		maxMigCountFn: func() (uint, abi.Status) { return 7, abi.OK },
	}
	d := newTestDevice(fd)
	cur, pend, err := d.MIGMode()
	if err != nil || cur != MIGEnabled || pend != MIGDisabled {
		t.Fatalf("MIGMode = (%v, %v, %v)", cur, pend, err)
	}
	act, err := d.SetMIGMode(MIGEnabled)
	if err != nil || act != ResetRequired {
		t.Fatalf("SetMIGMode = (%v, %v), want activation ResetRequired and nil err", act, err)
	}
	if n, err := d.MaxSlices(); err != nil || n != 7 {
		t.Fatalf("MaxSlices = (%d, %v)", n, err)
	}
}

func TestSliceLifecycle(t *testing.T) {
	fs := &fakeSlice{
		infoFn: func() (abi.GpuInstanceInfo, abi.Status) {
			return abi.GpuInstanceInfo{ID: 5, ProfileID: 1, Placement: abi.GpuInstancePlacement{Start: 0, Size: 2}}, abi.OK
		},
		destroyFn: func() abi.Status { return abi.OK },
		compProfileFn: func(uint, uint) (abi.ComputeInstanceProfileInfo, abi.Status) {
			return abi.ComputeInstanceProfileInfo{ID: 2, SliceCount: 1}, abi.OK
		},
		compRemainingFn: func(uint) (uint, abi.Status) { return 3, abi.OK },
		createCompFn: func(uint) (abi.ComputeSlice, abi.Status) {
			return &fakeComputeSlice{
				infoFn:    func() (abi.ComputeInstanceInfo, abi.Status) { return abi.ComputeInstanceInfo{ID: 9}, abi.OK },
				destroyFn: func() abi.Status { return abi.OK },
			}, abi.OK
		},
		compInstancesFn: func(uint) ([]abi.ComputeSlice, abi.Status) {
			return []abi.ComputeSlice{&fakeComputeSlice{}}, abi.OK
		},
		compByIDFn: func(uint) (abi.ComputeSlice, abi.Status) { return &fakeComputeSlice{}, abi.OK },
	}
	fd := &fakeDevice{
		createGpuInstFn:   func(uint) (abi.Slice, abi.Status) { return fs, abi.OK },
		createGpuPlaceFn:  func(uint, abi.GpuInstancePlacement) (abi.Slice, abi.Status) { return fs, abi.OK },
		gpuInstancesFn:    func(uint) ([]abi.Slice, abi.Status) { return []abi.Slice{fs}, abi.OK },
		gpuInstanceByIDFn: func(uint) (abi.Slice, abi.Status) { return fs, abi.OK },
		gpuProfileInfoFn: func(uint) (abi.GpuInstanceProfileInfo, abi.Status) {
			return abi.GpuInstanceProfileInfo{ID: 1, SliceCount: 2}, abi.OK
		},
		gpuRemainingFn: func(uint) (uint, abi.Status) { return 2, abi.OK },
	}
	d := newTestDevice(fd)

	s, err := d.CreateSlice(Slice2)
	if err != nil || s == nil {
		t.Fatalf("CreateSlice = (%v, %v)", s, err)
	}
	info, err := s.Info()
	if err != nil || info.ID != 5 || info.Placement.Size != 2 {
		t.Fatalf("Slice.Info = (%+v, %v)", info, err)
	}
	if _, err := d.CreateSliceWithPlacement(Slice2, SlicePlacement{Start: 0, Size: 2}); err != nil {
		t.Fatalf("CreateSliceWithPlacement = %v", err)
	}
	if ss, err := d.Slices(Slice2); err != nil || len(ss) != 1 {
		t.Fatalf("Slices = (%d, %v)", len(ss), err)
	}
	if _, err := d.Slice(5); err != nil {
		t.Fatalf("Slice = %v", err)
	}
	if pi, err := d.SliceProfileInfo(Slice2); err != nil || pi.SliceCount != 2 {
		t.Fatalf("SliceProfileInfo = (%+v, %v)", pi, err)
	}
	if n, err := d.SliceRemainingCapacity(Slice2); err != nil || n != 2 {
		t.Fatalf("SliceRemainingCapacity = (%d, %v)", n, err)
	}

	// Compute-slice surface on the Slice handle.
	if pi, err := s.ComputeSliceProfileInfo(ComputeSlice1, 0); err != nil || pi.ID != 2 {
		t.Fatalf("ComputeSliceProfileInfo = (%+v, %v)", pi, err)
	}
	if n, err := s.ComputeSliceRemainingCapacity(ComputeSlice1); err != nil || n != 3 {
		t.Fatalf("ComputeSliceRemainingCapacity = (%d, %v)", n, err)
	}
	cs, err := s.CreateComputeSlice(ComputeSlice1)
	if err != nil || cs == nil {
		t.Fatalf("CreateComputeSlice = (%v, %v)", cs, err)
	}
	if ci, err := cs.Info(); err != nil || ci.ID != 9 {
		t.Fatalf("ComputeSlice.Info = (%+v, %v)", ci, err)
	}
	if err := cs.Destroy(); err != nil {
		t.Fatalf("ComputeSlice.Destroy = %v", err)
	}
	if css, err := s.ComputeSlices(ComputeSlice1); err != nil || len(css) != 1 {
		t.Fatalf("ComputeSlices = (%d, %v)", len(css), err)
	}
	if _, err := s.ComputeSlice(9); err != nil {
		t.Fatalf("ComputeSlice = %v", err)
	}
	if err := s.Destroy(); err != nil {
		t.Fatalf("Slice.Destroy = %v", err)
	}
}

func TestMIGDeviceNavigation(t *testing.T) {
	child := &fakeDevice{indexFn: func() (int, abi.Status) { return 0, abi.OK }}
	parent := &fakeDevice{}
	fd := &fakeDevice{
		isMigDeviceFn:      func() (bool, abi.Status) { return true, abi.OK },
		migDeviceByIndexFn: func(uint) (abi.Device, abi.Status) { return child, abi.OK },
		parentDeviceFn:     func() (abi.Device, abi.Status) { return parent, abi.OK },
		gpuInstanceIDFn:    func() (uint, abi.Status) { return 4, abi.OK },
		computeInstIDFn:    func() (uint, abi.Status) { return 6, abi.OK },
	}
	d := newTestDevice(fd)
	if v, err := d.IsMIGDevice(); err != nil || !v {
		t.Fatalf("IsMIGDevice = (%v, %v)", v, err)
	}
	mig, err := d.MIGDevice(0)
	if err != nil || mig == nil {
		t.Fatalf("MIGDevice = (%v, %v)", mig, err)
	}
	if _, err := mig.Index(); err != nil {
		t.Fatalf("MIG device Index = %v", err)
	}
	if p, err := d.ParentDevice(); err != nil || p == nil {
		t.Fatalf("ParentDevice = (%v, %v)", p, err)
	}
	if v, err := d.SliceID(); err != nil || v != 4 {
		t.Fatalf("SliceID = (%d, %v)", v, err)
	}
	if v, err := d.ComputeSliceID(); err != nil || v != 6 {
		t.Fatalf("ComputeSliceID = (%d, %v)", v, err)
	}
}

func TestMIGErrorPropagation(t *testing.T) {
	ns := abi.NotSupported
	fd := &fakeDevice{
		migModeFn:          func() (uint, uint, abi.Status) { return 0, 0, ns },
		setMigModeFn:       func(uint) (abi.Status, abi.Status) { return ns, ns },
		maxMigCountFn:      func() (uint, abi.Status) { return 0, ns },
		createGpuInstFn:    func(uint) (abi.Slice, abi.Status) { return nil, ns },
		createGpuPlaceFn:   func(uint, abi.GpuInstancePlacement) (abi.Slice, abi.Status) { return nil, ns },
		gpuInstancesFn:     func(uint) ([]abi.Slice, abi.Status) { return nil, ns },
		gpuInstanceByIDFn:  func(uint) (abi.Slice, abi.Status) { return nil, ns },
		gpuProfileInfoFn:   func(uint) (abi.GpuInstanceProfileInfo, abi.Status) { return abi.GpuInstanceProfileInfo{}, ns },
		gpuRemainingFn:     func(uint) (uint, abi.Status) { return 0, ns },
		isMigDeviceFn:      func() (bool, abi.Status) { return false, ns },
		migDeviceByIndexFn: func(uint) (abi.Device, abi.Status) { return nil, ns },
		parentDeviceFn:     func() (abi.Device, abi.Status) { return nil, ns },
		gpuInstanceIDFn:    func() (uint, abi.Status) { return 0, ns },
		computeInstIDFn:    func() (uint, abi.Status) { return 0, ns },
	}
	d := newTestDevice(fd)
	tests := []struct {
		name string
		call func() error
	}{
		{"MIGMode", func() error { _, _, err := d.MIGMode(); return err }},
		{"SetMIGMode", func() error { _, err := d.SetMIGMode(MIGEnabled); return err }},
		{"MaxSlices", func() error { _, err := d.MaxSlices(); return err }},
		{"CreateSlice", func() error { _, err := d.CreateSlice(Slice1); return err }},
		{"CreateSliceWithPlacement", func() error { _, err := d.CreateSliceWithPlacement(Slice1, SlicePlacement{}); return err }},
		{"Slices", func() error { _, err := d.Slices(Slice1); return err }},
		{"Slice", func() error { _, err := d.Slice(0); return err }},
		{"SliceProfileInfo", func() error { _, err := d.SliceProfileInfo(Slice1); return err }},
		{"SliceRemainingCapacity", func() error { _, err := d.SliceRemainingCapacity(Slice1); return err }},
		{"IsMIGDevice", func() error { _, err := d.IsMIGDevice(); return err }},
		{"MIGDevice", func() error { _, err := d.MIGDevice(0); return err }},
		{"ParentDevice", func() error { _, err := d.ParentDevice(); return err }},
		{"SliceID", func() error { _, err := d.SliceID(); return err }},
		{"ComputeSliceID", func() error { _, err := d.ComputeSliceID(); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrNotSupported) {
				t.Fatalf("%s error = %v, want ErrNotSupported", tt.name, err)
			}
		})
	}
}

func TestSliceProfileHeaderParity(t *testing.T) {
	// The discrete profile set must match the header exactly (design v3 §3).
	tests := []struct {
		profile SliceProfile
		want    uint
	}{
		{Slice1, 0x0}, {Slice2, 0x1}, {Slice3, 0x2}, {Slice4, 0x3},
		{Slice7, 0x4}, {Slice8, 0x5}, {Slice6, 0x6}, {Slice1Rev1, 0x7},
		{Slice2Rev1, 0x8}, {Slice1Rev2, 0x9}, {Slice1GFX, 0x0A}, {Slice2GFX, 0x0B},
		{Slice4GFX, 0x0C}, {Slice1NoME, 0x0D}, {Slice2NoME, 0x0E}, {Slice1AllME, 0x0F},
		{Slice2AllME, 0x10}, {Slice2CE, 0x50}, {Slice4CE, 0x51}, {Slice8CE, 0x52},
		{Slice16CE, 0x53}, {Slice14CE, 0x54}, {SliceProfileCount, 0x55},
	}
	for _, tt := range tests {
		if uint(tt.profile) != tt.want {
			t.Errorf("profile %d = 0x%x, want 0x%x", tt.profile, uint(tt.profile), tt.want)
		}
	}
}
