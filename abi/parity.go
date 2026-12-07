//go:build linux && amd64

/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
#include <stddef.h>

// Union member offsets for the parity guard. cgo renders C unions as opaque
// byte arrays, so these offsets are computed here with offsetof from the
// clean-room header rather than unsafe.Offsetof on the Go side.
enum {
	HGML_PARITY_OFF_VALUE_DVAL   = offsetof(hgmlValue_t, dVal),
	HGML_PARITY_OFF_VALUE_SIVAL  = offsetof(hgmlValue_t, siVal),
	HGML_PARITY_OFF_VALUE_UIVAL  = offsetof(hgmlValue_t, uiVal),
	HGML_PARITY_OFF_VALUE_ULVAL  = offsetof(hgmlValue_t, ulVal),
	HGML_PARITY_OFF_VALUE_ULLVAL = offsetof(hgmlValue_t, ullVal),
	HGML_PARITY_OFF_VALUE_SLLVAL = offsetof(hgmlValue_t, sllVal),
	HGML_PARITY_OFF_VALUE_USVAL  = offsetof(hgmlValue_t, usVal),

	HGML_PARITY_OFF_SCHED_PARAMS_ARR             = offsetof(hgmlVgpuSchedulerParams_t, vgpuSchedDataWithARR),
	HGML_PARITY_OFF_SCHED_PARAMS_ARR_AVGFACTOR   = offsetof(hgmlVgpuSchedulerParams_t, vgpuSchedDataWithARR.avgFactor),
	HGML_PARITY_OFF_SCHED_PARAMS_ARR_TIMESLICE   = offsetof(hgmlVgpuSchedulerParams_t, vgpuSchedDataWithARR.timeslice),
	HGML_PARITY_OFF_SCHED_PARAMS_PLAIN           = offsetof(hgmlVgpuSchedulerParams_t, vgpuSchedData),
	HGML_PARITY_OFF_SCHED_PARAMS_PLAIN_TIMESLICE = offsetof(hgmlVgpuSchedulerParams_t, vgpuSchedData.timeslice),

	HGML_PARITY_OFF_SCHED_SET_ARR             = offsetof(hgmlVgpuSchedulerSetParams_t, vgpuSchedDataWithARR),
	HGML_PARITY_OFF_SCHED_SET_ARR_AVGFACTOR   = offsetof(hgmlVgpuSchedulerSetParams_t, vgpuSchedDataWithARR.avgFactor),
	HGML_PARITY_OFF_SCHED_SET_ARR_FREQUENCY   = offsetof(hgmlVgpuSchedulerSetParams_t, vgpuSchedDataWithARR.frequency),
	HGML_PARITY_OFF_SCHED_SET_PLAIN           = offsetof(hgmlVgpuSchedulerSetParams_t, vgpuSchedData),
	HGML_PARITY_OFF_SCHED_SET_PLAIN_TIMESLICE = offsetof(hgmlVgpuSchedulerSetParams_t, vgpuSchedData.timeslice),
};
*/
import "C"

import "unsafe"

// parityData is the derived ABI fact set: struct sizes/field offsets and numeric
// constant values. It is computed from the clean-room hgml.h via cgo and compared
// against the committed golden manifest (testdata/parity_manifest.json), which
// was verified against the T-Head SAIL SDK and libhgml.so on
// x86_64-linux. These are derived facts, not proprietary text.
type parityData struct {
	Meta      map[string]string       `json:"_meta,omitempty"`
	Structs   map[string]parityStruct `json:"structs"`
	Constants map[string]int64        `json:"constants"`
}

type parityStruct struct {
	Size   int            `json:"size"`
	Fields map[string]int `json:"fields"`
}

func computeParity() parityData {
	d := parityData{Structs: map[string]parityStruct{}, Constants: map[string]int64{}}

	{
		var x C.hgmlAccountingStats_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["gpuUtilization"] = int(unsafe.Offsetof(x.gpuUtilization))
		ps.Fields["memoryUtilization"] = int(unsafe.Offsetof(x.memoryUtilization))
		ps.Fields["maxMemoryUsage"] = int(unsafe.Offsetof(x.maxMemoryUsage))
		ps.Fields["time"] = int(unsafe.Offsetof(x.time))
		ps.Fields["startTime"] = int(unsafe.Offsetof(x.startTime))
		ps.Fields["isRunning"] = int(unsafe.Offsetof(x.isRunning))
		ps.Fields["reserved"] = int(unsafe.Offsetof(x.reserved))
		d.Structs["hgmlAccountingStats_t"] = ps
	}
	{
		var x C.hgmlBAR1Memory_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["bar1Total"] = int(unsafe.Offsetof(x.bar1Total))
		ps.Fields["bar1Free"] = int(unsafe.Offsetof(x.bar1Free))
		ps.Fields["bar1Used"] = int(unsafe.Offsetof(x.bar1Used))
		d.Structs["hgmlBAR1Memory_t"] = ps
	}
	{
		var x C.hgmlBlacklistDeviceInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["pciInfo"] = int(unsafe.Offsetof(x.pciInfo))
		ps.Fields["uuid"] = int(unsafe.Offsetof(x.uuid))
		d.Structs["hgmlBlacklistDeviceInfo_t"] = ps
	}
	{
		var x C.hgmlBridgeChipHierarchy_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["bridgeCount"] = int(unsafe.Offsetof(x.bridgeCount))
		ps.Fields["bridgeChipInfo"] = int(unsafe.Offsetof(x.bridgeChipInfo))
		d.Structs["hgmlBridgeChipHierarchy_t"] = ps
	}
	{
		var x C.hgmlC2cModeInfo_v1_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["isC2cEnabled"] = int(unsafe.Offsetof(x.isC2cEnabled))
		d.Structs["hgmlC2cModeInfo_v1_t"] = ps
	}
	{
		var x C.hgmlClkMonStatus_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["bGlobalStatus"] = int(unsafe.Offsetof(x.bGlobalStatus))
		ps.Fields["clkMonListSize"] = int(unsafe.Offsetof(x.clkMonListSize))
		ps.Fields["clkMonList"] = int(unsafe.Offsetof(x.clkMonList))
		d.Structs["hgmlClkMonStatus_t"] = ps
	}
	{
		var x C.hgmlComputeInstanceInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["device"] = int(unsafe.Offsetof(x.device))
		ps.Fields["gpuInstance"] = int(unsafe.Offsetof(x.gpuInstance))
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["profileId"] = int(unsafe.Offsetof(x.profileId))
		ps.Fields["placement"] = int(unsafe.Offsetof(x.placement))
		d.Structs["hgmlComputeInstanceInfo_t"] = ps
	}
	{
		var x C.hgmlComputeInstancePlacement_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["start"] = int(unsafe.Offsetof(x.start))
		ps.Fields["size"] = int(unsafe.Offsetof(x.size))
		d.Structs["hgmlComputeInstancePlacement_t"] = ps
	}
	{
		var x C.hgmlComputeInstanceProfileInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["sliceCount"] = int(unsafe.Offsetof(x.sliceCount))
		ps.Fields["instanceCount"] = int(unsafe.Offsetof(x.instanceCount))
		ps.Fields["multiprocessorCount"] = int(unsafe.Offsetof(x.multiprocessorCount))
		ps.Fields["sharedCopyEngineCount"] = int(unsafe.Offsetof(x.sharedCopyEngineCount))
		ps.Fields["sharedDecoderCount"] = int(unsafe.Offsetof(x.sharedDecoderCount))
		ps.Fields["sharedEncoderCount"] = int(unsafe.Offsetof(x.sharedEncoderCount))
		ps.Fields["sharedJpegCount"] = int(unsafe.Offsetof(x.sharedJpegCount))
		ps.Fields["sharedOfaCount"] = int(unsafe.Offsetof(x.sharedOfaCount))
		d.Structs["hgmlComputeInstanceProfileInfo_t"] = ps
	}
	{
		var x C.hgmlComputeInstanceProfileInfo_v2_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["sliceCount"] = int(unsafe.Offsetof(x.sliceCount))
		ps.Fields["instanceCount"] = int(unsafe.Offsetof(x.instanceCount))
		ps.Fields["multiprocessorCount"] = int(unsafe.Offsetof(x.multiprocessorCount))
		ps.Fields["sharedCopyEngineCount"] = int(unsafe.Offsetof(x.sharedCopyEngineCount))
		ps.Fields["sharedDecoderCount"] = int(unsafe.Offsetof(x.sharedDecoderCount))
		ps.Fields["sharedEncoderCount"] = int(unsafe.Offsetof(x.sharedEncoderCount))
		ps.Fields["sharedJpegCount"] = int(unsafe.Offsetof(x.sharedJpegCount))
		ps.Fields["sharedOfaCount"] = int(unsafe.Offsetof(x.sharedOfaCount))
		ps.Fields["name"] = int(unsafe.Offsetof(x.name))
		d.Structs["hgmlComputeInstanceProfileInfo_v2_t"] = ps
	}
	{
		var x C.hgmlConfComputeGpuAttestationReport_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["isCecAttestationReportPresent"] = int(unsafe.Offsetof(x.isCecAttestationReportPresent))
		ps.Fields["attestationReportSize"] = int(unsafe.Offsetof(x.attestationReportSize))
		ps.Fields["cecAttestationReportSize"] = int(unsafe.Offsetof(x.cecAttestationReportSize))
		ps.Fields["nonce"] = int(unsafe.Offsetof(x.nonce))
		ps.Fields["attestationReport"] = int(unsafe.Offsetof(x.attestationReport))
		ps.Fields["cecAttestationReport"] = int(unsafe.Offsetof(x.cecAttestationReport))
		d.Structs["hgmlConfComputeGpuAttestationReport_t"] = ps
	}
	{
		var x C.hgmlConfComputeGpuCertificate_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["certChainSize"] = int(unsafe.Offsetof(x.certChainSize))
		ps.Fields["attestationCertChainSize"] = int(unsafe.Offsetof(x.attestationCertChainSize))
		ps.Fields["certChain"] = int(unsafe.Offsetof(x.certChain))
		ps.Fields["attestationCertChain"] = int(unsafe.Offsetof(x.attestationCertChain))
		d.Structs["hgmlConfComputeGpuCertificate_t"] = ps
	}
	{
		var x C.hgmlConfComputeMemSizeInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["protectedMemSizeKib"] = int(unsafe.Offsetof(x.protectedMemSizeKib))
		ps.Fields["unprotectedMemSizeKib"] = int(unsafe.Offsetof(x.unprotectedMemSizeKib))
		d.Structs["hgmlConfComputeMemSizeInfo_t"] = ps
	}
	{
		var x C.hgmlConfComputeSystemCaps_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["cpuCaps"] = int(unsafe.Offsetof(x.cpuCaps))
		ps.Fields["gpusCaps"] = int(unsafe.Offsetof(x.gpusCaps))
		d.Structs["hgmlConfComputeSystemCaps_t"] = ps
	}
	{
		var x C.hgmlConfComputeSystemState_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["environment"] = int(unsafe.Offsetof(x.environment))
		ps.Fields["ccFeature"] = int(unsafe.Offsetof(x.ccFeature))
		ps.Fields["devToolsMode"] = int(unsafe.Offsetof(x.devToolsMode))
		d.Structs["hgmlConfComputeSystemState_t"] = ps
	}
	{
		var x C.hgmlDeviceAttributes_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["multiprocessorCount"] = int(unsafe.Offsetof(x.multiprocessorCount))
		ps.Fields["sharedCopyEngineCount"] = int(unsafe.Offsetof(x.sharedCopyEngineCount))
		ps.Fields["sharedDecoderCount"] = int(unsafe.Offsetof(x.sharedDecoderCount))
		ps.Fields["sharedEncoderCount"] = int(unsafe.Offsetof(x.sharedEncoderCount))
		ps.Fields["sharedJpegCount"] = int(unsafe.Offsetof(x.sharedJpegCount))
		ps.Fields["sharedOfaCount"] = int(unsafe.Offsetof(x.sharedOfaCount))
		ps.Fields["gpuInstanceSliceCount"] = int(unsafe.Offsetof(x.gpuInstanceSliceCount))
		ps.Fields["computeInstanceSliceCount"] = int(unsafe.Offsetof(x.computeInstanceSliceCount))
		ps.Fields["memorySizeMB"] = int(unsafe.Offsetof(x.memorySizeMB))
		d.Structs["hgmlDeviceAttributes_t"] = ps
	}
	{
		var x C.hgmlEccErrorCounts_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["l1Cache"] = int(unsafe.Offsetof(x.l1Cache))
		ps.Fields["l2Cache"] = int(unsafe.Offsetof(x.l2Cache))
		ps.Fields["deviceMemory"] = int(unsafe.Offsetof(x.deviceMemory))
		ps.Fields["registerFile"] = int(unsafe.Offsetof(x.registerFile))
		d.Structs["hgmlEccErrorCounts_t"] = ps
	}
	{
		var x C.hgmlEncoderSessionInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["sessionId"] = int(unsafe.Offsetof(x.sessionId))
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["vgpuInstance"] = int(unsafe.Offsetof(x.vgpuInstance))
		ps.Fields["codecType"] = int(unsafe.Offsetof(x.codecType))
		ps.Fields["hResolution"] = int(unsafe.Offsetof(x.hResolution))
		ps.Fields["vResolution"] = int(unsafe.Offsetof(x.vResolution))
		ps.Fields["averageFps"] = int(unsafe.Offsetof(x.averageFps))
		ps.Fields["averageLatency"] = int(unsafe.Offsetof(x.averageLatency))
		d.Structs["hgmlEncoderSessionInfo_t"] = ps
	}
	{
		var x C.hgmlEventData_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["device"] = int(unsafe.Offsetof(x.device))
		ps.Fields["eventType"] = int(unsafe.Offsetof(x.eventType))
		ps.Fields["eventData"] = int(unsafe.Offsetof(x.eventData))
		ps.Fields["gpuInstanceId"] = int(unsafe.Offsetof(x.gpuInstanceId))
		ps.Fields["computeInstanceId"] = int(unsafe.Offsetof(x.computeInstanceId))
		d.Structs["hgmlEventData_t"] = ps
	}
	{
		var x C.hgmlExcludedDeviceInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["pciInfo"] = int(unsafe.Offsetof(x.pciInfo))
		ps.Fields["uuid"] = int(unsafe.Offsetof(x.uuid))
		d.Structs["hgmlExcludedDeviceInfo_t"] = ps
	}
	{
		var x C.hgmlFBCSessionInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["sessionId"] = int(unsafe.Offsetof(x.sessionId))
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["vgpuInstance"] = int(unsafe.Offsetof(x.vgpuInstance))
		ps.Fields["displayOrdinal"] = int(unsafe.Offsetof(x.displayOrdinal))
		ps.Fields["sessionType"] = int(unsafe.Offsetof(x.sessionType))
		ps.Fields["sessionFlags"] = int(unsafe.Offsetof(x.sessionFlags))
		ps.Fields["hMaxResolution"] = int(unsafe.Offsetof(x.hMaxResolution))
		ps.Fields["vMaxResolution"] = int(unsafe.Offsetof(x.vMaxResolution))
		ps.Fields["hResolution"] = int(unsafe.Offsetof(x.hResolution))
		ps.Fields["vResolution"] = int(unsafe.Offsetof(x.vResolution))
		ps.Fields["averageFPS"] = int(unsafe.Offsetof(x.averageFPS))
		ps.Fields["averageLatency"] = int(unsafe.Offsetof(x.averageLatency))
		d.Structs["hgmlFBCSessionInfo_t"] = ps
	}
	{
		var x C.hgmlFBCStats_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["sessionsCount"] = int(unsafe.Offsetof(x.sessionsCount))
		ps.Fields["averageFPS"] = int(unsafe.Offsetof(x.averageFPS))
		ps.Fields["averageLatency"] = int(unsafe.Offsetof(x.averageLatency))
		d.Structs["hgmlFBCStats_t"] = ps
	}
	{
		var x C.hgmlFieldValue_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["fieldId"] = int(unsafe.Offsetof(x.fieldId))
		ps.Fields["scopeId"] = int(unsafe.Offsetof(x.scopeId))
		ps.Fields["timestamp"] = int(unsafe.Offsetof(x.timestamp))
		ps.Fields["latencyUsec"] = int(unsafe.Offsetof(x.latencyUsec))
		ps.Fields["valueType"] = int(unsafe.Offsetof(x.valueType))
		ps.Fields["hgmlReturn"] = int(unsafe.Offsetof(x.hgmlReturn))
		ps.Fields["value"] = int(unsafe.Offsetof(x.value))
		d.Structs["hgmlFieldValue_t"] = ps
	}
	{
		var x C.hgmlGpmMetricsGet_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["numMetrics"] = int(unsafe.Offsetof(x.numMetrics))
		ps.Fields["sample1"] = int(unsafe.Offsetof(x.sample1))
		ps.Fields["sample2"] = int(unsafe.Offsetof(x.sample2))
		ps.Fields["metrics"] = int(unsafe.Offsetof(x.metrics))
		d.Structs["hgmlGpmMetricsGet_t"] = ps
	}
	{
		var x C.hgmlGpmSupport_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["isSupportedDevice"] = int(unsafe.Offsetof(x.isSupportedDevice))
		d.Structs["hgmlGpmSupport_t"] = ps
	}
	{
		var x C.hgmlGpuDynamicPstatesInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["flags"] = int(unsafe.Offsetof(x.flags))
		ps.Fields["utilization"] = int(unsafe.Offsetof(x.utilization))
		d.Structs["hgmlGpuDynamicPstatesInfo_t"] = ps
	}
	{
		var x C.hgmlGpuFabricInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["clusterUuid"] = int(unsafe.Offsetof(x.clusterUuid))
		ps.Fields["status"] = int(unsafe.Offsetof(x.status))
		ps.Fields["cliqueId"] = int(unsafe.Offsetof(x.cliqueId))
		ps.Fields["state"] = int(unsafe.Offsetof(x.state))
		d.Structs["hgmlGpuFabricInfo_t"] = ps
	}
	{
		var x C.hgmlGpuInstanceInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["device"] = int(unsafe.Offsetof(x.device))
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["profileId"] = int(unsafe.Offsetof(x.profileId))
		ps.Fields["placement"] = int(unsafe.Offsetof(x.placement))
		d.Structs["hgmlGpuInstanceInfo_t"] = ps
	}
	{
		var x C.hgmlGpuInstancePlacement_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["start"] = int(unsafe.Offsetof(x.start))
		ps.Fields["size"] = int(unsafe.Offsetof(x.size))
		d.Structs["hgmlGpuInstancePlacement_t"] = ps
	}
	{
		var x C.hgmlGpuInstanceProfileInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["isP2pSupported"] = int(unsafe.Offsetof(x.isP2pSupported))
		ps.Fields["sliceCount"] = int(unsafe.Offsetof(x.sliceCount))
		ps.Fields["instanceCount"] = int(unsafe.Offsetof(x.instanceCount))
		ps.Fields["multiprocessorCount"] = int(unsafe.Offsetof(x.multiprocessorCount))
		ps.Fields["copyEngineCount"] = int(unsafe.Offsetof(x.copyEngineCount))
		ps.Fields["decoderCount"] = int(unsafe.Offsetof(x.decoderCount))
		ps.Fields["encoderCount"] = int(unsafe.Offsetof(x.encoderCount))
		ps.Fields["jpegCount"] = int(unsafe.Offsetof(x.jpegCount))
		ps.Fields["ofaCount"] = int(unsafe.Offsetof(x.ofaCount))
		ps.Fields["memorySizeMB"] = int(unsafe.Offsetof(x.memorySizeMB))
		d.Structs["hgmlGpuInstanceProfileInfo_t"] = ps
	}
	{
		var x C.hgmlGpuInstanceProfileInfo_v2_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["isP2pSupported"] = int(unsafe.Offsetof(x.isP2pSupported))
		ps.Fields["sliceCount"] = int(unsafe.Offsetof(x.sliceCount))
		ps.Fields["instanceCount"] = int(unsafe.Offsetof(x.instanceCount))
		ps.Fields["multiprocessorCount"] = int(unsafe.Offsetof(x.multiprocessorCount))
		ps.Fields["copyEngineCount"] = int(unsafe.Offsetof(x.copyEngineCount))
		ps.Fields["decoderCount"] = int(unsafe.Offsetof(x.decoderCount))
		ps.Fields["encoderCount"] = int(unsafe.Offsetof(x.encoderCount))
		ps.Fields["jpegCount"] = int(unsafe.Offsetof(x.jpegCount))
		ps.Fields["ofaCount"] = int(unsafe.Offsetof(x.ofaCount))
		ps.Fields["memorySizeMB"] = int(unsafe.Offsetof(x.memorySizeMB))
		ps.Fields["name"] = int(unsafe.Offsetof(x.name))
		d.Structs["hgmlGpuInstanceProfileInfo_v2_t"] = ps
	}
	{
		var x C.hgmlGpuThermalSettings_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["count"] = int(unsafe.Offsetof(x.count))
		ps.Fields["sensor"] = int(unsafe.Offsetof(x.sensor))
		d.Structs["hgmlGpuThermalSettings_t"] = ps
	}
	{
		var x C.hgmlHwbcEntry_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["hwbcId"] = int(unsafe.Offsetof(x.hwbcId))
		ps.Fields["firmwareVersion"] = int(unsafe.Offsetof(x.firmwareVersion))
		d.Structs["hgmlHwbcEntry_t"] = ps
	}
	{
		var x C.hgmlIcnLinkPowerThres_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["lowPwrThreshold"] = int(unsafe.Offsetof(x.lowPwrThreshold))
		d.Structs["hgmlIcnLinkPowerThres_t"] = ps
	}
	{
		var x C.hgmlIcnLinkUtilizationControl_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["units"] = int(unsafe.Offsetof(x.units))
		ps.Fields["pktfilter"] = int(unsafe.Offsetof(x.pktfilter))
		d.Structs["hgmlIcnLinkUtilizationControl_t"] = ps
	}
	{
		var x C.hgmlLedState_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["cause"] = int(unsafe.Offsetof(x.cause))
		ps.Fields["color"] = int(unsafe.Offsetof(x.color))
		d.Structs["hgmlLedState_t"] = ps
	}
	{
		var x C.hgmlMemory_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["total"] = int(unsafe.Offsetof(x.total))
		ps.Fields["free"] = int(unsafe.Offsetof(x.free))
		ps.Fields["used"] = int(unsafe.Offsetof(x.used))
		d.Structs["hgmlMemory_t"] = ps
	}
	{
		var x C.hgmlMemory_v2_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["total"] = int(unsafe.Offsetof(x.total))
		ps.Fields["reserved"] = int(unsafe.Offsetof(x.reserved))
		ps.Fields["free"] = int(unsafe.Offsetof(x.free))
		ps.Fields["used"] = int(unsafe.Offsetof(x.used))
		d.Structs["hgmlMemory_v2_t"] = ps
	}
	{
		var x C.hgmlPSUInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["state"] = int(unsafe.Offsetof(x.state))
		ps.Fields["current"] = int(unsafe.Offsetof(x.current))
		ps.Fields["voltage"] = int(unsafe.Offsetof(x.voltage))
		ps.Fields["power"] = int(unsafe.Offsetof(x.power))
		d.Structs["hgmlPSUInfo_t"] = ps
	}
	{
		var x C.hgmlPciInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["busIdLegacy"] = int(unsafe.Offsetof(x.busIdLegacy))
		ps.Fields["domain"] = int(unsafe.Offsetof(x.domain))
		ps.Fields["bus"] = int(unsafe.Offsetof(x.bus))
		ps.Fields["device"] = int(unsafe.Offsetof(x.device))
		ps.Fields["pciDeviceId"] = int(unsafe.Offsetof(x.pciDeviceId))
		ps.Fields["pciSubSystemId"] = int(unsafe.Offsetof(x.pciSubSystemId))
		ps.Fields["busId"] = int(unsafe.Offsetof(x.busId))
		ps.Fields["globalPpuId"] = int(unsafe.Offsetof(x.anon0))
		ps.Fields["snicProtoType"] = int(unsafe.Offsetof(x.anon0))
		d.Structs["hgmlPciInfo_t"] = ps
	}
	{
		var x C.hgmlPowerValue_v2_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["powerScope"] = int(unsafe.Offsetof(x.powerScope))
		ps.Fields["powerValueMw"] = int(unsafe.Offsetof(x.powerValueMw))
		d.Structs["hgmlPowerValue_v2_t"] = ps
	}
	{
		var x C.hgmlProcessDetailList_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["mode"] = int(unsafe.Offsetof(x.mode))
		ps.Fields["numProcArrayEntries"] = int(unsafe.Offsetof(x.numProcArrayEntries))
		ps.Fields["procArray"] = int(unsafe.Offsetof(x.procArray))
		d.Structs["hgmlProcessDetailList_t"] = ps
	}
	{
		var x C.hgmlProcessInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["usedGpuMemory"] = int(unsafe.Offsetof(x.usedGpuMemory))
		ps.Fields["gpuInstanceId"] = int(unsafe.Offsetof(x.gpuInstanceId))
		ps.Fields["computeInstanceId"] = int(unsafe.Offsetof(x.computeInstanceId))
		d.Structs["hgmlProcessInfo_t"] = ps
	}
	{
		var x C.hgmlProcessInfo_v1_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["usedGpuMemory"] = int(unsafe.Offsetof(x.usedGpuMemory))
		d.Structs["hgmlProcessInfo_v1_t"] = ps
	}
	{
		var x C.hgmlProcessInfo_v2_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["usedGpuMemory"] = int(unsafe.Offsetof(x.usedGpuMemory))
		ps.Fields["gpuInstanceId"] = int(unsafe.Offsetof(x.gpuInstanceId))
		ps.Fields["computeInstanceId"] = int(unsafe.Offsetof(x.computeInstanceId))
		d.Structs["hgmlProcessInfo_v2_t"] = ps
	}
	{
		var x C.hgmlProcessUtilizationSample_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["timeStamp"] = int(unsafe.Offsetof(x.timeStamp))
		ps.Fields["smUtil"] = int(unsafe.Offsetof(x.smUtil))
		ps.Fields["memUtil"] = int(unsafe.Offsetof(x.memUtil))
		ps.Fields["encUtil"] = int(unsafe.Offsetof(x.encUtil))
		ps.Fields["decUtil"] = int(unsafe.Offsetof(x.decUtil))
		d.Structs["hgmlProcessUtilizationSample_t"] = ps
	}
	{
		var x C.hgmlRowRemapperHistogramValues_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["max"] = int(unsafe.Offsetof(x.max))
		ps.Fields["high"] = int(unsafe.Offsetof(x.high))
		ps.Fields["partial"] = int(unsafe.Offsetof(x.partial))
		ps.Fields["low"] = int(unsafe.Offsetof(x.low))
		ps.Fields["none"] = int(unsafe.Offsetof(x.none))
		d.Structs["hgmlRowRemapperHistogramValues_t"] = ps
	}
	{
		var x C.hgmlSample_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["timeStamp"] = int(unsafe.Offsetof(x.timeStamp))
		ps.Fields["sampleValue"] = int(unsafe.Offsetof(x.sampleValue))
		d.Structs["hgmlSample_t"] = ps
	}
	{
		var x C.hgmlUnitFanSpeeds_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["fans"] = int(unsafe.Offsetof(x.fans))
		ps.Fields["count"] = int(unsafe.Offsetof(x.count))
		d.Structs["hgmlUnitFanSpeeds_t"] = ps
	}
	{
		var x C.hgmlUnitInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["name"] = int(unsafe.Offsetof(x.name))
		ps.Fields["id"] = int(unsafe.Offsetof(x.id))
		ps.Fields["serial"] = int(unsafe.Offsetof(x.serial))
		ps.Fields["firmwareVersion"] = int(unsafe.Offsetof(x.firmwareVersion))
		d.Structs["hgmlUnitInfo_t"] = ps
	}
	{
		var x C.hgmlUtilization_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["gpu"] = int(unsafe.Offsetof(x.gpu))
		ps.Fields["memory"] = int(unsafe.Offsetof(x.memory))
		d.Structs["hgmlUtilization_t"] = ps
	}
	{
		var x C.hgmlValue_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["dVal"] = int(C.HGML_PARITY_OFF_VALUE_DVAL)
		ps.Fields["siVal"] = int(C.HGML_PARITY_OFF_VALUE_SIVAL)
		ps.Fields["uiVal"] = int(C.HGML_PARITY_OFF_VALUE_UIVAL)
		ps.Fields["ulVal"] = int(C.HGML_PARITY_OFF_VALUE_ULVAL)
		ps.Fields["ullVal"] = int(C.HGML_PARITY_OFF_VALUE_ULLVAL)
		ps.Fields["sllVal"] = int(C.HGML_PARITY_OFF_VALUE_SLLVAL)
		ps.Fields["usVal"] = int(C.HGML_PARITY_OFF_VALUE_USVAL)
		d.Structs["hgmlValue_t"] = ps
	}
	{
		var x C.hgmlVgpuInstanceUtilizationSample_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["vgpuInstance"] = int(unsafe.Offsetof(x.vgpuInstance))
		ps.Fields["timeStamp"] = int(unsafe.Offsetof(x.timeStamp))
		ps.Fields["smUtil"] = int(unsafe.Offsetof(x.smUtil))
		ps.Fields["memUtil"] = int(unsafe.Offsetof(x.memUtil))
		ps.Fields["encUtil"] = int(unsafe.Offsetof(x.encUtil))
		ps.Fields["decUtil"] = int(unsafe.Offsetof(x.decUtil))
		d.Structs["hgmlVgpuInstanceUtilizationSample_t"] = ps
	}
	{
		var x C.hgmlVgpuLicenseInfo_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["isLicensed"] = int(unsafe.Offsetof(x.isLicensed))
		ps.Fields["licenseExpiry"] = int(unsafe.Offsetof(x.licenseExpiry))
		ps.Fields["currentState"] = int(unsafe.Offsetof(x.currentState))
		d.Structs["hgmlVgpuLicenseInfo_t"] = ps
	}
	{
		var x C.hgmlVgpuMetadata_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["revision"] = int(unsafe.Offsetof(x.revision))
		ps.Fields["guestInfoState"] = int(unsafe.Offsetof(x.guestInfoState))
		ps.Fields["guestDriverVersion"] = int(unsafe.Offsetof(x.guestDriverVersion))
		ps.Fields["hostDriverVersion"] = int(unsafe.Offsetof(x.hostDriverVersion))
		ps.Fields["reserved"] = int(unsafe.Offsetof(x.reserved))
		ps.Fields["vgpuVirtualizationCaps"] = int(unsafe.Offsetof(x.vgpuVirtualizationCaps))
		ps.Fields["guestVgpuVersion"] = int(unsafe.Offsetof(x.guestVgpuVersion))
		ps.Fields["opaqueDataSize"] = int(unsafe.Offsetof(x.opaqueDataSize))
		ps.Fields["opaqueData"] = int(unsafe.Offsetof(x.opaqueData))
		d.Structs["hgmlVgpuMetadata_t"] = ps
	}
	{
		var x C.hgmlVgpuPgpuCompatibility_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["vgpuVmCompatibility"] = int(unsafe.Offsetof(x.vgpuVmCompatibility))
		ps.Fields["compatibilityLimitCode"] = int(unsafe.Offsetof(x.compatibilityLimitCode))
		d.Structs["hgmlVgpuPgpuCompatibility_t"] = ps
	}
	{
		var x C.hgmlVgpuPgpuMetadata_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["version"] = int(unsafe.Offsetof(x.version))
		ps.Fields["revision"] = int(unsafe.Offsetof(x.revision))
		ps.Fields["hostDriverVersion"] = int(unsafe.Offsetof(x.hostDriverVersion))
		ps.Fields["pgpuVirtualizationCaps"] = int(unsafe.Offsetof(x.pgpuVirtualizationCaps))
		ps.Fields["reserved"] = int(unsafe.Offsetof(x.reserved))
		ps.Fields["hostSupportedVgpuRange"] = int(unsafe.Offsetof(x.hostSupportedVgpuRange))
		ps.Fields["opaqueDataSize"] = int(unsafe.Offsetof(x.opaqueDataSize))
		ps.Fields["opaqueData"] = int(unsafe.Offsetof(x.opaqueData))
		d.Structs["hgmlVgpuPgpuMetadata_t"] = ps
	}
	{
		var x C.hgmlVgpuProcessUtilizationSample_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["vgpuInstance"] = int(unsafe.Offsetof(x.vgpuInstance))
		ps.Fields["pid"] = int(unsafe.Offsetof(x.pid))
		ps.Fields["processName"] = int(unsafe.Offsetof(x.processName))
		ps.Fields["timeStamp"] = int(unsafe.Offsetof(x.timeStamp))
		ps.Fields["smUtil"] = int(unsafe.Offsetof(x.smUtil))
		ps.Fields["memUtil"] = int(unsafe.Offsetof(x.memUtil))
		ps.Fields["encUtil"] = int(unsafe.Offsetof(x.encUtil))
		ps.Fields["decUtil"] = int(unsafe.Offsetof(x.decUtil))
		d.Structs["hgmlVgpuProcessUtilizationSample_t"] = ps
	}
	{
		var x C.hgmlVgpuSchedulerCapabilities_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["supportedSchedulers"] = int(unsafe.Offsetof(x.supportedSchedulers))
		ps.Fields["maxTimeslice"] = int(unsafe.Offsetof(x.maxTimeslice))
		ps.Fields["minTimeslice"] = int(unsafe.Offsetof(x.minTimeslice))
		ps.Fields["isArrModeSupported"] = int(unsafe.Offsetof(x.isArrModeSupported))
		ps.Fields["maxFrequencyForARR"] = int(unsafe.Offsetof(x.maxFrequencyForARR))
		ps.Fields["minFrequencyForARR"] = int(unsafe.Offsetof(x.minFrequencyForARR))
		ps.Fields["maxAvgFactorForARR"] = int(unsafe.Offsetof(x.maxAvgFactorForARR))
		ps.Fields["minAvgFactorForARR"] = int(unsafe.Offsetof(x.minAvgFactorForARR))
		d.Structs["hgmlVgpuSchedulerCapabilities_t"] = ps
	}
	{
		var x C.hgmlVgpuSchedulerGetState_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["schedulerPolicy"] = int(unsafe.Offsetof(x.schedulerPolicy))
		ps.Fields["arrMode"] = int(unsafe.Offsetof(x.arrMode))
		ps.Fields["schedulerParams"] = int(unsafe.Offsetof(x.schedulerParams))
		d.Structs["hgmlVgpuSchedulerGetState_t"] = ps
	}
	{
		var x C.hgmlVgpuSchedulerLog_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["engineId"] = int(unsafe.Offsetof(x.engineId))
		ps.Fields["schedulerPolicy"] = int(unsafe.Offsetof(x.schedulerPolicy))
		ps.Fields["arrMode"] = int(unsafe.Offsetof(x.arrMode))
		ps.Fields["schedulerParams"] = int(unsafe.Offsetof(x.schedulerParams))
		ps.Fields["entriesCount"] = int(unsafe.Offsetof(x.entriesCount))
		ps.Fields["logEntries"] = int(unsafe.Offsetof(x.logEntries))
		d.Structs["hgmlVgpuSchedulerLog_t"] = ps
	}
	{
		var x C.hgmlVgpuSchedulerParams_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["vgpuSchedDataWithARR"] = int(C.HGML_PARITY_OFF_SCHED_PARAMS_ARR)
		ps.Fields["vgpuSchedDataWithARR.avgFactor"] = int(C.HGML_PARITY_OFF_SCHED_PARAMS_ARR_AVGFACTOR)
		ps.Fields["vgpuSchedDataWithARR.timeslice"] = int(C.HGML_PARITY_OFF_SCHED_PARAMS_ARR_TIMESLICE)
		ps.Fields["vgpuSchedData"] = int(C.HGML_PARITY_OFF_SCHED_PARAMS_PLAIN)
		ps.Fields["vgpuSchedData.timeslice"] = int(C.HGML_PARITY_OFF_SCHED_PARAMS_PLAIN_TIMESLICE)
		d.Structs["hgmlVgpuSchedulerParams_t"] = ps
	}
	{
		var x C.hgmlVgpuSchedulerSetParams_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["vgpuSchedDataWithARR"] = int(C.HGML_PARITY_OFF_SCHED_SET_ARR)
		ps.Fields["vgpuSchedDataWithARR.avgFactor"] = int(C.HGML_PARITY_OFF_SCHED_SET_ARR_AVGFACTOR)
		ps.Fields["vgpuSchedDataWithARR.frequency"] = int(C.HGML_PARITY_OFF_SCHED_SET_ARR_FREQUENCY)
		ps.Fields["vgpuSchedData"] = int(C.HGML_PARITY_OFF_SCHED_SET_PLAIN)
		ps.Fields["vgpuSchedData.timeslice"] = int(C.HGML_PARITY_OFF_SCHED_SET_PLAIN_TIMESLICE)
		d.Structs["hgmlVgpuSchedulerSetParams_t"] = ps
	}
	{
		var x C.hgmlVgpuSchedulerSetState_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["schedulerPolicy"] = int(unsafe.Offsetof(x.schedulerPolicy))
		ps.Fields["enableARRMode"] = int(unsafe.Offsetof(x.enableARRMode))
		ps.Fields["schedulerParams"] = int(unsafe.Offsetof(x.schedulerParams))
		d.Structs["hgmlVgpuSchedulerSetState_t"] = ps
	}
	{
		var x C.hgmlVgpuVersion_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["minVersion"] = int(unsafe.Offsetof(x.minVersion))
		ps.Fields["maxVersion"] = int(unsafe.Offsetof(x.maxVersion))
		d.Structs["hgmlVgpuVersion_t"] = ps
	}
	{
		var x C.hgmlViolationTime_t
		ps := parityStruct{Size: int(unsafe.Sizeof(x)), Fields: map[string]int{}}
		ps.Fields["referenceTime"] = int(unsafe.Offsetof(x.referenceTime))
		ps.Fields["violationTime"] = int(unsafe.Offsetof(x.violationTime))
		d.Structs["hgmlViolationTime_t"] = ps
	}
	d.Constants["HGML_API_VERSION"] = int64(C.HGML_API_VERSION)
	d.Constants["HGML_VALUE_NOT_AVAILABLE"] = int64(C.HGML_VALUE_NOT_AVAILABLE)
	d.Constants["HGML_DEVICE_PCI_BUS_ID_BUFFER_SIZE"] = int64(C.HGML_DEVICE_PCI_BUS_ID_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_PCI_BUS_ID_BUFFER_V2_SIZE"] = int64(C.HGML_DEVICE_PCI_BUS_ID_BUFFER_V2_SIZE)
	d.Constants["HGML_ICNLINK_MAX_LINKS"] = int64(C.HGML_ICNLINK_MAX_LINKS)
	d.Constants["HGML_TOPOLOGY_CPU"] = int64(C.HGML_TOPOLOGY_CPU)
	d.Constants["HGML_MAX_PHYSICAL_BRIDGE"] = int64(C.HGML_MAX_PHYSICAL_BRIDGE)
	d.Constants["HGML_MAX_THERMAL_SENSORS_PER_GPU"] = int64(C.HGML_MAX_THERMAL_SENSORS_PER_GPU)
	d.Constants["MAX_CLK_DOMAINS"] = int64(C.MAX_CLK_DOMAINS)
	d.Constants["HGML_SINGLE_BIT_ECC"] = int64(C.HGML_SINGLE_BIT_ECC)
	d.Constants["HGML_DOUBLE_BIT_ECC"] = int64(C.HGML_DOUBLE_BIT_ECC)
	d.Constants["HGML_MAX_GPU_PERF_PSTATES"] = int64(C.HGML_MAX_GPU_PERF_PSTATES)
	d.Constants["HGML_VGPU_NAME_BUFFER_SIZE"] = int64(C.HGML_VGPU_NAME_BUFFER_SIZE)
	d.Constants["INVALID_GPU_INSTANCE_PROFILE_ID"] = int64(C.INVALID_GPU_INSTANCE_PROFILE_ID)
	d.Constants["INVALID_GPU_INSTANCE_ID"] = int64(C.INVALID_GPU_INSTANCE_ID)
	d.Constants["HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION_NO"] = int64(C.HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION_NO)
	d.Constants["HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION_YES"] = int64(C.HGML_VGPU_VIRTUALIZATION_CAP_MIGRATION_YES)
	d.Constants["HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION_NO"] = int64(C.HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION_NO)
	d.Constants["HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION_YES"] = int64(C.HGML_VGPU_PGPU_VIRTUALIZATION_CAP_MIGRATION_YES)
	d.Constants["HGML_SUPPORTED_VGPU_SCHEDULER_POLICY_COUNT"] = int64(C.HGML_SUPPORTED_VGPU_SCHEDULER_POLICY_COUNT)
	d.Constants["HGML_SCHEDULER_SW_MAX_LOG_ENTRIES"] = int64(C.HGML_SCHEDULER_SW_MAX_LOG_ENTRIES)
	d.Constants["HGML_DEVICE_ARCH_ZHENWU"] = int64(C.HGML_DEVICE_ARCH_ZHENWU)
	d.Constants["HGML_DEVICE_ARCH_UNKNOWN"] = int64(C.HGML_DEVICE_ARCH_UNKNOWN)
	d.Constants["HGML_DRIVER_LINUX"] = int64(C.HGML_DRIVER_LINUX)
	d.Constants["HGML_BUS_TYPE_UNKNOWN"] = int64(C.HGML_BUS_TYPE_UNKNOWN)
	d.Constants["HGML_BUS_TYPE_PCI"] = int64(C.HGML_BUS_TYPE_PCI)
	d.Constants["HGML_BUS_TYPE_PCIE"] = int64(C.HGML_BUS_TYPE_PCIE)
	d.Constants["HGML_BUS_TYPE_FPCI"] = int64(C.HGML_BUS_TYPE_FPCI)
	d.Constants["HGML_BUS_TYPE_AGP"] = int64(C.HGML_BUS_TYPE_AGP)
	//nolint:misspell // CONTINOUS is the upstream libhgml ABI symbol spelling; the binding must match the library exactly.
	d.Constants["HGML_FAN_POLICY_TEMPERATURE_CONTINOUS_SW"] = int64(C.HGML_FAN_POLICY_TEMPERATURE_CONTINOUS_SW)
	d.Constants["HGML_FAN_POLICY_MANUAL"] = int64(C.HGML_FAN_POLICY_MANUAL)
	d.Constants["HGML_POWER_SOURCE_AC"] = int64(C.HGML_POWER_SOURCE_AC)
	d.Constants["HGML_POWER_SOURCE_BATTERY"] = int64(C.HGML_POWER_SOURCE_BATTERY)
	d.Constants["HGML_POWER_SOURCE_UNDERSIZED"] = int64(C.HGML_POWER_SOURCE_UNDERSIZED)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_INVALID"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_INVALID)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_2500MBPS"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_2500MBPS)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_5000MBPS"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_5000MBPS)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_8000MBPS"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_8000MBPS)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_16000MBPS"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_16000MBPS)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_32000MBPS"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_32000MBPS)
	d.Constants["HGML_PCIE_LINK_MAX_SPEED_64000MBPS"] = int64(C.HGML_PCIE_LINK_MAX_SPEED_64000MBPS)
	d.Constants["HGML_ADAPTIVE_CLOCKING_INFO_STATUS_DISABLED"] = int64(C.HGML_ADAPTIVE_CLOCKING_INFO_STATUS_DISABLED)
	d.Constants["HGML_ADAPTIVE_CLOCKING_INFO_STATUS_ENABLED"] = int64(C.HGML_ADAPTIVE_CLOCKING_INFO_STATUS_ENABLED)
	d.Constants["HGML_MAX_GPU_UTILIZATIONS"] = int64(C.HGML_MAX_GPU_UTILIZATIONS)
	d.Constants["HGML_FI_DEV_ECC_CURRENT"] = int64(C.HGML_FI_DEV_ECC_CURRENT)
	d.Constants["HGML_FI_DEV_ECC_PENDING"] = int64(C.HGML_FI_DEV_ECC_PENDING)
	d.Constants["HGML_FI_DEV_ECC_SBE_VOL_TOTAL"] = int64(C.HGML_FI_DEV_ECC_SBE_VOL_TOTAL)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_TOTAL"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_TOTAL)
	d.Constants["HGML_FI_DEV_ECC_SBE_AGG_TOTAL"] = int64(C.HGML_FI_DEV_ECC_SBE_AGG_TOTAL)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_TOTAL"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_TOTAL)
	d.Constants["HGML_FI_DEV_ECC_SBE_VOL_L1"] = int64(C.HGML_FI_DEV_ECC_SBE_VOL_L1)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_L1"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_L1)
	d.Constants["HGML_FI_DEV_ECC_SBE_VOL_L2"] = int64(C.HGML_FI_DEV_ECC_SBE_VOL_L2)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_L2"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_L2)
	d.Constants["HGML_FI_DEV_ECC_SBE_VOL_DEV"] = int64(C.HGML_FI_DEV_ECC_SBE_VOL_DEV)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_DEV"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_DEV)
	d.Constants["HGML_FI_DEV_ECC_SBE_VOL_REG"] = int64(C.HGML_FI_DEV_ECC_SBE_VOL_REG)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_REG"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_REG)
	d.Constants["HGML_FI_DEV_ECC_SBE_VOL_TEX"] = int64(C.HGML_FI_DEV_ECC_SBE_VOL_TEX)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_TEX"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_TEX)
	d.Constants["HGML_FI_DEV_ECC_DBE_VOL_CBU"] = int64(C.HGML_FI_DEV_ECC_DBE_VOL_CBU)
	d.Constants["HGML_FI_DEV_ECC_SBE_AGG_L1"] = int64(C.HGML_FI_DEV_ECC_SBE_AGG_L1)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_L1"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_L1)
	d.Constants["HGML_FI_DEV_ECC_SBE_AGG_L2"] = int64(C.HGML_FI_DEV_ECC_SBE_AGG_L2)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_L2"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_L2)
	d.Constants["HGML_FI_DEV_ECC_SBE_AGG_DEV"] = int64(C.HGML_FI_DEV_ECC_SBE_AGG_DEV)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_DEV"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_DEV)
	d.Constants["HGML_FI_DEV_ECC_SBE_AGG_REG"] = int64(C.HGML_FI_DEV_ECC_SBE_AGG_REG)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_REG"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_REG)
	d.Constants["HGML_FI_DEV_ECC_SBE_AGG_TEX"] = int64(C.HGML_FI_DEV_ECC_SBE_AGG_TEX)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_TEX"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_TEX)
	d.Constants["HGML_FI_DEV_ECC_DBE_AGG_CBU"] = int64(C.HGML_FI_DEV_ECC_DBE_AGG_CBU)
	d.Constants["HGML_FI_DEV_RETIRED_SBE"] = int64(C.HGML_FI_DEV_RETIRED_SBE)
	d.Constants["HGML_FI_DEV_RETIRED_DBE"] = int64(C.HGML_FI_DEV_RETIRED_DBE)
	d.Constants["HGML_FI_DEV_RETIRED_PENDING"] = int64(C.HGML_FI_DEV_RETIRED_PENDING)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L0"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L1"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L2"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L3"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L4"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L5"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_TOTAL)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L0"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L1"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L2"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L3"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L4"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L5"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_TOTAL)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L0"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L1"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L2"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L3"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L4"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L5"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_TOTAL)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L0"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L1"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L2"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L3"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L4"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L5"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_TOTAL)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L0"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L1"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L2"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L3"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L4"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L5"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_TOTAL)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L0"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L1"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L2"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L3"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L4"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L5"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_TOTAL)
	d.Constants["HGML_FI_DEV_PERF_POLICY_POWER"] = int64(C.HGML_FI_DEV_PERF_POLICY_POWER)
	d.Constants["HGML_FI_DEV_PERF_POLICY_THERMAL"] = int64(C.HGML_FI_DEV_PERF_POLICY_THERMAL)
	d.Constants["HGML_FI_DEV_PERF_POLICY_SYNC_BOOST"] = int64(C.HGML_FI_DEV_PERF_POLICY_SYNC_BOOST)
	d.Constants["HGML_FI_DEV_PERF_POLICY_BOARD_LIMIT"] = int64(C.HGML_FI_DEV_PERF_POLICY_BOARD_LIMIT)
	d.Constants["HGML_FI_DEV_PERF_POLICY_LOW_UTILIZATION"] = int64(C.HGML_FI_DEV_PERF_POLICY_LOW_UTILIZATION)
	d.Constants["HGML_FI_DEV_PERF_POLICY_RELIABILITY"] = int64(C.HGML_FI_DEV_PERF_POLICY_RELIABILITY)
	d.Constants["HGML_FI_DEV_PERF_POLICY_TOTAL_APP_CLOCKS"] = int64(C.HGML_FI_DEV_PERF_POLICY_TOTAL_APP_CLOCKS)
	d.Constants["HGML_FI_DEV_PERF_POLICY_TOTAL_BASE_CLOCKS"] = int64(C.HGML_FI_DEV_PERF_POLICY_TOTAL_BASE_CLOCKS)
	d.Constants["HGML_FI_DEV_MEMORY_TEMP"] = int64(C.HGML_FI_DEV_MEMORY_TEMP)
	d.Constants["HGML_FI_DEV_TOTAL_ENERGY_CONSUMPTION"] = int64(C.HGML_FI_DEV_TOTAL_ENERGY_CONSUMPTION)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L0"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L1"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L2"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L3"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L4"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L5"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_COMMON"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_COMMON)
	d.Constants["HGML_FI_DEV_ICNLINK_LINK_COUNT"] = int64(C.HGML_FI_DEV_ICNLINK_LINK_COUNT)
	d.Constants["HGML_FI_DEV_RETIRED_PENDING_SBE"] = int64(C.HGML_FI_DEV_RETIRED_PENDING_SBE)
	d.Constants["HGML_FI_DEV_RETIRED_PENDING_DBE"] = int64(C.HGML_FI_DEV_RETIRED_PENDING_DBE)
	d.Constants["HGML_FI_DEV_PCIE_REPLAY_COUNTER"] = int64(C.HGML_FI_DEV_PCIE_REPLAY_COUNTER)
	d.Constants["HGML_FI_DEV_PCIE_REPLAY_ROLLOVER_COUNTER"] = int64(C.HGML_FI_DEV_PCIE_REPLAY_ROLLOVER_COUNTER)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L6"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L7"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L8"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L9"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L10"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L11"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_FLIT_ERROR_COUNT_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L6"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L7"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L8"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L9"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L10"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L11"] = int64(C.HGML_FI_DEV_ICNLINK_CRC_DATA_ERROR_COUNT_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L6"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L7"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L8"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L9"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L10"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L11"] = int64(C.HGML_FI_DEV_ICNLINK_REPLAY_ERROR_COUNT_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L6"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L7"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L8"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L9"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L10"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L11"] = int64(C.HGML_FI_DEV_ICNLINK_RECOVERY_ERROR_COUNT_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L6"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L7"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L8"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L9"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L10"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L11"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C0_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L6"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L7"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L8"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L9"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L10"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L11"] = int64(C.HGML_FI_DEV_ICNLINK_BANDWIDTH_C1_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L6"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L7"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L8"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L9"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L10"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_SPEED_MBPS_L11"] = int64(C.HGML_FI_DEV_ICNLINK_SPEED_MBPS_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_THROUGHPUT_DATA_TX"] = int64(C.HGML_FI_DEV_ICNLINK_THROUGHPUT_DATA_TX)
	d.Constants["HGML_FI_DEV_ICNLINK_THROUGHPUT_DATA_RX"] = int64(C.HGML_FI_DEV_ICNLINK_THROUGHPUT_DATA_RX)
	d.Constants["HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_TX"] = int64(C.HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_TX)
	d.Constants["HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_RX"] = int64(C.HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_RX)
	d.Constants["HGML_FI_DEV_REMAPPED_COR"] = int64(C.HGML_FI_DEV_REMAPPED_COR)
	d.Constants["HGML_FI_DEV_REMAPPED_UNC"] = int64(C.HGML_FI_DEV_REMAPPED_UNC)
	d.Constants["HGML_FI_DEV_REMAPPED_PENDING"] = int64(C.HGML_FI_DEV_REMAPPED_PENDING)
	d.Constants["HGML_FI_DEV_REMAPPED_FAILURE"] = int64(C.HGML_FI_DEV_REMAPPED_FAILURE)
	d.Constants["HGML_FI_DEV_ICNLINK_REMOTE_ICNLINK_ID"] = int64(C.HGML_FI_DEV_ICNLINK_REMOTE_ICNLINK_ID)
	d.Constants["HGML_FI_DEV_ICNSWITCH_CONNECTED_LINK_COUNT"] = int64(C.HGML_FI_DEV_ICNSWITCH_CONNECTED_LINK_COUNT)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L0"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L0)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L1"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L1)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L2"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L2)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L3"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L3)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L4"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L4)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L5"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L5)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L6"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L6)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L7"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L7)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L8"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L8)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L9"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L9)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L10"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L10)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L11"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_L11)
	d.Constants["HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_TOTAL"] = int64(C.HGML_FI_DEV_ICNLINK_ECC_DATA_ERROR_COUNT_TOTAL)
	d.Constants["HGML_FI_DEV_ICNLINK_ERROR_DL_REPLAY"] = int64(C.HGML_FI_DEV_ICNLINK_ERROR_DL_REPLAY)
	d.Constants["HGML_FI_DEV_ICNLINK_ERROR_DL_RECOVERY"] = int64(C.HGML_FI_DEV_ICNLINK_ERROR_DL_RECOVERY)
	d.Constants["HGML_FI_DEV_ICNLINK_ERROR_DL_CRC"] = int64(C.HGML_FI_DEV_ICNLINK_ERROR_DL_CRC)
	d.Constants["HGML_FI_DEV_ICNLINK_GET_SPEED"] = int64(C.HGML_FI_DEV_ICNLINK_GET_SPEED)
	d.Constants["HGML_FI_DEV_ICNLINK_GET_STATE"] = int64(C.HGML_FI_DEV_ICNLINK_GET_STATE)
	d.Constants["HGML_FI_DEV_ICNLINK_GET_VERSION"] = int64(C.HGML_FI_DEV_ICNLINK_GET_VERSION)
	d.Constants["HGML_FI_DEV_ICNLINK_GET_POWER_STATE"] = int64(C.HGML_FI_DEV_ICNLINK_GET_POWER_STATE)
	d.Constants["HGML_FI_DEV_ICNLINK_GET_POWER_THRESHOLD"] = int64(C.HGML_FI_DEV_ICNLINK_GET_POWER_THRESHOLD)
	d.Constants["HGML_FI_DEV_PCIE_L0_TO_RECOVERY_COUNTER"] = int64(C.HGML_FI_DEV_PCIE_L0_TO_RECOVERY_COUNTER)
	d.Constants["HGML_FI_DEV_C2C_LINK_COUNT"] = int64(C.HGML_FI_DEV_C2C_LINK_COUNT)
	d.Constants["HGML_FI_DEV_C2C_LINK_GET_STATUS"] = int64(C.HGML_FI_DEV_C2C_LINK_GET_STATUS)
	d.Constants["HGML_FI_DEV_C2C_LINK_GET_MAX_BW"] = int64(C.HGML_FI_DEV_C2C_LINK_GET_MAX_BW)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_CORRECTABLE_ERRORS"] = int64(C.HGML_FI_DEV_PCIE_COUNT_CORRECTABLE_ERRORS)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_NAKS_RECEIVED"] = int64(C.HGML_FI_DEV_PCIE_COUNT_NAKS_RECEIVED)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_RECEIVER_ERROR"] = int64(C.HGML_FI_DEV_PCIE_COUNT_RECEIVER_ERROR)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_BAD_TLP"] = int64(C.HGML_FI_DEV_PCIE_COUNT_BAD_TLP)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_NAKS_SENT"] = int64(C.HGML_FI_DEV_PCIE_COUNT_NAKS_SENT)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_BAD_DLLP"] = int64(C.HGML_FI_DEV_PCIE_COUNT_BAD_DLLP)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_NON_FATAL_ERROR"] = int64(C.HGML_FI_DEV_PCIE_COUNT_NON_FATAL_ERROR)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_FATAL_ERROR"] = int64(C.HGML_FI_DEV_PCIE_COUNT_FATAL_ERROR)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_UNSUPPORTED_REQ"] = int64(C.HGML_FI_DEV_PCIE_COUNT_UNSUPPORTED_REQ)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_LCRC_ERROR"] = int64(C.HGML_FI_DEV_PCIE_COUNT_LCRC_ERROR)
	d.Constants["HGML_FI_DEV_PCIE_COUNT_LANE_ERROR"] = int64(C.HGML_FI_DEV_PCIE_COUNT_LANE_ERROR)
	d.Constants["HGML_FI_DEV_IS_RESETLESS_MIG_SUPPORTED"] = int64(C.HGML_FI_DEV_IS_RESETLESS_MIG_SUPPORTED)
	d.Constants["HGML_FI_DEV_POWER_AVERAGE"] = int64(C.HGML_FI_DEV_POWER_AVERAGE)
	d.Constants["HGML_FI_DEV_POWER_INSTANT"] = int64(C.HGML_FI_DEV_POWER_INSTANT)
	d.Constants["HGML_FI_DEV_POWER_MIN_LIMIT"] = int64(C.HGML_FI_DEV_POWER_MIN_LIMIT)
	d.Constants["HGML_FI_DEV_POWER_MAX_LIMIT"] = int64(C.HGML_FI_DEV_POWER_MAX_LIMIT)
	d.Constants["HGML_FI_DEV_POWER_DEFAULT_LIMIT"] = int64(C.HGML_FI_DEV_POWER_DEFAULT_LIMIT)
	d.Constants["HGML_FI_DEV_POWER_CURRENT_LIMIT"] = int64(C.HGML_FI_DEV_POWER_CURRENT_LIMIT)
	d.Constants["HGML_FI_DEV_ENERGY"] = int64(C.HGML_FI_DEV_ENERGY)
	d.Constants["HGML_FI_DEV_POWER_REQUESTED_LIMIT"] = int64(C.HGML_FI_DEV_POWER_REQUESTED_LIMIT)
	d.Constants["HGML_FI_DEV_TEMPERATURE_SHUTDOWN_TLIMIT"] = int64(C.HGML_FI_DEV_TEMPERATURE_SHUTDOWN_TLIMIT)
	d.Constants["HGML_FI_DEV_TEMPERATURE_SLOWDOWN_TLIMIT"] = int64(C.HGML_FI_DEV_TEMPERATURE_SLOWDOWN_TLIMIT)
	d.Constants["HGML_FI_DEV_TEMPERATURE_MEM_MAX_TLIMIT"] = int64(C.HGML_FI_DEV_TEMPERATURE_MEM_MAX_TLIMIT)
	d.Constants["HGML_FI_DEV_TEMPERATURE_GPU_MAX_TLIMIT"] = int64(C.HGML_FI_DEV_TEMPERATURE_GPU_MAX_TLIMIT)
	d.Constants["HGML_FI_DEV_ICNLINK_CABLE_STATUS"] = int64(C.HGML_FI_DEV_ICNLINK_CABLE_STATUS)
	d.Constants["HGML_FI_DEV_ICNLINK_LANE_WIDTH"] = int64(C.HGML_FI_DEV_ICNLINK_LANE_WIDTH)
	d.Constants["HGML_FI_DEV_ICNLINK_LINKUP_COUNT"] = int64(C.HGML_FI_DEV_ICNLINK_LINKUP_COUNT)
	d.Constants["HGML_FI_DEV_ICNLINK_LINKDOWN_COUNT"] = int64(C.HGML_FI_DEV_ICNLINK_LINKDOWN_COUNT)
	d.Constants["HGML_FI_DEV_ICNLINK_FECC_ERROR_COUNT"] = int64(C.HGML_FI_DEV_ICNLINK_FECC_ERROR_COUNT)
	d.Constants["HGML_FI_DEV_ICNLINK_FECU_ERROR_COUNT"] = int64(C.HGML_FI_DEV_ICNLINK_FECU_ERROR_COUNT)
	d.Constants["HGML_FI_DEV_ICNLINK_PACKET_ERROR_TX"] = int64(C.HGML_FI_DEV_ICNLINK_PACKET_ERROR_TX)
	d.Constants["HGML_FI_DEV_ICNLINK_PACKET_ERROR_RX"] = int64(C.HGML_FI_DEV_ICNLINK_PACKET_ERROR_RX)
	d.Constants["HGML_FI_DEV_ICNLINK_PACKET_TOTAL_TX"] = int64(C.HGML_FI_DEV_ICNLINK_PACKET_TOTAL_TX)
	d.Constants["HGML_FI_DEV_ICNLINK_PACKET_TOTAL_RX"] = int64(C.HGML_FI_DEV_ICNLINK_PACKET_TOTAL_RX)
	d.Constants["HGML_FI_DEV_CORE_UTILIZATION"] = int64(C.HGML_FI_DEV_CORE_UTILIZATION)
	d.Constants["HGML_FI_DEV_AUTO_RESET_STATUS"] = int64(C.HGML_FI_DEV_AUTO_RESET_STATUS)
	d.Constants["HGML_FI_DEV_ICNLINK_PHYSICAL_PORT"] = int64(C.HGML_FI_DEV_ICNLINK_PHYSICAL_PORT)
	d.Constants["HGML_FI_DEV_OVERCLOCKING_MODE"] = int64(C.HGML_FI_DEV_OVERCLOCKING_MODE)
	d.Constants["HGML_FI_DEV_HBM_VENDOR"] = int64(C.HGML_FI_DEV_HBM_VENDOR)
	d.Constants["HGML_FI_DEV_BASE_CLOCK"] = int64(C.HGML_FI_DEV_BASE_CLOCK)
	d.Constants["HGML_FI_DEV_REAR_ID"] = int64(C.HGML_FI_DEV_REAR_ID)
	d.Constants["HGML_FI_DEV_XID_PPU_RESET"] = int64(C.HGML_FI_DEV_XID_PPU_RESET)
	d.Constants["HGML_FI_DEV_XID_OS_REBOOT"] = int64(C.HGML_FI_DEV_XID_OS_REBOOT)
	d.Constants["HGML_FI_DEV_XID_COLD_REBOOT"] = int64(C.HGML_FI_DEV_XID_COLD_REBOOT)
	d.Constants["HGML_FI_DEV_PCM_ENABLED"] = int64(C.HGML_FI_DEV_PCM_ENABLED)
	d.Constants["HGML_FI_DEV_GPM_ENABLED"] = int64(C.HGML_FI_DEV_GPM_ENABLED)
	d.Constants["HGML_FI_DEV_TIDE_MODE_STATUS"] = int64(C.HGML_FI_DEV_TIDE_MODE_STATUS)
	d.Constants["HGML_FI_DEV_MPS_MODE_STATUS"] = int64(C.HGML_FI_DEV_MPS_MODE_STATUS)
	d.Constants["HGML_FI_MAX"] = int64(C.HGML_FI_MAX)
	d.Constants["HGML_HGFBC_SESSION_FLAG_DIFFMAP_ENABLED"] = int64(C.HGML_HGFBC_SESSION_FLAG_DIFFMAP_ENABLED)
	d.Constants["HGML_HGFBC_SESSION_FLAG_CLASSIFICATIONMAP_ENABLED"] = int64(C.HGML_HGFBC_SESSION_FLAG_CLASSIFICATIONMAP_ENABLED)
	d.Constants["HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_NO_WAIT"] = int64(C.HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_NO_WAIT)
	d.Constants["HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_INFINITE"] = int64(C.HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_INFINITE)
	d.Constants["HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_TIMEOUT"] = int64(C.HGML_HGFBC_SESSION_FLAG_CAPTURE_WITH_WAIT_TIMEOUT)
	d.Constants["HGML_CC_SYSTEM_CPU_CAPS_NONE"] = int64(C.HGML_CC_SYSTEM_CPU_CAPS_NONE)
	d.Constants["HGML_CC_SYSTEM_CPU_CAPS_AMD_SEV"] = int64(C.HGML_CC_SYSTEM_CPU_CAPS_AMD_SEV)
	d.Constants["HGML_CC_SYSTEM_CPU_CAPS_INTEL_TDX"] = int64(C.HGML_CC_SYSTEM_CPU_CAPS_INTEL_TDX)
	d.Constants["HGML_CC_SYSTEM_GPUS_CC_NOT_CAPABLE"] = int64(C.HGML_CC_SYSTEM_GPUS_CC_NOT_CAPABLE)
	d.Constants["HGML_CC_SYSTEM_GPUS_CC_CAPABLE"] = int64(C.HGML_CC_SYSTEM_GPUS_CC_CAPABLE)
	d.Constants["HGML_CC_SYSTEM_DEVTOOLS_MODE_OFF"] = int64(C.HGML_CC_SYSTEM_DEVTOOLS_MODE_OFF)
	d.Constants["HGML_CC_SYSTEM_DEVTOOLS_MODE_ON"] = int64(C.HGML_CC_SYSTEM_DEVTOOLS_MODE_ON)
	d.Constants["HGML_CC_SYSTEM_ENVIRONMENT_UNAVAILABLE"] = int64(C.HGML_CC_SYSTEM_ENVIRONMENT_UNAVAILABLE)
	d.Constants["HGML_CC_SYSTEM_ENVIRONMENT_SIM"] = int64(C.HGML_CC_SYSTEM_ENVIRONMENT_SIM)
	d.Constants["HGML_CC_SYSTEM_ENVIRONMENT_PROD"] = int64(C.HGML_CC_SYSTEM_ENVIRONMENT_PROD)
	d.Constants["HGML_CC_SYSTEM_FEATURE_DISABLED"] = int64(C.HGML_CC_SYSTEM_FEATURE_DISABLED)
	d.Constants["HGML_CC_SYSTEM_FEATURE_ENABLED"] = int64(C.HGML_CC_SYSTEM_FEATURE_ENABLED)
	d.Constants["HGML_CC_ACCEPTING_CLIENT_REQUESTS_FALSE"] = int64(C.HGML_CC_ACCEPTING_CLIENT_REQUESTS_FALSE)
	d.Constants["HGML_CC_ACCEPTING_CLIENT_REQUESTS_TRUE"] = int64(C.HGML_CC_ACCEPTING_CLIENT_REQUESTS_TRUE)
	d.Constants["HGML_GPU_CERT_CHAIN_SIZE"] = int64(C.HGML_GPU_CERT_CHAIN_SIZE)
	d.Constants["HGML_GPU_ATTESTATION_CERT_CHAIN_SIZE"] = int64(C.HGML_GPU_ATTESTATION_CERT_CHAIN_SIZE)
	d.Constants["HGML_CC_GPU_CEC_NONCE_SIZE"] = int64(C.HGML_CC_GPU_CEC_NONCE_SIZE)
	d.Constants["HGML_CC_GPU_ATTESTATION_REPORT_SIZE"] = int64(C.HGML_CC_GPU_ATTESTATION_REPORT_SIZE)
	d.Constants["HGML_CC_GPU_CEC_ATTESTATION_REPORT_SIZE"] = int64(C.HGML_CC_GPU_CEC_ATTESTATION_REPORT_SIZE)
	d.Constants["HGML_CC_CEC_ATTESTATION_REPORT_NOT_PRESENT"] = int64(C.HGML_CC_CEC_ATTESTATION_REPORT_NOT_PRESENT)
	d.Constants["HGML_CC_CEC_ATTESTATION_REPORT_PRESENT"] = int64(C.HGML_CC_CEC_ATTESTATION_REPORT_PRESENT)
	d.Constants["HGML_GPU_FABRIC_UUID_LEN"] = int64(C.HGML_GPU_FABRIC_UUID_LEN)
	d.Constants["HGML_GPU_FABRIC_STATE_NOT_SUPPORTED"] = int64(C.HGML_GPU_FABRIC_STATE_NOT_SUPPORTED)
	d.Constants["HGML_GPU_FABRIC_STATE_NOT_STARTED"] = int64(C.HGML_GPU_FABRIC_STATE_NOT_STARTED)
	d.Constants["HGML_GPU_FABRIC_STATE_IN_PROGRESS"] = int64(C.HGML_GPU_FABRIC_STATE_IN_PROGRESS)
	d.Constants["HGML_GPU_FABRIC_STATE_COMPLETED"] = int64(C.HGML_GPU_FABRIC_STATE_COMPLETED)
	d.Constants["HGML_POWER_SCOPE_GPU"] = int64(C.HGML_POWER_SCOPE_GPU)
	d.Constants["HGML_POWER_SCOPE_MODULE"] = int64(C.HGML_POWER_SCOPE_MODULE)
	d.Constants["HGML_POWER_SCOPE_MEMORY"] = int64(C.HGML_POWER_SCOPE_MEMORY)
	d.Constants["HGML_INIT_FLAG_NO_GPUS"] = int64(C.HGML_INIT_FLAG_NO_GPUS)
	d.Constants["HGML_INIT_FLAG_NO_ATTACH"] = int64(C.HGML_INIT_FLAG_NO_ATTACH)
	d.Constants["HGML_DEVICE_INFOROM_VERSION_BUFFER_SIZE"] = int64(C.HGML_DEVICE_INFOROM_VERSION_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_UUID_BUFFER_SIZE"] = int64(C.HGML_DEVICE_UUID_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_UUID_V2_BUFFER_SIZE"] = int64(C.HGML_DEVICE_UUID_V2_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_PART_NUMBER_BUFFER_SIZE"] = int64(C.HGML_DEVICE_PART_NUMBER_BUFFER_SIZE)
	d.Constants["HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE"] = int64(C.HGML_SYSTEM_DRIVER_VERSION_BUFFER_SIZE)
	d.Constants["HGML_SYSTEM_HGML_VERSION_BUFFER_SIZE"] = int64(C.HGML_SYSTEM_HGML_VERSION_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_NAME_BUFFER_SIZE"] = int64(C.HGML_DEVICE_NAME_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_NAME_V2_BUFFER_SIZE"] = int64(C.HGML_DEVICE_NAME_V2_BUFFER_SIZE)
	d.Constants["HGML_GSP_FIRMWARE_VERSION_BUF_SIZE"] = int64(C.HGML_GSP_FIRMWARE_VERSION_BUF_SIZE)
	d.Constants["HGML_DEVICE_SERIAL_BUFFER_SIZE"] = int64(C.HGML_DEVICE_SERIAL_BUFFER_SIZE)
	d.Constants["HGML_DEVICE_VBIOS_VERSION_BUFFER_SIZE"] = int64(C.HGML_DEVICE_VBIOS_VERSION_BUFFER_SIZE)
	d.Constants["HGML_AFFINITY_SCOPE_NODE"] = int64(C.HGML_AFFINITY_SCOPE_NODE)
	d.Constants["HGML_AFFINITY_SCOPE_SOCKET"] = int64(C.HGML_AFFINITY_SCOPE_SOCKET)
	d.Constants["HGML_DEVICE_MIG_DISABLE"] = int64(C.HGML_DEVICE_MIG_DISABLE)
	d.Constants["HGML_DEVICE_MIG_ENABLE"] = int64(C.HGML_DEVICE_MIG_ENABLE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_1_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_1_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_2_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_2_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_3_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_3_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_4_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_4_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_7_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_7_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_8_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_8_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_6_SLICE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_6_SLICE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_1_SLICE_REV1"] = int64(C.HGML_GPU_INSTANCE_PROFILE_1_SLICE_REV1)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_2_SLICE_REV1"] = int64(C.HGML_GPU_INSTANCE_PROFILE_2_SLICE_REV1)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_1_SLICE_REV2"] = int64(C.HGML_GPU_INSTANCE_PROFILE_1_SLICE_REV2)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_1_SLICE_GFX"] = int64(C.HGML_GPU_INSTANCE_PROFILE_1_SLICE_GFX)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_2_SLICE_GFX"] = int64(C.HGML_GPU_INSTANCE_PROFILE_2_SLICE_GFX)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_4_SLICE_GFX"] = int64(C.HGML_GPU_INSTANCE_PROFILE_4_SLICE_GFX)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_1_SLICE_NO_ME"] = int64(C.HGML_GPU_INSTANCE_PROFILE_1_SLICE_NO_ME)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_2_SLICE_NO_ME"] = int64(C.HGML_GPU_INSTANCE_PROFILE_2_SLICE_NO_ME)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_1_SLICE_ALL_ME"] = int64(C.HGML_GPU_INSTANCE_PROFILE_1_SLICE_ALL_ME)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_2_SLICE_ALL_ME"] = int64(C.HGML_GPU_INSTANCE_PROFILE_2_SLICE_ALL_ME)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_2_CE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_2_CE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_4_CE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_4_CE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_8_CE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_8_CE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_16_CE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_16_CE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_14_CE"] = int64(C.HGML_GPU_INSTANCE_PROFILE_14_CE)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_COUNT"] = int64(C.HGML_GPU_INSTANCE_PROFILE_COUNT)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_CAPS_P2P"] = int64(C.HGML_GPU_INSTANCE_PROFILE_CAPS_P2P)
	d.Constants["HGML_GPU_INTSTANCE_PROFILE_CAPS_P2P"] = int64(C.HGML_GPU_INTSTANCE_PROFILE_CAPS_P2P)
	d.Constants["HGML_GPU_INSTANCE_PROFILE_CAPS_GFX"] = int64(C.HGML_GPU_INSTANCE_PROFILE_CAPS_GFX)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_1_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_1_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_2_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_2_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_3_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_3_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_4_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_4_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_7_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_7_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_8_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_8_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_6_SLICE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_6_SLICE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_1_SLICE_REV1"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_1_SLICE_REV1)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_1_CU"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_1_CU)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_2_CU"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_2_CU)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_3_CU"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_3_CU)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_1_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_1_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_2_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_2_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_3_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_3_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_4_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_4_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_5_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_5_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_6_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_6_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_7_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_7_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_8_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_8_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_9_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_9_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_10_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_10_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_11_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_11_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_12_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_12_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_13_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_13_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_14_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_14_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_15_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_15_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_16_CE"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_16_CE)
	d.Constants["HGML_COMPUTE_INSTANCE_PROFILE_COUNT"] = int64(C.HGML_COMPUTE_INSTANCE_PROFILE_COUNT)
	d.Constants["HGML_COMPUTE_INSTANCE_ENGINE_PROFILE_SHARED"] = int64(C.HGML_COMPUTE_INSTANCE_ENGINE_PROFILE_SHARED)
	d.Constants["HGML_COMPUTE_INSTANCE_ENGINE_PROFILE_COUNT"] = int64(C.HGML_COMPUTE_INSTANCE_ENGINE_PROFILE_COUNT)
	d.Constants["HGML_GPM_METRICS_GET_VERSION"] = int64(C.HGML_GPM_METRICS_GET_VERSION)
	d.Constants["HGML_GPM_SUPPORT_VERSION"] = int64(C.HGML_GPM_SUPPORT_VERSION)
	d.Constants["HGML_ICNLINK_POWER_STATE_HIGH_SPEED"] = int64(C.HGML_ICNLINK_POWER_STATE_HIGH_SPEED)
	d.Constants["HGML_ICNLINK_POWER_STATE_LOW"] = int64(C.HGML_ICNLINK_POWER_STATE_LOW)
	d.Constants["HGML_ICNLINK_LOW_POWER_THRESHOLD_MIN"] = int64(C.HGML_ICNLINK_LOW_POWER_THRESHOLD_MIN)
	d.Constants["HGML_ICNLINK_LOW_POWER_THRESHOLD_MAX"] = int64(C.HGML_ICNLINK_LOW_POWER_THRESHOLD_MAX)
	d.Constants["HGML_ICNLINK_LOW_POWER_THRESHOLD_RESET"] = int64(C.HGML_ICNLINK_LOW_POWER_THRESHOLD_RESET)
	return d
}
