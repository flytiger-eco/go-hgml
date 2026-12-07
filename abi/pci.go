/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GetPciInfo returns the PCI location and identity of the device.
func (d *device) GetPciInfo() (PciInfo, Status) {
	var p C.hgmlPciInfo_t
	ret := status(C.w_hgmlDeviceGetPciInfo_v3(cDevice(d.handle), &p))
	return PciInfo{
		BusIDLegacy:   C.GoString(&p.busIdLegacy[0]),
		Domain:        uint32(p.domain),
		Bus:           uint32(p.bus),
		Device:        uint32(p.device),
		DeviceID:      uint32(p.pciDeviceId),
		SubSystemID:   uint32(p.pciSubSystemId),
		BusID:         C.GoString(&p.busId[0]),
		GlobalPpuID:   uint32(C.hgml_bind_pci_global_ppu_id(&p)),
		SnicProtoType: uint32(C.hgml_bind_pci_snic_proto_type(&p)),
	}, ret
}

// GetCurrPcieLinkGeneration returns the current PCIe link generation.
func (d *device) GetCurrPcieLinkGeneration() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetCurrPcieLinkGeneration(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetCurrPcieLinkWidth returns the current PCIe link width (lanes).
func (d *device) GetCurrPcieLinkWidth() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetCurrPcieLinkWidth(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetMaxPcieLinkGeneration returns the maximum PCIe link generation of the slot.
func (d *device) GetMaxPcieLinkGeneration() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMaxPcieLinkGeneration(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetGpuMaxPcieLinkGeneration returns the maximum PCIe link generation of the GPU.
func (d *device) GetGpuMaxPcieLinkGeneration() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetGpuMaxPcieLinkGeneration(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetMaxPcieLinkWidth returns the maximum PCIe link width (lanes).
func (d *device) GetMaxPcieLinkWidth() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetMaxPcieLinkWidth(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetPcieLinkMaxSpeed returns the maximum PCIe link speed in MB/s.
func (d *device) GetPcieLinkMaxSpeed() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPcieLinkMaxSpeed(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetPcieSpeed returns the current PCIe link speed in MB/s.
func (d *device) GetPcieSpeed() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPcieSpeed(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetPcieThroughput returns PCIe throughput (KB/s) for the given direction over
// the last sampling interval.
func (d *device) GetPcieThroughput(counter PcieUtilCounter) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPcieThroughput(cDevice(d.handle), C.hgmlPcieUtilCounter_t(counter), &v))
	return uint(v), ret
}

// GetPcieReplayCounter returns the PCIe replay (retransmit) counter.
func (d *device) GetPcieReplayCounter() (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetPcieReplayCounter(cDevice(d.handle), &v))
	return uint(v), ret
}

// GetCPUAffinity returns the CPU affinity bitmask as words of cpuSetSize unsigned
// longs. Bit i of word w corresponds to CPU w*64+i (on 64-bit platforms).
func (d *device) GetCPUAffinity(cpuSetSize uint) ([]uint64, Status) {
	if cpuSetSize == 0 {
		return nil, InvalidArgument
	}
	set := make([]C.ulong, cpuSetSize)
	ret := status(C.w_hgmlDeviceGetCpuAffinity(cDevice(d.handle), C.uint(cpuSetSize), &set[0]))
	return ulongSlice(set), ret
}

// GetCPUAffinityWithinScope returns the CPU affinity bitmask within a scope.
func (d *device) GetCPUAffinityWithinScope(cpuSetSize uint, scope AffinityScope) ([]uint64, Status) {
	if cpuSetSize == 0 {
		return nil, InvalidArgument
	}
	set := make([]C.ulong, cpuSetSize)
	ret := status(C.w_hgmlDeviceGetCpuAffinityWithinScope(cDevice(d.handle), C.uint(cpuSetSize), &set[0], C.hgmlAffinityScope_t(scope)))
	return ulongSlice(set), ret
}

// GetMemoryAffinity returns the NUMA-node affinity bitmask within a scope.
func (d *device) GetMemoryAffinity(nodeSetSize uint, scope AffinityScope) ([]uint64, Status) {
	if nodeSetSize == 0 {
		return nil, InvalidArgument
	}
	set := make([]C.ulong, nodeSetSize)
	ret := status(C.w_hgmlDeviceGetMemoryAffinity(cDevice(d.handle), C.uint(nodeSetSize), &set[0], C.hgmlAffinityScope_t(scope)))
	return ulongSlice(set), ret
}
