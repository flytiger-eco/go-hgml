/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Generated dlopen binding for libhgml.so. Do not edit by hand; regenerate
 * from the HGML header. Each wrapper forwards to a lazily resolved symbol and
 * returns HGML_ERROR_FUNCTION_NOT_FOUND when the symbol is absent.
 *
 * Coverage: this binding resolves exactly the 331 symbols that are BOTH
 * exported by the shipped libhgml.so (350 exports) AND declared in the
 * T-Head SAIL SDK header (API 13). The 19 exported-but-
 * undocumented symbols are deliberately
 * EXCLUDED: no SDK declaration exists, so binding them by guessed
 * signatures would risk ABI mismatch. They are tracked for a future re-diff.
 *
 * Header/library skew: the SDK header is API 13 while the shipped
 * library exports an API 12 surface; ~69 API-13 declarations are not exported
 * by this library and are therefore neither
 * reproduced in the clean-room header nor bound. A future library upgrade is a
 * deliberate re-diff, not a silent break.
 */

#ifndef GO_HGML_BINDING_H
#define GO_HGML_BINDING_H

#include "hgml.h"

/* Typed accessors for the hgmlPciInfo_t anonymous union {globalPpuId;
 * snicProtoType;}. cgo renders an anonymous union as opaque bytes, so these
 * clean-room helpers expose the members without byte reinterpretation. They
 * read the same storage (the union members share one offset). */
static inline unsigned int hgml_bind_pci_global_ppu_id(const hgmlPciInfo_t *p) {
	return p->globalPpuId;
}
static inline unsigned int hgml_bind_pci_snic_proto_type(const hgmlPciInfo_t *p) {
	return p->snicProtoType;
}

/* Typed accessors for the hgmlValue_t union (cgo renders unions as opaque
 * bytes). The caller selects the member matching hgmlFieldValue_t.valueType. */
static inline double hgml_bind_value_d(const hgmlValue_t *v) { return v->dVal; }
static inline int hgml_bind_value_si(const hgmlValue_t *v) { return v->siVal; }
static inline unsigned int hgml_bind_value_ui(const hgmlValue_t *v) { return v->uiVal; }
static inline unsigned long hgml_bind_value_ul(const hgmlValue_t *v) { return v->ulVal; }
static inline unsigned long long hgml_bind_value_ull(const hgmlValue_t *v) { return v->ullVal; }
static inline signed long long hgml_bind_value_sll(const hgmlValue_t *v) { return v->sllVal; }

/* Typed accessors for the vGPU scheduler parameter unions (cgo renders unions
 * as opaque bytes). ARR mode uses avgFactor+timeslice (params) or
 * avgFactor+frequency (set params); non-ARR uses timeslice. */
static inline unsigned int hgml_bind_sched_params_avg_factor(const hgmlVgpuSchedulerParams_t *p) { return p->vgpuSchedDataWithARR.avgFactor; }
static inline unsigned int hgml_bind_sched_params_timeslice(const hgmlVgpuSchedulerParams_t *p) { return p->vgpuSchedDataWithARR.timeslice; }
static inline void hgml_bind_sched_params_set_arr(hgmlVgpuSchedulerParams_t *p, unsigned int af, unsigned int ts) { p->vgpuSchedDataWithARR.avgFactor = af; p->vgpuSchedDataWithARR.timeslice = ts; }
static inline void hgml_bind_sched_params_set_ts(hgmlVgpuSchedulerParams_t *p, unsigned int ts) { p->vgpuSchedData.timeslice = ts; }
static inline unsigned int hgml_bind_sched_set_params_avg_factor(const hgmlVgpuSchedulerSetParams_t *p) { return p->vgpuSchedDataWithARR.avgFactor; }
static inline unsigned int hgml_bind_sched_set_params_frequency(const hgmlVgpuSchedulerSetParams_t *p) { return p->vgpuSchedDataWithARR.frequency; }
static inline unsigned int hgml_bind_sched_set_params_timeslice(const hgmlVgpuSchedulerSetParams_t *p) { return p->vgpuSchedData.timeslice; }
static inline void hgml_bind_sched_set_params_set_arr(hgmlVgpuSchedulerSetParams_t *p, unsigned int af, unsigned int freq) { p->vgpuSchedDataWithARR.avgFactor = af; p->vgpuSchedDataWithARR.frequency = freq; }
static inline void hgml_bind_sched_set_params_set_ts(hgmlVgpuSchedulerSetParams_t *p, unsigned int ts) { p->vgpuSchedData.timeslice = ts; }

/* Library load lifecycle. */
int hgml_bind_load(const char *path);
void hgml_bind_unload(void);
int hgml_bind_loaded(void);
const char *hgml_bind_dlerror(void);

/* Symbol wrappers. */
hgmlReturn_t w_hgmlInit_v2(void);
hgmlReturn_t w_hgmlInitWithFlags(unsigned int a0);
hgmlReturn_t w_hgmlShutdown(void);
const char* w_hgmlErrorString(hgmlReturn_t a0);
hgmlReturn_t w_hgmlSystemGetDriverVersion(char * a0, unsigned int a1);
hgmlReturn_t w_hgmlSystemGetHGMLVersion(char * a0, unsigned int a1);
hgmlReturn_t w_hgmlSystemGetHggcDriverVersion(int * a0);
hgmlReturn_t w_hgmlSystemGetHggcDriverVersion_v2(int * a0);
hgmlReturn_t w_hgmlSystemGetProcessName(unsigned int a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlSystemGetHicVersion(unsigned int * a0, hgmlHwbcEntry_t * a1);
hgmlReturn_t w_hgmlSystemGetTopologyGpuSet(unsigned int a0, unsigned int * a1, hgmlDevice_t * a2);
hgmlReturn_t w_hgmlUnitGetCount(unsigned int * a0);
hgmlReturn_t w_hgmlUnitGetHandleByIndex(unsigned int a0, hgmlUnit_t * a1);
hgmlReturn_t w_hgmlUnitGetUnitInfo(hgmlUnit_t a0, hgmlUnitInfo_t * a1);
hgmlReturn_t w_hgmlUnitGetLedState(hgmlUnit_t a0, hgmlLedState_t * a1);
hgmlReturn_t w_hgmlUnitGetPsuInfo(hgmlUnit_t a0, hgmlPSUInfo_t * a1);
hgmlReturn_t w_hgmlUnitGetTemperature(hgmlUnit_t a0, unsigned int a1, unsigned int * a2);
hgmlReturn_t w_hgmlUnitGetFanSpeedInfo(hgmlUnit_t a0, hgmlUnitFanSpeeds_t * a1);
hgmlReturn_t w_hgmlUnitGetDevices(hgmlUnit_t a0, unsigned int * a1, hgmlDevice_t * a2);
hgmlReturn_t w_hgmlDeviceGetCount_v2(unsigned int * a0);
hgmlReturn_t w_hgmlDeviceGetAttributes_v2(hgmlDevice_t a0, hgmlDeviceAttributes_t * a1);
hgmlReturn_t w_hgmlDeviceGetHandleByIndex_v2(unsigned int a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlDeviceGetHandleBySerial(const char * a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlDeviceGetHandleByUUID(const char * a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlDeviceGetHandleByPciBusId_v2(const char * a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlDeviceGetName(hgmlDevice_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetBrand(hgmlDevice_t a0, hgmlBrandType_t * a1);
hgmlReturn_t w_hgmlDeviceGetIndex(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetSerial(hgmlDevice_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetModuleId(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetC2cModeInfoV(hgmlDevice_t a0, hgmlC2cModeInfo_v1_t * a1);
hgmlReturn_t w_hgmlDeviceGetMemoryAffinity(hgmlDevice_t a0, unsigned int a1, unsigned long * a2, hgmlAffinityScope_t a3);
hgmlReturn_t w_hgmlDeviceGetCpuAffinityWithinScope(hgmlDevice_t a0, unsigned int a1, unsigned long * a2, hgmlAffinityScope_t a3);
hgmlReturn_t w_hgmlDeviceGetCpuAffinity(hgmlDevice_t a0, unsigned int a1, unsigned long * a2);
hgmlReturn_t w_hgmlDeviceSetCpuAffinity(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceClearCpuAffinity(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceGetTopologyCommonAncestor(hgmlDevice_t a0, hgmlDevice_t a1, hgmlGpuTopologyLevel_t * a2);
hgmlReturn_t w_hgmlDeviceGetTopologyNearestGpus(hgmlDevice_t a0, hgmlGpuTopologyLevel_t a1, unsigned int * a2, hgmlDevice_t * a3);
hgmlReturn_t w_hgmlDeviceGetP2PStatus(hgmlDevice_t a0, hgmlDevice_t a1, hgmlGpuP2PCapsIndex_t a2, hgmlGpuP2PStatus_t * a3);
hgmlReturn_t w_hgmlDeviceGetUUID(hgmlDevice_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetMinorNumber(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetBoardPartNumber(hgmlDevice_t a0, char* a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetInforomVersion(hgmlDevice_t a0, hgmlInforomObject_t a1, char * a2, unsigned int a3);
hgmlReturn_t w_hgmlDeviceGetInforomImageVersion(hgmlDevice_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetInforomConfigurationChecksum(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceValidateInforom(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceGetLastBBXFlushTime(hgmlDevice_t a0, unsigned long long * a1, unsigned long * a2);
hgmlReturn_t w_hgmlDeviceGetDisplayMode(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetDisplayActive(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetPersistenceMode(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetPciInfo_v3(hgmlDevice_t a0, hgmlPciInfo_t * a1);
hgmlReturn_t w_hgmlDeviceGetMaxPcieLinkGeneration(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetGpuMaxPcieLinkGeneration(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetMaxPcieLinkWidth(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetCurrPcieLinkGeneration(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetCurrPcieLinkWidth(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetPcieThroughput(hgmlDevice_t a0, hgmlPcieUtilCounter_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetPcieReplayCounter(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetClockInfo(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetMaxClockInfo(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetGpcClkVfOffset(hgmlDevice_t a0, int * a1);
hgmlReturn_t w_hgmlDeviceGetApplicationsClock(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetDefaultApplicationsClock(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetClock(hgmlDevice_t a0, hgmlClockType_t a1, hgmlClockId_t a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetMaxCustomerBoostClock(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetSupportedMemoryClocks(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetSupportedGraphicsClocks(hgmlDevice_t a0, unsigned int a1, unsigned int * a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetAutoBoostedClocksEnabled(hgmlDevice_t a0, hgmlEnableState_t * a1, hgmlEnableState_t * a2);
hgmlReturn_t w_hgmlDeviceGetFanSpeed(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetFanSpeed_v2(hgmlDevice_t a0, unsigned int a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetTargetFanSpeed(hgmlDevice_t a0, unsigned int a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetMinMaxFanSpeed(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetFanControlPolicy_v2(hgmlDevice_t a0, unsigned int a1, hgmlFanControlPolicy_t * a2);
hgmlReturn_t w_hgmlDeviceGetNumFans(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetTemperature(hgmlDevice_t a0, hgmlTemperatureSensors_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetTemperatureThreshold(hgmlDevice_t a0, hgmlTemperatureThresholds_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetThermalSettings(hgmlDevice_t a0, unsigned int a1, hgmlGpuThermalSettings_t * a2);
hgmlReturn_t w_hgmlDeviceGetPerformanceState(hgmlDevice_t a0, hgmlPstates_t * a1);
hgmlReturn_t w_hgmlDeviceGetCurrentClocksEventReasons(hgmlDevice_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlDeviceGetCurrentClocksThrottleReasons(hgmlDevice_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlDeviceGetSupportedClocksEventReasons(hgmlDevice_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlDeviceGetSupportedClocksThrottleReasons(hgmlDevice_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlDeviceGetPowerState(hgmlDevice_t a0, hgmlPstates_t * a1);
hgmlReturn_t w_hgmlDeviceGetDynamicPstatesInfo(hgmlDevice_t a0, hgmlGpuDynamicPstatesInfo_t * a1);
hgmlReturn_t w_hgmlDeviceGetMemClkVfOffset(hgmlDevice_t a0, int * a1);
hgmlReturn_t w_hgmlDeviceGetMinMaxClockOfPState(hgmlDevice_t a0, hgmlClockType_t a1, hgmlPstates_t a2, unsigned int * a3, unsigned int * a4);
hgmlReturn_t w_hgmlDeviceGetSupportedPerformanceStates(hgmlDevice_t a0, hgmlPstates_t * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetGpcClkMinMaxVfOffset(hgmlDevice_t a0, int * a1, int * a2);
hgmlReturn_t w_hgmlDeviceGetMemClkMinMaxVfOffset(hgmlDevice_t a0, int * a1, int * a2);
hgmlReturn_t w_hgmlDeviceGetPowerManagementMode(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetPowerManagementLimit(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetPowerManagementLimitConstraints(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetPowerManagementDefaultLimit(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetPowerUsage(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetTotalEnergyConsumption(hgmlDevice_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlDeviceGetEnforcedPowerLimit(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetGpuOperationMode(hgmlDevice_t a0, hgmlGpuOperationMode_t * a1, hgmlGpuOperationMode_t * a2);
hgmlReturn_t w_hgmlDeviceGetMemoryInfo(hgmlDevice_t a0, hgmlMemory_t * a1);
hgmlReturn_t w_hgmlDeviceGetMemoryInfo_v2(hgmlDevice_t a0, hgmlMemory_v2_t * a1);
hgmlReturn_t w_hgmlDeviceGetComputeMode(hgmlDevice_t a0, hgmlComputeMode_t * a1);
hgmlReturn_t w_hgmlDeviceGetHggcComputeCapability(hgmlDevice_t a0, int * a1, int * a2);
hgmlReturn_t w_hgmlDeviceGetEccMode(hgmlDevice_t a0, hgmlEnableState_t * a1, hgmlEnableState_t * a2);
hgmlReturn_t w_hgmlDeviceGetDefaultEccMode(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetBoardId(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetMultiGpuBoard(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetTotalEccErrors(hgmlDevice_t a0, hgmlMemoryErrorType_t a1, hgmlEccCounterType_t a2, unsigned long long * a3);
hgmlReturn_t w_hgmlDeviceGetDetailedEccErrors(hgmlDevice_t a0, hgmlMemoryErrorType_t a1, hgmlEccCounterType_t a2, hgmlEccErrorCounts_t * a3);
hgmlReturn_t w_hgmlDeviceGetMemoryErrorCounter(hgmlDevice_t a0, hgmlMemoryErrorType_t a1, hgmlEccCounterType_t a2, hgmlMemoryLocation_t a3, unsigned long long * a4);
hgmlReturn_t w_hgmlDeviceGetUtilizationRates(hgmlDevice_t a0, hgmlUtilization_t * a1);
hgmlReturn_t w_hgmlDeviceGetEncoderUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetEncoderCapacity(hgmlDevice_t a0, hgmlEncoderType_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetEncoderStats(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetEncoderSessions(hgmlDevice_t a0, unsigned int * a1, hgmlEncoderSessionInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetDecoderUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetJpgUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetOfaUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetFBCStats(hgmlDevice_t a0, hgmlFBCStats_t * a1);
hgmlReturn_t w_hgmlDeviceGetFBCSessions(hgmlDevice_t a0, unsigned int * a1, hgmlFBCSessionInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetDriverModel(hgmlDevice_t a0, hgmlDriverModel_t * a1, hgmlDriverModel_t * a2);
hgmlReturn_t w_hgmlDeviceGetVbiosVersion(hgmlDevice_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetBridgeChipInfo(hgmlDevice_t a0, hgmlBridgeChipHierarchy_t * a1);
hgmlReturn_t w_hgmlDeviceGetComputeRunningProcesses_v3(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetGraphicsRunningProcesses_v3(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetMPSComputeRunningProcesses_v3(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetRunningProcessDetailList(hgmlDevice_t a0, hgmlProcessDetailList_t * a1);
hgmlReturn_t w_hgmlDeviceOnSameBoard(hgmlDevice_t a0, hgmlDevice_t a1, int * a2);
hgmlReturn_t w_hgmlDeviceGetAPIRestriction(hgmlDevice_t a0, hgmlRestrictedAPI_t a1, hgmlEnableState_t * a2);
hgmlReturn_t w_hgmlDeviceGetSamples(hgmlDevice_t a0, hgmlSamplingType_t a1, unsigned long long a2, hgmlValueType_t * a3, unsigned int * a4, hgmlSample_t * a5);
hgmlReturn_t w_hgmlDeviceGetBAR1MemoryInfo(hgmlDevice_t a0, hgmlBAR1Memory_t * a1);
hgmlReturn_t w_hgmlDeviceGetViolationStatus(hgmlDevice_t a0, hgmlPerfPolicyType_t a1, hgmlViolationTime_t * a2);
hgmlReturn_t w_hgmlDeviceGetIrqNum(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetNumGpuCores(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetPowerSource(hgmlDevice_t a0, hgmlPowerSource_t * a1);
hgmlReturn_t w_hgmlDeviceGetMemoryBusWidth(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetPcieLinkMaxSpeed(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetPcieSpeed(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetAdaptiveClockInfoStatus(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetBusType(hgmlDevice_t a0, hgmlBusType_t * a1);
hgmlReturn_t w_hgmlDeviceGetGpuFabricInfo(hgmlDevice_t a0, hgmlGpuFabricInfo_t * a1);
hgmlReturn_t w_hgmlSystemGetConfComputeCapabilities(hgmlConfComputeSystemCaps_t * a0);
hgmlReturn_t w_hgmlSystemGetConfComputeState(hgmlConfComputeSystemState_t * a0);
hgmlReturn_t w_hgmlDeviceGetConfComputeMemSizeInfo(hgmlDevice_t a0, hgmlConfComputeMemSizeInfo_t * a1);
hgmlReturn_t w_hgmlSystemGetConfComputeGpusReadyState(unsigned int * a0);
hgmlReturn_t w_hgmlDeviceGetConfComputeProtectedMemoryUsage(hgmlDevice_t a0, hgmlMemory_t * a1);
hgmlReturn_t w_hgmlDeviceGetConfComputeGpuCertificate(hgmlDevice_t a0, hgmlConfComputeGpuCertificate_t * a1);
hgmlReturn_t w_hgmlDeviceGetConfComputeGpuAttestationReport(hgmlDevice_t a0, hgmlConfComputeGpuAttestationReport_t * a1);
hgmlReturn_t w_hgmlDeviceGetAccountingMode(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetAccountingStats(hgmlDevice_t a0, unsigned int a1, hgmlAccountingStats_t * a2);
hgmlReturn_t w_hgmlDeviceGetAccountingPids(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetAccountingBufferSize(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetRetiredPages(hgmlDevice_t a0, hgmlPageRetirementCause_t a1, unsigned int * a2, unsigned long long * a3);
hgmlReturn_t w_hgmlDeviceGetRetiredPages_v2(hgmlDevice_t a0, hgmlPageRetirementCause_t a1, unsigned int * a2, unsigned long long * a3, unsigned long long * a4);
hgmlReturn_t w_hgmlDeviceGetRetiredPagesPendingStatus(hgmlDevice_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceGetRemappedRows(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2, unsigned int * a3, unsigned int * a4);
hgmlReturn_t w_hgmlDeviceGetRowRemapperHistogram(hgmlDevice_t a0, hgmlRowRemapperHistogramValues_t * a1);
hgmlReturn_t w_hgmlDeviceGetArchitecture(hgmlDevice_t a0, hgmlDeviceArchitecture_t * a1);
hgmlReturn_t w_hgmlDeviceGetClkMonStatus(hgmlDevice_t a0, hgmlClkMonStatus_t * a1);
hgmlReturn_t w_hgmlDeviceGetProcessUtilization(hgmlDevice_t a0, hgmlProcessUtilizationSample_t * a1, unsigned int * a2, unsigned long long a3);
hgmlReturn_t w_hgmlUnitSetLedState(hgmlUnit_t a0, hgmlLedColor_t a1);
hgmlReturn_t w_hgmlDeviceSetPersistenceMode(hgmlDevice_t a0, hgmlEnableState_t a1);
hgmlReturn_t w_hgmlDeviceSetComputeMode(hgmlDevice_t a0, hgmlComputeMode_t a1);
hgmlReturn_t w_hgmlDeviceSetEccMode(hgmlDevice_t a0, hgmlEnableState_t a1);
hgmlReturn_t w_hgmlDeviceClearEccErrorCounts(hgmlDevice_t a0, hgmlEccCounterType_t a1);
hgmlReturn_t w_hgmlDeviceSetDriverModel(hgmlDevice_t a0, hgmlDriverModel_t a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceSetGpuLockedClocks(hgmlDevice_t a0, unsigned int a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceResetGpuLockedClocks(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceSetMemoryLockedClocks(hgmlDevice_t a0, unsigned int a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceResetMemoryLockedClocks(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceSetApplicationsClocks(hgmlDevice_t a0, unsigned int a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceResetApplicationsClocks(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceSetAutoBoostedClocksEnabled(hgmlDevice_t a0, hgmlEnableState_t a1);
hgmlReturn_t w_hgmlDeviceSetDefaultAutoBoostedClocksEnabled(hgmlDevice_t a0, hgmlEnableState_t a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceSetDefaultFanSpeed_v2(hgmlDevice_t a0, unsigned int a1);
hgmlReturn_t w_hgmlDeviceSetFanControlPolicy(hgmlDevice_t a0, unsigned int a1, hgmlFanControlPolicy_t a2);
hgmlReturn_t w_hgmlDeviceSetTemperatureThreshold(hgmlDevice_t a0, hgmlTemperatureThresholds_t a1, int * a2);
hgmlReturn_t w_hgmlDeviceSetPowerManagementLimit(hgmlDevice_t a0, unsigned int a1);
hgmlReturn_t w_hgmlDeviceSetGpuOperationMode(hgmlDevice_t a0, hgmlGpuOperationMode_t a1);
hgmlReturn_t w_hgmlDeviceSetAPIRestriction(hgmlDevice_t a0, hgmlRestrictedAPI_t a1, hgmlEnableState_t a2);
hgmlReturn_t w_hgmlDeviceSetFanSpeed_v2(hgmlDevice_t a0, unsigned int a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceSetGpcClkVfOffset(hgmlDevice_t a0, int a1);
hgmlReturn_t w_hgmlDeviceSetMemClkVfOffset(hgmlDevice_t a0, int a1);
hgmlReturn_t w_hgmlDeviceSetConfComputeUnprotectedMemSize(hgmlDevice_t a0, unsigned long long a1);
hgmlReturn_t w_hgmlSystemSetConfComputeGpusReadyState(unsigned int a0);
hgmlReturn_t w_hgmlDeviceSetAccountingMode(hgmlDevice_t a0, hgmlEnableState_t a1);
hgmlReturn_t w_hgmlDeviceClearAccountingPids(hgmlDevice_t a0);
hgmlReturn_t w_hgmlDeviceGetIcnLinkState(hgmlDevice_t a0, unsigned int a1, hgmlEnableState_t * a2);
hgmlReturn_t w_hgmlDeviceGetIcnLinkVersion(hgmlDevice_t a0, unsigned int a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetIcnLinkCapability(hgmlDevice_t a0, unsigned int a1, hgmlIcnLinkCapability_t a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetIcnLinkRemotePciInfo_v2(hgmlDevice_t a0, unsigned int a1, hgmlPciInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetIcnLinkErrorCounter(hgmlDevice_t a0, unsigned int a1, hgmlIcnLinkErrorCounter_t a2, unsigned long long * a3);
hgmlReturn_t w_hgmlDeviceResetIcnLinkErrorCounters(hgmlDevice_t a0, unsigned int a1);
hgmlReturn_t w_hgmlDeviceSetIcnLinkUtilizationControl(hgmlDevice_t a0, unsigned int a1, unsigned int a2, hgmlIcnLinkUtilizationControl_t * a3, unsigned int a4);
hgmlReturn_t w_hgmlDeviceGetIcnLinkUtilizationControl(hgmlDevice_t a0, unsigned int a1, unsigned int a2, hgmlIcnLinkUtilizationControl_t * a3);
hgmlReturn_t w_hgmlDeviceGetIcnLinkUtilizationCounter(hgmlDevice_t a0, unsigned int a1, unsigned int a2, unsigned long long * a3, unsigned long long * a4);
hgmlReturn_t w_hgmlDeviceFreezeIcnLinkUtilizationCounter(hgmlDevice_t a0, unsigned int a1, unsigned int a2, hgmlEnableState_t a3);
hgmlReturn_t w_hgmlDeviceResetIcnLinkUtilizationCounter(hgmlDevice_t a0, unsigned int a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetIcnLinkRemoteDeviceType(hgmlDevice_t a0, unsigned int a1, hgmlIntIcnLinkDeviceType_t * a2);
hgmlReturn_t w_hgmlEventSetCreate(hgmlEventSet_t * a0);
hgmlReturn_t w_hgmlDeviceRegisterEvents(hgmlDevice_t a0, unsigned long long a1, hgmlEventSet_t a2);
hgmlReturn_t w_hgmlDeviceGetSupportedEventTypes(hgmlDevice_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlEventSetWait_v2(hgmlEventSet_t a0, hgmlEventData_t * a1, unsigned int a2);
hgmlReturn_t w_hgmlEventSetFree(hgmlEventSet_t a0);
hgmlReturn_t w_hgmlDeviceModifyDrainState(hgmlPciInfo_t * a0, hgmlEnableState_t a1);
hgmlReturn_t w_hgmlDeviceQueryDrainState(hgmlPciInfo_t * a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlDeviceRemoveGpu_v2(hgmlPciInfo_t * a0, hgmlDetachGpuState_t a1, hgmlPcieLinkState_t a2);
hgmlReturn_t w_hgmlDeviceDiscoverGpus(hgmlPciInfo_t * a0);
hgmlReturn_t w_hgmlDeviceGetFieldValues(hgmlDevice_t a0, int a1, hgmlFieldValue_t * a2);
hgmlReturn_t w_hgmlDeviceClearFieldValues(hgmlDevice_t a0, int a1, hgmlFieldValue_t * a2);
hgmlReturn_t w_hgmlDeviceGetVirtualizationMode(hgmlDevice_t a0, hgmlGpuVirtualizationMode_t * a1);
hgmlReturn_t w_hgmlDeviceGetHostVgpuMode(hgmlDevice_t a0, hgmlHostVgpuMode_t * a1);
hgmlReturn_t w_hgmlDeviceSetVirtualizationMode(hgmlDevice_t a0, hgmlGpuVirtualizationMode_t a1);
hgmlReturn_t w_hgmlGetVgpuDriverCapabilities(hgmlVgpuDriverCapability_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetVgpuCapabilities(hgmlDevice_t a0, hgmlDeviceVgpuCapability_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetSupportedVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuTypeId_t * a2);
hgmlReturn_t w_hgmlDeviceGetCreatableVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuTypeId_t * a2);
hgmlReturn_t w_hgmlDeviceCreateVgpuInstance(hgmlDevice_t a0, hgmlVgpuProfileId_t a1, hgmlVgpuInstance_t* a2);
hgmlReturn_t w_hgmlDeviceDestroyVgpuInstance(hgmlVgpuInstance_t a0, bool a1);
hgmlReturn_t w_hgmlVgpuTypeGetVgpuProfileId(hgmlVgpuTypeId_t a0, hgmlVgpuProfileId_t* a1);
hgmlReturn_t w_hgmlVgpuTypeGetRemainingCapacity(hgmlVgpuTypeId_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetPciInfo(hgmlVgpuInstance_t a0, hgmlPciInfo_t * a1);
hgmlReturn_t w_hgmlVgpuTypeGetClass(hgmlVgpuTypeId_t a0, char * a1, unsigned int * a2);
hgmlReturn_t w_hgmlVgpuTypeGetName(hgmlVgpuTypeId_t a0, char * a1, unsigned int * a2);
hgmlReturn_t w_hgmlVgpuTypeGetGpuInstanceProfileId(hgmlVgpuTypeId_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuTypeGetDeviceID(hgmlVgpuTypeId_t a0, unsigned long long * a1, unsigned long long * a2);
hgmlReturn_t w_hgmlVgpuTypeGetFramebufferSize(hgmlVgpuTypeId_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlVgpuTypeGetNumDisplayHeads(hgmlVgpuTypeId_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuTypeGetResolution(hgmlVgpuTypeId_t a0, unsigned int a1, unsigned int * a2, unsigned int * a3);
hgmlReturn_t w_hgmlVgpuTypeGetLicense(hgmlVgpuTypeId_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlVgpuTypeGetFrameRateLimit(hgmlVgpuTypeId_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuTypeGetMaxInstances(hgmlDevice_t a0, hgmlVgpuTypeId_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlVgpuTypeGetMaxInstancesPerVm(hgmlVgpuTypeId_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetAliveVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuInstance_t * a2);
hgmlReturn_t w_hgmlDeviceGetActiveVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuInstance_t * a2);
hgmlReturn_t w_hgmlVgpuInstanceGetVmID(hgmlVgpuInstance_t a0, char * a1, unsigned int a2, hgmlVgpuVmIdType_t * a3);
hgmlReturn_t w_hgmlVgpuInstanceGetUUID(hgmlVgpuInstance_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlVgpuInstanceGetVmDriverVersion(hgmlVgpuInstance_t a0, char* a1, unsigned int a2);
hgmlReturn_t w_hgmlVgpuInstanceGetFbUsage(hgmlVgpuInstance_t a0, unsigned long long * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetLicenseStatus(hgmlVgpuInstance_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetType(hgmlVgpuInstance_t a0, hgmlVgpuTypeId_t * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetFrameRateLimit(hgmlVgpuInstance_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetEccMode(hgmlVgpuInstance_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetEncoderCapacity(hgmlVgpuInstance_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuInstanceSetEncoderCapacity(hgmlVgpuInstance_t a0, unsigned int a1);
hgmlReturn_t w_hgmlVgpuInstanceGetEncoderStats(hgmlVgpuInstance_t a0, unsigned int * a1, unsigned int * a2, unsigned int * a3);
hgmlReturn_t w_hgmlVgpuInstanceGetEncoderSessions(hgmlVgpuInstance_t a0, unsigned int * a1, hgmlEncoderSessionInfo_t * a2);
hgmlReturn_t w_hgmlVgpuInstanceGetFBCStats(hgmlVgpuInstance_t a0, hgmlFBCStats_t * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetFBCSessions(hgmlVgpuInstance_t a0, unsigned int * a1, hgmlFBCSessionInfo_t * a2);
hgmlReturn_t w_hgmlVgpuInstanceGetGpuInstanceId(hgmlVgpuInstance_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetGpuPciId(hgmlVgpuInstance_t a0, char * a1, unsigned int * a2);
hgmlReturn_t w_hgmlVgpuTypeGetCapabilities(hgmlVgpuTypeId_t a0, hgmlVgpuCapability_t a1, unsigned int * a2);
hgmlReturn_t w_hgmlVgpuInstanceGetMdevUUID(hgmlVgpuInstance_t a0, char * a1, unsigned int a2);
hgmlReturn_t w_hgmlVgpuInstanceGetMetadata(hgmlVgpuInstance_t a0, hgmlVgpuMetadata_t * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetVgpuMetadata(hgmlDevice_t a0, hgmlVgpuPgpuMetadata_t * a1, unsigned int * a2);
hgmlReturn_t w_hgmlGetVgpuCompatibility(hgmlVgpuMetadata_t * a0, hgmlVgpuPgpuMetadata_t * a1, hgmlVgpuPgpuCompatibility_t * a2);
hgmlReturn_t w_hgmlDeviceGetPgpuMetadataString(hgmlDevice_t a0, char * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetVgpuSchedulerLog(hgmlDevice_t a0, hgmlVgpuSchedulerLog_t * a1);
hgmlReturn_t w_hgmlDeviceGetVgpuSchedulerState(hgmlDevice_t a0, hgmlVgpuSchedulerGetState_t * a1);
hgmlReturn_t w_hgmlDeviceGetVgpuSchedulerCapabilities(hgmlDevice_t a0, hgmlVgpuSchedulerCapabilities_t * a1);
hgmlReturn_t w_hgmlDeviceSetVgpuSchedulerState(hgmlDevice_t a0, hgmlVgpuSchedulerSetState_t * a1);
hgmlReturn_t w_hgmlGetVgpuVersion(hgmlVgpuVersion_t * a0, hgmlVgpuVersion_t * a1);
hgmlReturn_t w_hgmlSetVgpuVersion(hgmlVgpuVersion_t * a0);
hgmlReturn_t w_hgmlDeviceGetVgpuUtilization(hgmlDevice_t a0, unsigned long long a1, hgmlValueType_t * a2, unsigned int * a3, hgmlVgpuInstanceUtilizationSample_t * a4);
hgmlReturn_t w_hgmlDeviceGetVgpuProcessUtilization(hgmlDevice_t a0, unsigned long long a1, unsigned int * a2, hgmlVgpuProcessUtilizationSample_t * a3);
hgmlReturn_t w_hgmlVgpuInstanceGetAccountingMode(hgmlVgpuInstance_t a0, hgmlEnableState_t * a1);
hgmlReturn_t w_hgmlVgpuInstanceGetAccountingPids(hgmlVgpuInstance_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlVgpuInstanceGetAccountingStats(hgmlVgpuInstance_t a0, unsigned int a1, hgmlAccountingStats_t * a2);
hgmlReturn_t w_hgmlVgpuInstanceClearAccountingPids(hgmlVgpuInstance_t a0);
hgmlReturn_t w_hgmlVgpuInstanceGetLicenseInfo_v2(hgmlVgpuInstance_t a0, hgmlVgpuLicenseInfo_t * a1);
hgmlReturn_t w_hgmlGetExcludedDeviceCount(unsigned int * a0);
hgmlReturn_t w_hgmlGetExcludedDeviceInfoByIndex(unsigned int a0, hgmlExcludedDeviceInfo_t * a1);
hgmlReturn_t w_hgmlDeviceSetMigMode(hgmlDevice_t a0, unsigned int a1, hgmlReturn_t * a2);
hgmlReturn_t w_hgmlDeviceGetMigMode(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceGetGpuInstanceProfileInfo(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstanceProfileInfo_t * a2);
hgmlReturn_t w_hgmlDeviceGetGpuInstancePossiblePlacements(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstancePlacement_t * a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetGpuInstanceProfileInfoV(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstanceProfileInfo_v2_t * a2);
hgmlReturn_t w_hgmlDeviceGetGpuInstancePossiblePlacements_v2(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstancePlacement_t * a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetGpuInstanceRemainingCapacity(hgmlDevice_t a0, unsigned int a1, unsigned int * a2);
hgmlReturn_t w_hgmlDeviceCreateGpuInstance(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstance_t * a2);
hgmlReturn_t w_hgmlDeviceCreateGpuInstanceWithPlacement(hgmlDevice_t a0, unsigned int a1, const hgmlGpuInstancePlacement_t * a2, hgmlGpuInstance_t * a3);
hgmlReturn_t w_hgmlGpuInstanceDestroy(hgmlGpuInstance_t a0);
hgmlReturn_t w_hgmlDeviceGetGpuInstances(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstance_t * a2, unsigned int * a3);
hgmlReturn_t w_hgmlDeviceGetGpuInstanceById(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstance_t * a2);
hgmlReturn_t w_hgmlGpuInstanceGetInfo(hgmlGpuInstance_t a0, hgmlGpuInstanceInfo_t * a1);
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceProfileInfo(hgmlGpuInstance_t a0, unsigned int a1, unsigned int a2, hgmlComputeInstanceProfileInfo_t * a3);
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceProfileInfoV(hgmlGpuInstance_t a0, unsigned int a1, unsigned int a2, hgmlComputeInstanceProfileInfo_v2_t * a3);
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceRemainingCapacity(hgmlGpuInstance_t a0, unsigned int a1, unsigned int * a2);
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstancePossiblePlacements(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstancePlacement_t * a2, unsigned int * a3);
hgmlReturn_t w_hgmlGpuInstanceCreateComputeInstance(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstance_t * a2);
hgmlReturn_t w_hgmlGpuInstanceCreateComputeInstanceWithPlacement(hgmlGpuInstance_t a0, unsigned int a1, const hgmlComputeInstancePlacement_t * a2, hgmlComputeInstance_t * a3);
hgmlReturn_t w_hgmlComputeInstanceDestroy(hgmlComputeInstance_t a0);
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstances(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstance_t * a2, unsigned int * a3);
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceById(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstance_t * a2);
hgmlReturn_t w_hgmlComputeInstanceGetInfo_v2(hgmlComputeInstance_t a0, hgmlComputeInstanceInfo_t * a1);
hgmlReturn_t w_hgmlDeviceIsMigDeviceHandle(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetGpuInstanceId(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetComputeInstanceId(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetMaxMigDeviceCount(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlDeviceGetMigDeviceHandleByIndex(hgmlDevice_t a0, unsigned int a1, hgmlDevice_t * a2);
hgmlReturn_t w_hgmlDeviceGetDeviceHandleFromMigDeviceHandle(hgmlDevice_t a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlGpmMetricsGet(hgmlGpmMetricsGet_t * a0);
hgmlReturn_t w_hgmlGpmSampleFree(hgmlGpmSample_t a0);
hgmlReturn_t w_hgmlGpmSampleAlloc(hgmlGpmSample_t * a0);
hgmlReturn_t w_hgmlGpmSampleGet(hgmlDevice_t a0, hgmlGpmSample_t a1);
hgmlReturn_t w_hgmlGpmMigSampleGet(hgmlDevice_t a0, unsigned int a1, hgmlGpmSample_t a2);
hgmlReturn_t w_hgmlGpmQueryDeviceSupport(hgmlDevice_t a0, hgmlGpmSupport_t * a1);
hgmlReturn_t w_hgmlGpmQueryIfStreamingEnabled(hgmlDevice_t a0, unsigned int * a1);
hgmlReturn_t w_hgmlGpmSetStreamingEnabled(hgmlDevice_t a0, unsigned int a1);
hgmlReturn_t w_hgmlDeviceSetIcnLinkDeviceLowPowerThreshold(hgmlDevice_t a0, hgmlIcnLinkPowerThres_t * a1);
hgmlReturn_t w_hgmlSystemSetIcnLinkBwMode(unsigned int a0);
hgmlReturn_t w_hgmlSystemGetIcnLinkBwMode(unsigned int * a0);
hgmlReturn_t w_hgmlDeviceSetPowerManagementLimit_v2(hgmlDevice_t a0, hgmlPowerValue_v2_t * a1);
hgmlReturn_t w_hgmlInit(void);
hgmlReturn_t w_hgmlDeviceGetCount(unsigned int * a0);
hgmlReturn_t w_hgmlDeviceGetHandleByIndex(unsigned int a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlDeviceGetHandleByPciBusId(const char * a0, hgmlDevice_t * a1);
hgmlReturn_t w_hgmlDeviceGetPciInfo(hgmlDevice_t a0, hgmlPciInfo_t * a1);
hgmlReturn_t w_hgmlDeviceGetIcnLinkRemotePciInfo(hgmlDevice_t a0, unsigned int a1, hgmlPciInfo_t * a2);
hgmlReturn_t w_hgmlDeviceRemoveGpu(hgmlPciInfo_t * a0);
hgmlReturn_t w_hgmlEventSetWait(hgmlEventSet_t a0, hgmlEventData_t * a1, unsigned int a2);
hgmlReturn_t w_hgmlDeviceGetAttributes(hgmlDevice_t a0, hgmlDeviceAttributes_t * a1);
hgmlReturn_t w_hgmlComputeInstanceGetInfo(hgmlComputeInstance_t a0, hgmlComputeInstanceInfo_t * a1);
hgmlReturn_t w_hgmlDeviceGetComputeRunningProcesses(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v1_t * a2);
hgmlReturn_t w_hgmlDeviceGetGraphicsRunningProcesses(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v1_t * a2);
hgmlReturn_t w_hgmlDeviceGetMPSComputeRunningProcesses(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v1_t * a2);
hgmlReturn_t w_hgmlVgpuInstanceGetLicenseInfo(hgmlVgpuInstance_t a0, hgmlVgpuLicenseInfo_t * a1);
hgmlReturn_t w_hgmlDeviceGetPciInfo_v2(hgmlDevice_t a0, hgmlPciInfo_t * a1);
hgmlReturn_t w_hgmlDeviceGetComputeRunningProcesses_v2(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v2_t * a2);
hgmlReturn_t w_hgmlDeviceGetGraphicsRunningProcesses_v2(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v2_t * a2);
hgmlReturn_t w_hgmlDeviceGetMPSComputeRunningProcesses_v2(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v2_t * a2);
hgmlReturn_t w_hgmlGetBlacklistDeviceCount(unsigned int * a0);
hgmlReturn_t w_hgmlGetBlacklistDeviceInfoByIndex(unsigned int a0, hgmlBlacklistDeviceInfo_t * a1);

#endif /* GO_HGML_BINDING_H */
