/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

// MemoryInfo describes framebuffer memory usage in bytes.
type MemoryInfo struct {
	Total uint64
	Free  uint64
	Used  uint64
}

// MemoryInfoV2 is the versioned memory query, adding driver-reserved bytes.
type MemoryInfoV2 struct {
	Total    uint64
	Reserved uint64
	Free     uint64
	Used     uint64
}

// BAR1MemoryInfo describes BAR1 (CPU-visible device memory) usage in bytes.
type BAR1MemoryInfo struct {
	Total uint64
	Free  uint64
	Used  uint64
}

// Utilization describes device utilization rates as percentages.
type Utilization struct {
	GPU    uint32
	Memory uint32
}

// PciInfo describes the PCI location and identity of a device.
type PciInfo struct {
	BusIDLegacy   string // legacy "%04X:%02X:%02X.%01X" form
	Domain        uint32
	Bus           uint32
	Device        uint32
	DeviceID      uint32 // combined vendor/device id
	SubSystemID   uint32
	BusID         string // "%08X:%02X:%02X.%01X" form
	GlobalPpuID   uint32
	SnicProtoType uint32 // union alias of GlobalPpuID (hgmlPciInfo_t union)
}

// EccErrorCounts holds per-location ECC error counts.
type EccErrorCounts struct {
	L1Cache      uint64
	L2Cache      uint64
	DeviceMemory uint64
	RegisterFile uint64
}

// ProcessInfo describes a process holding a context on the device.
type ProcessInfo struct {
	PID               uint32
	UsedGpuMemory     uint64
	GpuInstanceID     uint32
	ComputeInstanceID uint32
}

// GpuFabricInfo describes the device's fabric (multi-node interconnect) state.
type GpuFabricInfo struct {
	ClusterUUID [16]byte
	Status      Status
	CliqueID    uint32
	State       GpuFabricState
}

// GpuFabricState is the fabric registration state.
type GpuFabricState uint8

// GpuFabricState values.
const (
	FabricStateNotSupported GpuFabricState = 0
	FabricStateNotStarted   GpuFabricState = 1
	FabricStateInProgress   GpuFabricState = 2
	FabricStateCompleted    GpuFabricState = 3
)

// String returns the GPU fabric state name.
func (s GpuFabricState) String() string {
	switch s {
	case FabricStateNotSupported:
		return "NotSupported"
	case FabricStateNotStarted:
		return "NotStarted"
	case FabricStateInProgress:
		return "InProgress"
	case FabricStateCompleted:
		return "Completed"
	default:
		return "Unknown"
	}
}

// DeviceAttributes describes the resource slices of a (MIG) device.
type DeviceAttributes struct {
	MultiprocessorCount       uint32
	SharedCopyEngineCount     uint32
	SharedDecoderCount        uint32
	SharedEncoderCount        uint32
	SharedJpegCount           uint32
	SharedOfaCount            uint32
	GpuInstanceSliceCount     uint32
	ComputeInstanceSliceCount uint32
	MemorySizeMB              uint64
}

// ThermalSensor describes one thermal sensor reading.
type ThermalSensor struct {
	Controller     int32
	DefaultMinTemp int32
	DefaultMaxTemp int32
	CurrentTemp    int32
	Target         int32
}

// ThermalSettings is the set of thermal sensors on a device.
type ThermalSettings struct {
	Sensors []ThermalSensor
}

// AccountingStats describes per-process accounting statistics.
type AccountingStats struct {
	GPUUtilization    uint32
	MemoryUtilization uint32
	MaxMemoryUsage    uint64
	Time              uint64
	StartTime         uint64
	IsRunning         bool
}

// ViolationTime describes accumulated performance-violation time for a policy.
type ViolationTime struct {
	ReferenceTime uint64
	ViolationTime uint64
}

// BridgeChipInfo describes a single bridge chip.
type BridgeChipInfo struct {
	Type      uint32
	FwVersion uint32
}

// BridgeChipHierarchy describes the bridge chips between the device and host.
type BridgeChipHierarchy struct {
	BridgeCount uint8
	Bridges     []BridgeChipInfo
}

// HwbcEntry describes a hardware bridge controller (HIC) firmware entry.
type HwbcEntry struct {
	HwbcID          uint32
	FirmwareVersion string
}

// GpuInstancePlacement describes the slice placement of a GPU instance.
type GpuInstancePlacement struct {
	Start uint32
	Size  uint32
}

// GpuInstanceProfileInfo describes a GPU instance (MIG) profile.
type GpuInstanceProfileInfo struct {
	ID                  uint32
	IsP2pSupported      uint32
	SliceCount          uint32
	InstanceCount       uint32
	MultiprocessorCount uint32
	CopyEngineCount     uint32
	DecoderCount        uint32
	EncoderCount        uint32
	JpegCount           uint32
	OfaCount            uint32
	MemorySizeMB        uint64
}

// GpuInstanceInfo describes a created GPU instance.
type GpuInstanceInfo struct {
	ID        uint32
	ProfileID uint32
	Placement GpuInstancePlacement
}

// ComputeInstancePlacement describes the slice placement of a compute instance.
type ComputeInstancePlacement struct {
	Start uint32
	Size  uint32
}

// ComputeInstanceProfileInfo describes a compute instance profile.
type ComputeInstanceProfileInfo struct {
	ID                  uint32
	SliceCount          uint32
	InstanceCount       uint32
	MultiprocessorCount uint32
	CopyEngineCount     uint32
	DecoderCount        uint32
	EncoderCount        uint32
	JpegCount           uint32
	OfaCount            uint32
}

// ComputeInstanceInfo describes a created compute instance.
type ComputeInstanceInfo struct {
	ID        uint32
	ProfileID uint32
	Placement ComputeInstancePlacement
}

// UnitInfo describes a chassis unit.
type UnitInfo struct {
	Name            string
	ID              string
	Serial          string
	FirmwareVersion string
}

// LedState describes a unit identification LED state.
type LedState struct {
	Cause string
	Color LedColor
}

// PSUInfo describes a unit power-supply unit.
type PSUInfo struct {
	State   string
	Current uint32
	Voltage uint32
	Power   uint32
}

// UnitFanInfo describes a single unit fan.
type UnitFanInfo struct {
	Speed uint32
	State FanState
}

// UnitFanSpeeds is the set of fans on a unit.
type UnitFanSpeeds struct {
	Fans []UnitFanInfo
}

// TopologyLevel describes the closeness of two devices in the system topology,
// from a shared internal switch out to crossing the whole system.
type TopologyLevel int32

// TopologyLevel values.
const (
	TopologyInternal   TopologyLevel = 0
	TopologySingle     TopologyLevel = 10
	TopologyMultiple   TopologyLevel = 20
	TopologyHostBridge TopologyLevel = 30
	TopologyNode       TopologyLevel = 40
	TopologySystem     TopologyLevel = 50
)

// String returns the topology level name.
func (t TopologyLevel) String() string {
	switch t {
	case TopologyInternal:
		return "Internal"
	case TopologySingle:
		return "Single"
	case TopologyMultiple:
		return "Multiple"
	case TopologyHostBridge:
		return "HostBridge"
	case TopologyNode:
		return "Node"
	case TopologySystem:
		return "System"
	default:
		return "Unknown"
	}
}
