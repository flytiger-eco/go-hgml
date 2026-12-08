/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest

import "github.com/flytiger-eco/go-hgml/abi"

// Device is a function-field test double for abi.Device (a whole card
// or MIG device). Each FooFunc field supplies the implementation of method
// Foo; a nil field panics with a message naming the field. The zero value is
// ready to use: every method panics until its field is set. NewDevice presets
// a fake handle and identity defaults.
type Device struct {
	HandleFunc                             func() abi.DeviceHandle
	GetIndexFunc                           func() (int, abi.Status)
	GetUUIDFunc                            func() (string, abi.Status)
	GetNameFunc                            func() (string, abi.Status)
	GetSerialFunc                          func() (string, abi.Status)
	GetMinorNumberFunc                     func() (uint, abi.Status)
	GetBoardIDFunc                         func() (uint, abi.Status)
	GetBoardPartNumberFunc                 func() (string, abi.Status)
	GetModuleIDFunc                        func() (uint, abi.Status)
	GetBrandFunc                           func() (abi.Brand, abi.Status)
	GetArchitectureFunc                    func() (abi.DeviceArchitecture, abi.Status)
	GetAttributesFunc                      func() (abi.DeviceAttributes, abi.Status)
	GetNumGpuCoresFunc                     func() (uint, abi.Status)
	GetMemoryBusWidthFunc                  func() (uint, abi.Status)
	GetVbiosVersionFunc                    func() (string, abi.Status)
	GetInforomVersionFunc                  func(abi.InforomObject) (string, abi.Status)
	GetInforomImageVersionFunc             func() (string, abi.Status)
	GetMultiGpuBoardFunc                   func() (bool, abi.Status)
	GetIrqNumFunc                          func() (uint, abi.Status)
	GetDisplayModeFunc                     func() (abi.EnableState, abi.Status)
	GetDisplayActiveFunc                   func() (abi.EnableState, abi.Status)
	GetPersistenceModeFunc                 func() (abi.EnableState, abi.Status)
	SetPersistenceModeFunc                 func(abi.EnableState) abi.Status
	GetComputeModeFunc                     func() (abi.ComputeMode, abi.Status)
	SetComputeModeFunc                     func(abi.ComputeMode) abi.Status
	GetDriverModelFunc                     func() (abi.DriverModel, abi.DriverModel, abi.Status)
	GetGpuOperationModeFunc                func() (abi.GpuOperationMode, abi.GpuOperationMode, abi.Status)
	GetBridgeChipInfoFunc                  func() (abi.BridgeChipHierarchy, abi.Status)
	GetPgpuMetadataStringFunc              func() (string, abi.Status)
	GetC2cModeInfoFunc                     func() (bool, abi.Status)
	GetHggcComputeCapabilityFunc           func() (int, int, abi.Status)
	GetMemoryInfoFunc                      func() (abi.MemoryInfo, abi.Status)
	GetMemoryInfoV2Func                    func() (abi.MemoryInfoV2, abi.Status)
	GetBAR1MemoryInfoFunc                  func() (abi.BAR1MemoryInfo, abi.Status)
	GetUtilizationRatesFunc                func() (abi.Utilization, abi.Status)
	GetEncoderUtilizationFunc              func() (uint, uint, abi.Status)
	GetDecoderUtilizationFunc              func() (uint, uint, abi.Status)
	GetTemperatureFunc                     func(abi.TemperatureSensors) (uint, abi.Status)
	GetTemperatureThresholdFunc            func(abi.TemperatureThreshold) (uint, abi.Status)
	GetThermalSettingsFunc                 func(uint) (abi.ThermalSettings, abi.Status)
	GetFanSpeedFunc                        func() (uint, abi.Status)
	GetFanSpeedV2Func                      func(uint) (uint, abi.Status)
	GetNumFansFunc                         func() (uint, abi.Status)
	GetTargetFanSpeedFunc                  func(uint) (uint, abi.Status)
	GetMinMaxFanSpeedFunc                  func() (uint, uint, abi.Status)
	GetPerformanceStateFunc                func() (abi.PState, abi.Status)
	GetPowerUsageFunc                      func() (uint, abi.Status)
	GetPowerManagementLimitFunc            func() (uint, abi.Status)
	GetPowerManagementDefaultLimitFunc     func() (uint, abi.Status)
	GetEnforcedPowerLimitFunc              func() (uint, abi.Status)
	GetPowerManagementLimitConstraintsFunc func() (uint, uint, abi.Status)
	SetPowerManagementLimitFunc            func(uint) abi.Status
	GetTotalEnergyConsumptionFunc          func() (uint64, abi.Status)
	GetClockInfoFunc                       func(abi.ClockType) (uint, abi.Status)
	GetMaxClockInfoFunc                    func(abi.ClockType) (uint, abi.Status)
	GetApplicationsClockFunc               func(abi.ClockType) (uint, abi.Status)
	GetClockFunc                           func(abi.ClockType, abi.ClockID) (uint, abi.Status)
	GetMinMaxClockOfPStateFunc             func(abi.ClockType, abi.PState) (uint, uint, abi.Status)
	GetCurrentClocksEventReasonsFunc       func() (uint64, abi.Status)
	GetSupportedMemoryClocksFunc           func() ([]uint, abi.Status)
	GetSupportedGraphicsClocksFunc         func(uint) ([]uint, abi.Status)
	GetViolationStatusFunc                 func(abi.PerfPolicyType) (abi.ViolationTime, abi.Status)
	GetPciInfoFunc                         func() (abi.PciInfo, abi.Status)
	GetCurrPcieLinkGenerationFunc          func() (uint, abi.Status)
	GetCurrPcieLinkWidthFunc               func() (uint, abi.Status)
	GetMaxPcieLinkGenerationFunc           func() (uint, abi.Status)
	GetGpuMaxPcieLinkGenerationFunc        func() (uint, abi.Status)
	GetMaxPcieLinkWidthFunc                func() (uint, abi.Status)
	GetPcieLinkMaxSpeedFunc                func() (uint, abi.Status)
	GetPcieSpeedFunc                       func() (uint, abi.Status)
	GetPcieThroughputFunc                  func(abi.PcieUtilCounter) (uint, abi.Status)
	GetPcieReplayCounterFunc               func() (uint, abi.Status)
	GetCPUAffinityFunc                     func(uint) ([]uint64, abi.Status)
	GetCPUAffinityWithinScopeFunc          func(uint, abi.AffinityScope) ([]uint64, abi.Status)
	GetMemoryAffinityFunc                  func(uint, abi.AffinityScope) ([]uint64, abi.Status)
	GetIcnLinkStateFunc                    func(uint) (abi.EnableState, abi.Status)
	GetFieldValuesFunc                     func([]int) ([]abi.FieldValue, abi.Status)
	GetFieldValuesForScopeFunc             func([]int, uint32) ([]abi.FieldValue, abi.Status)
	GetIcnLinkVersionFunc                  func(uint) (uint, abi.Status)
	GetIcnLinkCapabilityFunc               func(uint, abi.IcnLinkCapability) (bool, abi.Status)
	GetIcnLinkErrorCounterFunc             func(uint, abi.IcnLinkErrorCounter) (uint64, abi.Status)
	ResetIcnLinkErrorCountersFunc          func(uint) abi.Status
	GetIcnLinkUtilizationCounterFunc       func(uint, uint) (uint64, uint64, abi.Status)
	GetIcnLinkUtilizationControlFunc       func(uint, uint) (abi.IcnLinkUtilizationControl, abi.Status)
	SetIcnLinkUtilizationControlFunc       func(uint, uint, abi.IcnLinkUtilizationControl, bool) abi.Status
	FreezeIcnLinkUtilizationCounterFunc    func(uint, uint, abi.EnableState) abi.Status
	ResetIcnLinkUtilizationCounterFunc     func(uint, uint) abi.Status
	GetIcnLinkRemotePciInfoFunc            func(uint) (abi.PciInfo, abi.Status)
	GetIcnLinkRemoteDeviceTypeFunc         func(uint) (abi.IcnLinkDeviceType, abi.Status)
	SetIcnLinkDeviceLowPowerThresholdFunc  func(uint) abi.Status
	ICNLinkFunc                            func(uint) abi.ICNLink
	GetTopologyCommonAncestorFunc          func(abi.Device) (abi.TopologyLevel, abi.Status)
	GetTopologyNearestGpusFunc             func(abi.TopologyLevel) ([]abi.Device, abi.Status)
	GetP2PStatusFunc                       func(abi.Device, abi.P2PCapsIndex) (abi.P2PStatus, abi.Status)
	GetEccModeFunc                         func() (abi.EnableState, abi.EnableState, abi.Status)
	SetEccModeFunc                         func(abi.EnableState) abi.Status
	GetTotalEccErrorsFunc                  func(abi.MemoryErrorType, abi.EccCounterType) (uint64, abi.Status)
	GetDetailedEccErrorsFunc               func(abi.MemoryErrorType, abi.EccCounterType) (abi.EccErrorCounts, abi.Status)
	GetMemoryErrorCounterFunc              func(abi.MemoryErrorType, abi.EccCounterType, abi.MemoryLocation) (uint64, abi.Status)
	ClearEccErrorCountsFunc                func(abi.EccCounterType) abi.Status
	GetComputeRunningProcessesFunc         func() ([]abi.ProcessInfo, abi.Status)
	GetGraphicsRunningProcessesFunc        func() ([]abi.ProcessInfo, abi.Status)
	GetMPSComputeRunningProcessesFunc      func() ([]abi.ProcessInfo, abi.Status)
	GetAccountingModeFunc                  func() (abi.EnableState, abi.Status)
	SetAccountingModeFunc                  func(abi.EnableState) abi.Status
	GetAccountingPidsFunc                  func() ([]uint, abi.Status)
	GetAccountingStatsFunc                 func(uint) (abi.AccountingStats, abi.Status)
	GetAccountingBufferSizeFunc            func() (uint, abi.Status)
	ClearAccountingPidsFunc                func() abi.Status
	GetMigModeFunc                         func() (uint, uint, abi.Status)
	SetMigModeFunc                         func(uint) (abi.Status, abi.Status)
	GetMaxMigDeviceCountFunc               func() (uint, abi.Status)
	GetMigDeviceHandleByIndexFunc          func(uint) (abi.Device, abi.Status)
	IsMigDeviceHandleFunc                  func() (bool, abi.Status)
	GetDeviceHandleFromMigDeviceHandleFunc func() (abi.Device, abi.Status)
	GetGpuInstanceIDFunc                   func() (uint, abi.Status)
	GetComputeInstanceIDFunc               func() (uint, abi.Status)
	GetGpuInstanceProfileInfoFunc          func(uint) (abi.GpuInstanceProfileInfo, abi.Status)
	GetGpuInstanceRemainingCapacityFunc    func(uint) (uint, abi.Status)
	CreateGpuInstanceFunc                  func(uint) (abi.Slice, abi.Status)
	CreateGpuInstanceWithPlacementFunc     func(uint, abi.GpuInstancePlacement) (abi.Slice, abi.Status)
	GetGpuInstancesFunc                    func(uint) ([]abi.Slice, abi.Status)
	GetGpuInstanceByIDFunc                 func(uint) (abi.Slice, abi.Status)
	GetGpuFabricInfoFunc                   func() (abi.GpuFabricInfo, abi.Status)
}

// Compile-time interface compliance check.
var _ abi.Device = (*Device)(nil)

// NewDevice returns a Device with a nonzero fake handle and deterministic
// identity defaults, all returning abi.OK: Handle returns 1; GetIndex returns
// 0; GetUUID returns "GPU-00000000-0000-0000-0000-000000000000"; GetName
// returns "hgmtest PPU"; GetSerial returns "HGMTEST0". All other fields are
// nil and panic when called.
func NewDevice() *Device {
	return &Device{
		HandleFunc:    func() abi.DeviceHandle { return 1 },
		GetIndexFunc:  func() (int, abi.Status) { return 0, abi.OK },
		GetUUIDFunc:   func() (string, abi.Status) { return "GPU-00000000-0000-0000-0000-000000000000", abi.OK },
		GetNameFunc:   func() (string, abi.Status) { return "hgmtest PPU", abi.OK },
		GetSerialFunc: func() (string, abi.Status) { return "HGMTEST0", abi.OK },
	}
}

// Handle delegates to HandleFunc.
func (d *Device) Handle() abi.DeviceHandle {
	if d.HandleFunc == nil {
		panic("hgmtest: Device.HandleFunc not set")
	}
	return d.HandleFunc()
}

// GetIndex delegates to GetIndexFunc.
func (d *Device) GetIndex() (int, abi.Status) {
	if d.GetIndexFunc == nil {
		panic("hgmtest: Device.GetIndexFunc not set")
	}
	return d.GetIndexFunc()
}

// GetUUID delegates to GetUUIDFunc.
func (d *Device) GetUUID() (string, abi.Status) {
	if d.GetUUIDFunc == nil {
		panic("hgmtest: Device.GetUUIDFunc not set")
	}
	return d.GetUUIDFunc()
}

// GetName delegates to GetNameFunc.
func (d *Device) GetName() (string, abi.Status) {
	if d.GetNameFunc == nil {
		panic("hgmtest: Device.GetNameFunc not set")
	}
	return d.GetNameFunc()
}

// GetSerial delegates to GetSerialFunc.
func (d *Device) GetSerial() (string, abi.Status) {
	if d.GetSerialFunc == nil {
		panic("hgmtest: Device.GetSerialFunc not set")
	}
	return d.GetSerialFunc()
}

// GetMinorNumber delegates to GetMinorNumberFunc.
func (d *Device) GetMinorNumber() (uint, abi.Status) {
	if d.GetMinorNumberFunc == nil {
		panic("hgmtest: Device.GetMinorNumberFunc not set")
	}
	return d.GetMinorNumberFunc()
}

// GetBoardID delegates to GetBoardIDFunc.
func (d *Device) GetBoardID() (uint, abi.Status) {
	if d.GetBoardIDFunc == nil {
		panic("hgmtest: Device.GetBoardIDFunc not set")
	}
	return d.GetBoardIDFunc()
}

// GetBoardPartNumber delegates to GetBoardPartNumberFunc.
func (d *Device) GetBoardPartNumber() (string, abi.Status) {
	if d.GetBoardPartNumberFunc == nil {
		panic("hgmtest: Device.GetBoardPartNumberFunc not set")
	}
	return d.GetBoardPartNumberFunc()
}

// GetModuleID delegates to GetModuleIDFunc.
func (d *Device) GetModuleID() (uint, abi.Status) {
	if d.GetModuleIDFunc == nil {
		panic("hgmtest: Device.GetModuleIDFunc not set")
	}
	return d.GetModuleIDFunc()
}

// GetBrand delegates to GetBrandFunc.
func (d *Device) GetBrand() (abi.Brand, abi.Status) {
	if d.GetBrandFunc == nil {
		panic("hgmtest: Device.GetBrandFunc not set")
	}
	return d.GetBrandFunc()
}

// GetArchitecture delegates to GetArchitectureFunc.
func (d *Device) GetArchitecture() (abi.DeviceArchitecture, abi.Status) {
	if d.GetArchitectureFunc == nil {
		panic("hgmtest: Device.GetArchitectureFunc not set")
	}
	return d.GetArchitectureFunc()
}

// GetAttributes delegates to GetAttributesFunc.
func (d *Device) GetAttributes() (abi.DeviceAttributes, abi.Status) {
	if d.GetAttributesFunc == nil {
		panic("hgmtest: Device.GetAttributesFunc not set")
	}
	return d.GetAttributesFunc()
}

// GetNumGpuCores delegates to GetNumGpuCoresFunc.
func (d *Device) GetNumGpuCores() (uint, abi.Status) {
	if d.GetNumGpuCoresFunc == nil {
		panic("hgmtest: Device.GetNumGpuCoresFunc not set")
	}
	return d.GetNumGpuCoresFunc()
}

// GetMemoryBusWidth delegates to GetMemoryBusWidthFunc.
func (d *Device) GetMemoryBusWidth() (uint, abi.Status) {
	if d.GetMemoryBusWidthFunc == nil {
		panic("hgmtest: Device.GetMemoryBusWidthFunc not set")
	}
	return d.GetMemoryBusWidthFunc()
}

// GetVbiosVersion delegates to GetVbiosVersionFunc.
func (d *Device) GetVbiosVersion() (string, abi.Status) {
	if d.GetVbiosVersionFunc == nil {
		panic("hgmtest: Device.GetVbiosVersionFunc not set")
	}
	return d.GetVbiosVersionFunc()
}

// GetInforomVersion delegates to GetInforomVersionFunc.
func (d *Device) GetInforomVersion(object abi.InforomObject) (string, abi.Status) {
	if d.GetInforomVersionFunc == nil {
		panic("hgmtest: Device.GetInforomVersionFunc not set")
	}
	return d.GetInforomVersionFunc(object)
}

// GetInforomImageVersion delegates to GetInforomImageVersionFunc.
func (d *Device) GetInforomImageVersion() (string, abi.Status) {
	if d.GetInforomImageVersionFunc == nil {
		panic("hgmtest: Device.GetInforomImageVersionFunc not set")
	}
	return d.GetInforomImageVersionFunc()
}

// GetMultiGpuBoard delegates to GetMultiGpuBoardFunc.
func (d *Device) GetMultiGpuBoard() (bool, abi.Status) {
	if d.GetMultiGpuBoardFunc == nil {
		panic("hgmtest: Device.GetMultiGpuBoardFunc not set")
	}
	return d.GetMultiGpuBoardFunc()
}

// GetIrqNum delegates to GetIrqNumFunc.
func (d *Device) GetIrqNum() (uint, abi.Status) {
	if d.GetIrqNumFunc == nil {
		panic("hgmtest: Device.GetIrqNumFunc not set")
	}
	return d.GetIrqNumFunc()
}

// GetDisplayMode delegates to GetDisplayModeFunc.
func (d *Device) GetDisplayMode() (abi.EnableState, abi.Status) {
	if d.GetDisplayModeFunc == nil {
		panic("hgmtest: Device.GetDisplayModeFunc not set")
	}
	return d.GetDisplayModeFunc()
}

// GetDisplayActive delegates to GetDisplayActiveFunc.
func (d *Device) GetDisplayActive() (abi.EnableState, abi.Status) {
	if d.GetDisplayActiveFunc == nil {
		panic("hgmtest: Device.GetDisplayActiveFunc not set")
	}
	return d.GetDisplayActiveFunc()
}

// GetPersistenceMode delegates to GetPersistenceModeFunc.
func (d *Device) GetPersistenceMode() (abi.EnableState, abi.Status) {
	if d.GetPersistenceModeFunc == nil {
		panic("hgmtest: Device.GetPersistenceModeFunc not set")
	}
	return d.GetPersistenceModeFunc()
}

// SetPersistenceMode delegates to SetPersistenceModeFunc.
func (d *Device) SetPersistenceMode(mode abi.EnableState) abi.Status {
	if d.SetPersistenceModeFunc == nil {
		panic("hgmtest: Device.SetPersistenceModeFunc not set")
	}
	return d.SetPersistenceModeFunc(mode)
}

// GetComputeMode delegates to GetComputeModeFunc.
func (d *Device) GetComputeMode() (abi.ComputeMode, abi.Status) {
	if d.GetComputeModeFunc == nil {
		panic("hgmtest: Device.GetComputeModeFunc not set")
	}
	return d.GetComputeModeFunc()
}

// SetComputeMode delegates to SetComputeModeFunc.
func (d *Device) SetComputeMode(mode abi.ComputeMode) abi.Status {
	if d.SetComputeModeFunc == nil {
		panic("hgmtest: Device.SetComputeModeFunc not set")
	}
	return d.SetComputeModeFunc(mode)
}

// GetDriverModel delegates to GetDriverModelFunc.
func (d *Device) GetDriverModel() (current, pending abi.DriverModel, ret abi.Status) {
	if d.GetDriverModelFunc == nil {
		panic("hgmtest: Device.GetDriverModelFunc not set")
	}
	return d.GetDriverModelFunc()
}

// GetGpuOperationMode delegates to GetGpuOperationModeFunc.
func (d *Device) GetGpuOperationMode() (current, pending abi.GpuOperationMode, ret abi.Status) {
	if d.GetGpuOperationModeFunc == nil {
		panic("hgmtest: Device.GetGpuOperationModeFunc not set")
	}
	return d.GetGpuOperationModeFunc()
}

// GetBridgeChipInfo delegates to GetBridgeChipInfoFunc.
func (d *Device) GetBridgeChipInfo() (abi.BridgeChipHierarchy, abi.Status) {
	if d.GetBridgeChipInfoFunc == nil {
		panic("hgmtest: Device.GetBridgeChipInfoFunc not set")
	}
	return d.GetBridgeChipInfoFunc()
}

// GetPgpuMetadataString delegates to GetPgpuMetadataStringFunc.
func (d *Device) GetPgpuMetadataString() (string, abi.Status) {
	if d.GetPgpuMetadataStringFunc == nil {
		panic("hgmtest: Device.GetPgpuMetadataStringFunc not set")
	}
	return d.GetPgpuMetadataStringFunc()
}

// GetC2cModeInfo delegates to GetC2cModeInfoFunc.
func (d *Device) GetC2cModeInfo() (bool, abi.Status) {
	if d.GetC2cModeInfoFunc == nil {
		panic("hgmtest: Device.GetC2cModeInfoFunc not set")
	}
	return d.GetC2cModeInfoFunc()
}

// GetHggcComputeCapability delegates to GetHggcComputeCapabilityFunc.
func (d *Device) GetHggcComputeCapability() (major, minor int, ret abi.Status) {
	if d.GetHggcComputeCapabilityFunc == nil {
		panic("hgmtest: Device.GetHggcComputeCapabilityFunc not set")
	}
	return d.GetHggcComputeCapabilityFunc()
}

// GetMemoryInfo delegates to GetMemoryInfoFunc.
func (d *Device) GetMemoryInfo() (abi.MemoryInfo, abi.Status) {
	if d.GetMemoryInfoFunc == nil {
		panic("hgmtest: Device.GetMemoryInfoFunc not set")
	}
	return d.GetMemoryInfoFunc()
}

// GetMemoryInfoV2 delegates to GetMemoryInfoV2Func.
func (d *Device) GetMemoryInfoV2() (abi.MemoryInfoV2, abi.Status) {
	if d.GetMemoryInfoV2Func == nil {
		panic("hgmtest: Device.GetMemoryInfoV2Func not set")
	}
	return d.GetMemoryInfoV2Func()
}

// GetBAR1MemoryInfo delegates to GetBAR1MemoryInfoFunc.
func (d *Device) GetBAR1MemoryInfo() (abi.BAR1MemoryInfo, abi.Status) {
	if d.GetBAR1MemoryInfoFunc == nil {
		panic("hgmtest: Device.GetBAR1MemoryInfoFunc not set")
	}
	return d.GetBAR1MemoryInfoFunc()
}

// GetUtilizationRates delegates to GetUtilizationRatesFunc.
func (d *Device) GetUtilizationRates() (abi.Utilization, abi.Status) {
	if d.GetUtilizationRatesFunc == nil {
		panic("hgmtest: Device.GetUtilizationRatesFunc not set")
	}
	return d.GetUtilizationRatesFunc()
}

// GetEncoderUtilization delegates to GetEncoderUtilizationFunc.
func (d *Device) GetEncoderUtilization() (utilization, samplingPeriodUs uint, ret abi.Status) {
	if d.GetEncoderUtilizationFunc == nil {
		panic("hgmtest: Device.GetEncoderUtilizationFunc not set")
	}
	return d.GetEncoderUtilizationFunc()
}

// GetDecoderUtilization delegates to GetDecoderUtilizationFunc.
func (d *Device) GetDecoderUtilization() (utilization, samplingPeriodUs uint, ret abi.Status) {
	if d.GetDecoderUtilizationFunc == nil {
		panic("hgmtest: Device.GetDecoderUtilizationFunc not set")
	}
	return d.GetDecoderUtilizationFunc()
}

// GetTemperature delegates to GetTemperatureFunc.
func (d *Device) GetTemperature(sensor abi.TemperatureSensors) (uint, abi.Status) {
	if d.GetTemperatureFunc == nil {
		panic("hgmtest: Device.GetTemperatureFunc not set")
	}
	return d.GetTemperatureFunc(sensor)
}

// GetTemperatureThreshold delegates to GetTemperatureThresholdFunc.
func (d *Device) GetTemperatureThreshold(threshold abi.TemperatureThreshold) (uint, abi.Status) {
	if d.GetTemperatureThresholdFunc == nil {
		panic("hgmtest: Device.GetTemperatureThresholdFunc not set")
	}
	return d.GetTemperatureThresholdFunc(threshold)
}

// GetThermalSettings delegates to GetThermalSettingsFunc.
func (d *Device) GetThermalSettings(sensorIndex uint) (abi.ThermalSettings, abi.Status) {
	if d.GetThermalSettingsFunc == nil {
		panic("hgmtest: Device.GetThermalSettingsFunc not set")
	}
	return d.GetThermalSettingsFunc(sensorIndex)
}

// GetFanSpeed delegates to GetFanSpeedFunc.
func (d *Device) GetFanSpeed() (uint, abi.Status) {
	if d.GetFanSpeedFunc == nil {
		panic("hgmtest: Device.GetFanSpeedFunc not set")
	}
	return d.GetFanSpeedFunc()
}

// GetFanSpeedV2 delegates to GetFanSpeedV2Func.
func (d *Device) GetFanSpeedV2(fan uint) (uint, abi.Status) {
	if d.GetFanSpeedV2Func == nil {
		panic("hgmtest: Device.GetFanSpeedV2Func not set")
	}
	return d.GetFanSpeedV2Func(fan)
}

// GetNumFans delegates to GetNumFansFunc.
func (d *Device) GetNumFans() (uint, abi.Status) {
	if d.GetNumFansFunc == nil {
		panic("hgmtest: Device.GetNumFansFunc not set")
	}
	return d.GetNumFansFunc()
}

// GetTargetFanSpeed delegates to GetTargetFanSpeedFunc.
func (d *Device) GetTargetFanSpeed(fan uint) (uint, abi.Status) {
	if d.GetTargetFanSpeedFunc == nil {
		panic("hgmtest: Device.GetTargetFanSpeedFunc not set")
	}
	return d.GetTargetFanSpeedFunc(fan)
}

// GetMinMaxFanSpeed delegates to GetMinMaxFanSpeedFunc.
func (d *Device) GetMinMaxFanSpeed() (minimum, maximum uint, ret abi.Status) {
	if d.GetMinMaxFanSpeedFunc == nil {
		panic("hgmtest: Device.GetMinMaxFanSpeedFunc not set")
	}
	return d.GetMinMaxFanSpeedFunc()
}

// GetPerformanceState delegates to GetPerformanceStateFunc.
func (d *Device) GetPerformanceState() (abi.PState, abi.Status) {
	if d.GetPerformanceStateFunc == nil {
		panic("hgmtest: Device.GetPerformanceStateFunc not set")
	}
	return d.GetPerformanceStateFunc()
}

// GetPowerUsage delegates to GetPowerUsageFunc.
func (d *Device) GetPowerUsage() (uint, abi.Status) {
	if d.GetPowerUsageFunc == nil {
		panic("hgmtest: Device.GetPowerUsageFunc not set")
	}
	return d.GetPowerUsageFunc()
}

// GetPowerManagementLimit delegates to GetPowerManagementLimitFunc.
func (d *Device) GetPowerManagementLimit() (uint, abi.Status) {
	if d.GetPowerManagementLimitFunc == nil {
		panic("hgmtest: Device.GetPowerManagementLimitFunc not set")
	}
	return d.GetPowerManagementLimitFunc()
}

// GetPowerManagementDefaultLimit delegates to GetPowerManagementDefaultLimitFunc.
func (d *Device) GetPowerManagementDefaultLimit() (uint, abi.Status) {
	if d.GetPowerManagementDefaultLimitFunc == nil {
		panic("hgmtest: Device.GetPowerManagementDefaultLimitFunc not set")
	}
	return d.GetPowerManagementDefaultLimitFunc()
}

// GetEnforcedPowerLimit delegates to GetEnforcedPowerLimitFunc.
func (d *Device) GetEnforcedPowerLimit() (uint, abi.Status) {
	if d.GetEnforcedPowerLimitFunc == nil {
		panic("hgmtest: Device.GetEnforcedPowerLimitFunc not set")
	}
	return d.GetEnforcedPowerLimitFunc()
}

// GetPowerManagementLimitConstraints delegates to GetPowerManagementLimitConstraintsFunc.
func (d *Device) GetPowerManagementLimitConstraints() (minimum, maximum uint, ret abi.Status) {
	if d.GetPowerManagementLimitConstraintsFunc == nil {
		panic("hgmtest: Device.GetPowerManagementLimitConstraintsFunc not set")
	}
	return d.GetPowerManagementLimitConstraintsFunc()
}

// SetPowerManagementLimit delegates to SetPowerManagementLimitFunc.
func (d *Device) SetPowerManagementLimit(limit uint) abi.Status {
	if d.SetPowerManagementLimitFunc == nil {
		panic("hgmtest: Device.SetPowerManagementLimitFunc not set")
	}
	return d.SetPowerManagementLimitFunc(limit)
}

// GetTotalEnergyConsumption delegates to GetTotalEnergyConsumptionFunc.
func (d *Device) GetTotalEnergyConsumption() (uint64, abi.Status) {
	if d.GetTotalEnergyConsumptionFunc == nil {
		panic("hgmtest: Device.GetTotalEnergyConsumptionFunc not set")
	}
	return d.GetTotalEnergyConsumptionFunc()
}

// GetClockInfo delegates to GetClockInfoFunc.
func (d *Device) GetClockInfo(clockType abi.ClockType) (uint, abi.Status) {
	if d.GetClockInfoFunc == nil {
		panic("hgmtest: Device.GetClockInfoFunc not set")
	}
	return d.GetClockInfoFunc(clockType)
}

// GetMaxClockInfo delegates to GetMaxClockInfoFunc.
func (d *Device) GetMaxClockInfo(clockType abi.ClockType) (uint, abi.Status) {
	if d.GetMaxClockInfoFunc == nil {
		panic("hgmtest: Device.GetMaxClockInfoFunc not set")
	}
	return d.GetMaxClockInfoFunc(clockType)
}

// GetApplicationsClock delegates to GetApplicationsClockFunc.
func (d *Device) GetApplicationsClock(clockType abi.ClockType) (uint, abi.Status) {
	if d.GetApplicationsClockFunc == nil {
		panic("hgmtest: Device.GetApplicationsClockFunc not set")
	}
	return d.GetApplicationsClockFunc(clockType)
}

// GetClock delegates to GetClockFunc.
func (d *Device) GetClock(clockType abi.ClockType, id abi.ClockID) (uint, abi.Status) {
	if d.GetClockFunc == nil {
		panic("hgmtest: Device.GetClockFunc not set")
	}
	return d.GetClockFunc(clockType, id)
}

// GetMinMaxClockOfPState delegates to GetMinMaxClockOfPStateFunc.
func (d *Device) GetMinMaxClockOfPState(clockType abi.ClockType, pstate abi.PState) (minimum, maximum uint, ret abi.Status) {
	if d.GetMinMaxClockOfPStateFunc == nil {
		panic("hgmtest: Device.GetMinMaxClockOfPStateFunc not set")
	}
	return d.GetMinMaxClockOfPStateFunc(clockType, pstate)
}

// GetCurrentClocksEventReasons delegates to GetCurrentClocksEventReasonsFunc.
func (d *Device) GetCurrentClocksEventReasons() (uint64, abi.Status) {
	if d.GetCurrentClocksEventReasonsFunc == nil {
		panic("hgmtest: Device.GetCurrentClocksEventReasonsFunc not set")
	}
	return d.GetCurrentClocksEventReasonsFunc()
}

// GetSupportedMemoryClocks delegates to GetSupportedMemoryClocksFunc.
func (d *Device) GetSupportedMemoryClocks() ([]uint, abi.Status) {
	if d.GetSupportedMemoryClocksFunc == nil {
		panic("hgmtest: Device.GetSupportedMemoryClocksFunc not set")
	}
	return d.GetSupportedMemoryClocksFunc()
}

// GetSupportedGraphicsClocks delegates to GetSupportedGraphicsClocksFunc.
func (d *Device) GetSupportedGraphicsClocks(memoryClockMHz uint) ([]uint, abi.Status) {
	if d.GetSupportedGraphicsClocksFunc == nil {
		panic("hgmtest: Device.GetSupportedGraphicsClocksFunc not set")
	}
	return d.GetSupportedGraphicsClocksFunc(memoryClockMHz)
}

// GetViolationStatus delegates to GetViolationStatusFunc.
func (d *Device) GetViolationStatus(policy abi.PerfPolicyType) (abi.ViolationTime, abi.Status) {
	if d.GetViolationStatusFunc == nil {
		panic("hgmtest: Device.GetViolationStatusFunc not set")
	}
	return d.GetViolationStatusFunc(policy)
}

// GetPciInfo delegates to GetPciInfoFunc.
func (d *Device) GetPciInfo() (abi.PciInfo, abi.Status) {
	if d.GetPciInfoFunc == nil {
		panic("hgmtest: Device.GetPciInfoFunc not set")
	}
	return d.GetPciInfoFunc()
}

// GetCurrPcieLinkGeneration delegates to GetCurrPcieLinkGenerationFunc.
func (d *Device) GetCurrPcieLinkGeneration() (uint, abi.Status) {
	if d.GetCurrPcieLinkGenerationFunc == nil {
		panic("hgmtest: Device.GetCurrPcieLinkGenerationFunc not set")
	}
	return d.GetCurrPcieLinkGenerationFunc()
}

// GetCurrPcieLinkWidth delegates to GetCurrPcieLinkWidthFunc.
func (d *Device) GetCurrPcieLinkWidth() (uint, abi.Status) {
	if d.GetCurrPcieLinkWidthFunc == nil {
		panic("hgmtest: Device.GetCurrPcieLinkWidthFunc not set")
	}
	return d.GetCurrPcieLinkWidthFunc()
}

// GetMaxPcieLinkGeneration delegates to GetMaxPcieLinkGenerationFunc.
func (d *Device) GetMaxPcieLinkGeneration() (uint, abi.Status) {
	if d.GetMaxPcieLinkGenerationFunc == nil {
		panic("hgmtest: Device.GetMaxPcieLinkGenerationFunc not set")
	}
	return d.GetMaxPcieLinkGenerationFunc()
}

// GetGpuMaxPcieLinkGeneration delegates to GetGpuMaxPcieLinkGenerationFunc.
func (d *Device) GetGpuMaxPcieLinkGeneration() (uint, abi.Status) {
	if d.GetGpuMaxPcieLinkGenerationFunc == nil {
		panic("hgmtest: Device.GetGpuMaxPcieLinkGenerationFunc not set")
	}
	return d.GetGpuMaxPcieLinkGenerationFunc()
}

// GetMaxPcieLinkWidth delegates to GetMaxPcieLinkWidthFunc.
func (d *Device) GetMaxPcieLinkWidth() (uint, abi.Status) {
	if d.GetMaxPcieLinkWidthFunc == nil {
		panic("hgmtest: Device.GetMaxPcieLinkWidthFunc not set")
	}
	return d.GetMaxPcieLinkWidthFunc()
}

// GetPcieLinkMaxSpeed delegates to GetPcieLinkMaxSpeedFunc.
func (d *Device) GetPcieLinkMaxSpeed() (uint, abi.Status) {
	if d.GetPcieLinkMaxSpeedFunc == nil {
		panic("hgmtest: Device.GetPcieLinkMaxSpeedFunc not set")
	}
	return d.GetPcieLinkMaxSpeedFunc()
}

// GetPcieSpeed delegates to GetPcieSpeedFunc.
func (d *Device) GetPcieSpeed() (uint, abi.Status) {
	if d.GetPcieSpeedFunc == nil {
		panic("hgmtest: Device.GetPcieSpeedFunc not set")
	}
	return d.GetPcieSpeedFunc()
}

// GetPcieThroughput delegates to GetPcieThroughputFunc.
func (d *Device) GetPcieThroughput(counter abi.PcieUtilCounter) (uint, abi.Status) {
	if d.GetPcieThroughputFunc == nil {
		panic("hgmtest: Device.GetPcieThroughputFunc not set")
	}
	return d.GetPcieThroughputFunc(counter)
}

// GetPcieReplayCounter delegates to GetPcieReplayCounterFunc.
func (d *Device) GetPcieReplayCounter() (uint, abi.Status) {
	if d.GetPcieReplayCounterFunc == nil {
		panic("hgmtest: Device.GetPcieReplayCounterFunc not set")
	}
	return d.GetPcieReplayCounterFunc()
}

// GetCPUAffinity delegates to GetCPUAffinityFunc.
func (d *Device) GetCPUAffinity(cpuSetSize uint) ([]uint64, abi.Status) {
	if d.GetCPUAffinityFunc == nil {
		panic("hgmtest: Device.GetCPUAffinityFunc not set")
	}
	return d.GetCPUAffinityFunc(cpuSetSize)
}

// GetCPUAffinityWithinScope delegates to GetCPUAffinityWithinScopeFunc.
func (d *Device) GetCPUAffinityWithinScope(cpuSetSize uint, scope abi.AffinityScope) ([]uint64, abi.Status) {
	if d.GetCPUAffinityWithinScopeFunc == nil {
		panic("hgmtest: Device.GetCPUAffinityWithinScopeFunc not set")
	}
	return d.GetCPUAffinityWithinScopeFunc(cpuSetSize, scope)
}

// GetMemoryAffinity delegates to GetMemoryAffinityFunc.
func (d *Device) GetMemoryAffinity(nodeSetSize uint, scope abi.AffinityScope) ([]uint64, abi.Status) {
	if d.GetMemoryAffinityFunc == nil {
		panic("hgmtest: Device.GetMemoryAffinityFunc not set")
	}
	return d.GetMemoryAffinityFunc(nodeSetSize, scope)
}

// GetIcnLinkState delegates to GetIcnLinkStateFunc.
func (d *Device) GetIcnLinkState(link uint) (abi.EnableState, abi.Status) {
	if d.GetIcnLinkStateFunc == nil {
		panic("hgmtest: Device.GetIcnLinkStateFunc not set")
	}
	return d.GetIcnLinkStateFunc(link)
}

// GetFieldValues delegates to GetFieldValuesFunc.
func (d *Device) GetFieldValues(fieldIDs []int) ([]abi.FieldValue, abi.Status) {
	if d.GetFieldValuesFunc == nil {
		panic("hgmtest: Device.GetFieldValuesFunc not set")
	}
	return d.GetFieldValuesFunc(fieldIDs)
}

// GetFieldValuesForScope delegates to GetFieldValuesForScopeFunc.
func (d *Device) GetFieldValuesForScope(fieldIDs []int, scopeID uint32) ([]abi.FieldValue, abi.Status) {
	if d.GetFieldValuesForScopeFunc == nil {
		panic("hgmtest: Device.GetFieldValuesForScopeFunc not set")
	}
	return d.GetFieldValuesForScopeFunc(fieldIDs, scopeID)
}

// GetIcnLinkVersion delegates to GetIcnLinkVersionFunc.
func (d *Device) GetIcnLinkVersion(link uint) (uint, abi.Status) {
	if d.GetIcnLinkVersionFunc == nil {
		panic("hgmtest: Device.GetIcnLinkVersionFunc not set")
	}
	return d.GetIcnLinkVersionFunc(link)
}

// GetIcnLinkCapability delegates to GetIcnLinkCapabilityFunc.
func (d *Device) GetIcnLinkCapability(link uint, capability abi.IcnLinkCapability) (bool, abi.Status) {
	if d.GetIcnLinkCapabilityFunc == nil {
		panic("hgmtest: Device.GetIcnLinkCapabilityFunc not set")
	}
	return d.GetIcnLinkCapabilityFunc(link, capability)
}

// GetIcnLinkErrorCounter delegates to GetIcnLinkErrorCounterFunc.
func (d *Device) GetIcnLinkErrorCounter(link uint, counter abi.IcnLinkErrorCounter) (uint64, abi.Status) {
	if d.GetIcnLinkErrorCounterFunc == nil {
		panic("hgmtest: Device.GetIcnLinkErrorCounterFunc not set")
	}
	return d.GetIcnLinkErrorCounterFunc(link, counter)
}

// ResetIcnLinkErrorCounters delegates to ResetIcnLinkErrorCountersFunc.
func (d *Device) ResetIcnLinkErrorCounters(link uint) abi.Status {
	if d.ResetIcnLinkErrorCountersFunc == nil {
		panic("hgmtest: Device.ResetIcnLinkErrorCountersFunc not set")
	}
	return d.ResetIcnLinkErrorCountersFunc(link)
}

// GetIcnLinkUtilizationCounter delegates to GetIcnLinkUtilizationCounterFunc.
func (d *Device) GetIcnLinkUtilizationCounter(link uint, counter uint) (rx, tx uint64, ret abi.Status) {
	if d.GetIcnLinkUtilizationCounterFunc == nil {
		panic("hgmtest: Device.GetIcnLinkUtilizationCounterFunc not set")
	}
	return d.GetIcnLinkUtilizationCounterFunc(link, counter)
}

// GetIcnLinkUtilizationControl delegates to GetIcnLinkUtilizationControlFunc.
func (d *Device) GetIcnLinkUtilizationControl(link uint, counter uint) (abi.IcnLinkUtilizationControl, abi.Status) {
	if d.GetIcnLinkUtilizationControlFunc == nil {
		panic("hgmtest: Device.GetIcnLinkUtilizationControlFunc not set")
	}
	return d.GetIcnLinkUtilizationControlFunc(link, counter)
}

// SetIcnLinkUtilizationControl delegates to SetIcnLinkUtilizationControlFunc.
func (d *Device) SetIcnLinkUtilizationControl(link uint, counter uint, control abi.IcnLinkUtilizationControl, reset bool) abi.Status {
	if d.SetIcnLinkUtilizationControlFunc == nil {
		panic("hgmtest: Device.SetIcnLinkUtilizationControlFunc not set")
	}
	return d.SetIcnLinkUtilizationControlFunc(link, counter, control, reset)
}

// FreezeIcnLinkUtilizationCounter delegates to FreezeIcnLinkUtilizationCounterFunc.
func (d *Device) FreezeIcnLinkUtilizationCounter(link uint, counter uint, freeze abi.EnableState) abi.Status {
	if d.FreezeIcnLinkUtilizationCounterFunc == nil {
		panic("hgmtest: Device.FreezeIcnLinkUtilizationCounterFunc not set")
	}
	return d.FreezeIcnLinkUtilizationCounterFunc(link, counter, freeze)
}

// ResetIcnLinkUtilizationCounter delegates to ResetIcnLinkUtilizationCounterFunc.
func (d *Device) ResetIcnLinkUtilizationCounter(link uint, counter uint) abi.Status {
	if d.ResetIcnLinkUtilizationCounterFunc == nil {
		panic("hgmtest: Device.ResetIcnLinkUtilizationCounterFunc not set")
	}
	return d.ResetIcnLinkUtilizationCounterFunc(link, counter)
}

// GetIcnLinkRemotePciInfo delegates to GetIcnLinkRemotePciInfoFunc.
func (d *Device) GetIcnLinkRemotePciInfo(link uint) (abi.PciInfo, abi.Status) {
	if d.GetIcnLinkRemotePciInfoFunc == nil {
		panic("hgmtest: Device.GetIcnLinkRemotePciInfoFunc not set")
	}
	return d.GetIcnLinkRemotePciInfoFunc(link)
}

// GetIcnLinkRemoteDeviceType delegates to GetIcnLinkRemoteDeviceTypeFunc.
func (d *Device) GetIcnLinkRemoteDeviceType(link uint) (abi.IcnLinkDeviceType, abi.Status) {
	if d.GetIcnLinkRemoteDeviceTypeFunc == nil {
		panic("hgmtest: Device.GetIcnLinkRemoteDeviceTypeFunc not set")
	}
	return d.GetIcnLinkRemoteDeviceTypeFunc(link)
}

// SetIcnLinkDeviceLowPowerThreshold delegates to SetIcnLinkDeviceLowPowerThresholdFunc.
func (d *Device) SetIcnLinkDeviceLowPowerThreshold(threshold uint) abi.Status {
	if d.SetIcnLinkDeviceLowPowerThresholdFunc == nil {
		panic("hgmtest: Device.SetIcnLinkDeviceLowPowerThresholdFunc not set")
	}
	return d.SetIcnLinkDeviceLowPowerThresholdFunc(threshold)
}

// ICNLink delegates to ICNLinkFunc.
func (d *Device) ICNLink(link uint) abi.ICNLink {
	if d.ICNLinkFunc == nil {
		panic("hgmtest: Device.ICNLinkFunc not set")
	}
	return d.ICNLinkFunc(link)
}

// GetTopologyCommonAncestor delegates to GetTopologyCommonAncestorFunc.
func (d *Device) GetTopologyCommonAncestor(other abi.Device) (abi.TopologyLevel, abi.Status) {
	if d.GetTopologyCommonAncestorFunc == nil {
		panic("hgmtest: Device.GetTopologyCommonAncestorFunc not set")
	}
	return d.GetTopologyCommonAncestorFunc(other)
}

// GetTopologyNearestGpus delegates to GetTopologyNearestGpusFunc.
func (d *Device) GetTopologyNearestGpus(level abi.TopologyLevel) ([]abi.Device, abi.Status) {
	if d.GetTopologyNearestGpusFunc == nil {
		panic("hgmtest: Device.GetTopologyNearestGpusFunc not set")
	}
	return d.GetTopologyNearestGpusFunc(level)
}

// GetP2PStatus delegates to GetP2PStatusFunc.
func (d *Device) GetP2PStatus(other abi.Device, index abi.P2PCapsIndex) (abi.P2PStatus, abi.Status) {
	if d.GetP2PStatusFunc == nil {
		panic("hgmtest: Device.GetP2PStatusFunc not set")
	}
	return d.GetP2PStatusFunc(other, index)
}

// GetEccMode delegates to GetEccModeFunc.
func (d *Device) GetEccMode() (current, pending abi.EnableState, ret abi.Status) {
	if d.GetEccModeFunc == nil {
		panic("hgmtest: Device.GetEccModeFunc not set")
	}
	return d.GetEccModeFunc()
}

// SetEccMode delegates to SetEccModeFunc.
func (d *Device) SetEccMode(mode abi.EnableState) abi.Status {
	if d.SetEccModeFunc == nil {
		panic("hgmtest: Device.SetEccModeFunc not set")
	}
	return d.SetEccModeFunc(mode)
}

// GetTotalEccErrors delegates to GetTotalEccErrorsFunc.
func (d *Device) GetTotalEccErrors(errorType abi.MemoryErrorType, counterType abi.EccCounterType) (uint64, abi.Status) {
	if d.GetTotalEccErrorsFunc == nil {
		panic("hgmtest: Device.GetTotalEccErrorsFunc not set")
	}
	return d.GetTotalEccErrorsFunc(errorType, counterType)
}

// GetDetailedEccErrors delegates to GetDetailedEccErrorsFunc.
func (d *Device) GetDetailedEccErrors(errorType abi.MemoryErrorType, counterType abi.EccCounterType) (abi.EccErrorCounts, abi.Status) {
	if d.GetDetailedEccErrorsFunc == nil {
		panic("hgmtest: Device.GetDetailedEccErrorsFunc not set")
	}
	return d.GetDetailedEccErrorsFunc(errorType, counterType)
}

// GetMemoryErrorCounter delegates to GetMemoryErrorCounterFunc.
func (d *Device) GetMemoryErrorCounter(errorType abi.MemoryErrorType, counterType abi.EccCounterType, location abi.MemoryLocation) (uint64, abi.Status) {
	if d.GetMemoryErrorCounterFunc == nil {
		panic("hgmtest: Device.GetMemoryErrorCounterFunc not set")
	}
	return d.GetMemoryErrorCounterFunc(errorType, counterType, location)
}

// ClearEccErrorCounts delegates to ClearEccErrorCountsFunc.
func (d *Device) ClearEccErrorCounts(counterType abi.EccCounterType) abi.Status {
	if d.ClearEccErrorCountsFunc == nil {
		panic("hgmtest: Device.ClearEccErrorCountsFunc not set")
	}
	return d.ClearEccErrorCountsFunc(counterType)
}

// GetComputeRunningProcesses delegates to GetComputeRunningProcessesFunc.
func (d *Device) GetComputeRunningProcesses() ([]abi.ProcessInfo, abi.Status) {
	if d.GetComputeRunningProcessesFunc == nil {
		panic("hgmtest: Device.GetComputeRunningProcessesFunc not set")
	}
	return d.GetComputeRunningProcessesFunc()
}

// GetGraphicsRunningProcesses delegates to GetGraphicsRunningProcessesFunc.
func (d *Device) GetGraphicsRunningProcesses() ([]abi.ProcessInfo, abi.Status) {
	if d.GetGraphicsRunningProcessesFunc == nil {
		panic("hgmtest: Device.GetGraphicsRunningProcessesFunc not set")
	}
	return d.GetGraphicsRunningProcessesFunc()
}

// GetMPSComputeRunningProcesses delegates to GetMPSComputeRunningProcessesFunc.
func (d *Device) GetMPSComputeRunningProcesses() ([]abi.ProcessInfo, abi.Status) {
	if d.GetMPSComputeRunningProcessesFunc == nil {
		panic("hgmtest: Device.GetMPSComputeRunningProcessesFunc not set")
	}
	return d.GetMPSComputeRunningProcessesFunc()
}

// GetAccountingMode delegates to GetAccountingModeFunc.
func (d *Device) GetAccountingMode() (abi.EnableState, abi.Status) {
	if d.GetAccountingModeFunc == nil {
		panic("hgmtest: Device.GetAccountingModeFunc not set")
	}
	return d.GetAccountingModeFunc()
}

// SetAccountingMode delegates to SetAccountingModeFunc.
func (d *Device) SetAccountingMode(mode abi.EnableState) abi.Status {
	if d.SetAccountingModeFunc == nil {
		panic("hgmtest: Device.SetAccountingModeFunc not set")
	}
	return d.SetAccountingModeFunc(mode)
}

// GetAccountingPids delegates to GetAccountingPidsFunc.
func (d *Device) GetAccountingPids() ([]uint, abi.Status) {
	if d.GetAccountingPidsFunc == nil {
		panic("hgmtest: Device.GetAccountingPidsFunc not set")
	}
	return d.GetAccountingPidsFunc()
}

// GetAccountingStats delegates to GetAccountingStatsFunc.
func (d *Device) GetAccountingStats(pid uint) (abi.AccountingStats, abi.Status) {
	if d.GetAccountingStatsFunc == nil {
		panic("hgmtest: Device.GetAccountingStatsFunc not set")
	}
	return d.GetAccountingStatsFunc(pid)
}

// GetAccountingBufferSize delegates to GetAccountingBufferSizeFunc.
func (d *Device) GetAccountingBufferSize() (uint, abi.Status) {
	if d.GetAccountingBufferSizeFunc == nil {
		panic("hgmtest: Device.GetAccountingBufferSizeFunc not set")
	}
	return d.GetAccountingBufferSizeFunc()
}

// ClearAccountingPids delegates to ClearAccountingPidsFunc.
func (d *Device) ClearAccountingPids() abi.Status {
	if d.ClearAccountingPidsFunc == nil {
		panic("hgmtest: Device.ClearAccountingPidsFunc not set")
	}
	return d.ClearAccountingPidsFunc()
}

// GetMigMode delegates to GetMigModeFunc.
func (d *Device) GetMigMode() (current, pending uint, ret abi.Status) {
	if d.GetMigModeFunc == nil {
		panic("hgmtest: Device.GetMigModeFunc not set")
	}
	return d.GetMigModeFunc()
}

// SetMigMode delegates to SetMigModeFunc.
func (d *Device) SetMigMode(mode uint) (activationStatus, ret abi.Status) {
	if d.SetMigModeFunc == nil {
		panic("hgmtest: Device.SetMigModeFunc not set")
	}
	return d.SetMigModeFunc(mode)
}

// GetMaxMigDeviceCount delegates to GetMaxMigDeviceCountFunc.
func (d *Device) GetMaxMigDeviceCount() (uint, abi.Status) {
	if d.GetMaxMigDeviceCountFunc == nil {
		panic("hgmtest: Device.GetMaxMigDeviceCountFunc not set")
	}
	return d.GetMaxMigDeviceCountFunc()
}

// GetMigDeviceHandleByIndex delegates to GetMigDeviceHandleByIndexFunc.
func (d *Device) GetMigDeviceHandleByIndex(index uint) (abi.Device, abi.Status) {
	if d.GetMigDeviceHandleByIndexFunc == nil {
		panic("hgmtest: Device.GetMigDeviceHandleByIndexFunc not set")
	}
	return d.GetMigDeviceHandleByIndexFunc(index)
}

// IsMigDeviceHandle delegates to IsMigDeviceHandleFunc.
func (d *Device) IsMigDeviceHandle() (bool, abi.Status) {
	if d.IsMigDeviceHandleFunc == nil {
		panic("hgmtest: Device.IsMigDeviceHandleFunc not set")
	}
	return d.IsMigDeviceHandleFunc()
}

// GetDeviceHandleFromMigDeviceHandle delegates to GetDeviceHandleFromMigDeviceHandleFunc.
func (d *Device) GetDeviceHandleFromMigDeviceHandle() (abi.Device, abi.Status) {
	if d.GetDeviceHandleFromMigDeviceHandleFunc == nil {
		panic("hgmtest: Device.GetDeviceHandleFromMigDeviceHandleFunc not set")
	}
	return d.GetDeviceHandleFromMigDeviceHandleFunc()
}

// GetGpuInstanceID delegates to GetGpuInstanceIDFunc.
func (d *Device) GetGpuInstanceID() (uint, abi.Status) {
	if d.GetGpuInstanceIDFunc == nil {
		panic("hgmtest: Device.GetGpuInstanceIDFunc not set")
	}
	return d.GetGpuInstanceIDFunc()
}

// GetComputeInstanceID delegates to GetComputeInstanceIDFunc.
func (d *Device) GetComputeInstanceID() (uint, abi.Status) {
	if d.GetComputeInstanceIDFunc == nil {
		panic("hgmtest: Device.GetComputeInstanceIDFunc not set")
	}
	return d.GetComputeInstanceIDFunc()
}

// GetGpuInstanceProfileInfo delegates to GetGpuInstanceProfileInfoFunc.
func (d *Device) GetGpuInstanceProfileInfo(profile uint) (abi.GpuInstanceProfileInfo, abi.Status) {
	if d.GetGpuInstanceProfileInfoFunc == nil {
		panic("hgmtest: Device.GetGpuInstanceProfileInfoFunc not set")
	}
	return d.GetGpuInstanceProfileInfoFunc(profile)
}

// GetGpuInstanceRemainingCapacity delegates to GetGpuInstanceRemainingCapacityFunc.
func (d *Device) GetGpuInstanceRemainingCapacity(profileID uint) (uint, abi.Status) {
	if d.GetGpuInstanceRemainingCapacityFunc == nil {
		panic("hgmtest: Device.GetGpuInstanceRemainingCapacityFunc not set")
	}
	return d.GetGpuInstanceRemainingCapacityFunc(profileID)
}

// CreateGpuInstance delegates to CreateGpuInstanceFunc.
func (d *Device) CreateGpuInstance(profileID uint) (abi.Slice, abi.Status) {
	if d.CreateGpuInstanceFunc == nil {
		panic("hgmtest: Device.CreateGpuInstanceFunc not set")
	}
	return d.CreateGpuInstanceFunc(profileID)
}

// CreateGpuInstanceWithPlacement delegates to CreateGpuInstanceWithPlacementFunc.
func (d *Device) CreateGpuInstanceWithPlacement(profileID uint, placement abi.GpuInstancePlacement) (abi.Slice, abi.Status) {
	if d.CreateGpuInstanceWithPlacementFunc == nil {
		panic("hgmtest: Device.CreateGpuInstanceWithPlacementFunc not set")
	}
	return d.CreateGpuInstanceWithPlacementFunc(profileID, placement)
}

// GetGpuInstances delegates to GetGpuInstancesFunc.
func (d *Device) GetGpuInstances(profileID uint) ([]abi.Slice, abi.Status) {
	if d.GetGpuInstancesFunc == nil {
		panic("hgmtest: Device.GetGpuInstancesFunc not set")
	}
	return d.GetGpuInstancesFunc(profileID)
}

// GetGpuInstanceByID delegates to GetGpuInstanceByIDFunc.
func (d *Device) GetGpuInstanceByID(id uint) (abi.Slice, abi.Status) {
	if d.GetGpuInstanceByIDFunc == nil {
		panic("hgmtest: Device.GetGpuInstanceByIDFunc not set")
	}
	return d.GetGpuInstanceByIDFunc(id)
}

// GetGpuFabricInfo delegates to GetGpuFabricInfoFunc.
func (d *Device) GetGpuFabricInfo() (abi.GpuFabricInfo, abi.Status) {
	if d.GetGpuFabricInfoFunc == nil {
		panic("hgmtest: Device.GetGpuFabricInfoFunc not set")
	}
	return d.GetGpuFabricInfoFunc()
}
