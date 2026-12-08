/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest_test

import (
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// Compile-time checks that the doubles satisfy the abi mock seam from
// outside the package.
var (
	_ abi.Interface    = (*hgmtest.Library)(nil)
	_ abi.Device       = (*hgmtest.Device)(nil)
	_ abi.Slice        = (*hgmtest.Slice)(nil)
	_ abi.ComputeSlice = (*hgmtest.ComputeSlice)(nil)
	_ abi.Chassis      = (*hgmtest.Chassis)(nil)
	_ abi.ICNLink      = (*hgmtest.ICNLink)(nil)
)

// requirePanic runs call and fails t unless it panics with exactly want.
func requirePanic(t *testing.T, want string, call func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic %q, got none", want)
		}
		if got, ok := r.(string); !ok || got != want {
			t.Fatalf("panic = %v (%T), want %q", r, r, want)
		}
	}()
	call()
}

// TestEnumerationSeam exercises the doubles through the abi interfaces the
// same way the product layer consumes them via newLibrary(abi.Interface).
func TestEnumerationSeam(t *testing.T) {
	dev := hgmtest.NewDevice()
	dev.GetPowerUsageFunc = func() (uint, abi.Status) { return 42000, abi.OK }

	lib := hgmtest.NewLibrary()
	lib.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	lib.DeviceGetHandleByIndexFunc = func(index int) (abi.Device, abi.Status) {
		if index != 0 {
			return nil, abi.InvalidArgument
		}
		return dev, abi.OK
	}

	var b abi.Interface = lib
	n, st := b.DeviceGetCount()
	if n != 1 || st != abi.OK {
		t.Fatalf("DeviceGetCount() = (%d, %v), want (1, OK)", n, st)
	}
	d, st := b.DeviceGetHandleByIndex(0)
	if st != abi.OK {
		t.Fatalf("DeviceGetHandleByIndex(0) status = %v, want OK", st)
	}
	uuid, st := d.GetUUID()
	if uuid != "GPU-00000000-0000-0000-0000-000000000000" || st != abi.OK {
		t.Fatalf("GetUUID() = (%q, %v), want the documented fake UUID, OK", uuid, st)
	}
	power, st := d.GetPowerUsage()
	if power != 42000 || st != abi.OK {
		t.Fatalf("GetPowerUsage() = (%d, %v), want (42000, OK)", power, st)
	}
	if _, st := b.DeviceGetHandleByIndex(1); st != abi.InvalidArgument {
		t.Fatalf("DeviceGetHandleByIndex(1) status = %v, want Invalid argument", st)
	}
}

// TestArgumentForwarding checks that representative methods pass every
// argument to their Func field unchanged and return its results unchanged,
// covering grouped parameters, multi-value results, and struct, interface
// and slice types.
func TestArgumentForwarding(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"Library.SystemGetProcessName", func(t *testing.T) {
			var got uint
			lib := &hgmtest.Library{SystemGetProcessNameFunc: func(pid uint) (string, abi.Status) {
				got = pid
				return "proc", abi.OK
			}}
			name, st := lib.SystemGetProcessName(1234)
			if got != 1234 || name != "proc" || st != abi.OK {
				t.Fatalf("got pid=%d name=%q st=%v, want pid=1234 name=proc st=OK", got, name, st)
			}
		}},
		{"Library.DeviceGetHandleByPciBusID", func(t *testing.T) {
			dev := hgmtest.NewDevice()
			var got string
			lib := &hgmtest.Library{DeviceGetHandleByPciBusIDFunc: func(busID string) (abi.Device, abi.Status) {
				got = busID
				return dev, abi.OK
			}}
			d, st := lib.DeviceGetHandleByPciBusID("0000:01:00.0")
			if got != "0000:01:00.0" || d != dev || st != abi.OK {
				t.Fatalf("got busID=%q d=%v st=%v, want forwarded busID and device", got, d, st)
			}
		}},
		{"Device.GetClock", func(t *testing.T) {
			var gotType abi.ClockType
			var gotID abi.ClockID
			dev := &hgmtest.Device{GetClockFunc: func(clockType abi.ClockType, id abi.ClockID) (uint, abi.Status) {
				gotType, gotID = clockType, id
				return 1500, abi.OK
			}}
			mhz, st := dev.GetClock(abi.ClockType(2), abi.ClockID(3))
			if gotType != 2 || gotID != 3 || mhz != 1500 || st != abi.OK {
				t.Fatalf("got type=%d id=%d mhz=%d st=%v, want 2, 3, 1500, OK", gotType, gotID, mhz, st)
			}
		}},
		{"Device.GetMemoryErrorCounter", func(t *testing.T) {
			var gotErr abi.MemoryErrorType
			var gotCtr abi.EccCounterType
			var gotLoc abi.MemoryLocation
			dev := &hgmtest.Device{GetMemoryErrorCounterFunc: func(errorType abi.MemoryErrorType, counterType abi.EccCounterType, location abi.MemoryLocation) (uint64, abi.Status) {
				gotErr, gotCtr, gotLoc = errorType, counterType, location
				return 7, abi.OK
			}}
			n, st := dev.GetMemoryErrorCounter(abi.MemoryErrorType(1), abi.EccCounterType(2), abi.MemoryLocation(3))
			if gotErr != 1 || gotCtr != 2 || gotLoc != 3 || n != 7 || st != abi.OK {
				t.Fatalf("got (%d,%d,%d) n=%d st=%v, want (1,2,3) 7 OK", gotErr, gotCtr, gotLoc, n, st)
			}
		}},
		{"Device.GetFieldValues", func(t *testing.T) {
			var gotIDs []int
			dev := &hgmtest.Device{GetFieldValuesFunc: func(ids []int) ([]abi.FieldValue, abi.Status) {
				gotIDs = ids
				return []abi.FieldValue{{FieldID: 508}}, abi.OK
			}}
			fvs, st := dev.GetFieldValues([]int{508, 509})
			if len(gotIDs) != 2 || gotIDs[0] != 508 || gotIDs[1] != 509 || len(fvs) != 1 || st != abi.OK {
				t.Fatalf("got ids=%v fvs=%v st=%v, want forwarded ids [508 509]", gotIDs, fvs, st)
			}
		}},
		{"Device.GetFieldValuesForScope", func(t *testing.T) {
			var gotIDs []int
			var gotScope uint32
			dev := &hgmtest.Device{GetFieldValuesForScopeFunc: func(ids []int, scope uint32) ([]abi.FieldValue, abi.Status) {
				gotIDs, gotScope = ids, scope
				return []abi.FieldValue{{FieldID: 508, ScopeID: scope}}, abi.OK
			}}
			fvs, st := dev.GetFieldValuesForScope([]int{508}, 7)
			if len(gotIDs) != 1 || gotIDs[0] != 508 || gotScope != 7 || len(fvs) != 1 || st != abi.OK {
				t.Fatalf("got ids=%v scope=%d st=%v, want forwarded ids [508] and scope 7", gotIDs, gotScope, st)
			}
		}},
		{"Device.SetIcnLinkUtilizationControl", func(t *testing.T) {
			want := abi.IcnLinkUtilizationControl{Units: 1, PktFilter: 0xFF}
			var gotLink, gotCtr uint
			var gotCtl abi.IcnLinkUtilizationControl
			var gotReset bool
			dev := &hgmtest.Device{SetIcnLinkUtilizationControlFunc: func(link, counter uint, control abi.IcnLinkUtilizationControl, reset bool) abi.Status {
				gotLink, gotCtr, gotCtl, gotReset = link, counter, control, reset
				return abi.OK
			}}
			if st := dev.SetIcnLinkUtilizationControl(4, 5, want, true); st != abi.OK {
				t.Fatalf("status = %v, want OK", st)
			}
			if gotLink != 4 || gotCtr != 5 || gotCtl != want || !gotReset {
				t.Fatalf("got (%d,%d,%+v,%t), want (4,5,%+v,true)", gotLink, gotCtr, gotCtl, gotReset, want)
			}
		}},
		{"Device.GetIcnLinkUtilizationCounter", func(t *testing.T) {
			var gotLink, gotCtr uint
			dev := &hgmtest.Device{GetIcnLinkUtilizationCounterFunc: func(link, counter uint) (uint64, uint64, abi.Status) {
				gotLink, gotCtr = link, counter
				return 11, 22, abi.OK
			}}
			rx, tx, st := dev.GetIcnLinkUtilizationCounter(1, 2)
			if gotLink != 1 || gotCtr != 2 || rx != 11 || tx != 22 || st != abi.OK {
				t.Fatalf("got (%d,%d) rx=%d tx=%d st=%v, want (1,2) 11 22 OK", gotLink, gotCtr, rx, tx, st)
			}
		}},
		{"Device.GetDriverModel", func(t *testing.T) {
			dev := &hgmtest.Device{GetDriverModelFunc: func() (abi.DriverModel, abi.DriverModel, abi.Status) {
				return abi.DriverModel(1), abi.DriverModel(2), abi.NotSupported
			}}
			current, pending, st := dev.GetDriverModel()
			if current != 1 || pending != 2 || st != abi.NotSupported {
				t.Fatalf("got (%d,%d,%v), want (1,2,Not supported)", current, pending, st)
			}
		}},
		{"Device.SetMigMode", func(t *testing.T) {
			var got uint
			dev := &hgmtest.Device{SetMigModeFunc: func(mode uint) (abi.Status, abi.Status) {
				got = mode
				return abi.AlreadyInitialized, abi.OK
			}}
			activation, st := dev.SetMigMode(1)
			if got != 1 || activation != abi.AlreadyInitialized || st != abi.OK {
				t.Fatalf("got mode=%d activation=%v st=%v, want 1, Already initialized, OK", got, activation, st)
			}
		}},
		{"Device.CreateGpuInstanceWithPlacement", func(t *testing.T) {
			want := abi.GpuInstancePlacement{Start: 1, Size: 2}
			var gotProfile uint
			var gotPlacement abi.GpuInstancePlacement
			sli := hgmtest.NewSlice()
			dev := &hgmtest.Device{CreateGpuInstanceWithPlacementFunc: func(profileID uint, placement abi.GpuInstancePlacement) (abi.Slice, abi.Status) {
				gotProfile, gotPlacement = profileID, placement
				return sli, abi.OK
			}}
			s, st := dev.CreateGpuInstanceWithPlacement(3, want)
			if gotProfile != 3 || gotPlacement != want || s != sli || st != abi.OK {
				t.Fatalf("got profile=%d placement=%+v s=%v st=%v, want 3, %+v, wired slice, OK", gotProfile, gotPlacement, s, st, want)
			}
		}},
		{"Device.GetTopologyCommonAncestor", func(t *testing.T) {
			other := hgmtest.NewDevice()
			var got abi.Device
			dev := &hgmtest.Device{GetTopologyCommonAncestorFunc: func(o abi.Device) (abi.TopologyLevel, abi.Status) {
				got = o
				return abi.TopologyLevel(4), abi.OK
			}}
			level, st := dev.GetTopologyCommonAncestor(other)
			if got != other || level != 4 || st != abi.OK {
				t.Fatalf("got other=%v level=%d st=%v, want forwarded device, 4, OK", got, level, st)
			}
		}},
		{"Device.ICNLink", func(t *testing.T) {
			link := hgmtest.NewICNLink()
			var got uint
			dev := &hgmtest.Device{ICNLinkFunc: func(l uint) abi.ICNLink {
				got = l
				return link
			}}
			if k := dev.ICNLink(7); got != 7 || k != link {
				t.Fatalf("got link=%d k=%v, want 7 and the wired link", got, k)
			}
		}},
		{"Device.GetCPUAffinityWithinScope", func(t *testing.T) {
			var gotSize uint
			var gotScope abi.AffinityScope
			dev := &hgmtest.Device{GetCPUAffinityWithinScopeFunc: func(cpuSetSize uint, scope abi.AffinityScope) ([]uint64, abi.Status) {
				gotSize, gotScope = cpuSetSize, scope
				return []uint64{0xFF}, abi.OK
			}}
			set, st := dev.GetCPUAffinityWithinScope(2, abi.AffinityScope(1))
			if gotSize != 2 || gotScope != 1 || len(set) != 1 || set[0] != 0xFF || st != abi.OK {
				t.Fatalf("got size=%d scope=%d set=%v st=%v, want 2, 1, [255], OK", gotSize, gotScope, set, st)
			}
		}},
		{"Slice.GetComputeInstanceProfileInfo", func(t *testing.T) {
			var gotProfile, gotEng uint
			sli := &hgmtest.Slice{GetComputeInstanceProfileInfoFunc: func(profile, engProfile uint) (abi.ComputeInstanceProfileInfo, abi.Status) {
				gotProfile, gotEng = profile, engProfile
				return abi.ComputeInstanceProfileInfo{}, abi.OK
			}}
			_, st := sli.GetComputeInstanceProfileInfo(1, 2)
			if gotProfile != 1 || gotEng != 2 || st != abi.OK {
				t.Fatalf("got (%d,%d,%v), want (1,2,OK)", gotProfile, gotEng, st)
			}
		}},
		{"Chassis.SetLedState", func(t *testing.T) {
			var got abi.LedColor
			ch := &hgmtest.Chassis{SetLedStateFunc: func(color abi.LedColor) abi.Status {
				got = color
				return abi.OK
			}}
			if st := ch.SetLedState(abi.LedColor(1)); got != 1 || st != abi.OK {
				t.Fatalf("got color=%d st=%v, want 1, OK", got, st)
			}
		}},
		{"ICNLink.SetUtilizationControl", func(t *testing.T) {
			want := abi.IcnLinkUtilizationControl{Units: 2}
			var gotCtr uint
			var gotCtl abi.IcnLinkUtilizationControl
			var gotReset bool
			link := &hgmtest.ICNLink{SetUtilizationControlFunc: func(counter uint, control abi.IcnLinkUtilizationControl, reset bool) abi.Status {
				gotCtr, gotCtl, gotReset = counter, control, reset
				return abi.OK
			}}
			if st := link.SetUtilizationControl(3, want, true); st != abi.OK {
				t.Fatalf("status = %v, want OK", st)
			}
			if gotCtr != 3 || gotCtl != want || !gotReset {
				t.Fatalf("got (%d,%+v,%t), want (3,%+v,true)", gotCtr, gotCtl, gotReset, want)
			}
		}},
		{"ICNLink.Utilization", func(t *testing.T) {
			var got uint
			link := &hgmtest.ICNLink{UtilizationFunc: func(counter uint) (uint64, uint64, abi.Status) {
				got = counter
				return 33, 44, abi.OK
			}}
			rx, tx, st := link.Utilization(5)
			if got != 5 || rx != 33 || tx != 44 || st != abi.OK {
				t.Fatalf("got counter=%d rx=%d tx=%d st=%v, want 5, 33, 44, OK", got, rx, tx, st)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.run(t) })
	}
}

// TestConstructorDefaults pins the documented preset fields of each
// constructor and checks that non-preset fields keep the nil-panic contract.
func TestConstructorDefaults(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"NewLibrary", func(t *testing.T) {
			lib := hgmtest.NewLibrary()
			if st := lib.Init(); st != abi.OK {
				t.Fatalf("Init() = %v, want OK", st)
			}
			if st := lib.InitWithFlags(1); st != abi.OK {
				t.Fatalf("InitWithFlags(1) = %v, want OK", st)
			}
			if st := lib.Shutdown(); st != abi.OK {
				t.Fatalf("Shutdown() = %v, want OK", st)
			}
			if got := lib.ErrorString(abi.NotSupported); got != abi.NotSupported.String() {
				t.Fatalf("ErrorString(NotSupported) = %q, want %q", got, abi.NotSupported.String())
			}
			if n, st := lib.DeviceGetCount(); n != 0 || st != abi.OK {
				t.Fatalf("DeviceGetCount() = (%d, %v), want (0, OK)", n, st)
			}
			if n, st := lib.ChassisGetCount(); n != 0 || st != abi.OK {
				t.Fatalf("ChassisGetCount() = (%d, %v), want (0, OK)", n, st)
			}
			requirePanic(t, "hgmtest: Library.DeviceGetHandleByIndexFunc not set", func() { lib.DeviceGetHandleByIndex(0) })
		}},
		{"NewDevice", func(t *testing.T) {
			dev := hgmtest.NewDevice()
			if h := dev.Handle(); h != 1 {
				t.Fatalf("Handle() = %d, want 1 (zero handles are invalid)", h)
			}
			if i, st := dev.GetIndex(); i != 0 || st != abi.OK {
				t.Fatalf("GetIndex() = (%d, %v), want (0, OK)", i, st)
			}
			if u, st := dev.GetUUID(); u != "GPU-00000000-0000-0000-0000-000000000000" || st != abi.OK {
				t.Fatalf("GetUUID() = (%q, %v), want the documented fake UUID, OK", u, st)
			}
			if n, st := dev.GetName(); n != "hgmtest PPU" || st != abi.OK {
				t.Fatalf("GetName() = (%q, %v), want (hgmtest PPU, OK)", n, st)
			}
			if s, st := dev.GetSerial(); s != "HGMTEST0" || st != abi.OK {
				t.Fatalf("GetSerial() = (%q, %v), want (HGMTEST0, OK)", s, st)
			}
			requirePanic(t, "hgmtest: Device.GetMemoryInfoFunc not set", func() { dev.GetMemoryInfo() })
		}},
		{"NewSlice", func(t *testing.T) {
			sli := hgmtest.NewSlice()
			if h := sli.Handle(); h != 1 {
				t.Fatalf("Handle() = %d, want 1", h)
			}
			requirePanic(t, "hgmtest: Slice.GetInfoFunc not set", func() { sli.GetInfo() })
		}},
		{"NewComputeSlice", func(t *testing.T) {
			cs := hgmtest.NewComputeSlice()
			if h := cs.Handle(); h != 1 {
				t.Fatalf("Handle() = %d, want 1", h)
			}
			requirePanic(t, "hgmtest: ComputeSlice.GetInfoFunc not set", func() { cs.GetInfo() })
		}},
		{"NewChassis", func(t *testing.T) {
			ch := hgmtest.NewChassis()
			if h := ch.Handle(); h != 1 {
				t.Fatalf("Handle() = %d, want 1", h)
			}
			requirePanic(t, "hgmtest: Chassis.GetUnitInfoFunc not set", func() { ch.GetUnitInfo() })
		}},
		{"NewICNLink", func(t *testing.T) {
			link := hgmtest.NewICNLink()
			requirePanic(t, "hgmtest: ICNLink.UpFunc not set", func() { link.Up() })
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.run(t) })
	}
}
