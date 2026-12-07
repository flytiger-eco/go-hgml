/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"reflect"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// topoFake returns a device double with the given handle whose common-ancestor
// query consults a symmetric handle-pair map, defaulting to TopologySystem.
func topoFake(handle abi.DeviceHandle, pairs map[[2]abi.DeviceHandle]TopologyLevel) *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.HandleFunc = func() abi.DeviceHandle { return handle }
	fd.GetTopologyCommonAncestorFunc = func(other abi.Device) (abi.TopologyLevel, abi.Status) {
		h := other.Handle()
		if l, ok := pairs[[2]abi.DeviceHandle{handle, h}]; ok {
			return l, abi.OK
		}
		if l, ok := pairs[[2]abi.DeviceHandle{h, handle}]; ok {
			return l, abi.OK
		}
		return abi.TopologySystem, abi.OK
	}
	return fd
}

func TestTopologyMatrix(t *testing.T) {
	pairs := map[[2]abi.DeviceHandle]TopologyLevel{
		{1, 2}: TopologySingle,
		{1, 3}: TopologyNode,
		{2, 3}: TopologySystem,
	}
	calls := 0
	fds := make([]*hgmtest.Device, 3)
	for i := range fds {
		fd := topoFake(abi.DeviceHandle(i+1), pairs)
		base := fd.GetTopologyCommonAncestorFunc
		fd.GetTopologyCommonAncestorFunc = func(other abi.Device) (abi.TopologyLevel, abi.Status) {
			calls++
			return base(other)
		}
		fds[i] = fd
	}
	devs := composedDevices(t, fds...)
	m, err := TopologyMatrix(devs)
	if err != nil {
		t.Fatalf("TopologyMatrix: %v", err)
	}
	want := [][]TopologyLevel{
		{TopologyInternal, TopologySingle, TopologyNode},
		{TopologySingle, TopologyInternal, TopologySystem},
		{TopologyNode, TopologySystem, TopologyInternal},
	}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("matrix = %v, want %v", m, want)
	}
	if calls != 3 {
		t.Errorf("ancestor queries = %d, want 3 (upper triangle only)", calls)
	}
}

func TestTopologyMatrixDegenerate(t *testing.T) {
	m, err := TopologyMatrix(nil)
	if err != nil || len(m) != 0 {
		t.Fatalf("TopologyMatrix(nil) = (%v, %v)", m, err)
	}
	devs := composedDevices(t, topoFake(1, nil))
	m, err = TopologyMatrix(devs)
	if err != nil || !reflect.DeepEqual(m, [][]TopologyLevel{{TopologyInternal}}) {
		t.Fatalf("TopologyMatrix(single) = (%v, %v)", m, err)
	}
}

func TestTopologyMatrixNilDevice(t *testing.T) {
	devs := composedDevices(t, topoFake(1, nil))
	_, err := TopologyMatrix([]*Device{devs[0], nil})
	if code, ok := StatusOf(err); !ok || code != InvalidArgument {
		t.Fatalf("TopologyMatrix error = %v, want InvalidArgument", err)
	}
}

func TestTopologyMatrixError(t *testing.T) {
	fd1 := topoFake(1, nil)
	fd2 := hgmtest.NewDevice()
	fd2.HandleFunc = func() abi.DeviceHandle { return 2 }
	fd2.GetTopologyCommonAncestorFunc = func(abi.Device) (abi.TopologyLevel, abi.Status) {
		return 0, abi.DeviceLost
	}
	fd1.GetTopologyCommonAncestorFunc = func(abi.Device) (abi.TopologyLevel, abi.Status) {
		return 0, abi.DeviceLost
	}
	devs := composedDevices(t, fd1, fd2)
	if _, err := TopologyMatrix(devs); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("TopologyMatrix error = %v, want ErrDeviceLost", err)
	}
}

func TestNearestGroups(t *testing.T) {
	cases := []struct {
		name  string
		pairs map[[2]abi.DeviceHandle]TopologyLevel
		n     int
		level TopologyLevel
		want  [][]int
	}{
		{"TransitiveChain",
			map[[2]abi.DeviceHandle]TopologyLevel{
				{1, 2}: TopologyNode,
				{2, 3}: TopologyNode,
				{1, 3}: TopologySystem,
			}, 3, TopologyNode, [][]int{{0, 1, 2}}},
		{"TwoPairs",
			map[[2]abi.DeviceHandle]TopologyLevel{
				{1, 2}: TopologySingle,
				{3, 4}: TopologySingle,
			}, 4, TopologySingle, [][]int{{0, 1}, {2, 3}}},
		{"Singletons", nil, 3, TopologyNode, [][]int{{0}, {1}, {2}}},
		{"InternalLevel",
			map[[2]abi.DeviceHandle]TopologyLevel{
				{1, 2}: TopologySingle,
			}, 2, TopologyInternal, [][]int{{0}, {1}}},
		{"SystemLevel", nil, 3, TopologySystem, [][]int{{0, 1, 2}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fds := make([]*hgmtest.Device, tc.n)
			for i := range fds {
				fds[i] = topoFake(abi.DeviceHandle(i+1), tc.pairs)
			}
			devs := composedDevices(t, fds...)
			groups, err := NearestGroups(devs, tc.level)
			if err != nil {
				t.Fatalf("NearestGroups: %v", err)
			}
			if !reflect.DeepEqual(groups, tc.want) {
				t.Errorf("groups = %v, want %v", groups, tc.want)
			}
			again, err := NearestGroups(devs, tc.level)
			if err != nil || !reflect.DeepEqual(groups, again) {
				t.Errorf("groups not deterministic: %v vs %v (%v)", groups, again, err)
			}
		})
	}
}

func TestNearestGroupsEmpty(t *testing.T) {
	groups, err := NearestGroups(nil, TopologyNode)
	if err != nil || len(groups) != 0 {
		t.Fatalf("NearestGroups(nil) = (%v, %v)", groups, err)
	}
}

func TestNearestGroupsError(t *testing.T) {
	fd := topoFake(1, nil)
	fd.GetTopologyCommonAncestorFunc = func(abi.Device) (abi.TopologyLevel, abi.Status) {
		return 0, abi.DeviceLost
	}
	devs := composedDevices(t, fd, topoFake(2, nil))
	if _, err := NearestGroups(devs, TopologyNode); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("NearestGroups error = %v, want ErrDeviceLost", err)
	}
}

// p2pFake returns a device double whose P2P query consults an ordered
// handle-pair map (default P2PStatusOK) and records the capability argument.
func p2pFake(handle abi.DeviceHandle, statuses map[[2]abi.DeviceHandle]P2PStatus, gotCap *P2PCapability) *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.HandleFunc = func() abi.DeviceHandle { return handle }
	fd.GetP2PStatusFunc = func(other abi.Device, capability abi.P2PCapsIndex) (abi.P2PStatus, abi.Status) {
		if gotCap != nil {
			*gotCap = capability
		}
		if other.Handle() == handle {
			panic("self P2P query: diagonal must not be queried")
		}
		if s, ok := statuses[[2]abi.DeviceHandle{handle, other.Handle()}]; ok {
			return s, abi.OK
		}
		return abi.P2PStatusOK, abi.OK
	}
	return fd
}

func TestP2PMatrix(t *testing.T) {
	statuses := map[[2]abi.DeviceHandle]P2PStatus{
		{1, 2}: P2PStatusOK,
		{2, 1}: P2PStatusGpuNotSupported,
	}
	var gotCap P2PCapability
	calls := 0
	fds := []*hgmtest.Device{p2pFake(1, statuses, &gotCap), p2pFake(2, statuses, &gotCap)}
	for _, fd := range fds {
		base := fd.GetP2PStatusFunc
		fd.GetP2PStatusFunc = func(other abi.Device, capability abi.P2PCapsIndex) (abi.P2PStatus, abi.Status) {
			calls++
			return base(other, capability)
		}
	}
	devs := composedDevices(t, fds...)
	m, err := P2PMatrix(devs, P2PWrite)
	if err != nil {
		t.Fatalf("P2PMatrix: %v", err)
	}
	want := [][]P2PStatus{
		{P2PStatusOK, P2PStatusOK},
		{P2PStatusGpuNotSupported, P2PStatusOK},
	}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("matrix = %v, want %v (directional)", m, want)
	}
	if calls != 2 {
		t.Errorf("p2p queries = %d, want 2 (ordered off-diagonal pairs)", calls)
	}
	if gotCap != P2PWrite {
		t.Errorf("capability = %v, want P2PWrite", gotCap)
	}
}

func TestP2PMatrixDegenerateAndErrors(t *testing.T) {
	m, err := P2PMatrix(nil, P2PRead)
	if err != nil || len(m) != 0 {
		t.Fatalf("P2PMatrix(nil) = (%v, %v)", m, err)
	}
	devs := composedDevices(t, p2pFake(1, nil, nil))
	if _, err := P2PMatrix([]*Device{nil, devs[0]}, P2PRead); !errors.Is(err, &Error{Code: InvalidArgument}) {
		t.Fatalf("P2PMatrix(nil element) = %v, want InvalidArgument", err)
	}
	fd := p2pFake(2, nil, nil)
	fd.GetP2PStatusFunc = func(abi.Device, abi.P2PCapsIndex) (abi.P2PStatus, abi.Status) {
		return 0, abi.DeviceLost
	}
	devs = composedDevices(t, p2pFake(1, nil, nil), fd)
	if _, err := P2PMatrix(devs, P2PRead); !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("P2PMatrix error = %v, want ErrDeviceLost", err)
	}
}

func TestCommonAncestorMethod(t *testing.T) {
	pairs := map[[2]abi.DeviceHandle]TopologyLevel{{1, 2}: TopologySingle}
	devs := composedDevices(t, topoFake(1, pairs), topoFake(2, pairs))
	level, err := devs[0].CommonAncestor(devs[1])
	if err != nil || level != TopologySingle {
		t.Fatalf("CommonAncestor = (%v, %v)", level, err)
	}
	if _, err := devs[0].CommonAncestor(nil); !errors.Is(err, &Error{Code: InvalidArgument}) {
		t.Fatalf("CommonAncestor(nil) = %v, want InvalidArgument", err)
	}
}

func TestNearestDevices(t *testing.T) {
	fd2 := hgmtest.NewDevice()
	fd2.GetIndexFunc = func() (int, abi.Status) { return 1, abi.OK }
	fd3 := hgmtest.NewDevice()
	fd3.GetIndexFunc = func() (int, abi.Status) { return 2, abi.OK }
	fd1 := hgmtest.NewDevice()
	fd1.GetTopologyNearestGpusFunc = func(level abi.TopologyLevel) ([]abi.Device, abi.Status) {
		if level != abi.TopologyNode {
			t.Errorf("level = %v, want TopologyNode", level)
		}
		return []abi.Device{fd2, fd3}, abi.OK
	}
	devs := composedDevices(t, fd1)
	nearest, err := devs[0].NearestDevices(TopologyNode)
	if err != nil {
		t.Fatalf("NearestDevices: %v", err)
	}
	if len(nearest) != 2 {
		t.Fatalf("nearest = %d devices, want 2", len(nearest))
	}
	for i, want := range []int{1, 2} {
		if idx, err := nearest[i].Index(); err != nil || idx != want {
			t.Errorf("nearest[%d].Index = (%d, %v), want %d", i, idx, err, want)
		}
	}
	fd1.GetTopologyNearestGpusFunc = func(abi.TopologyLevel) ([]abi.Device, abi.Status) {
		return nil, abi.NotSupported
	}
	if _, err := devs[0].NearestDevices(TopologyNode); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("NearestDevices error = %v, want ErrNotSupported", err)
	}
}

func TestP2PStatusMethod(t *testing.T) {
	statuses := map[[2]abi.DeviceHandle]P2PStatus{{1, 2}: P2PStatusNotSupported}
	var gotCap P2PCapability
	devs := composedDevices(t, p2pFake(1, statuses, &gotCap), p2pFake(2, statuses, nil))
	s, err := devs[0].P2PStatus(devs[1], P2PAtomics)
	if err != nil || s != P2PStatusNotSupported {
		t.Fatalf("P2PStatus = (%v, %v)", s, err)
	}
	if gotCap != P2PAtomics {
		t.Errorf("capability = %v, want P2PAtomics", gotCap)
	}
	if _, err := devs[0].P2PStatus(nil, P2PRead); !errors.Is(err, &Error{Code: InvalidArgument}) {
		t.Fatalf("P2PStatus(nil) = %v, want InvalidArgument", err)
	}
}

func TestTopologyAfterClose(t *testing.T) {
	fl := hgmtest.NewLibrary()
	fd := topoFake(1, nil)
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	fl.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return fd, abi.OK }
	lib := newLibrary(fl)
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := devs[0].CommonAncestor(devs[0]); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("CommonAncestor after Close = %v, want ErrNotInitialized", err)
	}
	if _, err := devs[0].NearestDevices(TopologyNode); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("NearestDevices after Close = %v, want ErrNotInitialized", err)
	}
	if _, err := devs[0].P2PStatus(devs[0], P2PRead); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("P2PStatus after Close = %v, want ErrNotInitialized", err)
	}
}

// TestTopologyStalePeer guards cross-generation usage: a live receiver must
// reject a peer handle left over from a closed session (ErrNotInitialized),
// not pass the stale raw handle into the C call.
func TestTopologyStalePeer(t *testing.T) {
	flOld := hgmtest.NewLibrary()
	fdOld := topoFake(1, nil)
	flOld.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	flOld.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return fdOld, abi.OK }
	libOld := newLibrary(flOld)
	oldDevs, err := libOld.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if err := libOld.Close(); err != nil {
		t.Fatal(err)
	}

	flNew := hgmtest.NewLibrary()
	fdNew := topoFake(2, nil)
	flNew.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	flNew.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return fdNew, abi.OK }
	libNew := newLibrary(flNew)
	newDevs, err := libNew.Devices()
	if err != nil {
		t.Fatal(err)
	}
	defer libNew.Close()

	if _, err := newDevs[0].CommonAncestor(oldDevs[0]); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("CommonAncestor(live, stale peer) = %v, want ErrNotInitialized", err)
	}
	if _, err := newDevs[0].P2PStatus(oldDevs[0], P2PRead); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("P2PStatus(live, stale peer) = %v, want ErrNotInitialized", err)
	}
}

func TestTopologyConstants(t *testing.T) {
	if TopologyInternal != 0 || TopologySingle != 10 || TopologyMultiple != 20 ||
		TopologyHostBridge != 30 || TopologyNode != 40 || TopologySystem != 50 {
		t.Error("TopologyLevel constants drifted from header parity")
	}
	if P2PRead != 0 || P2PWrite != 1 || P2PICNLink != 2 || P2PAtomics != 3 || P2PProp != 4 || P2PUnknown != 5 {
		t.Error("P2PCapability constants drifted from header parity")
	}
	if P2PStatusOK != 0 || P2PStatusUnknown != 6 {
		t.Error("P2PStatus constants drifted from header parity")
	}
}
