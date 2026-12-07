/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "github.com/flytiger-eco/go-hgml/abi"

// Brand identifies the device brand family (hgmlBrandType_t).
type Brand = abi.Brand

// Brand values.
const (
	// BrandUnknown is an unknown brand (HGML_BRAND_UNKNOWN).
	BrandUnknown = abi.BrandUnknown
	// BrandZhenwu is the Zhenwu brand (HGML_BRAND_ZHENWU).
	BrandZhenwu = abi.BrandZhenwu
)

// Architecture identifies the device architecture family
// (hgmlDeviceArchitecture_t).
type Architecture = abi.DeviceArchitecture

// Architecture values.
const (
	// ArchZhenwu is the Zhenwu architecture (HGML_DEVICE_ARCH_ZHENWU).
	ArchZhenwu = abi.ArchZhenwu
	// ArchUnknown is an unknown architecture (HGML_DEVICE_ARCH_UNKNOWN).
	ArchUnknown = abi.ArchUnknown
)

// PerfState is a device performance state, P0 (highest) to P15 (lowest)
// (hgmlPstates_t).
type PerfState = abi.PState

// Performance-state values.
const (
	// PerfState0 is performance state P0 (highest performance).
	PerfState0 = abi.PState0
	// PerfState1 is performance state P1.
	PerfState1 = abi.PState1
	// PerfState2 is performance state P2.
	PerfState2 = abi.PState2
	// PerfState3 is performance state P3.
	PerfState3 = abi.PState3
	// PerfStateUnknown is an unknown performance state.
	PerfStateUnknown = abi.PStateUnknown
)

// ClockDomain identifies a clock domain (hgmlClockType_t).
type ClockDomain = abi.ClockType

// Clock domains.
const (
	// ClockGraphics is the graphics clock domain (HGML_CLOCK_GRAPHICS).
	ClockGraphics = abi.ClockGraphics
	// ClockSM is the streaming-multiprocessor clock domain (HGML_CLOCK_SM).
	ClockSM = abi.ClockSM
	// ClockMem is the memory clock domain (HGML_CLOCK_MEM).
	ClockMem = abi.ClockMem
	// ClockVideo is the video clock domain (HGML_CLOCK_VIDEO).
	ClockVideo = abi.ClockVideo
)

// ClockID selects which clock value to query within a domain (hgmlClockId_t).
type ClockID = abi.ClockID

// ClockID values.
const (
	// ClockIDCurrent is the current clock value (HGML_CLOCK_ID_CURRENT).
	ClockIDCurrent = abi.ClockIDCurrent
	// ClockIDAppClockTarget is the application clock target (HGML_CLOCK_ID_APP_CLOCK_TARGET).
	ClockIDAppClockTarget = abi.ClockIDAppClockTarget
	// ClockIDAppClockDefault is the default application clock (HGML_CLOCK_ID_APP_CLOCK_DEFAULT).
	ClockIDAppClockDefault = abi.ClockIDAppClockDefault
	// ClockIDCustomerBoostMax is the maximum customer boost clock (HGML_CLOCK_ID_CUSTOMER_BOOST_MAX).
	ClockIDCustomerBoostMax = abi.ClockIDCustomerBoostMax
)

// TempSensor identifies a temperature sensor (hgmlTemperatureSensors_t).
type TempSensor = abi.TemperatureSensors

// TempSensorGPU is the device temperature sensor (HGML_TEMPERATURE_GPU).
const TempSensorGPU = abi.TemperatureGPU

// TempLimit identifies a temperature threshold (hgmlTemperatureThresholds_t).
type TempLimit = abi.TemperatureThreshold

// Temperature thresholds.
const (
	// TempLimitShutdown is the shutdown temperature threshold (HGML_TEMPERATURE_THRESHOLD_SHUTDOWN).
	TempLimitShutdown = abi.TemperatureThresholdShutdown
	// TempLimitSlowdown is the slowdown temperature threshold (HGML_TEMPERATURE_THRESHOLD_SLOWDOWN).
	TempLimitSlowdown = abi.TemperatureThresholdSlowdown
	// TempLimitMemMax is the maximum memory temperature threshold (HGML_TEMPERATURE_THRESHOLD_MEM_MAX).
	TempLimitMemMax = abi.TemperatureThresholdMemMax
	// TempLimitGPUMax is the maximum device temperature threshold (HGML_TEMPERATURE_THRESHOLD_GPU_MAX).
	TempLimitGPUMax = abi.TemperatureThresholdGpuMax
	// TempLimitAcousticMin is the minimum acoustic temperature threshold (HGML_TEMPERATURE_THRESHOLD_ACOUSTIC_MIN).
	TempLimitAcousticMin = abi.TemperatureThresholdAcousticMin
	// TempLimitAcousticCurr is the current acoustic temperature threshold (HGML_TEMPERATURE_THRESHOLD_ACOUSTIC_CURR).
	TempLimitAcousticCurr = abi.TemperatureThresholdAcousticCurr
	// TempLimitAcousticMax is the maximum acoustic temperature threshold (HGML_TEMPERATURE_THRESHOLD_ACOUSTIC_MAX).
	TempLimitAcousticMax = abi.TemperatureThresholdAcousticMax
)

// ECCErrorKind selects corrected (single-bit) or uncorrected (double-bit) ECC
// errors (hgmlMemoryErrorType_t).
type ECCErrorKind = abi.MemoryErrorType

// ECC error kinds.
const (
	// ECCErrorCorrected selects corrected (single-bit) ECC errors (HGML_MEMORY_ERROR_TYPE_CORRECTED).
	ECCErrorCorrected = abi.MemoryErrorCorrected
	// ECCErrorUncorrected selects uncorrected (double-bit) ECC errors (HGML_MEMORY_ERROR_TYPE_UNCORRECTED).
	ECCErrorUncorrected = abi.MemoryErrorUncorrected
)

// ECCScope selects volatile (since reset) or aggregate (lifetime) ECC counters
// (hgmlEccCounterType_t).
type ECCScope = abi.EccCounterType

// ECC counter scopes.
const (
	// ECCVolatile selects volatile counters, resettable (HGML_VOLATILE_ECC).
	ECCVolatile = abi.EccVolatile
	// ECCAggregate selects aggregate lifetime counters (HGML_AGGREGATE_ECC).
	ECCAggregate = abi.EccAggregate
)

// MemoryLocation identifies an on-device memory location for ECC counters
// (hgmlMemoryLocation_t).
type MemoryLocation = abi.MemoryLocation

// Memory locations.
const (
	// MemoryLocationL1Cache is the L1 cache (HGML_MEMORY_LOCATION_L1_CACHE).
	MemoryLocationL1Cache = abi.MemoryLocationL1Cache
	// MemoryLocationL2Cache is the L2 cache (HGML_MEMORY_LOCATION_L2_CACHE).
	MemoryLocationL2Cache = abi.MemoryLocationL2Cache
	// MemoryLocationDeviceMemory is device memory (HGML_MEMORY_LOCATION_DEVICE_MEMORY).
	MemoryLocationDeviceMemory = abi.MemoryLocationDeviceMemory
	// MemoryLocationRegisterFile is the register file (HGML_MEMORY_LOCATION_REGISTER_FILE).
	MemoryLocationRegisterFile = abi.MemoryLocationRegisterFile
	// MemoryLocationTextureMemory is texture memory (HGML_MEMORY_LOCATION_TEXTURE_MEMORY).
	MemoryLocationTextureMemory = abi.MemoryLocationTextureMemory
	// MemoryLocationTextureShm is texture shared memory (HGML_MEMORY_LOCATION_TEXTURE_SHM).
	MemoryLocationTextureShm = abi.MemoryLocationTextureShm
	// MemoryLocationCbu is the CBU (HGML_MEMORY_LOCATION_CBU).
	MemoryLocationCbu = abi.MemoryLocationCbu
	// MemoryLocationSram is SRAM (HGML_MEMORY_LOCATION_SRAM).
	MemoryLocationSram = abi.MemoryLocationSram
)

// InforomObject identifies an inforom object (hgmlInforomObject_t).
type InforomObject = abi.InforomObject

// Inforom objects.
const (
	// InforomOem is the OEM inforom object (HGML_INFOROM_OEM).
	InforomOem = abi.InforomOem
	// InforomEcc is the ECC inforom object (HGML_INFOROM_ECC).
	InforomEcc = abi.InforomEcc
	// InforomPower is the power inforom object (HGML_INFOROM_POWER).
	InforomPower = abi.InforomPower
)

// AffinityScope selects the scope of a CPU/memory affinity query
// (hgmlAffinityScope_t).
type AffinityScope = abi.AffinityScope

// Affinity scopes.
const (
	// AffinityScopeNode scopes affinity to the NUMA node (HGML_AFFINITY_SCOPE_NODE).
	AffinityScopeNode = abi.AffinityScopeNode
	// AffinityScopeSocket scopes affinity to the CPU socket (HGML_AFFINITY_SCOPE_SOCKET).
	AffinityScopeSocket = abi.AffinityScopeSocket
)

// LEDColor is a chassis identification LED color (hgmlLedColor_t).
type LEDColor = abi.LedColor

// LED colors.
const (
	// LEDGreen is the green LED state (HGML_LED_GREEN).
	LEDGreen = abi.LedGreen
	// LEDAmber is the amber LED state (HGML_LED_AMBER).
	LEDAmber = abi.LedAmber
)

// MIGMode is the MIG enablement state of a device (hgmlDeviceGet/SetMigMode).
type MIGMode = abi.MIGMode

// MIG modes.
const (
	// MIGDisabled disables MIG (HGML_DEVICE_MIG_DISABLE).
	MIGDisabled = abi.MIGDisabled
	// MIGEnabled enables MIG (HGML_DEVICE_MIG_ENABLE).
	MIGEnabled = abi.MIGEnabled
)

// InitFlags are the bit flags accepted by WithInitFlags (hgmlInitWithFlags).
type InitFlags = abi.InitFlags

// Initialization flags.
const (
	// InitNoGPUs skips device discovery during initialization (HGML_INIT_FLAG_NO_GPUS).
	InitNoGPUs = abi.InitNoGPUs
	// InitNoAttach skips attaching to the driver (HGML_INIT_FLAG_NO_ATTACH).
	InitNoAttach = abi.InitNoAttach
)

// EnableState reports whether a feature or link is enabled (hgmlEnableState_t).
type EnableState = abi.EnableState

// Enable states.
const (
	// FeatureDisabled means the feature is disabled (HGML_FEATURE_DISABLED).
	FeatureDisabled = abi.FeatureDisabled
	// FeatureEnabled means the feature is enabled (HGML_FEATURE_ENABLED).
	FeatureEnabled = abi.FeatureEnabled
)

// ComputeMode describes the device compute mode (hgmlComputeMode_t).
type ComputeMode = abi.ComputeMode

// Compute modes.
const (
	// ComputeModeDefault allows multiple contexts (HGML_COMPUTEMODE_DEFAULT).
	ComputeModeDefault = abi.ComputeModeDefault
	// ComputeModeExclusiveThread allows one exclusive thread (HGML_COMPUTEMODE_EXCLUSIVE_THREAD).
	ComputeModeExclusiveThread = abi.ComputeModeExclusiveThread
	// ComputeModeProhibited forbids contexts (HGML_COMPUTEMODE_PROHIBITED).
	ComputeModeProhibited = abi.ComputeModeProhibited
	// ComputeModeExclusiveProcess allows one exclusive process (HGML_COMPUTEMODE_EXCLUSIVE_PROCESS).
	ComputeModeExclusiveProcess = abi.ComputeModeExclusiveProcess
)

// DriverModel describes the driver model reported by the device
// (hgmlDriverModel_t).
type DriverModel = abi.DriverModel

// Driver models.
const (
	// DriverLinux is the Linux driver model (HGML_DRIVER_LINUX).
	DriverLinux = abi.DriverLinux
)

// GpuOperationMode describes the device operation mode (GOM)
// (hgmlGpuOperationMode_t).
type GpuOperationMode = abi.GpuOperationMode

// Operation modes.
const (
	// GomAllOn enables all features (HGML_GOM_ALL_ON).
	GomAllOn = abi.GomAllOn
	// GomCompute is compute-only mode (HGML_GOM_COMPUTE).
	GomCompute = abi.GomCompute
	// GomLowDP is low double-precision mode (HGML_GOM_LOW_DP).
	GomLowDP = abi.GomLowDP
)

// PcieUtilCounter selects a PCIe throughput direction (hgmlPcieUtilCounter_t).
type PcieUtilCounter = abi.PcieUtilCounter

// PCIe throughput counters.
const (
	// PcieUtilTxBytes counts transmitted bytes (HGML_PCIE_UTIL_TX_BYTES).
	PcieUtilTxBytes = abi.PcieUtilTxBytes
	// PcieUtilRxBytes counts received bytes (HGML_PCIE_UTIL_RX_BYTES).
	PcieUtilRxBytes = abi.PcieUtilRxBytes
)

// PerfPolicyType identifies a performance violation policy (hgmlPerfPolicyType_t).
type PerfPolicyType = abi.PerfPolicyType

// Performance violation policies.
const (
	// PerfPolicyPower is the power violation policy (HGML_PERF_POLICY_POWER).
	PerfPolicyPower = abi.PerfPolicyPower
	// PerfPolicyThermal is the thermal violation policy (HGML_PERF_POLICY_THERMAL).
	PerfPolicyThermal = abi.PerfPolicyThermal
	// PerfPolicySyncBoost is the sync-boost violation policy (HGML_PERF_POLICY_SYNC_BOOST).
	PerfPolicySyncBoost = abi.PerfPolicySyncBoost
	// PerfPolicyBoardLimit is the board-limit violation policy (HGML_PERF_POLICY_BOARD_LIMIT).
	PerfPolicyBoardLimit = abi.PerfPolicyBoardLimit
	// PerfPolicyLowUtilization is the low-utilization violation policy (HGML_PERF_POLICY_LOW_UTILIZATION).
	PerfPolicyLowUtilization = abi.PerfPolicyLowUtilization
	// PerfPolicyReliability is the reliability violation policy (HGML_PERF_POLICY_RELIABILITY).
	PerfPolicyReliability = abi.PerfPolicyReliability
)

// FanState reports whether a fan is operating normally (hgmlFanState_t).
type FanState = abi.FanState

// Fan states.
const (
	// FanNormal means the fan is operating normally (HGML_FAN_NORMAL).
	FanNormal = abi.FanNormal
	// FanFailed means the fan has failed (HGML_FAN_FAILED).
	FanFailed = abi.FanFailed
)

// BusType identifies the bus a device is attached to (hgmlBusType_t).
type BusType uint32

// Bus types.
const (
	// BusTypeUnknown is an unknown bus type (HGML_BUS_TYPE_UNKNOWN).
	BusTypeUnknown BusType = 0
	// BusTypePCI is the PCI bus (HGML_BUS_TYPE_PCI).
	BusTypePCI BusType = 1
	// BusTypePCIE is the PCI Express bus (HGML_BUS_TYPE_PCIE).
	BusTypePCIE BusType = 2
	// BusTypeFPCI is the FPCI bus (HGML_BUS_TYPE_FPCI).
	BusTypeFPCI BusType = 3
	// BusTypeAGP is the AGP bus (HGML_BUS_TYPE_AGP).
	BusTypeAGP BusType = 4
)

// String returns a human-readable name for the bus type.
func (b BusType) String() string {
	switch b {
	case BusTypePCI:
		return "PCI"
	case BusTypePCIE:
		return "PCIE"
	case BusTypeFPCI:
		return "FPCI"
	case BusTypeAGP:
		return "AGP"
	default:
		return "Unknown"
	}
}

// SliceProfile is a MIG slice (GPU instance) profile identifier. The values are
// the exact discrete profile set defined by hgml.h (API 13); there is no
// wildcard. Use Slices with a concrete profile.
type SliceProfile = abi.SliceProfile

// MIG slice profiles (header-parity values).
const (
	// Slice1 is the 1-slice profile (0x0).
	Slice1 = abi.Slice1
	// Slice2 is the 2-slice profile (0x1).
	Slice2 = abi.Slice2
	// Slice3 is the 3-slice profile (0x2).
	Slice3 = abi.Slice3
	// Slice4 is the 4-slice profile (0x3).
	Slice4 = abi.Slice4
	// Slice7 is the 7-slice profile (0x4).
	Slice7 = abi.Slice7
	// Slice8 is the 8-slice profile (0x5).
	Slice8 = abi.Slice8
	// Slice6 is the 6-slice profile (0x6).
	Slice6 = abi.Slice6
	// Slice1Rev1 is the 1-slice rev1 profile (0x7).
	Slice1Rev1 = abi.Slice1Rev1
	// Slice2Rev1 is the 2-slice rev1 profile (0x8).
	Slice2Rev1 = abi.Slice2Rev1
	// Slice1Rev2 is the 1-slice rev2 profile (0x9).
	Slice1Rev2 = abi.Slice1Rev2
	// Slice1GFX is the 1-slice GFX profile (0x0A).
	Slice1GFX = abi.Slice1GFX
	// Slice2GFX is the 2-slice GFX profile (0x0B).
	Slice2GFX = abi.Slice2GFX
	// Slice4GFX is the 4-slice GFX profile (0x0C).
	Slice4GFX = abi.Slice4GFX
	// Slice1NoME is the 1-slice no-ME profile (0x0D).
	Slice1NoME = abi.Slice1NoME
	// Slice2NoME is the 2-slice no-ME profile (0x0E).
	Slice2NoME = abi.Slice2NoME
	// Slice1AllME is the 1-slice all-ME profile (0x0F).
	Slice1AllME = abi.Slice1AllME
	// Slice2AllME is the 2-slice all-ME profile (0x10).
	Slice2AllME = abi.Slice2AllME
	// Slice2CE is the 2-CE profile (0x50).
	Slice2CE = abi.Slice2CE
	// Slice4CE is the 4-CE profile (0x51).
	Slice4CE = abi.Slice4CE
	// Slice8CE is the 8-CE profile (0x52).
	Slice8CE = abi.Slice8CE
	// Slice16CE is the 16-CE profile (0x53).
	Slice16CE = abi.Slice16CE
	// Slice14CE is the 14-CE profile (0x54).
	Slice14CE = abi.Slice14CE
	// SliceProfileCount is the profile count bound (HGML_GPU_INSTANCE_PROFILE_COUNT, 0x55).
	SliceProfileCount = abi.SliceProfileCount
)

// ComputeSliceProfile is a MIG compute-slice (compute instance) profile
// identifier (header parity).
type ComputeSliceProfile = abi.ComputeSliceProfile

// MIG compute-slice profiles.
const (
	// ComputeSlice1 is the 1-slice compute profile (0x0).
	ComputeSlice1 = abi.ComputeSlice1
	// ComputeSlice2 is the 2-slice compute profile (0x1).
	ComputeSlice2 = abi.ComputeSlice2
	// ComputeSlice3 is the 3-slice compute profile (0x2).
	ComputeSlice3 = abi.ComputeSlice3
	// ComputeSlice4 is the 4-slice compute profile (0x3).
	ComputeSlice4 = abi.ComputeSlice4
	// ComputeSlice7 is the 7-slice compute profile (0x4).
	ComputeSlice7 = abi.ComputeSlice7
	// ComputeSlice8 is the 8-slice compute profile (0x5).
	ComputeSlice8 = abi.ComputeSlice8
	// ComputeSlice6 is the 6-slice compute profile (0x6).
	ComputeSlice6 = abi.ComputeSlice6
	// ComputeSlice1Rev1 is the 1-slice rev1 compute profile (0x7).
	ComputeSlice1Rev1 = abi.ComputeSlice1Rev1
	// ComputeSlice1CU is the 1-CU compute profile (0x8).
	ComputeSlice1CU = abi.ComputeSlice1CU
	// ComputeSlice2CU is the 2-CU compute profile (0x9).
	ComputeSlice2CU = abi.ComputeSlice2CU
	// ComputeSlice3CU is the 3-CU compute profile (0xa).
	ComputeSlice3CU = abi.ComputeSlice3CU
	// ComputeSlice1CE is the 1-CE compute profile (0xb).
	ComputeSlice1CE = abi.ComputeSlice1CE
	// ComputeSlice2CE is the 2-CE compute profile (0xc).
	ComputeSlice2CE = abi.ComputeSlice2CE
	// ComputeSlice3CE is the 3-CE compute profile (0xd).
	ComputeSlice3CE = abi.ComputeSlice3CE
	// ComputeSlice4CE is the 4-CE compute profile (0xe).
	ComputeSlice4CE = abi.ComputeSlice4CE
	// ComputeSlice5CE is the 5-CE compute profile (0xf).
	ComputeSlice5CE = abi.ComputeSlice5CE
	// ComputeSlice6CE is the 6-CE compute profile (0x10).
	ComputeSlice6CE = abi.ComputeSlice6CE
	// ComputeSlice7CE is the 7-CE compute profile (0x11).
	ComputeSlice7CE = abi.ComputeSlice7CE
	// ComputeSlice8CE is the 8-CE compute profile (0x12).
	ComputeSlice8CE = abi.ComputeSlice8CE
	// ComputeSlice9CE is the 9-CE compute profile (0x13).
	ComputeSlice9CE = abi.ComputeSlice9CE
	// ComputeSlice10CE is the 10-CE compute profile (0x14).
	ComputeSlice10CE = abi.ComputeSlice10CE
	// ComputeSlice11CE is the 11-CE compute profile (0x15).
	ComputeSlice11CE = abi.ComputeSlice11CE
	// ComputeSlice12CE is the 12-CE compute profile (0x16).
	ComputeSlice12CE = abi.ComputeSlice12CE
	// ComputeSlice13CE is the 13-CE compute profile (0x17).
	ComputeSlice13CE = abi.ComputeSlice13CE
	// ComputeSlice14CE is the 14-CE compute profile (0x18).
	ComputeSlice14CE = abi.ComputeSlice14CE
	// ComputeSlice15CE is the 15-CE compute profile (0x19).
	ComputeSlice15CE = abi.ComputeSlice15CE
	// ComputeSlice16CE is the 16-CE compute profile (0x1a).
	ComputeSlice16CE = abi.ComputeSlice16CE
	// ComputeSliceProfileCount is the compute-profile count bound (HGML_COMPUTE_INSTANCE_PROFILE_COUNT, 0x1b).
	ComputeSliceProfileCount = abi.ComputeSliceProfileCount
)

// IcnLinkCapability identifies an ICN link capability to query
// (hgmlIcnLinkCapability_t).
type IcnLinkCapability = abi.IcnLinkCapability

// ICN link capabilities.
const (
	// IcnCapP2PSupported queries peer-to-peer support (HGML_ICNLINK_CAP_P2P_SUPPORTED).
	IcnCapP2PSupported = abi.IcnCapP2PSupported
	// IcnCapSysmemAccess queries system-memory access (HGML_ICNLINK_CAP_SYSMEM_ACCESS).
	IcnCapSysmemAccess = abi.IcnCapSysmemAccess
	// IcnCapP2PAtomics queries peer-to-peer atomics (HGML_ICNLINK_CAP_P2P_ATOMICS).
	IcnCapP2PAtomics = abi.IcnCapP2PAtomics
	// IcnCapSysmemAtomics queries system-memory atomics (HGML_ICNLINK_CAP_SYSMEM_ATOMICS).
	IcnCapSysmemAtomics = abi.IcnCapSysmemAtomics
	// IcnCapSliBridge queries SLI bridge support (HGML_ICNLINK_CAP_SLI_BRIDGE).
	IcnCapSliBridge = abi.IcnCapSliBridge
	// IcnCapValid queries whether the capability is valid (HGML_ICNLINK_CAP_VALID).
	IcnCapValid = abi.IcnCapValid
)

// IcnLinkErrorCounter identifies an ICN link error counter
// (hgmlIcnLinkErrorCounter_t).
type IcnLinkErrorCounter = abi.IcnLinkErrorCounter

// ICN link error counters.
const (
	// IcnErrorDLReplay counts data-link replays (HGML_ICNLINK_ERROR_DL_REPLAY).
	IcnErrorDLReplay = abi.IcnErrorDLReplay
	// IcnErrorDLRecovery counts data-link recoveries (HGML_ICNLINK_ERROR_DL_RECOVERY).
	IcnErrorDLRecovery = abi.IcnErrorDLRecovery
	// IcnErrorDLCrcFlit counts data-link CRC flit errors (HGML_ICNLINK_ERROR_DL_CRC_FLIT).
	IcnErrorDLCrcFlit = abi.IcnErrorDLCrcFlit
	// IcnErrorDLCrcData counts data-link CRC data errors (HGML_ICNLINK_ERROR_DL_CRC_DATA).
	IcnErrorDLCrcData = abi.IcnErrorDLCrcData
	// IcnErrorDLEccData counts data-link ECC data errors (HGML_ICNLINK_ERROR_DL_ECC_DATA).
	IcnErrorDLEccData = abi.IcnErrorDLEccData
)

// IcnLinkDeviceType identifies the device at the remote end of an ICN link
// (hgmlIntIcnLinkDeviceType_t).
type IcnLinkDeviceType = abi.IcnLinkDeviceType

// ICN remote device types.
const (
	// IcnDevicePPU is a PPU device (HGML_ICNLINK_DEVICE_TYPE_PPU).
	IcnDevicePPU = abi.IcnDevicePPU
	// IcnDeviceIBMNPU is an IBM NPU device (HGML_ICNLINK_DEVICE_TYPE_IBMNPU).
	IcnDeviceIBMNPU = abi.IcnDeviceIBMNPU
	// IcnDeviceSwitch is a switch (HGML_ICNLINK_DEVICE_TYPE_SWITCH).
	IcnDeviceSwitch = abi.IcnDeviceSwitch
	// IcnDeviceUnknown is an unknown device (HGML_ICNLINK_DEVICE_TYPE_UNKNOWN).
	IcnDeviceUnknown = abi.IcnDeviceUnknown
)

// IcnLinkUtilizationCountUnits selects the unit of an ICN utilization counter
// (hgmlIcnLinkUtilizationCountUnits_t).
type IcnLinkUtilizationCountUnits = abi.IcnLinkUtilizationCountUnits

// ICN utilization counter units.
const (
	// IcnUnitCycles counts cycles (HGML_ICNLINK_COUNTER_UNIT_CYCLES).
	IcnUnitCycles = abi.IcnUnitCycles
	// IcnUnitPackets counts packets (HGML_ICNLINK_COUNTER_UNIT_PACKETS).
	IcnUnitPackets = abi.IcnUnitPackets
	// IcnUnitBytes counts bytes (HGML_ICNLINK_COUNTER_UNIT_BYTES).
	IcnUnitBytes = abi.IcnUnitBytes
)

// IcnLinkUtilizationCountPktTypes is a bitmask of ICN packet types to count
// (hgmlIcnLinkUtilizationCountPktTypes_t).
type IcnLinkUtilizationCountPktTypes = abi.IcnLinkUtilizationCountPktTypes

// ICN utilization packet-type filters.
const (
	// IcnPktNop counts NOP packets (HGML_ICNLINK_COUNTER_PKTYPE_NOP).
	IcnPktNop = abi.IcnPktNop
	// IcnPktRead counts read packets (HGML_ICNLINK_COUNTER_PKTYPE_READ).
	IcnPktRead = abi.IcnPktRead
	// IcnPktWrite counts write packets (HGML_ICNLINK_COUNTER_PKTYPE_WRITE).
	IcnPktWrite = abi.IcnPktWrite
	// IcnPktRatom counts remote-atomic packets (HGML_ICNLINK_COUNTER_PKTYPE_RATOM).
	IcnPktRatom = abi.IcnPktRatom
	// IcnPktNratom counts non-remote-atomic packets (HGML_ICNLINK_COUNTER_PKTYPE_NRATOM).
	IcnPktNratom = abi.IcnPktNratom
	// IcnPktFlush counts flush packets (HGML_ICNLINK_COUNTER_PKTYPE_FLUSH).
	IcnPktFlush = abi.IcnPktFlush
	// IcnPktRespData counts response-with-data packets (HGML_ICNLINK_COUNTER_PKTYPE_RESP_DATA).
	IcnPktRespData = abi.IcnPktRespData
	// IcnPktRespNoData counts response-without-data packets (HGML_ICNLINK_COUNTER_PKTYPE_RESP_NODATA).
	IcnPktRespNoData = abi.IcnPktRespNoData
	// IcnPktAll counts all packet types (HGML_ICNLINK_COUNTER_PKTYPE_ALL).
	IcnPktAll = abi.IcnPktAll
)

// IcnLinkUtilizationControl configures an ICN utilization counter
// (hgmlIcnLinkUtilizationControl_t).
type IcnLinkUtilizationControl = abi.IcnLinkUtilizationControl

// FabricState is the fabric registration state (hgmlGpuFabricState_t).
type FabricState = abi.GpuFabricState

// Fabric states.
const (
	// FabricStateNotSupported means fabric is not supported (HGML_GPU_FABRIC_STATE_NOT_SUPPORTED).
	FabricStateNotSupported = abi.FabricStateNotSupported
	// FabricStateNotStarted means fabric registration has not started (HGML_GPU_FABRIC_STATE_NOT_STARTED).
	FabricStateNotStarted = abi.FabricStateNotStarted
	// FabricStateInProgress means fabric registration is in progress (HGML_GPU_FABRIC_STATE_IN_PROGRESS).
	FabricStateInProgress = abi.FabricStateInProgress
	// FabricStateCompleted means fabric registration completed (HGML_GPU_FABRIC_STATE_COMPLETED).
	FabricStateCompleted = abi.FabricStateCompleted
)
