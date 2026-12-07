/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "github.com/flytiger-eco/go-hgml/abi"

// The fakes below implement the abi interfaces by embedding them (so they
// satisfy the interface at compile time) and overriding the methods a test
// exercises with function fields. An overridden method whose field is nil
// panics, surfacing unexpected calls. Methods that are not overridden fall
// through to the nil embedded interface and also panic if called. This keeps the
// fakes small while making every test's expectations explicit.

type fakeInterface struct {
	abi.Interface
	initFn           func() abi.Status
	initWithFlagsFn  func(uint32) abi.Status
	shutdownFn       func() abi.Status
	deviceCountFn    func() (int, abi.Status)
	byIndexFn        func(int) (abi.Device, abi.Status)
	byUUIDFn         func(string) (abi.Device, abi.Status)
	bySerialFn       func(string) (abi.Device, abi.Status)
	byPCIFn          func(string) (abi.Device, abi.Status)
	driverVersionFn  func() (string, abi.Status)
	versionFn        func() (string, abi.Status)
	hggcVersionFn    func() (int, abi.Status)
	hicVersionFn     func() ([]abi.HwbcEntry, abi.Status)
	icnBwModeFn      func() (uint, abi.Status)
	setIcnBwModeFn   func(uint) abi.Status
	topologyGpuSetFn func(uint) ([]abi.Device, abi.Status)
	chassisCountFn   func() (uint, abi.Status)
	chassisByIndexFn func(uint) (abi.Chassis, abi.Status)
}

// Lifecycle methods default to OK when unset so tests that only exercise queries
// can still Open/Close without wiring lifecycle spies.
func (f *fakeInterface) Init() abi.Status {
	if f.initFn != nil {
		return f.initFn()
	}
	return abi.OK
}
func (f *fakeInterface) InitWithFlags(x uint32) abi.Status {
	if f.initWithFlagsFn != nil {
		return f.initWithFlagsFn(x)
	}
	return abi.OK
}
func (f *fakeInterface) Shutdown() abi.Status {
	if f.shutdownFn != nil {
		return f.shutdownFn()
	}
	return abi.OK
}
func (f *fakeInterface) DeviceGetCount() (int, abi.Status) { return f.deviceCountFn() }
func (f *fakeInterface) DeviceGetHandleByIndex(i int) (abi.Device, abi.Status) {
	return f.byIndexFn(i)
}
func (f *fakeInterface) DeviceGetHandleByUUID(s string) (abi.Device, abi.Status) {
	return f.byUUIDFn(s)
}
func (f *fakeInterface) DeviceGetHandleBySerial(s string) (abi.Device, abi.Status) {
	return f.bySerialFn(s)
}
func (f *fakeInterface) DeviceGetHandleByPciBusID(s string) (abi.Device, abi.Status) {
	return f.byPCIFn(s)
}
func (f *fakeInterface) SystemGetDriverVersion() (string, abi.Status) { return f.driverVersionFn() }
func (f *fakeInterface) SystemGetHGMLVersion() (string, abi.Status)   { return f.versionFn() }
func (f *fakeInterface) SystemGetHggcDriverVersionV2() (int, abi.Status) {
	return f.hggcVersionFn()
}
func (f *fakeInterface) SystemGetHicVersion() ([]abi.HwbcEntry, abi.Status) {
	return f.hicVersionFn()
}
func (f *fakeInterface) SystemGetIcnLinkBwMode() (uint, abi.Status) { return f.icnBwModeFn() }
func (f *fakeInterface) SystemSetIcnLinkBwMode(m uint) abi.Status   { return f.setIcnBwModeFn(m) }
func (f *fakeInterface) SystemGetTopologyGpuSet(c uint) ([]abi.Device, abi.Status) {
	return f.topologyGpuSetFn(c)
}
func (f *fakeInterface) ChassisGetCount() (uint, abi.Status) { return f.chassisCountFn() }
func (f *fakeInterface) ChassisGetHandleByIndex(i uint) (abi.Chassis, abi.Status) {
	return f.chassisByIndexFn(i)
}

type fakeDevice struct {
	abi.Device
	handle             abi.DeviceHandle
	indexFn            func() (int, abi.Status)
	uuidFn             func() (string, abi.Status)
	nameFn             func() (string, abi.Status)
	serialFn           func() (string, abi.Status)
	minorNumberFn      func() (uint, abi.Status)
	boardIDFn          func() (uint, abi.Status)
	boardPartNumberFn  func() (string, abi.Status)
	moduleIDFn         func() (uint, abi.Status)
	brandFn            func() (abi.Brand, abi.Status)
	architectureFn     func() (abi.DeviceArchitecture, abi.Status)
	attributesFn       func() (abi.DeviceAttributes, abi.Status)
	coreCountFn        func() (uint, abi.Status)
	memoryBusWidthFn   func() (uint, abi.Status)
	vbiosVersionFn     func() (string, abi.Status)
	inforomVersionFn   func(abi.InforomObject) (string, abi.Status)
	inforomImageFn     func() (string, abi.Status)
	multiGpuBoardFn    func() (bool, abi.Status)
	irqNumFn           func() (uint, abi.Status)
	displayModeFn      func() (abi.EnableState, abi.Status)
	displayActiveFn    func() (abi.EnableState, abi.Status)
	persistenceModeFn  func() (abi.EnableState, abi.Status)
	setPersistenceFn   func(abi.EnableState) abi.Status
	computeModeFn      func() (abi.ComputeMode, abi.Status)
	setComputeModeFn   func(abi.ComputeMode) abi.Status
	driverModelFn      func() (abi.DriverModel, abi.DriverModel, abi.Status)
	gomFn              func() (abi.GpuOperationMode, abi.GpuOperationMode, abi.Status)
	bridgeChipFn       func() (abi.BridgeChipHierarchy, abi.Status)
	pgpuMetadataFn     func() (string, abi.Status)
	c2cFn              func() (bool, abi.Status)
	hggcCapFn          func() (int, int, abi.Status)
	memoryV2Fn         func() (abi.MemoryInfoV2, abi.Status)
	bar1Fn             func() (abi.BAR1MemoryInfo, abi.Status)
	utilizationFn      func() (abi.Utilization, abi.Status)
	encoderUtilFn      func() (uint, uint, abi.Status)
	decoderUtilFn      func() (uint, uint, abi.Status)
	temperatureFn      func(abi.TemperatureSensors) (uint, abi.Status)
	tempThresholdFn    func(abi.TemperatureThreshold) (uint, abi.Status)
	thermalSettingsFn  func(uint) (abi.ThermalSettings, abi.Status)
	fanSpeedFn         func() (uint, abi.Status)
	fanSpeedV2Fn       func(uint) (uint, abi.Status)
	numFansFn          func() (uint, abi.Status)
	targetFanSpeedFn   func(uint) (uint, abi.Status)
	minMaxFanSpeedFn   func() (uint, uint, abi.Status)
	perfStateFn        func() (abi.PState, abi.Status)
	powerUsageFn       func() (uint, abi.Status)
	powerLimitFn       func() (uint, abi.Status)
	defaultPowerFn     func() (uint, abi.Status)
	enforcedPowerFn    func() (uint, abi.Status)
	powerConstraintsFn func() (uint, uint, abi.Status)
	setPowerLimitFn    func(uint) abi.Status
	energyFn           func() (uint64, abi.Status)
	clockInfoFn        func(abi.ClockType) (uint, abi.Status)
	maxClockFn         func(abi.ClockType) (uint, abi.Status)
	appsClockFn        func(abi.ClockType) (uint, abi.Status)
	clockFn            func(abi.ClockType, abi.ClockID) (uint, abi.Status)
	minMaxClockFn      func(abi.ClockType, abi.PState) (uint, uint, abi.Status)
	clockEventFn       func() (uint64, abi.Status)
	supportedMemFn     func() ([]uint, abi.Status)
	supportedGfxFn     func(uint) ([]uint, abi.Status)
	violationFn        func(abi.PerfPolicyType) (abi.ViolationTime, abi.Status)
	pciInfoFn          func() (abi.PciInfo, abi.Status)
	pcieGenFn          func() (uint, abi.Status)
	pcieWidthFn        func() (uint, abi.Status)
	pcieThroughputFn   func(abi.PcieUtilCounter) (uint, abi.Status)
	cpuAffinityFn      func(uint) ([]uint64, abi.Status)
	cpuAffinityScopeFn func(uint, abi.AffinityScope) ([]uint64, abi.Status)
	memoryAffinityFn   func(uint, abi.AffinityScope) ([]uint64, abi.Status)
	eccModeFn          func() (abi.EnableState, abi.EnableState, abi.Status)
	setEccModeFn       func(abi.EnableState) abi.Status
	totalEccFn         func(abi.MemoryErrorType, abi.EccCounterType) (uint64, abi.Status)
	detailedEccFn      func(abi.MemoryErrorType, abi.EccCounterType) (abi.EccErrorCounts, abi.Status)
	computeProcsFn     func() ([]abi.ProcessInfo, abi.Status)
	graphicsProcsFn    func() ([]abi.ProcessInfo, abi.Status)
	mpsProcsFn         func() ([]abi.ProcessInfo, abi.Status)
	accountingModeFn   func() (abi.EnableState, abi.Status)
	setAccountingFn    func(abi.EnableState) abi.Status
	accountingPidsFn   func() ([]uint, abi.Status)
	accountingStatsFn  func(uint) (abi.AccountingStats, abi.Status)
	fabricFn           func() (abi.GpuFabricInfo, abi.Status)
	migModeFn          func() (uint, uint, abi.Status)
	setMigModeFn       func(uint) (abi.Status, abi.Status)
	maxMigCountFn      func() (uint, abi.Status)
	createGpuInstFn    func(uint) (abi.Slice, abi.Status)
	createGpuPlaceFn   func(uint, abi.GpuInstancePlacement) (abi.Slice, abi.Status)
	gpuInstancesFn     func(uint) ([]abi.Slice, abi.Status)
	gpuInstanceByIDFn  func(uint) (abi.Slice, abi.Status)
	gpuProfileInfoFn   func(uint) (abi.GpuInstanceProfileInfo, abi.Status)
	gpuRemainingFn     func(uint) (uint, abi.Status)
	migDeviceByIndexFn func(uint) (abi.Device, abi.Status)
	isMigDeviceFn      func() (bool, abi.Status)
	parentDeviceFn     func() (abi.Device, abi.Status)
	gpuInstanceIDFn    func() (uint, abi.Status)
	computeInstIDFn    func() (uint, abi.Status)
	icnLinkStateFn     func(uint) (abi.EnableState, abi.Status)
	icnLinkFn          func(uint) abi.ICNLink
}

func (f *fakeDevice) Handle() abi.DeviceHandle                 { return f.handle }
func (f *fakeDevice) GetIndex() (int, abi.Status)              { return f.indexFn() }
func (f *fakeDevice) GetUUID() (string, abi.Status)            { return f.uuidFn() }
func (f *fakeDevice) GetName() (string, abi.Status)            { return f.nameFn() }
func (f *fakeDevice) GetSerial() (string, abi.Status)          { return f.serialFn() }
func (f *fakeDevice) GetMinorNumber() (uint, abi.Status)       { return f.minorNumberFn() }
func (f *fakeDevice) GetBoardID() (uint, abi.Status)           { return f.boardIDFn() }
func (f *fakeDevice) GetBoardPartNumber() (string, abi.Status) { return f.boardPartNumberFn() }
func (f *fakeDevice) GetModuleID() (uint, abi.Status)          { return f.moduleIDFn() }
func (f *fakeDevice) GetBrand() (abi.Brand, abi.Status)        { return f.brandFn() }
func (f *fakeDevice) GetArchitecture() (abi.DeviceArchitecture, abi.Status) {
	return f.architectureFn()
}
func (f *fakeDevice) GetAttributes() (abi.DeviceAttributes, abi.Status) { return f.attributesFn() }
func (f *fakeDevice) GetNumGpuCores() (uint, abi.Status)                { return f.coreCountFn() }
func (f *fakeDevice) GetMemoryBusWidth() (uint, abi.Status)             { return f.memoryBusWidthFn() }
func (f *fakeDevice) GetVbiosVersion() (string, abi.Status)             { return f.vbiosVersionFn() }
func (f *fakeDevice) GetInforomVersion(o abi.InforomObject) (string, abi.Status) {
	return f.inforomVersionFn(o)
}
func (f *fakeDevice) GetInforomImageVersion() (string, abi.Status) { return f.inforomImageFn() }
func (f *fakeDevice) GetMultiGpuBoard() (bool, abi.Status)         { return f.multiGpuBoardFn() }
func (f *fakeDevice) GetIrqNum() (uint, abi.Status)                { return f.irqNumFn() }
func (f *fakeDevice) GetDisplayMode() (abi.EnableState, abi.Status) {
	return f.displayModeFn()
}
func (f *fakeDevice) GetDisplayActive() (abi.EnableState, abi.Status) {
	return f.displayActiveFn()
}
func (f *fakeDevice) GetPersistenceMode() (abi.EnableState, abi.Status) {
	return f.persistenceModeFn()
}
func (f *fakeDevice) SetPersistenceMode(m abi.EnableState) abi.Status { return f.setPersistenceFn(m) }
func (f *fakeDevice) GetComputeMode() (abi.ComputeMode, abi.Status)   { return f.computeModeFn() }
func (f *fakeDevice) SetComputeMode(m abi.ComputeMode) abi.Status     { return f.setComputeModeFn(m) }
func (f *fakeDevice) GetDriverModel() (abi.DriverModel, abi.DriverModel, abi.Status) {
	return f.driverModelFn()
}
func (f *fakeDevice) GetGpuOperationMode() (abi.GpuOperationMode, abi.GpuOperationMode, abi.Status) {
	return f.gomFn()
}
func (f *fakeDevice) GetBridgeChipInfo() (abi.BridgeChipHierarchy, abi.Status) {
	return f.bridgeChipFn()
}
func (f *fakeDevice) GetPgpuMetadataString() (string, abi.Status) { return f.pgpuMetadataFn() }
func (f *fakeDevice) GetC2cModeInfo() (bool, abi.Status)          { return f.c2cFn() }
func (f *fakeDevice) GetHggcComputeCapability() (int, int, abi.Status) {
	return f.hggcCapFn()
}
func (f *fakeDevice) GetMemoryInfoV2() (abi.MemoryInfoV2, abi.Status) { return f.memoryV2Fn() }
func (f *fakeDevice) GetBAR1MemoryInfo() (abi.BAR1MemoryInfo, abi.Status) {
	return f.bar1Fn()
}
func (f *fakeDevice) GetUtilizationRates() (abi.Utilization, abi.Status) {
	return f.utilizationFn()
}
func (f *fakeDevice) GetEncoderUtilization() (uint, uint, abi.Status) { return f.encoderUtilFn() }
func (f *fakeDevice) GetDecoderUtilization() (uint, uint, abi.Status) { return f.decoderUtilFn() }
func (f *fakeDevice) GetTemperature(s abi.TemperatureSensors) (uint, abi.Status) {
	return f.temperatureFn(s)
}
func (f *fakeDevice) GetTemperatureThreshold(t abi.TemperatureThreshold) (uint, abi.Status) {
	return f.tempThresholdFn(t)
}
func (f *fakeDevice) GetThermalSettings(i uint) (abi.ThermalSettings, abi.Status) {
	return f.thermalSettingsFn(i)
}
func (f *fakeDevice) GetFanSpeed() (uint, abi.Status)             { return f.fanSpeedFn() }
func (f *fakeDevice) GetFanSpeedV2(i uint) (uint, abi.Status)     { return f.fanSpeedV2Fn(i) }
func (f *fakeDevice) GetNumFans() (uint, abi.Status)              { return f.numFansFn() }
func (f *fakeDevice) GetTargetFanSpeed(i uint) (uint, abi.Status) { return f.targetFanSpeedFn(i) }
func (f *fakeDevice) GetMinMaxFanSpeed() (uint, uint, abi.Status) { return f.minMaxFanSpeedFn() }
func (f *fakeDevice) GetPerformanceState() (abi.PState, abi.Status) {
	return f.perfStateFn()
}
func (f *fakeDevice) GetPowerUsage() (uint, abi.Status) { return f.powerUsageFn() }
func (f *fakeDevice) GetPowerManagementLimit() (uint, abi.Status) {
	return f.powerLimitFn()
}
func (f *fakeDevice) GetPowerManagementDefaultLimit() (uint, abi.Status) {
	return f.defaultPowerFn()
}
func (f *fakeDevice) GetEnforcedPowerLimit() (uint, abi.Status) { return f.enforcedPowerFn() }
func (f *fakeDevice) GetPowerManagementLimitConstraints() (uint, uint, abi.Status) {
	return f.powerConstraintsFn()
}
func (f *fakeDevice) SetPowerManagementLimit(l uint) abi.Status { return f.setPowerLimitFn(l) }
func (f *fakeDevice) GetTotalEnergyConsumption() (uint64, abi.Status) {
	return f.energyFn()
}
func (f *fakeDevice) GetClockInfo(c abi.ClockType) (uint, abi.Status) { return f.clockInfoFn(c) }
func (f *fakeDevice) GetMaxClockInfo(c abi.ClockType) (uint, abi.Status) {
	return f.maxClockFn(c)
}
func (f *fakeDevice) GetApplicationsClock(c abi.ClockType) (uint, abi.Status) {
	return f.appsClockFn(c)
}
func (f *fakeDevice) GetClock(c abi.ClockType, id abi.ClockID) (uint, abi.Status) {
	return f.clockFn(c, id)
}
func (f *fakeDevice) GetMinMaxClockOfPState(c abi.ClockType, p abi.PState) (uint, uint, abi.Status) {
	return f.minMaxClockFn(c, p)
}
func (f *fakeDevice) GetCurrentClocksEventReasons() (uint64, abi.Status) {
	return f.clockEventFn()
}
func (f *fakeDevice) GetSupportedMemoryClocks() ([]uint, abi.Status) { return f.supportedMemFn() }
func (f *fakeDevice) GetSupportedGraphicsClocks(m uint) ([]uint, abi.Status) {
	return f.supportedGfxFn(m)
}
func (f *fakeDevice) GetViolationStatus(p abi.PerfPolicyType) (abi.ViolationTime, abi.Status) {
	return f.violationFn(p)
}
func (f *fakeDevice) GetPciInfo() (abi.PciInfo, abi.Status) { return f.pciInfoFn() }
func (f *fakeDevice) GetCurrPcieLinkGeneration() (uint, abi.Status) {
	return f.pcieGenFn()
}
func (f *fakeDevice) GetCurrPcieLinkWidth() (uint, abi.Status) { return f.pcieWidthFn() }
func (f *fakeDevice) GetPcieThroughput(c abi.PcieUtilCounter) (uint, abi.Status) {
	return f.pcieThroughputFn(c)
}
func (f *fakeDevice) GetCPUAffinity(n uint) ([]uint64, abi.Status) { return f.cpuAffinityFn(n) }
func (f *fakeDevice) GetCPUAffinityWithinScope(n uint, s abi.AffinityScope) ([]uint64, abi.Status) {
	return f.cpuAffinityScopeFn(n, s)
}
func (f *fakeDevice) GetMemoryAffinity(n uint, s abi.AffinityScope) ([]uint64, abi.Status) {
	return f.memoryAffinityFn(n, s)
}
func (f *fakeDevice) GetEccMode() (abi.EnableState, abi.EnableState, abi.Status) {
	return f.eccModeFn()
}
func (f *fakeDevice) SetEccMode(m abi.EnableState) abi.Status { return f.setEccModeFn(m) }
func (f *fakeDevice) GetTotalEccErrors(k abi.MemoryErrorType, c abi.EccCounterType) (uint64, abi.Status) {
	return f.totalEccFn(k, c)
}
func (f *fakeDevice) GetDetailedEccErrors(k abi.MemoryErrorType, c abi.EccCounterType) (abi.EccErrorCounts, abi.Status) {
	return f.detailedEccFn(k, c)
}
func (f *fakeDevice) GetComputeRunningProcesses() ([]abi.ProcessInfo, abi.Status) {
	return f.computeProcsFn()
}
func (f *fakeDevice) GetGraphicsRunningProcesses() ([]abi.ProcessInfo, abi.Status) {
	return f.graphicsProcsFn()
}
func (f *fakeDevice) GetMPSComputeRunningProcesses() ([]abi.ProcessInfo, abi.Status) {
	return f.mpsProcsFn()
}
func (f *fakeDevice) GetAccountingMode() (abi.EnableState, abi.Status) {
	return f.accountingModeFn()
}
func (f *fakeDevice) SetAccountingMode(m abi.EnableState) abi.Status { return f.setAccountingFn(m) }
func (f *fakeDevice) GetAccountingPids() ([]uint, abi.Status)        { return f.accountingPidsFn() }
func (f *fakeDevice) GetAccountingStats(pid uint) (abi.AccountingStats, abi.Status) {
	return f.accountingStatsFn(pid)
}
func (f *fakeDevice) GetGpuFabricInfo() (abi.GpuFabricInfo, abi.Status) { return f.fabricFn() }
func (f *fakeDevice) GetMigMode() (uint, uint, abi.Status)              { return f.migModeFn() }
func (f *fakeDevice) SetMigMode(m uint) (abi.Status, abi.Status)        { return f.setMigModeFn(m) }
func (f *fakeDevice) GetMaxMigDeviceCount() (uint, abi.Status)          { return f.maxMigCountFn() }
func (f *fakeDevice) CreateGpuInstance(p uint) (abi.Slice, abi.Status)  { return f.createGpuInstFn(p) }
func (f *fakeDevice) CreateGpuInstanceWithPlacement(p uint, pl abi.GpuInstancePlacement) (abi.Slice, abi.Status) {
	return f.createGpuPlaceFn(p, pl)
}
func (f *fakeDevice) GetGpuInstances(p uint) ([]abi.Slice, abi.Status) { return f.gpuInstancesFn(p) }
func (f *fakeDevice) GetGpuInstanceByID(id uint) (abi.Slice, abi.Status) {
	return f.gpuInstanceByIDFn(id)
}
func (f *fakeDevice) GetGpuInstanceProfileInfo(p uint) (abi.GpuInstanceProfileInfo, abi.Status) {
	return f.gpuProfileInfoFn(p)
}
func (f *fakeDevice) GetGpuInstanceRemainingCapacity(p uint) (uint, abi.Status) {
	return f.gpuRemainingFn(p)
}
func (f *fakeDevice) GetMigDeviceHandleByIndex(i uint) (abi.Device, abi.Status) {
	return f.migDeviceByIndexFn(i)
}
func (f *fakeDevice) IsMigDeviceHandle() (bool, abi.Status) { return f.isMigDeviceFn() }
func (f *fakeDevice) GetDeviceHandleFromMigDeviceHandle() (abi.Device, abi.Status) {
	return f.parentDeviceFn()
}
func (f *fakeDevice) GetGpuInstanceID() (uint, abi.Status)     { return f.gpuInstanceIDFn() }
func (f *fakeDevice) GetComputeInstanceID() (uint, abi.Status) { return f.computeInstIDFn() }
func (f *fakeDevice) GetIcnLinkState(i uint) (abi.EnableState, abi.Status) {
	return f.icnLinkStateFn(i)
}
func (f *fakeDevice) ICNLink(i uint) abi.ICNLink { return f.icnLinkFn(i) }

type fakeSlice struct {
	abi.Slice
	infoFn          func() (abi.GpuInstanceInfo, abi.Status)
	destroyFn       func() abi.Status
	compProfileFn   func(uint, uint) (abi.ComputeInstanceProfileInfo, abi.Status)
	compRemainingFn func(uint) (uint, abi.Status)
	createCompFn    func(uint) (abi.ComputeSlice, abi.Status)
	compInstancesFn func(uint) ([]abi.ComputeSlice, abi.Status)
	compByIDFn      func(uint) (abi.ComputeSlice, abi.Status)
}

func (f *fakeSlice) GetInfo() (abi.GpuInstanceInfo, abi.Status) { return f.infoFn() }
func (f *fakeSlice) Destroy() abi.Status                        { return f.destroyFn() }
func (f *fakeSlice) GetComputeInstanceProfileInfo(p, e uint) (abi.ComputeInstanceProfileInfo, abi.Status) {
	return f.compProfileFn(p, e)
}
func (f *fakeSlice) GetComputeInstanceRemainingCapacity(p uint) (uint, abi.Status) {
	return f.compRemainingFn(p)
}
func (f *fakeSlice) CreateComputeInstance(p uint) (abi.ComputeSlice, abi.Status) {
	return f.createCompFn(p)
}
func (f *fakeSlice) GetComputeInstances(p uint) ([]abi.ComputeSlice, abi.Status) {
	return f.compInstancesFn(p)
}
func (f *fakeSlice) GetComputeInstanceByID(id uint) (abi.ComputeSlice, abi.Status) {
	return f.compByIDFn(id)
}

type fakeComputeSlice struct {
	abi.ComputeSlice
	infoFn    func() (abi.ComputeInstanceInfo, abi.Status)
	destroyFn func() abi.Status
}

func (f *fakeComputeSlice) GetInfo() (abi.ComputeInstanceInfo, abi.Status) { return f.infoFn() }
func (f *fakeComputeSlice) Destroy() abi.Status                            { return f.destroyFn() }

type fakeChassis struct {
	abi.Chassis
	unitInfoFn  func() (abi.UnitInfo, abi.Status)
	ledStateFn  func() (abi.LedState, abi.Status)
	setLedFn    func(abi.LedColor) abi.Status
	psuInfoFn   func() (abi.PSUInfo, abi.Status)
	tempFn      func(uint) (uint, abi.Status)
	fanSpeedsFn func() (abi.UnitFanSpeeds, abi.Status)
	devicesFn   func() ([]abi.Device, abi.Status)
}

func (f *fakeChassis) GetUnitInfo() (abi.UnitInfo, abi.Status)  { return f.unitInfoFn() }
func (f *fakeChassis) GetLedState() (abi.LedState, abi.Status)  { return f.ledStateFn() }
func (f *fakeChassis) SetLedState(c abi.LedColor) abi.Status    { return f.setLedFn(c) }
func (f *fakeChassis) GetPsuInfo() (abi.PSUInfo, abi.Status)    { return f.psuInfoFn() }
func (f *fakeChassis) GetTemperature(t uint) (uint, abi.Status) { return f.tempFn(t) }
func (f *fakeChassis) GetFanSpeedInfo() (abi.UnitFanSpeeds, abi.Status) {
	return f.fanSpeedsFn()
}
func (f *fakeChassis) GetDevices() ([]abi.Device, abi.Status) { return f.devicesFn() }

type fakeICNLink struct {
	abi.ICNLink
	upFn         func() (abi.EnableState, abi.Status)
	versionFn    func() (uint, abi.Status)
	supportsFn   func(abi.IcnLinkCapability) (bool, abi.Status)
	errorCountFn func(abi.IcnLinkErrorCounter) (uint64, abi.Status)
	resetErrFn   func() abi.Status
	remotePCIFn  func() (abi.PciInfo, abi.Status)
	remoteTypeFn func() (abi.IcnLinkDeviceType, abi.Status)
	utilFn       func(uint) (uint64, uint64, abi.Status)
	utilCtrlFn   func(uint) (abi.IcnLinkUtilizationControl, abi.Status)
	setUtilFn    func(uint, abi.IcnLinkUtilizationControl, bool) abi.Status
	lowPowerFn   func(uint) abi.Status
}

func (f *fakeICNLink) Up() (abi.EnableState, abi.Status) { return f.upFn() }
func (f *fakeICNLink) Version() (uint, abi.Status)       { return f.versionFn() }
func (f *fakeICNLink) Supports(c abi.IcnLinkCapability) (bool, abi.Status) {
	return f.supportsFn(c)
}
func (f *fakeICNLink) ErrorCount(c abi.IcnLinkErrorCounter) (uint64, abi.Status) {
	return f.errorCountFn(c)
}
func (f *fakeICNLink) ResetErrors() abi.Status              { return f.resetErrFn() }
func (f *fakeICNLink) RemotePCI() (abi.PciInfo, abi.Status) { return f.remotePCIFn() }
func (f *fakeICNLink) RemoteType() (abi.IcnLinkDeviceType, abi.Status) {
	return f.remoteTypeFn()
}
func (f *fakeICNLink) Utilization(c uint) (uint64, uint64, abi.Status) { return f.utilFn(c) }
func (f *fakeICNLink) UtilizationControl(c uint) (abi.IcnLinkUtilizationControl, abi.Status) {
	return f.utilCtrlFn(c)
}
func (f *fakeICNLink) SetUtilizationControl(c uint, ctrl abi.IcnLinkUtilizationControl, r bool) abi.Status {
	return f.setUtilFn(c, ctrl, r)
}
func (f *fakeICNLink) SetLowPowerThreshold(t uint) abi.Status { return f.lowPowerFn(t) }
