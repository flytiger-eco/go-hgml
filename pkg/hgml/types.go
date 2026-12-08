/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "github.com/flytiger-eco/go-hgml/abi"

// MemoryUsage describes framebuffer memory usage in bytes, including the
// driver-reserved portion (hgmlMemory_v2_t).
type MemoryUsage = abi.MemoryInfoV2

// BAR1MemoryInfo describes BAR1 (CPU-visible device memory) usage in bytes
// (hgmlBAR1Memory_t).
type BAR1MemoryInfo = abi.BAR1MemoryInfo

// Usage reports device utilization as percentages. Compute is the fraction of
// time one or more kernels was executing; Memory is the fraction of time global
// memory was being read or written.
type Usage struct {
	// Compute is the compute (kernel execution) utilization percentage.
	Compute uint32
	// Memory is the memory-bandwidth utilization percentage.
	Memory uint32
}

// PCIInfo describes the PCI location and identity of a device (hgmlPciInfo_t).
// BusID is the 8-hex-digit domain form; GlobalPpuID and SnicProtoType are union
// aliases reported by the library.
type PCIInfo = abi.PciInfo

// PCIeLinkInfo describes the current PCI Express link state of a device.
type PCIeLinkInfo struct {
	// Generation is the current PCIe link generation (hgmlDeviceGetCurrPcieLinkGeneration).
	Generation uint
	// Width is the current PCIe link width (hgmlDeviceGetCurrPcieLinkWidth).
	Width uint
}

// ProcessInfo describes a process holding a context on a device
// (hgmlProcessInfo_t). DeviceMemory is the device memory used by the process in
// bytes; SliceID and ComputeSliceID identify the MIG instances (zero for a whole
// card).
type ProcessInfo struct {
	// PID is the operating-system process identifier.
	PID uint32
	// DeviceMemory is the device memory used by the process, in bytes.
	DeviceMemory uint64
	// SliceID is the MIG slice (GPU instance) identifier, or zero.
	SliceID uint32
	// ComputeSliceID is the MIG compute-slice (compute instance) identifier, or zero.
	ComputeSliceID uint32
}

// FabricInfo describes a device's fabric (multi-node interconnect) state
// (hgmlGpuFabricInfo_t).
type FabricInfo = abi.GpuFabricInfo

// ComputeCapability is the HGGC compute capability of a device
// (hgmlDeviceGetHggcComputeCapability).
type ComputeCapability struct {
	// Major is the major compute-capability version.
	Major int
	// Minor is the minor compute-capability version.
	Minor int
}

// DeviceAttributes describes the resource slices of a (MIG) device
// (hgmlDeviceAttributes_t).
type DeviceAttributes = abi.DeviceAttributes

// ThermalSettings is the set of thermal sensors on a device
// (hgmlGpuThermalSettings_t).
type ThermalSettings = abi.ThermalSettings

// ThermalSensor describes one thermal sensor reading (hgmlGpuThermalSettings_t
// sensor entry).
type ThermalSensor = abi.ThermalSensor

// AccountingStats describes per-process accounting statistics
// (hgmlAccountingStats_t).
type AccountingStats = abi.AccountingStats

// ViolationTime describes accumulated performance-violation time for a policy
// (hgmlViolationTime_t).
type ViolationTime = abi.ViolationTime

// BridgeChipHierarchy describes the bridge chips between a device and the host
// (hgmlBridgeChipHierarchy_t).
type BridgeChipHierarchy = abi.BridgeChipHierarchy

// BridgeChipInfo describes a single bridge chip (hgmlBridgeChipInfo_t).
type BridgeChipInfo = abi.BridgeChipInfo

// HwbcEntry describes a hardware bridge controller (HIC) firmware entry
// (hgmlHwbcEntry_t).
type HwbcEntry = abi.HwbcEntry

// ECCErrorCounts holds per-location ECC error counts (hgmlEccErrorCounts_t).
type ECCErrorCounts = abi.EccErrorCounts

// SliceInfo describes a created MIG slice (GPU instance) (hgmlGpuInstanceInfo_t).
type SliceInfo = abi.GpuInstanceInfo

// SlicePlacement describes the slice placement of a MIG slice
// (hgmlGpuInstancePlacement_t).
type SlicePlacement = abi.GpuInstancePlacement

// SliceProfileInfo describes a MIG slice (GPU instance) profile
// (hgmlGpuInstanceProfileInfo_t).
type SliceProfileInfo = abi.GpuInstanceProfileInfo

// ComputeSliceInfo describes a created MIG compute slice (compute instance)
// (hgmlComputeInstanceInfo_t).
type ComputeSliceInfo = abi.ComputeInstanceInfo

// ComputeSlicePlacement describes the placement of a MIG compute slice
// (hgmlComputeInstancePlacement_t).
type ComputeSlicePlacement = abi.ComputeInstancePlacement

// ComputeSliceProfileInfo describes a MIG compute-slice (compute instance)
// profile (hgmlComputeInstanceProfileInfo_t).
type ComputeSliceProfileInfo = abi.ComputeInstanceProfileInfo

// ChassisInfo describes a chassis unit (hgmlUnitInfo_t).
type ChassisInfo = abi.UnitInfo

// LEDState describes a chassis identification LED state (hgmlLedState_t).
type LEDState = abi.LedState

// PSUInfo describes a chassis power-supply unit (hgmlPSUInfo_t).
type PSUInfo = abi.PSUInfo

// ChassisFanSpeeds is the set of fans on a chassis unit (hgmlUnitFanSpeeds_t).
type ChassisFanSpeeds = abi.UnitFanSpeeds

// ChassisFanInfo describes a single chassis fan (hgmlUnitFanInfo_t).
type ChassisFanInfo = abi.UnitFanInfo

// processInfoFromABI converts a raw process record to the product vocabulary
// (UsedGpuMemory becomes DeviceMemory).
func processInfoFromABI(p abi.ProcessInfo) ProcessInfo {
	return ProcessInfo{
		PID:            p.PID,
		DeviceMemory:   p.UsedGpuMemory,
		SliceID:        p.GpuInstanceID,
		ComputeSliceID: p.ComputeInstanceID,
	}
}

// processInfosFromABI converts a slice of raw process records.
func processInfosFromABI(in []abi.ProcessInfo) []ProcessInfo {
	out := make([]ProcessInfo, len(in))
	for i, p := range in {
		out[i] = processInfoFromABI(p)
	}
	return out
}

// FieldValue is one field-value telemetry sample (hgmlFieldValue_t). Value
// holds the C union decoded into independent Go fields (see FieldValueData);
// read the field selected by ValueType. Return is the per-sample status and can
// be non-OK even when the bulk call succeeds overall.
type FieldValue = abi.FieldValue

// FieldValueData holds the C hgmlValue_t union decoded into independent Go
// fields. The fields are alternate decodings of the same C union storage, not
// overlapping Go storage: writing UllVal does not change UIVal. Read the field
// selected by FieldValue.ValueType.
type FieldValueData = abi.FieldValueData
