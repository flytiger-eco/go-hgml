/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import "strconv"

// EnableState reports whether a feature or link is enabled.
type EnableState int32

// EnableState values.
const (
	FeatureDisabled EnableState = 0
	FeatureEnabled  EnableState = 1
)

// String returns the enable-state name.
func (s EnableState) String() string {
	switch s {
	case FeatureDisabled:
		return "Disabled"
	case FeatureEnabled:
		return "Enabled"
	default:
		return "Unknown"
	}
}

// TemperatureSensors identifies a temperature sensor.
type TemperatureSensors int32

// TemperatureGPU is a TemperatureSensors value.
const TemperatureGPU TemperatureSensors = 0

// TemperatureThreshold identifies a temperature threshold sensor.
type TemperatureThreshold int32

// TemperatureThreshold values.
const (
	TemperatureThresholdShutdown     TemperatureThreshold = 0
	TemperatureThresholdSlowdown     TemperatureThreshold = 1
	TemperatureThresholdMemMax       TemperatureThreshold = 2
	TemperatureThresholdGpuMax       TemperatureThreshold = 3
	TemperatureThresholdAcousticMin  TemperatureThreshold = 4
	TemperatureThresholdAcousticCurr TemperatureThreshold = 5
	TemperatureThresholdAcousticMax  TemperatureThreshold = 6
)

// ClockType identifies a clock domain.
type ClockType int32

// ClockType values.
const (
	ClockGraphics ClockType = 0
	ClockSM       ClockType = 1
	ClockMem      ClockType = 2
	ClockVideo    ClockType = 3
)

// String returns the clock-type name.
func (c ClockType) String() string {
	switch c {
	case ClockGraphics:
		return "Graphics"
	case ClockSM:
		return "SM"
	case ClockMem:
		return "Mem"
	case ClockVideo:
		return "Video"
	default:
		return "Unknown"
	}
}

// ClockID identifies which clock value to query within a domain.
type ClockID int32

// ClockID values.
const (
	ClockIDCurrent          ClockID = 0
	ClockIDAppClockTarget   ClockID = 1
	ClockIDAppClockDefault  ClockID = 2
	ClockIDCustomerBoostMax ClockID = 3
)

// Brand identifies the device brand family.
type Brand int32

// Brand values.
const (
	BrandUnknown Brand = 0
	BrandZhenwu  Brand = 14
)

// String returns the brand name.
func (b Brand) String() string {
	switch b {
	case BrandZhenwu:
		return "Zhenwu"
	default:
		return "Unknown"
	}
}

// DeviceArchitecture identifies the device architecture family. The values are
// the HGML architecture identifiers (e.g. Zhenwu), not a generic GPU enum.
type DeviceArchitecture uint32

// DeviceArchitecture values.
const (
	ArchZhenwu  DeviceArchitecture = 7
	ArchUnknown DeviceArchitecture = 0xffffffff
)

// String returns the device-architecture name.
func (a DeviceArchitecture) String() string {
	switch a {
	case ArchZhenwu:
		return "Zhenwu"
	default:
		return "Unknown"
	}
}

// ComputeMode describes the device compute mode.
type ComputeMode int32

// ComputeMode values.
const (
	ComputeModeDefault          ComputeMode = 0
	ComputeModeExclusiveThread  ComputeMode = 1
	ComputeModeProhibited       ComputeMode = 2
	ComputeModeExclusiveProcess ComputeMode = 3
)

// String returns the compute-mode name.
func (m ComputeMode) String() string {
	switch m {
	case ComputeModeDefault:
		return "Default"
	case ComputeModeExclusiveThread:
		return "ExclusiveThread"
	case ComputeModeProhibited:
		return "Prohibited"
	case ComputeModeExclusiveProcess:
		return "ExclusiveProcess"
	default:
		return "Unknown"
	}
}

// MemoryErrorType selects corrected (single-bit) or uncorrected (double-bit) ECC.
type MemoryErrorType int32

// MemoryErrorType values.
const (
	MemoryErrorCorrected   MemoryErrorType = 0
	MemoryErrorUncorrected MemoryErrorType = 1
)

// EccCounterType selects volatile (since reset) or aggregate (lifetime) counters.
type EccCounterType int32

// EccCounterType values.
const (
	EccVolatile  EccCounterType = 0
	EccAggregate EccCounterType = 1
)

// MemoryLocation identifies an on-device memory location for ECC counters.
type MemoryLocation int32

// MemoryLocation values.
const (
	MemoryLocationL1Cache       MemoryLocation = 0
	MemoryLocationL2Cache       MemoryLocation = 1
	MemoryLocationDeviceMemory  MemoryLocation = 2
	MemoryLocationRegisterFile  MemoryLocation = 3
	MemoryLocationTextureMemory MemoryLocation = 4
	MemoryLocationTextureShm    MemoryLocation = 5
	MemoryLocationCbu           MemoryLocation = 6
	MemoryLocationSram          MemoryLocation = 7
)

// PState is a device performance state, P0 (highest) to P15 (lowest).
type PState int32

// PState values.
const (
	PState0       PState = 0
	PState1       PState = 1
	PState2       PState = 2
	PState3       PState = 3
	PStateUnknown PState = 32
)

// String returns the performance-state name.
func (p PState) String() string {
	if p >= 0 && p <= 15 {
		return "P" + strconv.Itoa(int(p))
	}
	return "Unknown"
}

// InforomObject identifies an inforom object.
type InforomObject int32

// InforomObject values.
const (
	InforomOem   InforomObject = 0
	InforomEcc   InforomObject = 1
	InforomPower InforomObject = 2
)

// GpuOperationMode describes the GPU operation mode (GOM).
type GpuOperationMode int32

// GpuOperationMode values.
const (
	GomAllOn   GpuOperationMode = 0
	GomCompute GpuOperationMode = 1
	GomLowDP   GpuOperationMode = 2
)

// DriverModel describes the driver model reported by the device
// (hgmlDriverModel_t).
type DriverModel int32

// DriverModel values.
const (
	DriverLinux DriverModel = 0xff
)

// AffinityScope selects the scope of a CPU/memory affinity query.
type AffinityScope uint32

// AffinityScope values.
const (
	AffinityScopeNode   AffinityScope = 0
	AffinityScopeSocket AffinityScope = 1
)

// PcieUtilCounter selects a PCIe throughput direction.
type PcieUtilCounter int32

// PcieUtilCounter values.
const (
	PcieUtilTxBytes PcieUtilCounter = 0
	PcieUtilRxBytes PcieUtilCounter = 1
)

// PerfPolicyType identifies a performance violation policy.
type PerfPolicyType int32

// PerfPolicyType values.
const (
	PerfPolicyPower          PerfPolicyType = 0
	PerfPolicyThermal        PerfPolicyType = 1
	PerfPolicySyncBoost      PerfPolicyType = 2
	PerfPolicyBoardLimit     PerfPolicyType = 3
	PerfPolicyLowUtilization PerfPolicyType = 4
	PerfPolicyReliability    PerfPolicyType = 5
)

// FanState reports whether a fan is operating normally.
type FanState int32

// FanState values.
const (
	FanNormal FanState = 0
	FanFailed FanState = 1
)

// LedColor is a unit identification LED color.
type LedColor int32

// LedColor values.
const (
	LedGreen LedColor = 0
	LedAmber LedColor = 1
)
