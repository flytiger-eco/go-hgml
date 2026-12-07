/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"fmt"

	"github.com/flytiger-eco/go-hgml/abi"
)

// TopologyLevel describes the closeness of two devices in the system topology
// (hgmlGpuTopologyLevel_t). Smaller levels mean closer devices: TopologyInternal
// is the same device, TopologySystem the farthest reachable relation.
type TopologyLevel = abi.TopologyLevel

// Topology levels (header-parity values).
const (
	// TopologyInternal means the two handles refer to the same device.
	TopologyInternal = abi.TopologyInternal
	// TopologySingle means the devices share a single switch or closer.
	TopologySingle = abi.TopologySingle
	// TopologyMultiple means the devices share multiple switches.
	TopologyMultiple = abi.TopologyMultiple
	// TopologyHostBridge means the devices share a PCI host bridge.
	TopologyHostBridge = abi.TopologyHostBridge
	// TopologyNode means the devices share a NUMA node or closer.
	TopologyNode = abi.TopologyNode
	// TopologySystem means the devices are connected only at the system level.
	TopologySystem = abi.TopologySystem
)

// P2PCapability selects a peer-to-peer capability to query
// (hgmlGpuP2PCapsIndex_t). It is the capability argument of Device.P2PStatus and
// P2PMatrix.
type P2PCapability = abi.P2PCapsIndex

// Peer-to-peer capabilities (header-parity values).
const (
	// P2PRead queries peer-to-peer read capability.
	P2PRead = abi.P2PCapsRead
	// P2PWrite queries peer-to-peer write capability.
	P2PWrite = abi.P2PCapsWrite
	// P2PICNLink queries peer-to-peer over the ICN interconnect.
	P2PICNLink = abi.P2PCapsIcnLink
	// P2PAtomics queries peer-to-peer atomic operations.
	P2PAtomics = abi.P2PCapsAtomics
	// P2PProp queries peer-to-peer propagation capability.
	P2PProp = abi.P2PCapsProp
	// P2PUnknown is the unknown capability sentinel.
	P2PUnknown = abi.P2PCapsUnknown
)

// P2PStatus is the result of a peer-to-peer capability query
// (hgmlGpuP2PStatus_t). P2PStatusOK means the access is supported; the other
// values name the reason it is not.
type P2PStatus = abi.P2PStatus

// Peer-to-peer status values (header-parity values).
const (
	// P2PStatusOK means the peer-to-peer access is supported.
	P2PStatusOK = abi.P2PStatusOK
	// P2PStatusChipsetNotSupported means the chipset does not support it.
	P2PStatusChipsetNotSupported = abi.P2PStatusChipsetNotSupported
	// P2PStatusGpuNotSupported means the device does not support it.
	P2PStatusGpuNotSupported = abi.P2PStatusGpuNotSupported
	// P2PStatusIohTopologyNotSupported means the IOH topology does not support it.
	P2PStatusIohTopologyNotSupported = abi.P2PStatusIohTopologyNotSupported
	// P2PStatusDisabledByRegkey means it is disabled by a registry key.
	P2PStatusDisabledByRegkey = abi.P2PStatusDisabledByRegkey
	// P2PStatusNotSupported means it is not supported.
	P2PStatusNotSupported = abi.P2PStatusNotSupported
	// P2PStatusUnknown means the status could not be determined.
	P2PStatusUnknown = abi.P2PStatusUnknown
)

// CommonAncestor returns the topology level of the closest common ancestor of d
// and other (hgmlDeviceGetTopologyCommonAncestor). Smaller levels mean closer
// devices. A nil other returns InvalidArgument. The returned level is meaningful
// only when err is nil.
func (d *Device) CommonAncestor(other *Device) (TopologyLevel, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	if other == nil {
		return 0, wrap("CommonAncestor", d.label, InvalidArgument)
	}
	if err := other.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetTopologyCommonAncestor(other.raw)
	return v, wrap("CommonAncestor", d.label, ret)
}

// NearestDevices returns the devices whose common ancestor with d is at the given
// topology level (hgmlDeviceGetTopologyNearestGpus), as handles bound to the same
// session. The returned devices are meaningful only when err is nil.
func (d *Device) NearestDevices(level TopologyLevel) ([]*Device, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raws, ret := d.raw.GetTopologyNearestGpus(level)
	if ret != OK {
		return nil, wrap("NearestDevices", d.label, ret)
	}
	out := make([]*Device, 0, len(raws))
	for i, raw := range raws {
		out = append(out, d.device(raw, fmt.Sprintf("%s nearest %d", d.label, i)))
	}
	return out, nil
}

// P2PStatus returns the peer-to-peer status of d accessing other for the given
// capability (hgmlDeviceGetP2PStatus). P2P capability is directional: the status
// of d accessing other may differ from other accessing d. A nil other returns
// InvalidArgument. The returned status is meaningful only when err is nil.
func (d *Device) P2PStatus(other *Device, capability P2PCapability) (P2PStatus, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	if other == nil {
		return 0, wrap("P2PStatus", d.label, InvalidArgument)
	}
	if err := other.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetP2PStatus(other.raw, capability)
	return v, wrap("P2PStatus", d.label, ret)
}

// TopologyMatrix returns the NxN common-ancestor topology matrix of devs, where
// entry [i][j] is the topology level of the closest common ancestor of devices i
// and j (smaller levels mean closer devices). The diagonal is TopologyInternal
// without querying a device against itself. The common ancestor is symmetric, so
// only the upper triangle is queried (n*(n-1)/2 calls) and mirrored. A nil
// element returns InvalidArgument; any query failure aborts the whole matrix.
func TopologyMatrix(devs []*Device) ([][]TopologyLevel, error) {
	for _, d := range devs {
		if d == nil {
			return nil, wrap("TopologyMatrix", "", InvalidArgument)
		}
	}
	n := len(devs)
	m := make([][]TopologyLevel, n)
	for i := range m {
		m[i] = make([]TopologyLevel, n)
		m[i][i] = TopologyInternal
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			level, err := devs[i].CommonAncestor(devs[j])
			if err != nil {
				return nil, err
			}
			m[i][j] = level
			m[j][i] = level
		}
	}
	return m, nil
}

// NearestGroups partitions the indices of devs into groups of devices that share
// a common ancestor at or closer than level (pairwise common-ancestor level <=
// level). For example, TopologyNode groups devices attached to the same NUMA node
// or closer.
//
// Grouping is the connected-component closure of the pairwise relation
// (union-find): if A is close to B and B is close to C, all three land in one
// group even when A and C are farther apart than level. Devices with no peer at
// the level form singleton groups. Groups are ordered by their smallest member
// index and members within a group are ascending, so the result is deterministic.
// A nil element returns InvalidArgument; any query failure aborts the grouping.
func NearestGroups(devs []*Device, level TopologyLevel) ([][]int, error) {
	m, err := TopologyMatrix(devs)
	if err != nil {
		return nil, err
	}
	parent := make([]int, len(devs))
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]] // path halving
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra == rb {
			return
		}
		// Keep the smaller index as the root so roots are group minima.
		if ra < rb {
			parent[rb] = ra
		} else {
			parent[ra] = rb
		}
	}
	for i := range devs {
		for j := i + 1; j < len(devs); j++ {
			if m[i][j] <= level {
				union(i, j)
			}
		}
	}
	byRoot := make(map[int][]int)
	for i := range devs {
		root := find(i)
		byRoot[root] = append(byRoot[root], i)
	}
	// Roots are group minima, so visiting indices in ascending order emits the
	// groups ordered by their smallest member without a separate sort.
	groups := make([][]int, 0, len(byRoot))
	for i := range devs {
		if find(i) == i {
			groups = append(groups, byRoot[i])
		}
	}
	return groups, nil
}

// P2PMatrix returns the NxN peer-to-peer capability matrix of devs for the given
// capability, where entry [i][j] is the status of device i accessing device j.
// P2P capability is directional, so every ordered off-diagonal pair is queried
// (n*(n-1) calls) and no symmetry is assumed. The diagonal is P2PStatusOK without
// querying: a device always accesses its own memory. A nil element returns
// InvalidArgument; any query failure aborts the whole matrix.
func P2PMatrix(devs []*Device, capability P2PCapability) ([][]P2PStatus, error) {
	for _, d := range devs {
		if d == nil {
			return nil, wrap("P2PMatrix", "", InvalidArgument)
		}
	}
	n := len(devs)
	m := make([][]P2PStatus, n)
	for i := range m {
		m[i] = make([]P2PStatus, n)
		m[i][i] = P2PStatusOK
	}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			s, err := devs[i].P2PStatus(devs[j], capability)
			if err != nil {
				return nil, err
			}
			m[i][j] = s
		}
	}
	return m, nil
}
