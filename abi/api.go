/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package abi is the raw cgo binding to the T-Head SAIL HGML C library. It
// exposes 1:1 wrappers around the bound symbols (the C name minus the hgml
// prefix), Go mirrors of the C structs, and the Status result code. Every call
// returns a Status rather than an error; the zero value OK means success. The
// handle-oriented interfaces (Interface, Device, Slice, Chassis and friends)
// are the mock seam beneath the product package pkg/hgml and the domain
// packages (vgpu, gpm, cc, events); most callers should prefer those APIs.
//
// Building requires cgo and the HGML headers; running requires the libhgml
// shared library and PPU hardware. Tests run hardware-free with the library
// unloaded.
package abi

// Interface is the library-level HGML raw API: lifecycle, system queries,
// device enumeration and chassis enumeration. Device-level queries live on the
// Device handle returned by the enumeration methods. Every method returns a
// Status code (not an error). Obtain an Interface with New.
//
// The handle-oriented shape is the mock seam: the product layer wraps these
// interfaces and test doubles can implement them without cgo or hardware.
type Interface interface {
	// Lifecycle
	Init() Status
	InitWithFlags(flags uint32) Status
	Shutdown() Status
	ErrorString(s Status) string

	// System queries
	SystemGetDriverVersion() (string, Status)
	SystemGetHGMLVersion() (string, Status)
	SystemGetHggcDriverVersion() (int, Status)
	SystemGetHggcDriverVersionV2() (int, Status)
	SystemGetHicVersion() ([]HwbcEntry, Status)
	SystemGetProcessName(pid uint) (string, Status)
	SystemGetTopologyGpuSet(cpuNumber uint) ([]Device, Status)
	SystemGetIcnLinkBwMode() (uint, Status)
	SystemSetIcnLinkBwMode(mode uint) Status

	// Device enumeration
	DeviceGetCount() (int, Status)
	DeviceGetHandleByIndex(index int) (Device, Status)
	DeviceGetHandleByUUID(uuid string) (Device, Status)
	DeviceGetHandleBySerial(serial string) (Device, Status)
	DeviceGetHandleByPciBusID(busID string) (Device, Status)

	// Chassis enumeration
	ChassisGetCount() (uint, Status)
	ChassisGetHandleByIndex(index uint) (Chassis, Status)
}

// Device is a handle to a single PPU device (whole card or MIG device). Every
// method returns a Status code. Handle exposes the opaque underlying handle so
// power users can call the raw functions without cgo crossing packages.
type Device interface {
	Handle() DeviceHandle

	// Identity and board information
	GetIndex() (int, Status)
	GetUUID() (string, Status)
	GetName() (string, Status)
	GetSerial() (string, Status)
	GetMinorNumber() (uint, Status)
	GetBoardID() (uint, Status)
	GetBoardPartNumber() (string, Status)
	GetModuleID() (uint, Status)
	GetBrand() (Brand, Status)
	GetArchitecture() (DeviceArchitecture, Status)
	GetAttributes() (DeviceAttributes, Status)
	GetNumGpuCores() (uint, Status)
	GetMemoryBusWidth() (uint, Status)
	GetVbiosVersion() (string, Status)
	GetInforomVersion(object InforomObject) (string, Status)
	GetInforomImageVersion() (string, Status)
	GetMultiGpuBoard() (bool, Status)
	GetIrqNum() (uint, Status)
	GetDisplayMode() (EnableState, Status)
	GetDisplayActive() (EnableState, Status)
	GetPersistenceMode() (EnableState, Status)
	SetPersistenceMode(mode EnableState) Status
	GetComputeMode() (ComputeMode, Status)
	SetComputeMode(mode ComputeMode) Status
	GetDriverModel() (current, pending DriverModel, ret Status)
	GetGpuOperationMode() (current, pending GpuOperationMode, ret Status)
	GetBridgeChipInfo() (BridgeChipHierarchy, Status)
	GetPgpuMetadataString() (string, Status)
	GetC2cModeInfo() (bool, Status)
	GetHggcComputeCapability() (major, minor int, ret Status)

	// Memory, utilization, temperature, power, clocks and fans
	GetMemoryInfo() (MemoryInfo, Status)
	GetMemoryInfoV2() (MemoryInfoV2, Status)
	GetBAR1MemoryInfo() (BAR1MemoryInfo, Status)
	GetUtilizationRates() (Utilization, Status)
	GetEncoderUtilization() (utilization, samplingPeriodUs uint, ret Status)
	GetDecoderUtilization() (utilization, samplingPeriodUs uint, ret Status)
	GetTemperature(sensor TemperatureSensors) (uint, Status)
	GetTemperatureThreshold(threshold TemperatureThreshold) (uint, Status)
	GetThermalSettings(sensorIndex uint) (ThermalSettings, Status)
	GetFanSpeed() (uint, Status)
	GetFanSpeedV2(fan uint) (uint, Status)
	GetNumFans() (uint, Status)
	GetTargetFanSpeed(fan uint) (uint, Status)
	GetMinMaxFanSpeed() (minimum, maximum uint, ret Status)
	GetPerformanceState() (PState, Status)
	GetPowerUsage() (uint, Status)
	GetPowerManagementLimit() (uint, Status)
	GetPowerManagementDefaultLimit() (uint, Status)
	GetEnforcedPowerLimit() (uint, Status)
	GetPowerManagementLimitConstraints() (minimum, maximum uint, ret Status)
	SetPowerManagementLimit(limit uint) Status
	GetTotalEnergyConsumption() (uint64, Status)
	GetClockInfo(clockType ClockType) (uint, Status)
	GetMaxClockInfo(clockType ClockType) (uint, Status)
	GetApplicationsClock(clockType ClockType) (uint, Status)
	GetClock(clockType ClockType, id ClockID) (uint, Status)
	GetMinMaxClockOfPState(clockType ClockType, pstate PState) (minimum, maximum uint, ret Status)
	GetCurrentClocksEventReasons() (uint64, Status)
	GetSupportedMemoryClocks() ([]uint, Status)
	GetSupportedGraphicsClocks(memoryClockMHz uint) ([]uint, Status)
	GetViolationStatus(policy PerfPolicyType) (ViolationTime, Status)

	// PCI and affinity
	GetPciInfo() (PciInfo, Status)
	GetCurrPcieLinkGeneration() (uint, Status)
	GetCurrPcieLinkWidth() (uint, Status)
	GetMaxPcieLinkGeneration() (uint, Status)
	GetGpuMaxPcieLinkGeneration() (uint, Status)
	GetMaxPcieLinkWidth() (uint, Status)
	GetPcieLinkMaxSpeed() (uint, Status)
	GetPcieSpeed() (uint, Status)
	GetPcieThroughput(counter PcieUtilCounter) (uint, Status)
	GetPcieReplayCounter() (uint, Status)
	GetCPUAffinity(cpuSetSize uint) ([]uint64, Status)
	GetCPUAffinityWithinScope(cpuSetSize uint, scope AffinityScope) ([]uint64, Status)
	GetMemoryAffinity(nodeSetSize uint, scope AffinityScope) ([]uint64, Status)

	// ICN interconnect links (raw per-link surface)
	GetIcnLinkState(link uint) (EnableState, Status)
	GetIcnLinkVersion(link uint) (uint, Status)
	GetIcnLinkCapability(link uint, capability IcnLinkCapability) (bool, Status)
	GetIcnLinkErrorCounter(link uint, counter IcnLinkErrorCounter) (uint64, Status)
	ResetIcnLinkErrorCounters(link uint) Status
	GetIcnLinkUtilizationCounter(link, counter uint) (rx, tx uint64, ret Status)
	GetIcnLinkUtilizationControl(link, counter uint) (IcnLinkUtilizationControl, Status)
	SetIcnLinkUtilizationControl(link, counter uint, control IcnLinkUtilizationControl, reset bool) Status
	FreezeIcnLinkUtilizationCounter(link, counter uint, freeze EnableState) Status
	ResetIcnLinkUtilizationCounter(link, counter uint) Status
	GetIcnLinkRemotePciInfo(link uint) (PciInfo, Status)
	GetIcnLinkRemoteDeviceType(link uint) (IcnLinkDeviceType, Status)
	SetIcnLinkDeviceLowPowerThreshold(threshold uint) Status
	// ICNLink returns the link object for a link index (0..IcnLinkMaxLinks-1).
	ICNLink(link uint) ICNLink

	// Field-value telemetry
	// GetFieldValues queries bulk field values at scope 0
	// (hgmlDeviceGetFieldValues). Each sample carries its own Return.
	GetFieldValues(fieldIDs []int) ([]FieldValue, Status)
	// GetFieldValuesForScope queries field values at a scope ID
	// (hgmlDeviceGetFieldValues with scopeId set). The scope selects the link
	// for scope-aware ICN fields and is ignored elsewhere; see the package-level
	// DeviceGetFieldValuesForScope for the full contract.
	GetFieldValuesForScope(fieldIDs []int, scopeID uint32) ([]FieldValue, Status)

	// Topology and peer-to-peer
	GetTopologyCommonAncestor(other Device) (TopologyLevel, Status)
	GetTopologyNearestGpus(level TopologyLevel) ([]Device, Status)
	GetP2PStatus(other Device, index P2PCapsIndex) (P2PStatus, Status)

	// ECC
	GetEccMode() (current, pending EnableState, ret Status)
	SetEccMode(mode EnableState) Status
	GetTotalEccErrors(errorType MemoryErrorType, counterType EccCounterType) (uint64, Status)
	GetDetailedEccErrors(errorType MemoryErrorType, counterType EccCounterType) (EccErrorCounts, Status)
	GetMemoryErrorCounter(errorType MemoryErrorType, counterType EccCounterType, location MemoryLocation) (uint64, Status)
	ClearEccErrorCounts(counterType EccCounterType) Status

	// Processes and accounting
	GetComputeRunningProcesses() ([]ProcessInfo, Status)
	GetGraphicsRunningProcesses() ([]ProcessInfo, Status)
	GetMPSComputeRunningProcesses() ([]ProcessInfo, Status)
	GetAccountingMode() (EnableState, Status)
	SetAccountingMode(mode EnableState) Status
	GetAccountingPids() ([]uint, Status)
	GetAccountingStats(pid uint) (AccountingStats, Status)
	GetAccountingBufferSize() (uint, Status)
	ClearAccountingPids() Status

	// MIG and instances
	GetMigMode() (current, pending uint, ret Status)
	SetMigMode(mode uint) (activationStatus, ret Status)
	GetMaxMigDeviceCount() (uint, Status)
	GetMigDeviceHandleByIndex(index uint) (Device, Status)
	IsMigDeviceHandle() (bool, Status)
	GetDeviceHandleFromMigDeviceHandle() (Device, Status)
	GetGpuInstanceID() (uint, Status)
	GetComputeInstanceID() (uint, Status)
	GetGpuInstanceProfileInfo(profile uint) (GpuInstanceProfileInfo, Status)
	GetGpuInstanceRemainingCapacity(profileID uint) (uint, Status)
	CreateGpuInstance(profileID uint) (Slice, Status)
	CreateGpuInstanceWithPlacement(profileID uint, placement GpuInstancePlacement) (Slice, Status)
	GetGpuInstances(profileID uint) ([]Slice, Status)
	GetGpuInstanceByID(id uint) (Slice, Status)

	// Fabric (deprecated v1 symbol; the modern variant is not exported by the
	// current library).
	GetGpuFabricInfo() (GpuFabricInfo, Status)
}

// Slice is a handle to a MIG GPU instance (C hgmlGpuInstance_t).
type Slice interface {
	Handle() SliceHandle
	GetInfo() (GpuInstanceInfo, Status)
	Destroy() Status
	GetComputeInstanceProfileInfo(profile, engProfile uint) (ComputeInstanceProfileInfo, Status)
	GetComputeInstanceRemainingCapacity(profileID uint) (uint, Status)
	CreateComputeInstance(profileID uint) (ComputeSlice, Status)
	GetComputeInstances(profileID uint) ([]ComputeSlice, Status)
	GetComputeInstanceByID(id uint) (ComputeSlice, Status)
}

// ComputeSlice is a handle to a MIG compute instance (C hgmlComputeInstance_t).
type ComputeSlice interface {
	Handle() ComputeSliceHandle
	GetInfo() (ComputeInstanceInfo, Status)
	Destroy() Status
}

// Chassis is a handle to a chassis unit (C hgmlUnit_t).
type Chassis interface {
	Handle() ChassisHandle
	GetUnitInfo() (UnitInfo, Status)
	GetLedState() (LedState, Status)
	SetLedState(color LedColor) Status
	GetPsuInfo() (PSUInfo, Status)
	GetTemperature(typ uint) (uint, Status)
	GetFanSpeedInfo() (UnitFanSpeeds, Status)
	GetDevices() ([]Device, Status)
}

// ICNLink is a single ICN interconnect link on a device. It is a convenience
// object bound to a device handle and a link index; its methods delegate to the
// device's per-link raw queries.
type ICNLink interface {
	Up() (EnableState, Status)
	Version() (uint, Status)
	Supports(capability IcnLinkCapability) (bool, Status)
	ErrorCount(counter IcnLinkErrorCounter) (uint64, Status)
	ResetErrors() Status
	RemotePCI() (PciInfo, Status)
	RemoteType() (IcnLinkDeviceType, Status)
	Utilization(counter uint) (rx, tx uint64, ret Status)
	UtilizationControl(counter uint) (IcnLinkUtilizationControl, Status)
	SetUtilizationControl(counter uint, control IcnLinkUtilizationControl, reset bool) Status
	SetLowPowerThreshold(threshold uint) Status
}

// Compile-time interface compliance checks.
var (
	_ Interface    = (*library)(nil)
	_ Device       = (*device)(nil)
	_ Slice        = (*slice)(nil)
	_ ComputeSlice = (*computeSlice)(nil)
	_ Chassis      = (*chassis)(nil)
	_ ICNLink      = (*icnLink)(nil)
)
