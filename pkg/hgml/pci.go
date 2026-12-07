/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/host"
)

// Affinity buffer sizing: when the host CPU/NUMA count is unavailable we start
// from a generous default and grow on InsufficientSize. maxAffinityRetries bounds
// the growth so a misbehaving driver cannot loop forever.
const (
	defaultAffinityWords = 16 // 1024 CPUs / NUMA nodes
	maxAffinityRetries   = 4
)

// affinityWords converts an element count to the number of uint64 bitmask words
// needed to represent it.
func affinityWords(count int) uint {
	if count <= 0 {
		return 1
	}
	return uint((count + 63) / 64)
}

// PCI returns the PCI location and identity of the device (hgmlDeviceGetPciInfo_v2).
func (d *Device) PCI() (PCIInfo, error) {
	if err := d.check(); err != nil {
		return PCIInfo{}, err
	}
	v, ret := d.raw.GetPciInfo()
	return v, wrap("PCI", d.label, ret)
}

// PCIeLink returns the current PCIe link generation and width
// (hgmlDeviceGetCurrPcieLinkGeneration + hgmlDeviceGetCurrPcieLinkWidth).
func (d *Device) PCIeLink() (PCIeLinkInfo, error) {
	if err := d.check(); err != nil {
		return PCIeLinkInfo{}, err
	}
	gen, ret := d.raw.GetCurrPcieLinkGeneration()
	if ret != OK {
		return PCIeLinkInfo{}, wrap("PCIeLink", d.label, ret)
	}
	width, ret := d.raw.GetCurrPcieLinkWidth()
	if ret != OK {
		return PCIeLinkInfo{}, wrap("PCIeLink", d.label, ret)
	}
	return PCIeLinkInfo{Generation: gen, Width: width}, nil
}

// PCIeThroughput returns the PCIe throughput for the given direction in KB/s
// (hgmlDeviceGetPcieThroughput).
func (d *Device) PCIeThroughput(counter PcieUtilCounter) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetPcieThroughput(counter)
	return v, wrap("PCIeThroughput", d.label, ret)
}

// affinityMask runs an affinity bitmask query sized from the host (hostCount),
// falling back to a default size when the host count is unavailable, and growing
// the buffer on InsufficientSize up to maxAffinityRetries times.
func (d *Device) affinityMask(op string, hostCount func() (int, error), query func(uint) ([]uint64, Status)) ([]uint64, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	size := uint(defaultAffinityWords)
	if n, err := hostCount(); err == nil && n > 0 {
		size = affinityWords(n)
	}
	for attempt := 0; ; attempt++ {
		mask, ret := query(size)
		if ret == InsufficientSize && attempt < maxAffinityRetries {
			size *= 2
			continue
		}
		return mask, wrap(op, d.label, ret)
	}
}

// CPUAffinity returns the CPU affinity bitmask of the device
// (hgmlDeviceGetCpuAffinity). The buffer is sized from the host CPU count and
// grown on InsufficientSize. Bit i of word w corresponds to CPU w*64+i; use CPUs
// for a decoded list.
func (d *Device) CPUAffinity() ([]uint64, error) {
	return d.affinityMask("CPUAffinity", d.hostFS.HostCPUCount, func(size uint) ([]uint64, Status) {
		return d.raw.GetCPUAffinity(size)
	})
}

// CPUAffinityWithinScope returns the CPU affinity bitmask within the given scope
// (hgmlDeviceGetCpuAffinityWithinScope), sized and grown like CPUAffinity.
func (d *Device) CPUAffinityWithinScope(scope AffinityScope) ([]uint64, error) {
	return d.affinityMask("CPUAffinityWithinScope", d.hostFS.HostCPUCount, func(size uint) ([]uint64, Status) {
		return d.raw.GetCPUAffinityWithinScope(size, scope)
	})
}

// NUMAAffinity returns the NUMA-node (memory) affinity bitmask within the given
// scope (hgmlDeviceGetMemoryAffinity). The buffer is sized from the host NUMA
// node count and grown on InsufficientSize.
func (d *Device) NUMAAffinity(scope AffinityScope) ([]uint64, error) {
	return d.affinityMask("NUMAAffinity", d.hostFS.HostNUMACount, func(size uint) ([]uint64, Status) {
		return d.raw.GetMemoryAffinity(size, scope)
	})
}

// CPUs returns the IDs of the CPUs local to the device, decoded from the CPU
// affinity bitmask (hgmlDeviceGetCpuAffinity + host mask decoding).
func (d *Device) CPUs() ([]int, error) {
	mask, err := d.CPUAffinity()
	if err != nil {
		return nil, err
	}
	return host.DecodeAffinityMask(mask), nil
}

// SetCPUAffinity sets the calling thread's CPU affinity to the CPUs local to the
// device (hgmlDeviceSetCpuAffinity). It calls the raw symbol directly.
func (d *Device) SetCPUAffinity() error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("SetCPUAffinity", d.label, abi.DeviceSetCPUAffinity(d.raw.Handle()))
}

// ClearCPUAffinity restores the calling thread's CPU affinity to its prior state
// after SetCPUAffinity (hgmlDeviceClearCpuAffinity). It calls the raw symbol
// directly.
func (d *Device) ClearCPUAffinity() error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("ClearCPUAffinity", d.label, abi.DeviceClearCPUAffinity(d.raw.Handle()))
}

// BusType returns the bus the device is attached to (hgmlDeviceGetBusType). It
// calls the raw symbol directly.
func (d *Device) BusType() (BusType, error) {
	if err := d.check(); err != nil {
		return BusTypeUnknown, err
	}
	v, ret := abi.DeviceGetBusType(d.raw.Handle())
	return BusType(v), wrap("BusType", d.label, ret)
}
