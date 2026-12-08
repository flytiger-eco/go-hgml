/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// The interfaces below segregate the device surface by domain so consumers can
// depend on only the capabilities they use (interface segregation). *Device
// implements all of them; accept the narrow interface in your APIs. They are
// consumer-side views: new methods may be added over time, so implement them by
// embedding *Device rather than reimplementing the set.

// Identity is the device identity and board-information surface.
type Identity interface {
	Index() (int, error)
	UUID() (string, error)
	Name() (string, error)
	Serial() (string, error)
	MinorNumber() (uint, error)
	BoardID() (uint, error)
	BoardPartNumber() (string, error)
	ModuleID() (uint, error)
	Brand() (Brand, error)
	Architecture() (Architecture, error)
	Attributes() (DeviceAttributes, error)
	CoreCount() (uint, error)
	MemoryBusWidth() (uint, error)
	VbiosVersion() (string, error)
	InforomVersion(object InforomObject) (string, error)
	InforomImageVersion() (string, error)
	MultiDeviceBoard() (bool, error)
	IrqNum() (uint, error)
	DisplayMode() (EnableState, error)
	DisplayActive() (EnableState, error)
	PersistenceMode() (EnableState, error)
	SetPersistenceMode(mode EnableState) error
	ComputeMode() (ComputeMode, error)
	SetComputeMode(mode ComputeMode) error
	DriverModel() (current, pending DriverModel, err error)
	GpuOperationMode() (current, pending GpuOperationMode, err error)
	BridgeChipInfo() (BridgeChipHierarchy, error)
	PgpuMetadata() (string, error)
	C2CEnabled() (bool, error)
	HGGCCapability() (ComputeCapability, error)
}

// Memory is the device memory and utilization surface.
type Memory interface {
	Memory() (MemoryUsage, error)
	BAR1Memory() (BAR1MemoryInfo, error)
	Usage() (Usage, error)
	EncoderUsage() (utilization, samplingPeriodUs uint, err error)
	DecoderUsage() (utilization, samplingPeriodUs uint, err error)
}

// Thermal is the temperature, fan and performance-state surface.
type Thermal interface {
	Temperature(sensor TempSensor) (uint, error)
	TemperatureLimit(limit TempLimit) (uint, error)
	ThermalSettings(sensorIndex uint) (ThermalSettings, error)
	FanSpeed() (uint, error)
	FanSpeedAt(fan uint) (uint, error)
	NumFans() (uint, error)
	TargetFanSpeed(fan uint) (uint, error)
	MinMaxFanSpeed() (minimum, maximum uint, err error)
	PerformanceState() (PerfState, error)
}

// Power is the power draw, limit and energy surface.
type Power interface {
	PowerUsage() (uint, error)
	PowerLimit() (uint, error)
	DefaultPowerLimit() (uint, error)
	EnforcedPowerLimit() (uint, error)
	PowerLimitConstraints() (minimum, maximum uint, err error)
	SetPowerLimit(limit uint) error
	EnergyConsumption() (uint64, error)
}

// Clocks is the clock frequency and throttling surface.
type Clocks interface {
	Clock(domain ClockDomain) (uint, error)
	MaxClock(domain ClockDomain) (uint, error)
	ApplicationsClock(domain ClockDomain) (uint, error)
	ClockAt(domain ClockDomain, id ClockID) (uint, error)
	MinMaxClockOfPState(domain ClockDomain, pstate PerfState) (minimum, maximum uint, err error)
	ClockEventReasons() (uint64, error)
	SupportedMemoryClocks() ([]uint, error)
	SupportedGraphicsClocks(memoryClockMHz uint) ([]uint, error)
	ViolationStatus(policy PerfPolicyType) (ViolationTime, error)
}

// PCIDomain is the PCI/PCIe location, link, throughput and CPU/NUMA affinity
// surface. It is named PCIDomain (rather than PCI) because the package-level PCI
// constructor builds a DeviceID from a PCI bus ID.
type PCIDomain interface {
	PCI() (PCIInfo, error)
	PCIeLink() (PCIeLinkInfo, error)
	PCIeThroughput(counter PcieUtilCounter) (uint, error)
	CPUAffinity() ([]uint64, error)
	CPUAffinityWithinScope(scope AffinityScope) ([]uint64, error)
	NUMAAffinity(scope AffinityScope) ([]uint64, error)
	CPUs() ([]int, error)
	SetCPUAffinity() error
	ClearCPUAffinity() error
	BusType() (BusType, error)
}

// ICN is the per-device ICN interconnect-link surface.
type ICN interface {
	ICNLinks() ([]*ICNLink, error)
	ICNLink(link uint) (*ICNLink, error)
	ICNCounters() (ICNCounters, error)
}

// Telemetry is the bulk field-value telemetry surface. Each sample carries its
// own status; a nil error does not imply every sample succeeded.
type Telemetry interface {
	FieldValues(fieldIDs []int) ([]FieldValue, error)
	FieldValuesForScope(fieldIDs []int, scopeID uint32) ([]FieldValue, error)
}

// ECC is the ECC mode and error-counter surface.
type ECC interface {
	ECCMode() (current, pending EnableState, err error)
	SetECCMode(mode EnableState) error
	DefaultECCMode() (EnableState, error)
	ECCErrors(kind ECCErrorKind, scope ECCScope) (uint64, error)
	ECCErrorsByLocation(kind ECCErrorKind, scope ECCScope) (ECCErrorCounts, error)
}

// Processes is the running-process and accounting surface.
type Processes interface {
	ComputeProcesses() ([]ProcessInfo, error)
	GraphicsProcesses() ([]ProcessInfo, error)
	MPSProcesses() ([]ProcessInfo, error)
	AccountingStats(pid uint) (AccountingStats, error)
	AccountingPids() ([]uint, error)
	AccountingMode() (EnableState, error)
	SetAccountingMode(mode EnableState) error
}

// MIG is the MIG mode, slice (GPU instance) and MIG-device navigation surface.
type MIG interface {
	MIGMode() (current, pending MIGMode, err error)
	SetMIGMode(mode MIGMode) (activation Status, err error)
	MaxSlices() (uint, error)
	CreateSlice(profile SliceProfile) (*Slice, error)
	CreateSliceWithPlacement(profile SliceProfile, placement SlicePlacement) (*Slice, error)
	Slices(profile SliceProfile) ([]*Slice, error)
	Slice(id uint) (*Slice, error)
	SliceProfileInfo(profile SliceProfile) (SliceProfileInfo, error)
	SliceRemainingCapacity(profile SliceProfile) (uint, error)
	IsMIGDevice() (bool, error)
	MIGDevice(index uint) (*Device, error)
	ParentDevice() (*Device, error)
	SliceID() (uint, error)
	ComputeSliceID() (uint, error)
}

// Fabric is the device fabric (multi-node interconnect) surface.
type Fabric interface {
	// Fabric returns the fabric state.
	//
	// Deprecated: the underlying hgmlDeviceGetGpuFabricInfo is deprecated in
	// HGML 13.0; the modern variant is not exported by the current library, so
	// no replacement is available yet.
	Fabric() (FabricInfo, error)
}

// Compile-time checks that *Device implements every domain interface.
var (
	_ Identity  = (*Device)(nil)
	_ Memory    = (*Device)(nil)
	_ Thermal   = (*Device)(nil)
	_ Power     = (*Device)(nil)
	_ Clocks    = (*Device)(nil)
	_ PCIDomain = (*Device)(nil)
	_ ICN       = (*Device)(nil)
	_ Telemetry = (*Device)(nil)
	_ ECC       = (*Device)(nil)
	_ Processes = (*Device)(nil)
	_ MIG       = (*Device)(nil)
	_ Fabric    = (*Device)(nil)
)
