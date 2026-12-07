/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// sliceWithID returns a MIG slice double whose Info reports the given instance ID.
func sliceWithID(id uint32) *hgmtest.Slice {
	s := hgmtest.NewSlice()
	s.GetInfoFunc = func() (abi.GpuInstanceInfo, abi.Status) {
		return abi.GpuInstanceInfo{ID: id}, abi.OK
	}
	return s
}

// computeWithID returns a compute-slice double whose Info reports the given ID.
func computeWithID(id uint32) *hgmtest.ComputeSlice {
	c := hgmtest.NewComputeSlice()
	c.GetInfoFunc = func() (abi.ComputeInstanceInfo, abi.Status) {
		return abi.ComputeInstanceInfo{ID: id}, abi.OK
	}
	return c
}

// sliceIDs reads the instance ID of each slice, failing the test on any error.
func sliceIDs(t *testing.T, slices []*Slice) []uint32 {
	t.Helper()
	ids := make([]uint32, 0, len(slices))
	for _, s := range slices {
		info, err := s.Info()
		if err != nil {
			t.Fatalf("Slice.Info: %v", err)
		}
		ids = append(ids, info.ID)
	}
	return ids
}

func TestAllSlices(t *testing.T) {
	fd := hgmtest.NewDevice()
	queried := make(map[uint]bool)
	fd.GetGpuInstancesFunc = func(profile uint) ([]abi.Slice, abi.Status) {
		queried[profile] = true
		switch profile {
		case uint(Slice1):
			return []abi.Slice{sliceWithID(1)}, abi.OK
		case uint(Slice2):
			// ID 1 duplicates the Slice1 instance and must be deduplicated.
			return []abi.Slice{sliceWithID(2), sliceWithID(1)}, abi.OK
		case uint(Slice2CE):
			return []abi.Slice{sliceWithID(3)}, abi.OK
		case uint(Slice4):
			return nil, abi.NotSupported
		default:
			return nil, abi.InvalidArgument
		}
	}
	got, err := composedDevice(t, fd).AllSlices()
	if err != nil {
		t.Fatalf("AllSlices: %v", err)
	}
	if ids := sliceIDs(t, got); !reflect.DeepEqual(ids, []uint32{1, 2, 3}) {
		t.Errorf("instance IDs = %v, want [1 2 3] (deduplicated, first-seen order)", ids)
	}
	// The exact discrete profile set {0x0..0x10, 0x50..0x54} must be queried.
	want := make(map[uint]bool)
	for p := uint(0x0); p <= 0x10; p++ {
		want[p] = true
	}
	for p := uint(0x50); p <= 0x54; p++ {
		want[p] = true
	}
	if !reflect.DeepEqual(queried, want) {
		t.Errorf("queried profiles = %v, want the full discrete set %v", queried, want)
	}
}

func TestAllSlicesEmpty(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetGpuInstancesFunc = func(uint) ([]abi.Slice, abi.Status) { return nil, abi.NotSupported }
	got, err := composedDevice(t, fd).AllSlices()
	if err != nil || len(got) != 0 {
		t.Fatalf("AllSlices (no MIG) = (%v, %v), want empty", got, err)
	}
}

func TestAllSlicesHardError(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetGpuInstancesFunc = func(profile uint) ([]abi.Slice, abi.Status) {
		if profile == uint(Slice2) {
			return nil, abi.DeviceLost
		}
		return nil, abi.NotSupported
	}
	if _, err := composedDevice(t, fd).AllSlices(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("AllSlices error = %v, want ErrDeviceLost", err)
	}
}

func TestAllSlicesInfoHardError(t *testing.T) {
	bad := hgmtest.NewSlice()
	bad.GetInfoFunc = func() (abi.GpuInstanceInfo, abi.Status) { return abi.GpuInstanceInfo{}, abi.DeviceLost }
	fd := hgmtest.NewDevice()
	fd.GetGpuInstancesFunc = func(profile uint) ([]abi.Slice, abi.Status) {
		if profile == uint(Slice1) {
			return []abi.Slice{bad}, abi.OK
		}
		return nil, abi.NotSupported
	}
	if _, err := composedDevice(t, fd).AllSlices(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("AllSlices Info error = %v, want ErrDeviceLost", err)
	}
}

func TestAllSlicesAfterClose(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetGpuInstancesFunc = func(uint) ([]abi.Slice, abi.Status) { return nil, abi.NotSupported }
	lib := newLibrary(singleDeviceLibrary(fd))
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := devs[0].AllSlices(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("AllSlices after Close = %v, want ErrNotInitialized", err)
	}
}

// singleDeviceLibrary wires fd as the single device of a library double.
func singleDeviceLibrary(fd *hgmtest.Device) *hgmtest.Library {
	fl := hgmtest.NewLibrary()
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	fl.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return fd, abi.OK }
	return fl
}

// migParentFake returns a physical-device double with the given MIG mode, max
// slice count and per-index MIG device slots. Absent slots report NotFound.
func migParentFake(mode uint, modeStatus abi.Status, maxSlices uint, slots map[uint]abi.Device) *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.GetMigModeFunc = func() (uint, uint, abi.Status) { return mode, 0, modeStatus }
	fd.GetMaxMigDeviceCountFunc = func() (uint, abi.Status) { return maxSlices, abi.OK }
	fd.GetMigDeviceHandleByIndexFunc = func(i uint) (abi.Device, abi.Status) {
		if d, ok := slots[i]; ok {
			return d, abi.OK
		}
		return nil, abi.NotFound
	}
	return fd
}

// migSlot returns a MIG device double reporting the given enumeration index.
func migSlot(index int) *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.GetIndexFunc = func() (int, abi.Status) { return index, abi.OK }
	return fd
}

func TestDeviceMIGDevices(t *testing.T) {
	cases := []struct {
		name       string
		mode       uint
		modeStatus abi.Status
		max        uint
		slots      map[uint]abi.Device
		want       []int
	}{
		{"EnabledSkipsEmptySlots", uint(MIGEnabled), abi.OK, 3,
			map[uint]abi.Device{0: migSlot(10), 2: migSlot(12)}, []int{10, 12}},
		{"Disabled", uint(MIGDisabled), abi.OK, 3,
			map[uint]abi.Device{0: migSlot(10)}, nil},
		{"ModeUnsupported", 0, abi.NotSupported, 3,
			map[uint]abi.Device{0: migSlot(10)}, nil},
		{"NoSlots", uint(MIGEnabled), abi.OK, 2, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parent := migParentFake(tc.mode, tc.modeStatus, tc.max, tc.slots)
			got, err := composedDevice(t, parent).MIGDevices()
			if err != nil {
				t.Fatalf("MIGDevices: %v", err)
			}
			indices := make([]int, 0, len(got))
			for _, d := range got {
				idx, err := d.Index()
				if err != nil {
					t.Fatalf("MIG device Index: %v", err)
				}
				indices = append(indices, idx)
			}
			if !slices.Equal(indices, tc.want) {
				t.Errorf("MIG indices = %v, want %v", indices, tc.want)
			}
		})
	}
}

func TestDeviceMIGDevicesNoEnumerationWhenNotEnabled(t *testing.T) {
	for _, status := range []abi.Status{abi.OK, abi.NotSupported} {
		mode := uint(MIGDisabled)
		if status == abi.NotSupported {
			mode = 0
		}
		fd := migParentFake(mode, status, 3, nil)
		fd.GetMaxMigDeviceCountFunc = func() (uint, abi.Status) {
			t.Error("MaxSlices must not be called when MIG is disabled or unsupported")
			return 0, abi.OK
		}
		if _, err := composedDevice(t, fd).MIGDevices(); err != nil {
			t.Fatalf("MIGDevices (status %v): %v", status, err)
		}
	}
}

func TestDeviceMIGDevicesHardError(t *testing.T) {
	parent := migParentFake(uint(MIGEnabled), abi.OK, 2, map[uint]abi.Device{0: migSlot(10)})
	parent.GetMigDeviceHandleByIndexFunc = func(i uint) (abi.Device, abi.Status) {
		if i == 1 {
			return nil, abi.DeviceLost
		}
		return migSlot(10), abi.OK
	}
	if _, err := composedDevice(t, parent).MIGDevices(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("MIGDevices error = %v, want ErrDeviceLost", err)
	}
}

func TestDeviceMIGDevicesModeHardError(t *testing.T) {
	parent := migParentFake(0, abi.DeviceLost, 0, nil)
	if _, err := composedDevice(t, parent).MIGDevices(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("MIGDevices mode error = %v, want ErrDeviceLost", err)
	}
}

func TestLibraryMIGDevices(t *testing.T) {
	enabled := migParentFake(uint(MIGEnabled), abi.OK, 2,
		map[uint]abi.Device{0: migSlot(10), 1: migSlot(11)})
	disabled := migParentFake(uint(MIGDisabled), abi.OK, 2, nil)
	fl := hgmtest.NewLibrary()
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return 2, abi.OK }
	fl.DeviceGetHandleByIndexFunc = func(i int) (abi.Device, abi.Status) {
		return []abi.Device{enabled, disabled}[i], abi.OK
	}
	lib := newLibrary(fl)
	t.Cleanup(func() { _ = lib.Close() })
	got, err := lib.MIGDevices()
	if err != nil {
		t.Fatalf("Library.MIGDevices: %v", err)
	}
	indices := make([]int, 0, len(got))
	for _, d := range got {
		idx, err := d.Index()
		if err != nil {
			t.Fatal(err)
		}
		indices = append(indices, idx)
	}
	if !reflect.DeepEqual(indices, []int{10, 11}) {
		t.Errorf("MIG indices = %v, want [10 11] (across parents, disabled contributes none)", indices)
	}
}

func TestLibraryMIGDevicesError(t *testing.T) {
	bad := migParentFake(0, abi.DeviceLost, 0, nil)
	fl := hgmtest.NewLibrary()
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	fl.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return bad, abi.OK }
	lib := newLibrary(fl)
	t.Cleanup(func() { _ = lib.Close() })
	if _, err := lib.MIGDevices(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("Library.MIGDevices error = %v, want ErrDeviceLost", err)
	}
}

func TestAllComputeSlices(t *testing.T) {
	fs := hgmtest.NewSlice()
	queried := make(map[uint]bool)
	fs.GetComputeInstancesFunc = func(profile uint) ([]abi.ComputeSlice, abi.Status) {
		queried[profile] = true
		switch profile {
		case uint(ComputeSlice1):
			return []abi.ComputeSlice{computeWithID(1)}, abi.OK
		case uint(ComputeSlice2):
			return []abi.ComputeSlice{computeWithID(2), computeWithID(1)}, abi.OK
		case uint(ComputeSlice3):
			return []abi.ComputeSlice{computeWithID(3)}, abi.OK
		case uint(ComputeSlice4):
			return nil, abi.NotSupported
		default:
			return nil, abi.InvalidArgument
		}
	}
	fd := hgmtest.NewDevice()
	fd.GetGpuInstanceByIDFunc = func(uint) (abi.Slice, abi.Status) { return fs, abi.OK }
	s, err := composedDevice(t, fd).Slice(0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.AllComputeSlices()
	if err != nil {
		t.Fatalf("AllComputeSlices: %v", err)
	}
	ids := make([]uint32, 0, len(got))
	for _, c := range got {
		info, err := c.Info()
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, info.ID)
	}
	if !reflect.DeepEqual(ids, []uint32{1, 2, 3}) {
		t.Errorf("compute IDs = %v, want [1 2 3] (deduplicated)", ids)
	}
	// The full compute-profile set 0x0..ComputeSliceProfileCount-1 is queried.
	if len(queried) != int(ComputeSliceProfileCount) {
		t.Errorf("queried %d compute profiles, want %d", len(queried), ComputeSliceProfileCount)
	}
	if !queried[0x0] || !queried[uint(ComputeSliceProfileCount)-1] || queried[uint(ComputeSliceProfileCount)] {
		t.Errorf("compute profile bounds not respected: %v", queried)
	}
}

func TestAllComputeSlicesHardError(t *testing.T) {
	fs := hgmtest.NewSlice()
	fs.GetComputeInstancesFunc = func(profile uint) ([]abi.ComputeSlice, abi.Status) {
		if profile == uint(ComputeSlice2) {
			return nil, abi.DeviceLost
		}
		return nil, abi.NotSupported
	}
	fd := hgmtest.NewDevice()
	fd.GetGpuInstanceByIDFunc = func(uint) (abi.Slice, abi.Status) { return fs, abi.OK }
	s, err := composedDevice(t, fd).Slice(0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AllComputeSlices(); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("AllComputeSlices error = %v, want ErrDeviceLost", err)
	}
}

func TestMIGAggregateAfterClose(t *testing.T) {
	parent := migParentFake(uint(MIGEnabled), abi.OK, 1, map[uint]abi.Device{0: migSlot(10)})
	fs := hgmtest.NewSlice()
	fs.GetComputeInstancesFunc = func(uint) ([]abi.ComputeSlice, abi.Status) { return nil, abi.NotSupported }
	parent.GetGpuInstanceByIDFunc = func(uint) (abi.Slice, abi.Status) { return fs, abi.OK }
	lib := newLibrary(singleDeviceLibrary(parent))
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	s, err := devs[0].Slice(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := devs[0].MIGDevices(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("MIGDevices after Close = %v, want ErrNotInitialized", err)
	}
	if _, err := s.AllComputeSlices(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("AllComputeSlices after Close = %v, want ErrNotInitialized", err)
	}
}
