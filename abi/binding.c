/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 *
 * Generated dlopen binding for libhgml.so. Do not edit by hand; regenerate
 * from the HGML header. Each wrapper forwards to a resolved symbol and returns
 * HGML_ERROR_FUNCTION_NOT_FOUND when the symbol is absent.
 *
 * Structure follows the proven dlopen patterns of NVIDIA/go-nvml and the ROCm
 * go-amd/rocm_smi Go bindings (independent Apache-2.0 expression here): symbols
 * are resolved via dlsym at load; OPTIONAL symbols degrade to
 * HGML_ERROR_FUNCTION_NOT_FOUND at the call site rather than failing the load;
 * a small CORE symbol set (Init_v2/Shutdown/GetCount_v2/GetHandleByIndex_v2/
 * ErrorString) is required for a successful load; loading is serialized by the
 * Go layer (loadMu) for thread safety; and every resolved pointer is reset on
 * failed load and on unload (MF-1) so no dangling pointer survives dlclose.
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

#include "binding.h"
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>

static void *hgml_lib = NULL;

#define HGML_SYM(name) static __typeof__(name) *p_##name
#define HGML_LOAD(name) p_##name = (__typeof__(name) *)dlsym(hgml_lib, #name)

HGML_SYM(hgmlInit_v2);
HGML_SYM(hgmlInitWithFlags);
HGML_SYM(hgmlShutdown);
HGML_SYM(hgmlErrorString);
HGML_SYM(hgmlSystemGetDriverVersion);
HGML_SYM(hgmlSystemGetHGMLVersion);
HGML_SYM(hgmlSystemGetHggcDriverVersion);
HGML_SYM(hgmlSystemGetHggcDriverVersion_v2);
HGML_SYM(hgmlSystemGetProcessName);
HGML_SYM(hgmlSystemGetHicVersion);
HGML_SYM(hgmlSystemGetTopologyGpuSet);
HGML_SYM(hgmlUnitGetCount);
HGML_SYM(hgmlUnitGetHandleByIndex);
HGML_SYM(hgmlUnitGetUnitInfo);
HGML_SYM(hgmlUnitGetLedState);
HGML_SYM(hgmlUnitGetPsuInfo);
HGML_SYM(hgmlUnitGetTemperature);
HGML_SYM(hgmlUnitGetFanSpeedInfo);
HGML_SYM(hgmlUnitGetDevices);
HGML_SYM(hgmlDeviceGetCount_v2);
HGML_SYM(hgmlDeviceGetAttributes_v2);
HGML_SYM(hgmlDeviceGetHandleByIndex_v2);
HGML_SYM(hgmlDeviceGetHandleBySerial);
HGML_SYM(hgmlDeviceGetHandleByUUID);
HGML_SYM(hgmlDeviceGetHandleByPciBusId_v2);
HGML_SYM(hgmlDeviceGetName);
HGML_SYM(hgmlDeviceGetBrand);
HGML_SYM(hgmlDeviceGetIndex);
HGML_SYM(hgmlDeviceGetSerial);
HGML_SYM(hgmlDeviceGetModuleId);
HGML_SYM(hgmlDeviceGetC2cModeInfoV);
HGML_SYM(hgmlDeviceGetMemoryAffinity);
HGML_SYM(hgmlDeviceGetCpuAffinityWithinScope);
HGML_SYM(hgmlDeviceGetCpuAffinity);
HGML_SYM(hgmlDeviceSetCpuAffinity);
HGML_SYM(hgmlDeviceClearCpuAffinity);
HGML_SYM(hgmlDeviceGetTopologyCommonAncestor);
HGML_SYM(hgmlDeviceGetTopologyNearestGpus);
HGML_SYM(hgmlDeviceGetP2PStatus);
HGML_SYM(hgmlDeviceGetUUID);
HGML_SYM(hgmlDeviceGetMinorNumber);
HGML_SYM(hgmlDeviceGetBoardPartNumber);
HGML_SYM(hgmlDeviceGetInforomVersion);
HGML_SYM(hgmlDeviceGetInforomImageVersion);
HGML_SYM(hgmlDeviceGetInforomConfigurationChecksum);
HGML_SYM(hgmlDeviceValidateInforom);
HGML_SYM(hgmlDeviceGetLastBBXFlushTime);
HGML_SYM(hgmlDeviceGetDisplayMode);
HGML_SYM(hgmlDeviceGetDisplayActive);
HGML_SYM(hgmlDeviceGetPersistenceMode);
HGML_SYM(hgmlDeviceGetPciInfo_v3);
HGML_SYM(hgmlDeviceGetMaxPcieLinkGeneration);
HGML_SYM(hgmlDeviceGetGpuMaxPcieLinkGeneration);
HGML_SYM(hgmlDeviceGetMaxPcieLinkWidth);
HGML_SYM(hgmlDeviceGetCurrPcieLinkGeneration);
HGML_SYM(hgmlDeviceGetCurrPcieLinkWidth);
HGML_SYM(hgmlDeviceGetPcieThroughput);
HGML_SYM(hgmlDeviceGetPcieReplayCounter);
HGML_SYM(hgmlDeviceGetClockInfo);
HGML_SYM(hgmlDeviceGetMaxClockInfo);
HGML_SYM(hgmlDeviceGetGpcClkVfOffset);
HGML_SYM(hgmlDeviceGetApplicationsClock);
HGML_SYM(hgmlDeviceGetDefaultApplicationsClock);
HGML_SYM(hgmlDeviceGetClock);
HGML_SYM(hgmlDeviceGetMaxCustomerBoostClock);
HGML_SYM(hgmlDeviceGetSupportedMemoryClocks);
HGML_SYM(hgmlDeviceGetSupportedGraphicsClocks);
HGML_SYM(hgmlDeviceGetAutoBoostedClocksEnabled);
HGML_SYM(hgmlDeviceGetFanSpeed);
HGML_SYM(hgmlDeviceGetFanSpeed_v2);
HGML_SYM(hgmlDeviceGetTargetFanSpeed);
HGML_SYM(hgmlDeviceGetMinMaxFanSpeed);
HGML_SYM(hgmlDeviceGetFanControlPolicy_v2);
HGML_SYM(hgmlDeviceGetNumFans);
HGML_SYM(hgmlDeviceGetTemperature);
HGML_SYM(hgmlDeviceGetTemperatureThreshold);
HGML_SYM(hgmlDeviceGetThermalSettings);
HGML_SYM(hgmlDeviceGetPerformanceState);
HGML_SYM(hgmlDeviceGetCurrentClocksEventReasons);
HGML_SYM(hgmlDeviceGetCurrentClocksThrottleReasons);
HGML_SYM(hgmlDeviceGetSupportedClocksEventReasons);
HGML_SYM(hgmlDeviceGetSupportedClocksThrottleReasons);
HGML_SYM(hgmlDeviceGetPowerState);
HGML_SYM(hgmlDeviceGetDynamicPstatesInfo);
HGML_SYM(hgmlDeviceGetMemClkVfOffset);
HGML_SYM(hgmlDeviceGetMinMaxClockOfPState);
HGML_SYM(hgmlDeviceGetSupportedPerformanceStates);
HGML_SYM(hgmlDeviceGetGpcClkMinMaxVfOffset);
HGML_SYM(hgmlDeviceGetMemClkMinMaxVfOffset);
HGML_SYM(hgmlDeviceGetPowerManagementMode);
HGML_SYM(hgmlDeviceGetPowerManagementLimit);
HGML_SYM(hgmlDeviceGetPowerManagementLimitConstraints);
HGML_SYM(hgmlDeviceGetPowerManagementDefaultLimit);
HGML_SYM(hgmlDeviceGetPowerUsage);
HGML_SYM(hgmlDeviceGetTotalEnergyConsumption);
HGML_SYM(hgmlDeviceGetEnforcedPowerLimit);
HGML_SYM(hgmlDeviceGetGpuOperationMode);
HGML_SYM(hgmlDeviceGetMemoryInfo);
HGML_SYM(hgmlDeviceGetMemoryInfo_v2);
HGML_SYM(hgmlDeviceGetComputeMode);
HGML_SYM(hgmlDeviceGetHggcComputeCapability);
HGML_SYM(hgmlDeviceGetEccMode);
HGML_SYM(hgmlDeviceGetDefaultEccMode);
HGML_SYM(hgmlDeviceGetBoardId);
HGML_SYM(hgmlDeviceGetMultiGpuBoard);
HGML_SYM(hgmlDeviceGetTotalEccErrors);
HGML_SYM(hgmlDeviceGetDetailedEccErrors);
HGML_SYM(hgmlDeviceGetMemoryErrorCounter);
HGML_SYM(hgmlDeviceGetUtilizationRates);
HGML_SYM(hgmlDeviceGetEncoderUtilization);
HGML_SYM(hgmlDeviceGetEncoderCapacity);
HGML_SYM(hgmlDeviceGetEncoderStats);
HGML_SYM(hgmlDeviceGetEncoderSessions);
HGML_SYM(hgmlDeviceGetDecoderUtilization);
HGML_SYM(hgmlDeviceGetJpgUtilization);
HGML_SYM(hgmlDeviceGetOfaUtilization);
HGML_SYM(hgmlDeviceGetFBCStats);
HGML_SYM(hgmlDeviceGetFBCSessions);
HGML_SYM(hgmlDeviceGetDriverModel);
HGML_SYM(hgmlDeviceGetVbiosVersion);
HGML_SYM(hgmlDeviceGetBridgeChipInfo);
HGML_SYM(hgmlDeviceGetComputeRunningProcesses_v3);
HGML_SYM(hgmlDeviceGetGraphicsRunningProcesses_v3);
HGML_SYM(hgmlDeviceGetMPSComputeRunningProcesses_v3);
HGML_SYM(hgmlDeviceGetRunningProcessDetailList);
HGML_SYM(hgmlDeviceOnSameBoard);
HGML_SYM(hgmlDeviceGetAPIRestriction);
HGML_SYM(hgmlDeviceGetSamples);
HGML_SYM(hgmlDeviceGetBAR1MemoryInfo);
HGML_SYM(hgmlDeviceGetViolationStatus);
HGML_SYM(hgmlDeviceGetIrqNum);
HGML_SYM(hgmlDeviceGetNumGpuCores);
HGML_SYM(hgmlDeviceGetPowerSource);
HGML_SYM(hgmlDeviceGetMemoryBusWidth);
HGML_SYM(hgmlDeviceGetPcieLinkMaxSpeed);
HGML_SYM(hgmlDeviceGetPcieSpeed);
HGML_SYM(hgmlDeviceGetAdaptiveClockInfoStatus);
HGML_SYM(hgmlDeviceGetBusType);
HGML_SYM(hgmlDeviceGetGpuFabricInfo);
HGML_SYM(hgmlSystemGetConfComputeCapabilities);
HGML_SYM(hgmlSystemGetConfComputeState);
HGML_SYM(hgmlDeviceGetConfComputeMemSizeInfo);
HGML_SYM(hgmlSystemGetConfComputeGpusReadyState);
HGML_SYM(hgmlDeviceGetConfComputeProtectedMemoryUsage);
HGML_SYM(hgmlDeviceGetConfComputeGpuCertificate);
HGML_SYM(hgmlDeviceGetConfComputeGpuAttestationReport);
HGML_SYM(hgmlDeviceGetAccountingMode);
HGML_SYM(hgmlDeviceGetAccountingStats);
HGML_SYM(hgmlDeviceGetAccountingPids);
HGML_SYM(hgmlDeviceGetAccountingBufferSize);
HGML_SYM(hgmlDeviceGetRetiredPages);
HGML_SYM(hgmlDeviceGetRetiredPages_v2);
HGML_SYM(hgmlDeviceGetRetiredPagesPendingStatus);
HGML_SYM(hgmlDeviceGetRemappedRows);
HGML_SYM(hgmlDeviceGetRowRemapperHistogram);
HGML_SYM(hgmlDeviceGetArchitecture);
HGML_SYM(hgmlDeviceGetClkMonStatus);
HGML_SYM(hgmlDeviceGetProcessUtilization);
HGML_SYM(hgmlUnitSetLedState);
HGML_SYM(hgmlDeviceSetPersistenceMode);
HGML_SYM(hgmlDeviceSetComputeMode);
HGML_SYM(hgmlDeviceSetEccMode);
HGML_SYM(hgmlDeviceClearEccErrorCounts);
HGML_SYM(hgmlDeviceSetDriverModel);
HGML_SYM(hgmlDeviceSetGpuLockedClocks);
HGML_SYM(hgmlDeviceResetGpuLockedClocks);
HGML_SYM(hgmlDeviceSetMemoryLockedClocks);
HGML_SYM(hgmlDeviceResetMemoryLockedClocks);
HGML_SYM(hgmlDeviceSetApplicationsClocks);
HGML_SYM(hgmlDeviceResetApplicationsClocks);
HGML_SYM(hgmlDeviceSetAutoBoostedClocksEnabled);
HGML_SYM(hgmlDeviceSetDefaultAutoBoostedClocksEnabled);
HGML_SYM(hgmlDeviceSetDefaultFanSpeed_v2);
HGML_SYM(hgmlDeviceSetFanControlPolicy);
HGML_SYM(hgmlDeviceSetTemperatureThreshold);
HGML_SYM(hgmlDeviceSetPowerManagementLimit);
HGML_SYM(hgmlDeviceSetGpuOperationMode);
HGML_SYM(hgmlDeviceSetAPIRestriction);
HGML_SYM(hgmlDeviceSetFanSpeed_v2);
HGML_SYM(hgmlDeviceSetGpcClkVfOffset);
HGML_SYM(hgmlDeviceSetMemClkVfOffset);
HGML_SYM(hgmlDeviceSetConfComputeUnprotectedMemSize);
HGML_SYM(hgmlSystemSetConfComputeGpusReadyState);
HGML_SYM(hgmlDeviceSetAccountingMode);
HGML_SYM(hgmlDeviceClearAccountingPids);
HGML_SYM(hgmlDeviceGetIcnLinkState);
HGML_SYM(hgmlDeviceGetIcnLinkVersion);
HGML_SYM(hgmlDeviceGetIcnLinkCapability);
HGML_SYM(hgmlDeviceGetIcnLinkRemotePciInfo_v2);
HGML_SYM(hgmlDeviceGetIcnLinkErrorCounter);
HGML_SYM(hgmlDeviceResetIcnLinkErrorCounters);
HGML_SYM(hgmlDeviceSetIcnLinkUtilizationControl);
HGML_SYM(hgmlDeviceGetIcnLinkUtilizationControl);
HGML_SYM(hgmlDeviceGetIcnLinkUtilizationCounter);
HGML_SYM(hgmlDeviceFreezeIcnLinkUtilizationCounter);
HGML_SYM(hgmlDeviceResetIcnLinkUtilizationCounter);
HGML_SYM(hgmlDeviceGetIcnLinkRemoteDeviceType);
HGML_SYM(hgmlEventSetCreate);
HGML_SYM(hgmlDeviceRegisterEvents);
HGML_SYM(hgmlDeviceGetSupportedEventTypes);
HGML_SYM(hgmlEventSetWait_v2);
HGML_SYM(hgmlEventSetFree);
HGML_SYM(hgmlDeviceModifyDrainState);
HGML_SYM(hgmlDeviceQueryDrainState);
HGML_SYM(hgmlDeviceRemoveGpu_v2);
HGML_SYM(hgmlDeviceDiscoverGpus);
HGML_SYM(hgmlDeviceGetFieldValues);
HGML_SYM(hgmlDeviceClearFieldValues);
HGML_SYM(hgmlDeviceGetVirtualizationMode);
HGML_SYM(hgmlDeviceGetHostVgpuMode);
HGML_SYM(hgmlDeviceSetVirtualizationMode);
HGML_SYM(hgmlGetVgpuDriverCapabilities);
HGML_SYM(hgmlDeviceGetVgpuCapabilities);
HGML_SYM(hgmlDeviceGetSupportedVgpus);
HGML_SYM(hgmlDeviceGetCreatableVgpus);
HGML_SYM(hgmlDeviceCreateVgpuInstance);
HGML_SYM(hgmlDeviceDestroyVgpuInstance);
HGML_SYM(hgmlVgpuTypeGetVgpuProfileId);
HGML_SYM(hgmlVgpuTypeGetRemainingCapacity);
HGML_SYM(hgmlVgpuInstanceGetPciInfo);
HGML_SYM(hgmlVgpuTypeGetClass);
HGML_SYM(hgmlVgpuTypeGetName);
HGML_SYM(hgmlVgpuTypeGetGpuInstanceProfileId);
HGML_SYM(hgmlVgpuTypeGetDeviceID);
HGML_SYM(hgmlVgpuTypeGetFramebufferSize);
HGML_SYM(hgmlVgpuTypeGetNumDisplayHeads);
HGML_SYM(hgmlVgpuTypeGetResolution);
HGML_SYM(hgmlVgpuTypeGetLicense);
HGML_SYM(hgmlVgpuTypeGetFrameRateLimit);
HGML_SYM(hgmlVgpuTypeGetMaxInstances);
HGML_SYM(hgmlVgpuTypeGetMaxInstancesPerVm);
HGML_SYM(hgmlDeviceGetAliveVgpus);
HGML_SYM(hgmlDeviceGetActiveVgpus);
HGML_SYM(hgmlVgpuInstanceGetVmID);
HGML_SYM(hgmlVgpuInstanceGetUUID);
HGML_SYM(hgmlVgpuInstanceGetVmDriverVersion);
HGML_SYM(hgmlVgpuInstanceGetFbUsage);
HGML_SYM(hgmlVgpuInstanceGetLicenseStatus);
HGML_SYM(hgmlVgpuInstanceGetType);
HGML_SYM(hgmlVgpuInstanceGetFrameRateLimit);
HGML_SYM(hgmlVgpuInstanceGetEccMode);
HGML_SYM(hgmlVgpuInstanceGetEncoderCapacity);
HGML_SYM(hgmlVgpuInstanceSetEncoderCapacity);
HGML_SYM(hgmlVgpuInstanceGetEncoderStats);
HGML_SYM(hgmlVgpuInstanceGetEncoderSessions);
HGML_SYM(hgmlVgpuInstanceGetFBCStats);
HGML_SYM(hgmlVgpuInstanceGetFBCSessions);
HGML_SYM(hgmlVgpuInstanceGetGpuInstanceId);
HGML_SYM(hgmlVgpuInstanceGetGpuPciId);
HGML_SYM(hgmlVgpuTypeGetCapabilities);
HGML_SYM(hgmlVgpuInstanceGetMdevUUID);
HGML_SYM(hgmlVgpuInstanceGetMetadata);
HGML_SYM(hgmlDeviceGetVgpuMetadata);
HGML_SYM(hgmlGetVgpuCompatibility);
HGML_SYM(hgmlDeviceGetPgpuMetadataString);
HGML_SYM(hgmlDeviceGetVgpuSchedulerLog);
HGML_SYM(hgmlDeviceGetVgpuSchedulerState);
HGML_SYM(hgmlDeviceGetVgpuSchedulerCapabilities);
HGML_SYM(hgmlDeviceSetVgpuSchedulerState);
HGML_SYM(hgmlGetVgpuVersion);
HGML_SYM(hgmlSetVgpuVersion);
HGML_SYM(hgmlDeviceGetVgpuUtilization);
HGML_SYM(hgmlDeviceGetVgpuProcessUtilization);
HGML_SYM(hgmlVgpuInstanceGetAccountingMode);
HGML_SYM(hgmlVgpuInstanceGetAccountingPids);
HGML_SYM(hgmlVgpuInstanceGetAccountingStats);
HGML_SYM(hgmlVgpuInstanceClearAccountingPids);
HGML_SYM(hgmlVgpuInstanceGetLicenseInfo_v2);
HGML_SYM(hgmlGetExcludedDeviceCount);
HGML_SYM(hgmlGetExcludedDeviceInfoByIndex);
HGML_SYM(hgmlDeviceSetMigMode);
HGML_SYM(hgmlDeviceGetMigMode);
HGML_SYM(hgmlDeviceGetGpuInstanceProfileInfo);
HGML_SYM(hgmlDeviceGetGpuInstancePossiblePlacements);
HGML_SYM(hgmlDeviceGetGpuInstanceProfileInfoV);
HGML_SYM(hgmlDeviceGetGpuInstancePossiblePlacements_v2);
HGML_SYM(hgmlDeviceGetGpuInstanceRemainingCapacity);
HGML_SYM(hgmlDeviceCreateGpuInstance);
HGML_SYM(hgmlDeviceCreateGpuInstanceWithPlacement);
HGML_SYM(hgmlGpuInstanceDestroy);
HGML_SYM(hgmlDeviceGetGpuInstances);
HGML_SYM(hgmlDeviceGetGpuInstanceById);
HGML_SYM(hgmlGpuInstanceGetInfo);
HGML_SYM(hgmlGpuInstanceGetComputeInstanceProfileInfo);
HGML_SYM(hgmlGpuInstanceGetComputeInstanceProfileInfoV);
HGML_SYM(hgmlGpuInstanceGetComputeInstanceRemainingCapacity);
HGML_SYM(hgmlGpuInstanceGetComputeInstancePossiblePlacements);
HGML_SYM(hgmlGpuInstanceCreateComputeInstance);
HGML_SYM(hgmlGpuInstanceCreateComputeInstanceWithPlacement);
HGML_SYM(hgmlComputeInstanceDestroy);
HGML_SYM(hgmlGpuInstanceGetComputeInstances);
HGML_SYM(hgmlGpuInstanceGetComputeInstanceById);
HGML_SYM(hgmlComputeInstanceGetInfo_v2);
HGML_SYM(hgmlDeviceIsMigDeviceHandle);
HGML_SYM(hgmlDeviceGetGpuInstanceId);
HGML_SYM(hgmlDeviceGetComputeInstanceId);
HGML_SYM(hgmlDeviceGetMaxMigDeviceCount);
HGML_SYM(hgmlDeviceGetMigDeviceHandleByIndex);
HGML_SYM(hgmlDeviceGetDeviceHandleFromMigDeviceHandle);
HGML_SYM(hgmlGpmMetricsGet);
HGML_SYM(hgmlGpmSampleFree);
HGML_SYM(hgmlGpmSampleAlloc);
HGML_SYM(hgmlGpmSampleGet);
HGML_SYM(hgmlGpmMigSampleGet);
HGML_SYM(hgmlGpmQueryDeviceSupport);
HGML_SYM(hgmlGpmQueryIfStreamingEnabled);
HGML_SYM(hgmlGpmSetStreamingEnabled);
HGML_SYM(hgmlDeviceSetIcnLinkDeviceLowPowerThreshold);
HGML_SYM(hgmlSystemSetIcnLinkBwMode);
HGML_SYM(hgmlSystemGetIcnLinkBwMode);
HGML_SYM(hgmlDeviceSetPowerManagementLimit_v2);
HGML_SYM(hgmlInit);
HGML_SYM(hgmlDeviceGetCount);
HGML_SYM(hgmlDeviceGetHandleByIndex);
HGML_SYM(hgmlDeviceGetHandleByPciBusId);
HGML_SYM(hgmlDeviceGetPciInfo);
HGML_SYM(hgmlDeviceGetIcnLinkRemotePciInfo);
HGML_SYM(hgmlDeviceRemoveGpu);
HGML_SYM(hgmlEventSetWait);
HGML_SYM(hgmlDeviceGetAttributes);
HGML_SYM(hgmlComputeInstanceGetInfo);
HGML_SYM(hgmlDeviceGetComputeRunningProcesses);
HGML_SYM(hgmlDeviceGetGraphicsRunningProcesses);
HGML_SYM(hgmlDeviceGetMPSComputeRunningProcesses);
HGML_SYM(hgmlVgpuInstanceGetLicenseInfo);
HGML_SYM(hgmlDeviceGetPciInfo_v2);
HGML_SYM(hgmlDeviceGetComputeRunningProcesses_v2);
HGML_SYM(hgmlDeviceGetGraphicsRunningProcesses_v2);
HGML_SYM(hgmlDeviceGetMPSComputeRunningProcesses_v2);
HGML_SYM(hgmlGetBlacklistDeviceCount);
HGML_SYM(hgmlGetBlacklistDeviceInfoByIndex);

/* Reset every resolved symbol pointer so no dangling pointer survives dlclose. */
static void hgml_reset_syms(void) {
	p_hgmlInit_v2 = NULL;
	p_hgmlInitWithFlags = NULL;
	p_hgmlShutdown = NULL;
	p_hgmlErrorString = NULL;
	p_hgmlSystemGetDriverVersion = NULL;
	p_hgmlSystemGetHGMLVersion = NULL;
	p_hgmlSystemGetHggcDriverVersion = NULL;
	p_hgmlSystemGetHggcDriverVersion_v2 = NULL;
	p_hgmlSystemGetProcessName = NULL;
	p_hgmlSystemGetHicVersion = NULL;
	p_hgmlSystemGetTopologyGpuSet = NULL;
	p_hgmlUnitGetCount = NULL;
	p_hgmlUnitGetHandleByIndex = NULL;
	p_hgmlUnitGetUnitInfo = NULL;
	p_hgmlUnitGetLedState = NULL;
	p_hgmlUnitGetPsuInfo = NULL;
	p_hgmlUnitGetTemperature = NULL;
	p_hgmlUnitGetFanSpeedInfo = NULL;
	p_hgmlUnitGetDevices = NULL;
	p_hgmlDeviceGetCount_v2 = NULL;
	p_hgmlDeviceGetAttributes_v2 = NULL;
	p_hgmlDeviceGetHandleByIndex_v2 = NULL;
	p_hgmlDeviceGetHandleBySerial = NULL;
	p_hgmlDeviceGetHandleByUUID = NULL;
	p_hgmlDeviceGetHandleByPciBusId_v2 = NULL;
	p_hgmlDeviceGetName = NULL;
	p_hgmlDeviceGetBrand = NULL;
	p_hgmlDeviceGetIndex = NULL;
	p_hgmlDeviceGetSerial = NULL;
	p_hgmlDeviceGetModuleId = NULL;
	p_hgmlDeviceGetC2cModeInfoV = NULL;
	p_hgmlDeviceGetMemoryAffinity = NULL;
	p_hgmlDeviceGetCpuAffinityWithinScope = NULL;
	p_hgmlDeviceGetCpuAffinity = NULL;
	p_hgmlDeviceSetCpuAffinity = NULL;
	p_hgmlDeviceClearCpuAffinity = NULL;
	p_hgmlDeviceGetTopologyCommonAncestor = NULL;
	p_hgmlDeviceGetTopologyNearestGpus = NULL;
	p_hgmlDeviceGetP2PStatus = NULL;
	p_hgmlDeviceGetUUID = NULL;
	p_hgmlDeviceGetMinorNumber = NULL;
	p_hgmlDeviceGetBoardPartNumber = NULL;
	p_hgmlDeviceGetInforomVersion = NULL;
	p_hgmlDeviceGetInforomImageVersion = NULL;
	p_hgmlDeviceGetInforomConfigurationChecksum = NULL;
	p_hgmlDeviceValidateInforom = NULL;
	p_hgmlDeviceGetLastBBXFlushTime = NULL;
	p_hgmlDeviceGetDisplayMode = NULL;
	p_hgmlDeviceGetDisplayActive = NULL;
	p_hgmlDeviceGetPersistenceMode = NULL;
	p_hgmlDeviceGetPciInfo_v3 = NULL;
	p_hgmlDeviceGetMaxPcieLinkGeneration = NULL;
	p_hgmlDeviceGetGpuMaxPcieLinkGeneration = NULL;
	p_hgmlDeviceGetMaxPcieLinkWidth = NULL;
	p_hgmlDeviceGetCurrPcieLinkGeneration = NULL;
	p_hgmlDeviceGetCurrPcieLinkWidth = NULL;
	p_hgmlDeviceGetPcieThroughput = NULL;
	p_hgmlDeviceGetPcieReplayCounter = NULL;
	p_hgmlDeviceGetClockInfo = NULL;
	p_hgmlDeviceGetMaxClockInfo = NULL;
	p_hgmlDeviceGetGpcClkVfOffset = NULL;
	p_hgmlDeviceGetApplicationsClock = NULL;
	p_hgmlDeviceGetDefaultApplicationsClock = NULL;
	p_hgmlDeviceGetClock = NULL;
	p_hgmlDeviceGetMaxCustomerBoostClock = NULL;
	p_hgmlDeviceGetSupportedMemoryClocks = NULL;
	p_hgmlDeviceGetSupportedGraphicsClocks = NULL;
	p_hgmlDeviceGetAutoBoostedClocksEnabled = NULL;
	p_hgmlDeviceGetFanSpeed = NULL;
	p_hgmlDeviceGetFanSpeed_v2 = NULL;
	p_hgmlDeviceGetTargetFanSpeed = NULL;
	p_hgmlDeviceGetMinMaxFanSpeed = NULL;
	p_hgmlDeviceGetFanControlPolicy_v2 = NULL;
	p_hgmlDeviceGetNumFans = NULL;
	p_hgmlDeviceGetTemperature = NULL;
	p_hgmlDeviceGetTemperatureThreshold = NULL;
	p_hgmlDeviceGetThermalSettings = NULL;
	p_hgmlDeviceGetPerformanceState = NULL;
	p_hgmlDeviceGetCurrentClocksEventReasons = NULL;
	p_hgmlDeviceGetCurrentClocksThrottleReasons = NULL;
	p_hgmlDeviceGetSupportedClocksEventReasons = NULL;
	p_hgmlDeviceGetSupportedClocksThrottleReasons = NULL;
	p_hgmlDeviceGetPowerState = NULL;
	p_hgmlDeviceGetDynamicPstatesInfo = NULL;
	p_hgmlDeviceGetMemClkVfOffset = NULL;
	p_hgmlDeviceGetMinMaxClockOfPState = NULL;
	p_hgmlDeviceGetSupportedPerformanceStates = NULL;
	p_hgmlDeviceGetGpcClkMinMaxVfOffset = NULL;
	p_hgmlDeviceGetMemClkMinMaxVfOffset = NULL;
	p_hgmlDeviceGetPowerManagementMode = NULL;
	p_hgmlDeviceGetPowerManagementLimit = NULL;
	p_hgmlDeviceGetPowerManagementLimitConstraints = NULL;
	p_hgmlDeviceGetPowerManagementDefaultLimit = NULL;
	p_hgmlDeviceGetPowerUsage = NULL;
	p_hgmlDeviceGetTotalEnergyConsumption = NULL;
	p_hgmlDeviceGetEnforcedPowerLimit = NULL;
	p_hgmlDeviceGetGpuOperationMode = NULL;
	p_hgmlDeviceGetMemoryInfo = NULL;
	p_hgmlDeviceGetMemoryInfo_v2 = NULL;
	p_hgmlDeviceGetComputeMode = NULL;
	p_hgmlDeviceGetHggcComputeCapability = NULL;
	p_hgmlDeviceGetEccMode = NULL;
	p_hgmlDeviceGetDefaultEccMode = NULL;
	p_hgmlDeviceGetBoardId = NULL;
	p_hgmlDeviceGetMultiGpuBoard = NULL;
	p_hgmlDeviceGetTotalEccErrors = NULL;
	p_hgmlDeviceGetDetailedEccErrors = NULL;
	p_hgmlDeviceGetMemoryErrorCounter = NULL;
	p_hgmlDeviceGetUtilizationRates = NULL;
	p_hgmlDeviceGetEncoderUtilization = NULL;
	p_hgmlDeviceGetEncoderCapacity = NULL;
	p_hgmlDeviceGetEncoderStats = NULL;
	p_hgmlDeviceGetEncoderSessions = NULL;
	p_hgmlDeviceGetDecoderUtilization = NULL;
	p_hgmlDeviceGetJpgUtilization = NULL;
	p_hgmlDeviceGetOfaUtilization = NULL;
	p_hgmlDeviceGetFBCStats = NULL;
	p_hgmlDeviceGetFBCSessions = NULL;
	p_hgmlDeviceGetDriverModel = NULL;
	p_hgmlDeviceGetVbiosVersion = NULL;
	p_hgmlDeviceGetBridgeChipInfo = NULL;
	p_hgmlDeviceGetComputeRunningProcesses_v3 = NULL;
	p_hgmlDeviceGetGraphicsRunningProcesses_v3 = NULL;
	p_hgmlDeviceGetMPSComputeRunningProcesses_v3 = NULL;
	p_hgmlDeviceGetRunningProcessDetailList = NULL;
	p_hgmlDeviceOnSameBoard = NULL;
	p_hgmlDeviceGetAPIRestriction = NULL;
	p_hgmlDeviceGetSamples = NULL;
	p_hgmlDeviceGetBAR1MemoryInfo = NULL;
	p_hgmlDeviceGetViolationStatus = NULL;
	p_hgmlDeviceGetIrqNum = NULL;
	p_hgmlDeviceGetNumGpuCores = NULL;
	p_hgmlDeviceGetPowerSource = NULL;
	p_hgmlDeviceGetMemoryBusWidth = NULL;
	p_hgmlDeviceGetPcieLinkMaxSpeed = NULL;
	p_hgmlDeviceGetPcieSpeed = NULL;
	p_hgmlDeviceGetAdaptiveClockInfoStatus = NULL;
	p_hgmlDeviceGetBusType = NULL;
	p_hgmlDeviceGetGpuFabricInfo = NULL;
	p_hgmlSystemGetConfComputeCapabilities = NULL;
	p_hgmlSystemGetConfComputeState = NULL;
	p_hgmlDeviceGetConfComputeMemSizeInfo = NULL;
	p_hgmlSystemGetConfComputeGpusReadyState = NULL;
	p_hgmlDeviceGetConfComputeProtectedMemoryUsage = NULL;
	p_hgmlDeviceGetConfComputeGpuCertificate = NULL;
	p_hgmlDeviceGetConfComputeGpuAttestationReport = NULL;
	p_hgmlDeviceGetAccountingMode = NULL;
	p_hgmlDeviceGetAccountingStats = NULL;
	p_hgmlDeviceGetAccountingPids = NULL;
	p_hgmlDeviceGetAccountingBufferSize = NULL;
	p_hgmlDeviceGetRetiredPages = NULL;
	p_hgmlDeviceGetRetiredPages_v2 = NULL;
	p_hgmlDeviceGetRetiredPagesPendingStatus = NULL;
	p_hgmlDeviceGetRemappedRows = NULL;
	p_hgmlDeviceGetRowRemapperHistogram = NULL;
	p_hgmlDeviceGetArchitecture = NULL;
	p_hgmlDeviceGetClkMonStatus = NULL;
	p_hgmlDeviceGetProcessUtilization = NULL;
	p_hgmlUnitSetLedState = NULL;
	p_hgmlDeviceSetPersistenceMode = NULL;
	p_hgmlDeviceSetComputeMode = NULL;
	p_hgmlDeviceSetEccMode = NULL;
	p_hgmlDeviceClearEccErrorCounts = NULL;
	p_hgmlDeviceSetDriverModel = NULL;
	p_hgmlDeviceSetGpuLockedClocks = NULL;
	p_hgmlDeviceResetGpuLockedClocks = NULL;
	p_hgmlDeviceSetMemoryLockedClocks = NULL;
	p_hgmlDeviceResetMemoryLockedClocks = NULL;
	p_hgmlDeviceSetApplicationsClocks = NULL;
	p_hgmlDeviceResetApplicationsClocks = NULL;
	p_hgmlDeviceSetAutoBoostedClocksEnabled = NULL;
	p_hgmlDeviceSetDefaultAutoBoostedClocksEnabled = NULL;
	p_hgmlDeviceSetDefaultFanSpeed_v2 = NULL;
	p_hgmlDeviceSetFanControlPolicy = NULL;
	p_hgmlDeviceSetTemperatureThreshold = NULL;
	p_hgmlDeviceSetPowerManagementLimit = NULL;
	p_hgmlDeviceSetGpuOperationMode = NULL;
	p_hgmlDeviceSetAPIRestriction = NULL;
	p_hgmlDeviceSetFanSpeed_v2 = NULL;
	p_hgmlDeviceSetGpcClkVfOffset = NULL;
	p_hgmlDeviceSetMemClkVfOffset = NULL;
	p_hgmlDeviceSetConfComputeUnprotectedMemSize = NULL;
	p_hgmlSystemSetConfComputeGpusReadyState = NULL;
	p_hgmlDeviceSetAccountingMode = NULL;
	p_hgmlDeviceClearAccountingPids = NULL;
	p_hgmlDeviceGetIcnLinkState = NULL;
	p_hgmlDeviceGetIcnLinkVersion = NULL;
	p_hgmlDeviceGetIcnLinkCapability = NULL;
	p_hgmlDeviceGetIcnLinkRemotePciInfo_v2 = NULL;
	p_hgmlDeviceGetIcnLinkErrorCounter = NULL;
	p_hgmlDeviceResetIcnLinkErrorCounters = NULL;
	p_hgmlDeviceSetIcnLinkUtilizationControl = NULL;
	p_hgmlDeviceGetIcnLinkUtilizationControl = NULL;
	p_hgmlDeviceGetIcnLinkUtilizationCounter = NULL;
	p_hgmlDeviceFreezeIcnLinkUtilizationCounter = NULL;
	p_hgmlDeviceResetIcnLinkUtilizationCounter = NULL;
	p_hgmlDeviceGetIcnLinkRemoteDeviceType = NULL;
	p_hgmlEventSetCreate = NULL;
	p_hgmlDeviceRegisterEvents = NULL;
	p_hgmlDeviceGetSupportedEventTypes = NULL;
	p_hgmlEventSetWait_v2 = NULL;
	p_hgmlEventSetFree = NULL;
	p_hgmlDeviceModifyDrainState = NULL;
	p_hgmlDeviceQueryDrainState = NULL;
	p_hgmlDeviceRemoveGpu_v2 = NULL;
	p_hgmlDeviceDiscoverGpus = NULL;
	p_hgmlDeviceGetFieldValues = NULL;
	p_hgmlDeviceClearFieldValues = NULL;
	p_hgmlDeviceGetVirtualizationMode = NULL;
	p_hgmlDeviceGetHostVgpuMode = NULL;
	p_hgmlDeviceSetVirtualizationMode = NULL;
	p_hgmlGetVgpuDriverCapabilities = NULL;
	p_hgmlDeviceGetVgpuCapabilities = NULL;
	p_hgmlDeviceGetSupportedVgpus = NULL;
	p_hgmlDeviceGetCreatableVgpus = NULL;
	p_hgmlDeviceCreateVgpuInstance = NULL;
	p_hgmlDeviceDestroyVgpuInstance = NULL;
	p_hgmlVgpuTypeGetVgpuProfileId = NULL;
	p_hgmlVgpuTypeGetRemainingCapacity = NULL;
	p_hgmlVgpuInstanceGetPciInfo = NULL;
	p_hgmlVgpuTypeGetClass = NULL;
	p_hgmlVgpuTypeGetName = NULL;
	p_hgmlVgpuTypeGetGpuInstanceProfileId = NULL;
	p_hgmlVgpuTypeGetDeviceID = NULL;
	p_hgmlVgpuTypeGetFramebufferSize = NULL;
	p_hgmlVgpuTypeGetNumDisplayHeads = NULL;
	p_hgmlVgpuTypeGetResolution = NULL;
	p_hgmlVgpuTypeGetLicense = NULL;
	p_hgmlVgpuTypeGetFrameRateLimit = NULL;
	p_hgmlVgpuTypeGetMaxInstances = NULL;
	p_hgmlVgpuTypeGetMaxInstancesPerVm = NULL;
	p_hgmlDeviceGetAliveVgpus = NULL;
	p_hgmlDeviceGetActiveVgpus = NULL;
	p_hgmlVgpuInstanceGetVmID = NULL;
	p_hgmlVgpuInstanceGetUUID = NULL;
	p_hgmlVgpuInstanceGetVmDriverVersion = NULL;
	p_hgmlVgpuInstanceGetFbUsage = NULL;
	p_hgmlVgpuInstanceGetLicenseStatus = NULL;
	p_hgmlVgpuInstanceGetType = NULL;
	p_hgmlVgpuInstanceGetFrameRateLimit = NULL;
	p_hgmlVgpuInstanceGetEccMode = NULL;
	p_hgmlVgpuInstanceGetEncoderCapacity = NULL;
	p_hgmlVgpuInstanceSetEncoderCapacity = NULL;
	p_hgmlVgpuInstanceGetEncoderStats = NULL;
	p_hgmlVgpuInstanceGetEncoderSessions = NULL;
	p_hgmlVgpuInstanceGetFBCStats = NULL;
	p_hgmlVgpuInstanceGetFBCSessions = NULL;
	p_hgmlVgpuInstanceGetGpuInstanceId = NULL;
	p_hgmlVgpuInstanceGetGpuPciId = NULL;
	p_hgmlVgpuTypeGetCapabilities = NULL;
	p_hgmlVgpuInstanceGetMdevUUID = NULL;
	p_hgmlVgpuInstanceGetMetadata = NULL;
	p_hgmlDeviceGetVgpuMetadata = NULL;
	p_hgmlGetVgpuCompatibility = NULL;
	p_hgmlDeviceGetPgpuMetadataString = NULL;
	p_hgmlDeviceGetVgpuSchedulerLog = NULL;
	p_hgmlDeviceGetVgpuSchedulerState = NULL;
	p_hgmlDeviceGetVgpuSchedulerCapabilities = NULL;
	p_hgmlDeviceSetVgpuSchedulerState = NULL;
	p_hgmlGetVgpuVersion = NULL;
	p_hgmlSetVgpuVersion = NULL;
	p_hgmlDeviceGetVgpuUtilization = NULL;
	p_hgmlDeviceGetVgpuProcessUtilization = NULL;
	p_hgmlVgpuInstanceGetAccountingMode = NULL;
	p_hgmlVgpuInstanceGetAccountingPids = NULL;
	p_hgmlVgpuInstanceGetAccountingStats = NULL;
	p_hgmlVgpuInstanceClearAccountingPids = NULL;
	p_hgmlVgpuInstanceGetLicenseInfo_v2 = NULL;
	p_hgmlGetExcludedDeviceCount = NULL;
	p_hgmlGetExcludedDeviceInfoByIndex = NULL;
	p_hgmlDeviceSetMigMode = NULL;
	p_hgmlDeviceGetMigMode = NULL;
	p_hgmlDeviceGetGpuInstanceProfileInfo = NULL;
	p_hgmlDeviceGetGpuInstancePossiblePlacements = NULL;
	p_hgmlDeviceGetGpuInstanceProfileInfoV = NULL;
	p_hgmlDeviceGetGpuInstancePossiblePlacements_v2 = NULL;
	p_hgmlDeviceGetGpuInstanceRemainingCapacity = NULL;
	p_hgmlDeviceCreateGpuInstance = NULL;
	p_hgmlDeviceCreateGpuInstanceWithPlacement = NULL;
	p_hgmlGpuInstanceDestroy = NULL;
	p_hgmlDeviceGetGpuInstances = NULL;
	p_hgmlDeviceGetGpuInstanceById = NULL;
	p_hgmlGpuInstanceGetInfo = NULL;
	p_hgmlGpuInstanceGetComputeInstanceProfileInfo = NULL;
	p_hgmlGpuInstanceGetComputeInstanceProfileInfoV = NULL;
	p_hgmlGpuInstanceGetComputeInstanceRemainingCapacity = NULL;
	p_hgmlGpuInstanceGetComputeInstancePossiblePlacements = NULL;
	p_hgmlGpuInstanceCreateComputeInstance = NULL;
	p_hgmlGpuInstanceCreateComputeInstanceWithPlacement = NULL;
	p_hgmlComputeInstanceDestroy = NULL;
	p_hgmlGpuInstanceGetComputeInstances = NULL;
	p_hgmlGpuInstanceGetComputeInstanceById = NULL;
	p_hgmlComputeInstanceGetInfo_v2 = NULL;
	p_hgmlDeviceIsMigDeviceHandle = NULL;
	p_hgmlDeviceGetGpuInstanceId = NULL;
	p_hgmlDeviceGetComputeInstanceId = NULL;
	p_hgmlDeviceGetMaxMigDeviceCount = NULL;
	p_hgmlDeviceGetMigDeviceHandleByIndex = NULL;
	p_hgmlDeviceGetDeviceHandleFromMigDeviceHandle = NULL;
	p_hgmlGpmMetricsGet = NULL;
	p_hgmlGpmSampleFree = NULL;
	p_hgmlGpmSampleAlloc = NULL;
	p_hgmlGpmSampleGet = NULL;
	p_hgmlGpmMigSampleGet = NULL;
	p_hgmlGpmQueryDeviceSupport = NULL;
	p_hgmlGpmQueryIfStreamingEnabled = NULL;
	p_hgmlGpmSetStreamingEnabled = NULL;
	p_hgmlDeviceSetIcnLinkDeviceLowPowerThreshold = NULL;
	p_hgmlSystemSetIcnLinkBwMode = NULL;
	p_hgmlSystemGetIcnLinkBwMode = NULL;
	p_hgmlDeviceSetPowerManagementLimit_v2 = NULL;
	p_hgmlInit = NULL;
	p_hgmlDeviceGetCount = NULL;
	p_hgmlDeviceGetHandleByIndex = NULL;
	p_hgmlDeviceGetHandleByPciBusId = NULL;
	p_hgmlDeviceGetPciInfo = NULL;
	p_hgmlDeviceGetIcnLinkRemotePciInfo = NULL;
	p_hgmlDeviceRemoveGpu = NULL;
	p_hgmlEventSetWait = NULL;
	p_hgmlDeviceGetAttributes = NULL;
	p_hgmlComputeInstanceGetInfo = NULL;
	p_hgmlDeviceGetComputeRunningProcesses = NULL;
	p_hgmlDeviceGetGraphicsRunningProcesses = NULL;
	p_hgmlDeviceGetMPSComputeRunningProcesses = NULL;
	p_hgmlVgpuInstanceGetLicenseInfo = NULL;
	p_hgmlDeviceGetPciInfo_v2 = NULL;
	p_hgmlDeviceGetComputeRunningProcesses_v2 = NULL;
	p_hgmlDeviceGetGraphicsRunningProcesses_v2 = NULL;
	p_hgmlDeviceGetMPSComputeRunningProcesses_v2 = NULL;
	p_hgmlGetBlacklistDeviceCount = NULL;
	p_hgmlGetBlacklistDeviceInfoByIndex = NULL;
}

int hgml_bind_load(const char *path) {
	if (hgml_lib != NULL) { return 1; }
	hgml_lib = dlopen(path, RTLD_NOW | RTLD_LOCAL);
	if (hgml_lib == NULL) { return 0; }
	HGML_LOAD(hgmlInit_v2);
	HGML_LOAD(hgmlInitWithFlags);
	HGML_LOAD(hgmlShutdown);
	HGML_LOAD(hgmlErrorString);
	HGML_LOAD(hgmlSystemGetDriverVersion);
	HGML_LOAD(hgmlSystemGetHGMLVersion);
	HGML_LOAD(hgmlSystemGetHggcDriverVersion);
	HGML_LOAD(hgmlSystemGetHggcDriverVersion_v2);
	HGML_LOAD(hgmlSystemGetProcessName);
	HGML_LOAD(hgmlSystemGetHicVersion);
	HGML_LOAD(hgmlSystemGetTopologyGpuSet);
	HGML_LOAD(hgmlUnitGetCount);
	HGML_LOAD(hgmlUnitGetHandleByIndex);
	HGML_LOAD(hgmlUnitGetUnitInfo);
	HGML_LOAD(hgmlUnitGetLedState);
	HGML_LOAD(hgmlUnitGetPsuInfo);
	HGML_LOAD(hgmlUnitGetTemperature);
	HGML_LOAD(hgmlUnitGetFanSpeedInfo);
	HGML_LOAD(hgmlUnitGetDevices);
	HGML_LOAD(hgmlDeviceGetCount_v2);
	HGML_LOAD(hgmlDeviceGetAttributes_v2);
	HGML_LOAD(hgmlDeviceGetHandleByIndex_v2);
	HGML_LOAD(hgmlDeviceGetHandleBySerial);
	HGML_LOAD(hgmlDeviceGetHandleByUUID);
	HGML_LOAD(hgmlDeviceGetHandleByPciBusId_v2);
	HGML_LOAD(hgmlDeviceGetName);
	HGML_LOAD(hgmlDeviceGetBrand);
	HGML_LOAD(hgmlDeviceGetIndex);
	HGML_LOAD(hgmlDeviceGetSerial);
	HGML_LOAD(hgmlDeviceGetModuleId);
	HGML_LOAD(hgmlDeviceGetC2cModeInfoV);
	HGML_LOAD(hgmlDeviceGetMemoryAffinity);
	HGML_LOAD(hgmlDeviceGetCpuAffinityWithinScope);
	HGML_LOAD(hgmlDeviceGetCpuAffinity);
	HGML_LOAD(hgmlDeviceSetCpuAffinity);
	HGML_LOAD(hgmlDeviceClearCpuAffinity);
	HGML_LOAD(hgmlDeviceGetTopologyCommonAncestor);
	HGML_LOAD(hgmlDeviceGetTopologyNearestGpus);
	HGML_LOAD(hgmlDeviceGetP2PStatus);
	HGML_LOAD(hgmlDeviceGetUUID);
	HGML_LOAD(hgmlDeviceGetMinorNumber);
	HGML_LOAD(hgmlDeviceGetBoardPartNumber);
	HGML_LOAD(hgmlDeviceGetInforomVersion);
	HGML_LOAD(hgmlDeviceGetInforomImageVersion);
	HGML_LOAD(hgmlDeviceGetInforomConfigurationChecksum);
	HGML_LOAD(hgmlDeviceValidateInforom);
	HGML_LOAD(hgmlDeviceGetLastBBXFlushTime);
	HGML_LOAD(hgmlDeviceGetDisplayMode);
	HGML_LOAD(hgmlDeviceGetDisplayActive);
	HGML_LOAD(hgmlDeviceGetPersistenceMode);
	HGML_LOAD(hgmlDeviceGetPciInfo_v3);
	HGML_LOAD(hgmlDeviceGetMaxPcieLinkGeneration);
	HGML_LOAD(hgmlDeviceGetGpuMaxPcieLinkGeneration);
	HGML_LOAD(hgmlDeviceGetMaxPcieLinkWidth);
	HGML_LOAD(hgmlDeviceGetCurrPcieLinkGeneration);
	HGML_LOAD(hgmlDeviceGetCurrPcieLinkWidth);
	HGML_LOAD(hgmlDeviceGetPcieThroughput);
	HGML_LOAD(hgmlDeviceGetPcieReplayCounter);
	HGML_LOAD(hgmlDeviceGetClockInfo);
	HGML_LOAD(hgmlDeviceGetMaxClockInfo);
	HGML_LOAD(hgmlDeviceGetGpcClkVfOffset);
	HGML_LOAD(hgmlDeviceGetApplicationsClock);
	HGML_LOAD(hgmlDeviceGetDefaultApplicationsClock);
	HGML_LOAD(hgmlDeviceGetClock);
	HGML_LOAD(hgmlDeviceGetMaxCustomerBoostClock);
	HGML_LOAD(hgmlDeviceGetSupportedMemoryClocks);
	HGML_LOAD(hgmlDeviceGetSupportedGraphicsClocks);
	HGML_LOAD(hgmlDeviceGetAutoBoostedClocksEnabled);
	HGML_LOAD(hgmlDeviceGetFanSpeed);
	HGML_LOAD(hgmlDeviceGetFanSpeed_v2);
	HGML_LOAD(hgmlDeviceGetTargetFanSpeed);
	HGML_LOAD(hgmlDeviceGetMinMaxFanSpeed);
	HGML_LOAD(hgmlDeviceGetFanControlPolicy_v2);
	HGML_LOAD(hgmlDeviceGetNumFans);
	HGML_LOAD(hgmlDeviceGetTemperature);
	HGML_LOAD(hgmlDeviceGetTemperatureThreshold);
	HGML_LOAD(hgmlDeviceGetThermalSettings);
	HGML_LOAD(hgmlDeviceGetPerformanceState);
	HGML_LOAD(hgmlDeviceGetCurrentClocksEventReasons);
	HGML_LOAD(hgmlDeviceGetCurrentClocksThrottleReasons);
	HGML_LOAD(hgmlDeviceGetSupportedClocksEventReasons);
	HGML_LOAD(hgmlDeviceGetSupportedClocksThrottleReasons);
	HGML_LOAD(hgmlDeviceGetPowerState);
	HGML_LOAD(hgmlDeviceGetDynamicPstatesInfo);
	HGML_LOAD(hgmlDeviceGetMemClkVfOffset);
	HGML_LOAD(hgmlDeviceGetMinMaxClockOfPState);
	HGML_LOAD(hgmlDeviceGetSupportedPerformanceStates);
	HGML_LOAD(hgmlDeviceGetGpcClkMinMaxVfOffset);
	HGML_LOAD(hgmlDeviceGetMemClkMinMaxVfOffset);
	HGML_LOAD(hgmlDeviceGetPowerManagementMode);
	HGML_LOAD(hgmlDeviceGetPowerManagementLimit);
	HGML_LOAD(hgmlDeviceGetPowerManagementLimitConstraints);
	HGML_LOAD(hgmlDeviceGetPowerManagementDefaultLimit);
	HGML_LOAD(hgmlDeviceGetPowerUsage);
	HGML_LOAD(hgmlDeviceGetTotalEnergyConsumption);
	HGML_LOAD(hgmlDeviceGetEnforcedPowerLimit);
	HGML_LOAD(hgmlDeviceGetGpuOperationMode);
	HGML_LOAD(hgmlDeviceGetMemoryInfo);
	HGML_LOAD(hgmlDeviceGetMemoryInfo_v2);
	HGML_LOAD(hgmlDeviceGetComputeMode);
	HGML_LOAD(hgmlDeviceGetHggcComputeCapability);
	HGML_LOAD(hgmlDeviceGetEccMode);
	HGML_LOAD(hgmlDeviceGetDefaultEccMode);
	HGML_LOAD(hgmlDeviceGetBoardId);
	HGML_LOAD(hgmlDeviceGetMultiGpuBoard);
	HGML_LOAD(hgmlDeviceGetTotalEccErrors);
	HGML_LOAD(hgmlDeviceGetDetailedEccErrors);
	HGML_LOAD(hgmlDeviceGetMemoryErrorCounter);
	HGML_LOAD(hgmlDeviceGetUtilizationRates);
	HGML_LOAD(hgmlDeviceGetEncoderUtilization);
	HGML_LOAD(hgmlDeviceGetEncoderCapacity);
	HGML_LOAD(hgmlDeviceGetEncoderStats);
	HGML_LOAD(hgmlDeviceGetEncoderSessions);
	HGML_LOAD(hgmlDeviceGetDecoderUtilization);
	HGML_LOAD(hgmlDeviceGetJpgUtilization);
	HGML_LOAD(hgmlDeviceGetOfaUtilization);
	HGML_LOAD(hgmlDeviceGetFBCStats);
	HGML_LOAD(hgmlDeviceGetFBCSessions);
	HGML_LOAD(hgmlDeviceGetDriverModel);
	HGML_LOAD(hgmlDeviceGetVbiosVersion);
	HGML_LOAD(hgmlDeviceGetBridgeChipInfo);
	HGML_LOAD(hgmlDeviceGetComputeRunningProcesses_v3);
	HGML_LOAD(hgmlDeviceGetGraphicsRunningProcesses_v3);
	HGML_LOAD(hgmlDeviceGetMPSComputeRunningProcesses_v3);
	HGML_LOAD(hgmlDeviceGetRunningProcessDetailList);
	HGML_LOAD(hgmlDeviceOnSameBoard);
	HGML_LOAD(hgmlDeviceGetAPIRestriction);
	HGML_LOAD(hgmlDeviceGetSamples);
	HGML_LOAD(hgmlDeviceGetBAR1MemoryInfo);
	HGML_LOAD(hgmlDeviceGetViolationStatus);
	HGML_LOAD(hgmlDeviceGetIrqNum);
	HGML_LOAD(hgmlDeviceGetNumGpuCores);
	HGML_LOAD(hgmlDeviceGetPowerSource);
	HGML_LOAD(hgmlDeviceGetMemoryBusWidth);
	HGML_LOAD(hgmlDeviceGetPcieLinkMaxSpeed);
	HGML_LOAD(hgmlDeviceGetPcieSpeed);
	HGML_LOAD(hgmlDeviceGetAdaptiveClockInfoStatus);
	HGML_LOAD(hgmlDeviceGetBusType);
	HGML_LOAD(hgmlDeviceGetGpuFabricInfo);
	HGML_LOAD(hgmlSystemGetConfComputeCapabilities);
	HGML_LOAD(hgmlSystemGetConfComputeState);
	HGML_LOAD(hgmlDeviceGetConfComputeMemSizeInfo);
	HGML_LOAD(hgmlSystemGetConfComputeGpusReadyState);
	HGML_LOAD(hgmlDeviceGetConfComputeProtectedMemoryUsage);
	HGML_LOAD(hgmlDeviceGetConfComputeGpuCertificate);
	HGML_LOAD(hgmlDeviceGetConfComputeGpuAttestationReport);
	HGML_LOAD(hgmlDeviceGetAccountingMode);
	HGML_LOAD(hgmlDeviceGetAccountingStats);
	HGML_LOAD(hgmlDeviceGetAccountingPids);
	HGML_LOAD(hgmlDeviceGetAccountingBufferSize);
	HGML_LOAD(hgmlDeviceGetRetiredPages);
	HGML_LOAD(hgmlDeviceGetRetiredPages_v2);
	HGML_LOAD(hgmlDeviceGetRetiredPagesPendingStatus);
	HGML_LOAD(hgmlDeviceGetRemappedRows);
	HGML_LOAD(hgmlDeviceGetRowRemapperHistogram);
	HGML_LOAD(hgmlDeviceGetArchitecture);
	HGML_LOAD(hgmlDeviceGetClkMonStatus);
	HGML_LOAD(hgmlDeviceGetProcessUtilization);
	HGML_LOAD(hgmlUnitSetLedState);
	HGML_LOAD(hgmlDeviceSetPersistenceMode);
	HGML_LOAD(hgmlDeviceSetComputeMode);
	HGML_LOAD(hgmlDeviceSetEccMode);
	HGML_LOAD(hgmlDeviceClearEccErrorCounts);
	HGML_LOAD(hgmlDeviceSetDriverModel);
	HGML_LOAD(hgmlDeviceSetGpuLockedClocks);
	HGML_LOAD(hgmlDeviceResetGpuLockedClocks);
	HGML_LOAD(hgmlDeviceSetMemoryLockedClocks);
	HGML_LOAD(hgmlDeviceResetMemoryLockedClocks);
	HGML_LOAD(hgmlDeviceSetApplicationsClocks);
	HGML_LOAD(hgmlDeviceResetApplicationsClocks);
	HGML_LOAD(hgmlDeviceSetAutoBoostedClocksEnabled);
	HGML_LOAD(hgmlDeviceSetDefaultAutoBoostedClocksEnabled);
	HGML_LOAD(hgmlDeviceSetDefaultFanSpeed_v2);
	HGML_LOAD(hgmlDeviceSetFanControlPolicy);
	HGML_LOAD(hgmlDeviceSetTemperatureThreshold);
	HGML_LOAD(hgmlDeviceSetPowerManagementLimit);
	HGML_LOAD(hgmlDeviceSetGpuOperationMode);
	HGML_LOAD(hgmlDeviceSetAPIRestriction);
	HGML_LOAD(hgmlDeviceSetFanSpeed_v2);
	HGML_LOAD(hgmlDeviceSetGpcClkVfOffset);
	HGML_LOAD(hgmlDeviceSetMemClkVfOffset);
	HGML_LOAD(hgmlDeviceSetConfComputeUnprotectedMemSize);
	HGML_LOAD(hgmlSystemSetConfComputeGpusReadyState);
	HGML_LOAD(hgmlDeviceSetAccountingMode);
	HGML_LOAD(hgmlDeviceClearAccountingPids);
	HGML_LOAD(hgmlDeviceGetIcnLinkState);
	HGML_LOAD(hgmlDeviceGetIcnLinkVersion);
	HGML_LOAD(hgmlDeviceGetIcnLinkCapability);
	HGML_LOAD(hgmlDeviceGetIcnLinkRemotePciInfo_v2);
	HGML_LOAD(hgmlDeviceGetIcnLinkErrorCounter);
	HGML_LOAD(hgmlDeviceResetIcnLinkErrorCounters);
	HGML_LOAD(hgmlDeviceSetIcnLinkUtilizationControl);
	HGML_LOAD(hgmlDeviceGetIcnLinkUtilizationControl);
	HGML_LOAD(hgmlDeviceGetIcnLinkUtilizationCounter);
	HGML_LOAD(hgmlDeviceFreezeIcnLinkUtilizationCounter);
	HGML_LOAD(hgmlDeviceResetIcnLinkUtilizationCounter);
	HGML_LOAD(hgmlDeviceGetIcnLinkRemoteDeviceType);
	HGML_LOAD(hgmlEventSetCreate);
	HGML_LOAD(hgmlDeviceRegisterEvents);
	HGML_LOAD(hgmlDeviceGetSupportedEventTypes);
	HGML_LOAD(hgmlEventSetWait_v2);
	HGML_LOAD(hgmlEventSetFree);
	HGML_LOAD(hgmlDeviceModifyDrainState);
	HGML_LOAD(hgmlDeviceQueryDrainState);
	HGML_LOAD(hgmlDeviceRemoveGpu_v2);
	HGML_LOAD(hgmlDeviceDiscoverGpus);
	HGML_LOAD(hgmlDeviceGetFieldValues);
	HGML_LOAD(hgmlDeviceClearFieldValues);
	HGML_LOAD(hgmlDeviceGetVirtualizationMode);
	HGML_LOAD(hgmlDeviceGetHostVgpuMode);
	HGML_LOAD(hgmlDeviceSetVirtualizationMode);
	HGML_LOAD(hgmlGetVgpuDriverCapabilities);
	HGML_LOAD(hgmlDeviceGetVgpuCapabilities);
	HGML_LOAD(hgmlDeviceGetSupportedVgpus);
	HGML_LOAD(hgmlDeviceGetCreatableVgpus);
	HGML_LOAD(hgmlDeviceCreateVgpuInstance);
	HGML_LOAD(hgmlDeviceDestroyVgpuInstance);
	HGML_LOAD(hgmlVgpuTypeGetVgpuProfileId);
	HGML_LOAD(hgmlVgpuTypeGetRemainingCapacity);
	HGML_LOAD(hgmlVgpuInstanceGetPciInfo);
	HGML_LOAD(hgmlVgpuTypeGetClass);
	HGML_LOAD(hgmlVgpuTypeGetName);
	HGML_LOAD(hgmlVgpuTypeGetGpuInstanceProfileId);
	HGML_LOAD(hgmlVgpuTypeGetDeviceID);
	HGML_LOAD(hgmlVgpuTypeGetFramebufferSize);
	HGML_LOAD(hgmlVgpuTypeGetNumDisplayHeads);
	HGML_LOAD(hgmlVgpuTypeGetResolution);
	HGML_LOAD(hgmlVgpuTypeGetLicense);
	HGML_LOAD(hgmlVgpuTypeGetFrameRateLimit);
	HGML_LOAD(hgmlVgpuTypeGetMaxInstances);
	HGML_LOAD(hgmlVgpuTypeGetMaxInstancesPerVm);
	HGML_LOAD(hgmlDeviceGetAliveVgpus);
	HGML_LOAD(hgmlDeviceGetActiveVgpus);
	HGML_LOAD(hgmlVgpuInstanceGetVmID);
	HGML_LOAD(hgmlVgpuInstanceGetUUID);
	HGML_LOAD(hgmlVgpuInstanceGetVmDriverVersion);
	HGML_LOAD(hgmlVgpuInstanceGetFbUsage);
	HGML_LOAD(hgmlVgpuInstanceGetLicenseStatus);
	HGML_LOAD(hgmlVgpuInstanceGetType);
	HGML_LOAD(hgmlVgpuInstanceGetFrameRateLimit);
	HGML_LOAD(hgmlVgpuInstanceGetEccMode);
	HGML_LOAD(hgmlVgpuInstanceGetEncoderCapacity);
	HGML_LOAD(hgmlVgpuInstanceSetEncoderCapacity);
	HGML_LOAD(hgmlVgpuInstanceGetEncoderStats);
	HGML_LOAD(hgmlVgpuInstanceGetEncoderSessions);
	HGML_LOAD(hgmlVgpuInstanceGetFBCStats);
	HGML_LOAD(hgmlVgpuInstanceGetFBCSessions);
	HGML_LOAD(hgmlVgpuInstanceGetGpuInstanceId);
	HGML_LOAD(hgmlVgpuInstanceGetGpuPciId);
	HGML_LOAD(hgmlVgpuTypeGetCapabilities);
	HGML_LOAD(hgmlVgpuInstanceGetMdevUUID);
	HGML_LOAD(hgmlVgpuInstanceGetMetadata);
	HGML_LOAD(hgmlDeviceGetVgpuMetadata);
	HGML_LOAD(hgmlGetVgpuCompatibility);
	HGML_LOAD(hgmlDeviceGetPgpuMetadataString);
	HGML_LOAD(hgmlDeviceGetVgpuSchedulerLog);
	HGML_LOAD(hgmlDeviceGetVgpuSchedulerState);
	HGML_LOAD(hgmlDeviceGetVgpuSchedulerCapabilities);
	HGML_LOAD(hgmlDeviceSetVgpuSchedulerState);
	HGML_LOAD(hgmlGetVgpuVersion);
	HGML_LOAD(hgmlSetVgpuVersion);
	HGML_LOAD(hgmlDeviceGetVgpuUtilization);
	HGML_LOAD(hgmlDeviceGetVgpuProcessUtilization);
	HGML_LOAD(hgmlVgpuInstanceGetAccountingMode);
	HGML_LOAD(hgmlVgpuInstanceGetAccountingPids);
	HGML_LOAD(hgmlVgpuInstanceGetAccountingStats);
	HGML_LOAD(hgmlVgpuInstanceClearAccountingPids);
	HGML_LOAD(hgmlVgpuInstanceGetLicenseInfo_v2);
	HGML_LOAD(hgmlGetExcludedDeviceCount);
	HGML_LOAD(hgmlGetExcludedDeviceInfoByIndex);
	HGML_LOAD(hgmlDeviceSetMigMode);
	HGML_LOAD(hgmlDeviceGetMigMode);
	HGML_LOAD(hgmlDeviceGetGpuInstanceProfileInfo);
	HGML_LOAD(hgmlDeviceGetGpuInstancePossiblePlacements);
	HGML_LOAD(hgmlDeviceGetGpuInstanceProfileInfoV);
	HGML_LOAD(hgmlDeviceGetGpuInstancePossiblePlacements_v2);
	HGML_LOAD(hgmlDeviceGetGpuInstanceRemainingCapacity);
	HGML_LOAD(hgmlDeviceCreateGpuInstance);
	HGML_LOAD(hgmlDeviceCreateGpuInstanceWithPlacement);
	HGML_LOAD(hgmlGpuInstanceDestroy);
	HGML_LOAD(hgmlDeviceGetGpuInstances);
	HGML_LOAD(hgmlDeviceGetGpuInstanceById);
	HGML_LOAD(hgmlGpuInstanceGetInfo);
	HGML_LOAD(hgmlGpuInstanceGetComputeInstanceProfileInfo);
	HGML_LOAD(hgmlGpuInstanceGetComputeInstanceProfileInfoV);
	HGML_LOAD(hgmlGpuInstanceGetComputeInstanceRemainingCapacity);
	HGML_LOAD(hgmlGpuInstanceGetComputeInstancePossiblePlacements);
	HGML_LOAD(hgmlGpuInstanceCreateComputeInstance);
	HGML_LOAD(hgmlGpuInstanceCreateComputeInstanceWithPlacement);
	HGML_LOAD(hgmlComputeInstanceDestroy);
	HGML_LOAD(hgmlGpuInstanceGetComputeInstances);
	HGML_LOAD(hgmlGpuInstanceGetComputeInstanceById);
	HGML_LOAD(hgmlComputeInstanceGetInfo_v2);
	HGML_LOAD(hgmlDeviceIsMigDeviceHandle);
	HGML_LOAD(hgmlDeviceGetGpuInstanceId);
	HGML_LOAD(hgmlDeviceGetComputeInstanceId);
	HGML_LOAD(hgmlDeviceGetMaxMigDeviceCount);
	HGML_LOAD(hgmlDeviceGetMigDeviceHandleByIndex);
	HGML_LOAD(hgmlDeviceGetDeviceHandleFromMigDeviceHandle);
	HGML_LOAD(hgmlGpmMetricsGet);
	HGML_LOAD(hgmlGpmSampleFree);
	HGML_LOAD(hgmlGpmSampleAlloc);
	HGML_LOAD(hgmlGpmSampleGet);
	HGML_LOAD(hgmlGpmMigSampleGet);
	HGML_LOAD(hgmlGpmQueryDeviceSupport);
	HGML_LOAD(hgmlGpmQueryIfStreamingEnabled);
	HGML_LOAD(hgmlGpmSetStreamingEnabled);
	HGML_LOAD(hgmlDeviceSetIcnLinkDeviceLowPowerThreshold);
	HGML_LOAD(hgmlSystemSetIcnLinkBwMode);
	HGML_LOAD(hgmlSystemGetIcnLinkBwMode);
	HGML_LOAD(hgmlDeviceSetPowerManagementLimit_v2);
	HGML_LOAD(hgmlInit);
	HGML_LOAD(hgmlDeviceGetCount);
	HGML_LOAD(hgmlDeviceGetHandleByIndex);
	HGML_LOAD(hgmlDeviceGetHandleByPciBusId);
	HGML_LOAD(hgmlDeviceGetPciInfo);
	HGML_LOAD(hgmlDeviceGetIcnLinkRemotePciInfo);
	HGML_LOAD(hgmlDeviceRemoveGpu);
	HGML_LOAD(hgmlEventSetWait);
	HGML_LOAD(hgmlDeviceGetAttributes);
	HGML_LOAD(hgmlComputeInstanceGetInfo);
	HGML_LOAD(hgmlDeviceGetComputeRunningProcesses);
	HGML_LOAD(hgmlDeviceGetGraphicsRunningProcesses);
	HGML_LOAD(hgmlDeviceGetMPSComputeRunningProcesses);
	HGML_LOAD(hgmlVgpuInstanceGetLicenseInfo);
	HGML_LOAD(hgmlDeviceGetPciInfo_v2);
	HGML_LOAD(hgmlDeviceGetComputeRunningProcesses_v2);
	HGML_LOAD(hgmlDeviceGetGraphicsRunningProcesses_v2);
	HGML_LOAD(hgmlDeviceGetMPSComputeRunningProcesses_v2);
	HGML_LOAD(hgmlGetBlacklistDeviceCount);
	HGML_LOAD(hgmlGetBlacklistDeviceInfoByIndex);
	/* Core symbols must resolve; everything else is optional. */
	if (!p_hgmlInit_v2 || !p_hgmlShutdown || !p_hgmlDeviceGetCount_v2 ||
	    !p_hgmlDeviceGetHandleByIndex_v2 || !p_hgmlErrorString) {
		hgml_reset_syms();
		dlclose(hgml_lib); hgml_lib = NULL; return 0;
	}
	return 1;
}

void hgml_bind_unload(void) {
	if (hgml_lib != NULL) { hgml_reset_syms(); dlclose(hgml_lib); hgml_lib = NULL; }
}

int hgml_bind_loaded(void) { return hgml_lib != NULL; }
const char *hgml_bind_dlerror(void) { return dlerror(); }

hgmlReturn_t w_hgmlInit_v2(void) { return p_hgmlInit_v2 ? p_hgmlInit_v2() : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlInitWithFlags(unsigned int a0) { return p_hgmlInitWithFlags ? p_hgmlInitWithFlags(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlShutdown(void) { return p_hgmlShutdown ? p_hgmlShutdown() : HGML_ERROR_FUNCTION_NOT_FOUND; }
const char* w_hgmlErrorString(hgmlReturn_t a0) { return p_hgmlErrorString ? p_hgmlErrorString(a0) : "unknown error"; }
hgmlReturn_t w_hgmlSystemGetDriverVersion(char * a0, unsigned int a1) { return p_hgmlSystemGetDriverVersion ? p_hgmlSystemGetDriverVersion(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetHGMLVersion(char * a0, unsigned int a1) { return p_hgmlSystemGetHGMLVersion ? p_hgmlSystemGetHGMLVersion(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetHggcDriverVersion(int * a0) { return p_hgmlSystemGetHggcDriverVersion ? p_hgmlSystemGetHggcDriverVersion(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetHggcDriverVersion_v2(int * a0) { return p_hgmlSystemGetHggcDriverVersion_v2 ? p_hgmlSystemGetHggcDriverVersion_v2(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetProcessName(unsigned int a0, char * a1, unsigned int a2) { return p_hgmlSystemGetProcessName ? p_hgmlSystemGetProcessName(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetHicVersion(unsigned int * a0, hgmlHwbcEntry_t * a1) { return p_hgmlSystemGetHicVersion ? p_hgmlSystemGetHicVersion(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetTopologyGpuSet(unsigned int a0, unsigned int * a1, hgmlDevice_t * a2) { return p_hgmlSystemGetTopologyGpuSet ? p_hgmlSystemGetTopologyGpuSet(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetCount(unsigned int * a0) { return p_hgmlUnitGetCount ? p_hgmlUnitGetCount(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetHandleByIndex(unsigned int a0, hgmlUnit_t * a1) { return p_hgmlUnitGetHandleByIndex ? p_hgmlUnitGetHandleByIndex(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetUnitInfo(hgmlUnit_t a0, hgmlUnitInfo_t * a1) { return p_hgmlUnitGetUnitInfo ? p_hgmlUnitGetUnitInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetLedState(hgmlUnit_t a0, hgmlLedState_t * a1) { return p_hgmlUnitGetLedState ? p_hgmlUnitGetLedState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetPsuInfo(hgmlUnit_t a0, hgmlPSUInfo_t * a1) { return p_hgmlUnitGetPsuInfo ? p_hgmlUnitGetPsuInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetTemperature(hgmlUnit_t a0, unsigned int a1, unsigned int * a2) { return p_hgmlUnitGetTemperature ? p_hgmlUnitGetTemperature(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetFanSpeedInfo(hgmlUnit_t a0, hgmlUnitFanSpeeds_t * a1) { return p_hgmlUnitGetFanSpeedInfo ? p_hgmlUnitGetFanSpeedInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitGetDevices(hgmlUnit_t a0, unsigned int * a1, hgmlDevice_t * a2) { return p_hgmlUnitGetDevices ? p_hgmlUnitGetDevices(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCount_v2(unsigned int * a0) { return p_hgmlDeviceGetCount_v2 ? p_hgmlDeviceGetCount_v2(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAttributes_v2(hgmlDevice_t a0, hgmlDeviceAttributes_t * a1) { return p_hgmlDeviceGetAttributes_v2 ? p_hgmlDeviceGetAttributes_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHandleByIndex_v2(unsigned int a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetHandleByIndex_v2 ? p_hgmlDeviceGetHandleByIndex_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHandleBySerial(const char * a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetHandleBySerial ? p_hgmlDeviceGetHandleBySerial(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHandleByUUID(const char * a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetHandleByUUID ? p_hgmlDeviceGetHandleByUUID(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHandleByPciBusId_v2(const char * a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetHandleByPciBusId_v2 ? p_hgmlDeviceGetHandleByPciBusId_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetName(hgmlDevice_t a0, char * a1, unsigned int a2) { return p_hgmlDeviceGetName ? p_hgmlDeviceGetName(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetBrand(hgmlDevice_t a0, hgmlBrandType_t * a1) { return p_hgmlDeviceGetBrand ? p_hgmlDeviceGetBrand(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIndex(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetIndex ? p_hgmlDeviceGetIndex(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSerial(hgmlDevice_t a0, char * a1, unsigned int a2) { return p_hgmlDeviceGetSerial ? p_hgmlDeviceGetSerial(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetModuleId(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetModuleId ? p_hgmlDeviceGetModuleId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetC2cModeInfoV(hgmlDevice_t a0, hgmlC2cModeInfo_v1_t * a1) { return p_hgmlDeviceGetC2cModeInfoV ? p_hgmlDeviceGetC2cModeInfoV(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemoryAffinity(hgmlDevice_t a0, unsigned int a1, unsigned long * a2, hgmlAffinityScope_t a3) { return p_hgmlDeviceGetMemoryAffinity ? p_hgmlDeviceGetMemoryAffinity(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCpuAffinityWithinScope(hgmlDevice_t a0, unsigned int a1, unsigned long * a2, hgmlAffinityScope_t a3) { return p_hgmlDeviceGetCpuAffinityWithinScope ? p_hgmlDeviceGetCpuAffinityWithinScope(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCpuAffinity(hgmlDevice_t a0, unsigned int a1, unsigned long * a2) { return p_hgmlDeviceGetCpuAffinity ? p_hgmlDeviceGetCpuAffinity(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetCpuAffinity(hgmlDevice_t a0) { return p_hgmlDeviceSetCpuAffinity ? p_hgmlDeviceSetCpuAffinity(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceClearCpuAffinity(hgmlDevice_t a0) { return p_hgmlDeviceClearCpuAffinity ? p_hgmlDeviceClearCpuAffinity(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTopologyCommonAncestor(hgmlDevice_t a0, hgmlDevice_t a1, hgmlGpuTopologyLevel_t * a2) { return p_hgmlDeviceGetTopologyCommonAncestor ? p_hgmlDeviceGetTopologyCommonAncestor(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTopologyNearestGpus(hgmlDevice_t a0, hgmlGpuTopologyLevel_t a1, unsigned int * a2, hgmlDevice_t * a3) { return p_hgmlDeviceGetTopologyNearestGpus ? p_hgmlDeviceGetTopologyNearestGpus(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetP2PStatus(hgmlDevice_t a0, hgmlDevice_t a1, hgmlGpuP2PCapsIndex_t a2, hgmlGpuP2PStatus_t * a3) { return p_hgmlDeviceGetP2PStatus ? p_hgmlDeviceGetP2PStatus(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetUUID(hgmlDevice_t a0, char * a1, unsigned int a2) { return p_hgmlDeviceGetUUID ? p_hgmlDeviceGetUUID(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMinorNumber(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetMinorNumber ? p_hgmlDeviceGetMinorNumber(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetBoardPartNumber(hgmlDevice_t a0, char* a1, unsigned int a2) { return p_hgmlDeviceGetBoardPartNumber ? p_hgmlDeviceGetBoardPartNumber(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetInforomVersion(hgmlDevice_t a0, hgmlInforomObject_t a1, char * a2, unsigned int a3) { return p_hgmlDeviceGetInforomVersion ? p_hgmlDeviceGetInforomVersion(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetInforomImageVersion(hgmlDevice_t a0, char * a1, unsigned int a2) { return p_hgmlDeviceGetInforomImageVersion ? p_hgmlDeviceGetInforomImageVersion(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetInforomConfigurationChecksum(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetInforomConfigurationChecksum ? p_hgmlDeviceGetInforomConfigurationChecksum(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceValidateInforom(hgmlDevice_t a0) { return p_hgmlDeviceValidateInforom ? p_hgmlDeviceValidateInforom(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetLastBBXFlushTime(hgmlDevice_t a0, unsigned long long * a1, unsigned long * a2) { return p_hgmlDeviceGetLastBBXFlushTime ? p_hgmlDeviceGetLastBBXFlushTime(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDisplayMode(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetDisplayMode ? p_hgmlDeviceGetDisplayMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDisplayActive(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetDisplayActive ? p_hgmlDeviceGetDisplayActive(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPersistenceMode(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetPersistenceMode ? p_hgmlDeviceGetPersistenceMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPciInfo_v3(hgmlDevice_t a0, hgmlPciInfo_t * a1) { return p_hgmlDeviceGetPciInfo_v3 ? p_hgmlDeviceGetPciInfo_v3(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMaxPcieLinkGeneration(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetMaxPcieLinkGeneration ? p_hgmlDeviceGetMaxPcieLinkGeneration(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuMaxPcieLinkGeneration(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetGpuMaxPcieLinkGeneration ? p_hgmlDeviceGetGpuMaxPcieLinkGeneration(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMaxPcieLinkWidth(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetMaxPcieLinkWidth ? p_hgmlDeviceGetMaxPcieLinkWidth(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCurrPcieLinkGeneration(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetCurrPcieLinkGeneration ? p_hgmlDeviceGetCurrPcieLinkGeneration(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCurrPcieLinkWidth(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetCurrPcieLinkWidth ? p_hgmlDeviceGetCurrPcieLinkWidth(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPcieThroughput(hgmlDevice_t a0, hgmlPcieUtilCounter_t a1, unsigned int * a2) { return p_hgmlDeviceGetPcieThroughput ? p_hgmlDeviceGetPcieThroughput(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPcieReplayCounter(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetPcieReplayCounter ? p_hgmlDeviceGetPcieReplayCounter(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetClockInfo(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2) { return p_hgmlDeviceGetClockInfo ? p_hgmlDeviceGetClockInfo(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMaxClockInfo(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2) { return p_hgmlDeviceGetMaxClockInfo ? p_hgmlDeviceGetMaxClockInfo(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpcClkVfOffset(hgmlDevice_t a0, int * a1) { return p_hgmlDeviceGetGpcClkVfOffset ? p_hgmlDeviceGetGpcClkVfOffset(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetApplicationsClock(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2) { return p_hgmlDeviceGetApplicationsClock ? p_hgmlDeviceGetApplicationsClock(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDefaultApplicationsClock(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2) { return p_hgmlDeviceGetDefaultApplicationsClock ? p_hgmlDeviceGetDefaultApplicationsClock(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetClock(hgmlDevice_t a0, hgmlClockType_t a1, hgmlClockId_t a2, unsigned int * a3) { return p_hgmlDeviceGetClock ? p_hgmlDeviceGetClock(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMaxCustomerBoostClock(hgmlDevice_t a0, hgmlClockType_t a1, unsigned int * a2) { return p_hgmlDeviceGetMaxCustomerBoostClock ? p_hgmlDeviceGetMaxCustomerBoostClock(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedMemoryClocks(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetSupportedMemoryClocks ? p_hgmlDeviceGetSupportedMemoryClocks(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedGraphicsClocks(hgmlDevice_t a0, unsigned int a1, unsigned int * a2, unsigned int * a3) { return p_hgmlDeviceGetSupportedGraphicsClocks ? p_hgmlDeviceGetSupportedGraphicsClocks(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAutoBoostedClocksEnabled(hgmlDevice_t a0, hgmlEnableState_t * a1, hgmlEnableState_t * a2) { return p_hgmlDeviceGetAutoBoostedClocksEnabled ? p_hgmlDeviceGetAutoBoostedClocksEnabled(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetFanSpeed(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetFanSpeed ? p_hgmlDeviceGetFanSpeed(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetFanSpeed_v2(hgmlDevice_t a0, unsigned int a1, unsigned int * a2) { return p_hgmlDeviceGetFanSpeed_v2 ? p_hgmlDeviceGetFanSpeed_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTargetFanSpeed(hgmlDevice_t a0, unsigned int a1, unsigned int * a2) { return p_hgmlDeviceGetTargetFanSpeed ? p_hgmlDeviceGetTargetFanSpeed(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMinMaxFanSpeed(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetMinMaxFanSpeed ? p_hgmlDeviceGetMinMaxFanSpeed(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetFanControlPolicy_v2(hgmlDevice_t a0, unsigned int a1, hgmlFanControlPolicy_t * a2) { return p_hgmlDeviceGetFanControlPolicy_v2 ? p_hgmlDeviceGetFanControlPolicy_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetNumFans(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetNumFans ? p_hgmlDeviceGetNumFans(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTemperature(hgmlDevice_t a0, hgmlTemperatureSensors_t a1, unsigned int * a2) { return p_hgmlDeviceGetTemperature ? p_hgmlDeviceGetTemperature(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTemperatureThreshold(hgmlDevice_t a0, hgmlTemperatureThresholds_t a1, unsigned int * a2) { return p_hgmlDeviceGetTemperatureThreshold ? p_hgmlDeviceGetTemperatureThreshold(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetThermalSettings(hgmlDevice_t a0, unsigned int a1, hgmlGpuThermalSettings_t * a2) { return p_hgmlDeviceGetThermalSettings ? p_hgmlDeviceGetThermalSettings(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPerformanceState(hgmlDevice_t a0, hgmlPstates_t * a1) { return p_hgmlDeviceGetPerformanceState ? p_hgmlDeviceGetPerformanceState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCurrentClocksEventReasons(hgmlDevice_t a0, unsigned long long * a1) { return p_hgmlDeviceGetCurrentClocksEventReasons ? p_hgmlDeviceGetCurrentClocksEventReasons(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCurrentClocksThrottleReasons(hgmlDevice_t a0, unsigned long long * a1) { return p_hgmlDeviceGetCurrentClocksThrottleReasons ? p_hgmlDeviceGetCurrentClocksThrottleReasons(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedClocksEventReasons(hgmlDevice_t a0, unsigned long long * a1) { return p_hgmlDeviceGetSupportedClocksEventReasons ? p_hgmlDeviceGetSupportedClocksEventReasons(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedClocksThrottleReasons(hgmlDevice_t a0, unsigned long long * a1) { return p_hgmlDeviceGetSupportedClocksThrottleReasons ? p_hgmlDeviceGetSupportedClocksThrottleReasons(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerState(hgmlDevice_t a0, hgmlPstates_t * a1) { return p_hgmlDeviceGetPowerState ? p_hgmlDeviceGetPowerState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDynamicPstatesInfo(hgmlDevice_t a0, hgmlGpuDynamicPstatesInfo_t * a1) { return p_hgmlDeviceGetDynamicPstatesInfo ? p_hgmlDeviceGetDynamicPstatesInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemClkVfOffset(hgmlDevice_t a0, int * a1) { return p_hgmlDeviceGetMemClkVfOffset ? p_hgmlDeviceGetMemClkVfOffset(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMinMaxClockOfPState(hgmlDevice_t a0, hgmlClockType_t a1, hgmlPstates_t a2, unsigned int * a3, unsigned int * a4) { return p_hgmlDeviceGetMinMaxClockOfPState ? p_hgmlDeviceGetMinMaxClockOfPState(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedPerformanceStates(hgmlDevice_t a0, hgmlPstates_t * a1, unsigned int a2) { return p_hgmlDeviceGetSupportedPerformanceStates ? p_hgmlDeviceGetSupportedPerformanceStates(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpcClkMinMaxVfOffset(hgmlDevice_t a0, int * a1, int * a2) { return p_hgmlDeviceGetGpcClkMinMaxVfOffset ? p_hgmlDeviceGetGpcClkMinMaxVfOffset(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemClkMinMaxVfOffset(hgmlDevice_t a0, int * a1, int * a2) { return p_hgmlDeviceGetMemClkMinMaxVfOffset ? p_hgmlDeviceGetMemClkMinMaxVfOffset(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerManagementMode(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetPowerManagementMode ? p_hgmlDeviceGetPowerManagementMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerManagementLimit(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetPowerManagementLimit ? p_hgmlDeviceGetPowerManagementLimit(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerManagementLimitConstraints(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetPowerManagementLimitConstraints ? p_hgmlDeviceGetPowerManagementLimitConstraints(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerManagementDefaultLimit(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetPowerManagementDefaultLimit ? p_hgmlDeviceGetPowerManagementDefaultLimit(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerUsage(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetPowerUsage ? p_hgmlDeviceGetPowerUsage(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTotalEnergyConsumption(hgmlDevice_t a0, unsigned long long * a1) { return p_hgmlDeviceGetTotalEnergyConsumption ? p_hgmlDeviceGetTotalEnergyConsumption(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetEnforcedPowerLimit(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetEnforcedPowerLimit ? p_hgmlDeviceGetEnforcedPowerLimit(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuOperationMode(hgmlDevice_t a0, hgmlGpuOperationMode_t * a1, hgmlGpuOperationMode_t * a2) { return p_hgmlDeviceGetGpuOperationMode ? p_hgmlDeviceGetGpuOperationMode(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemoryInfo(hgmlDevice_t a0, hgmlMemory_t * a1) { return p_hgmlDeviceGetMemoryInfo ? p_hgmlDeviceGetMemoryInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemoryInfo_v2(hgmlDevice_t a0, hgmlMemory_v2_t * a1) { return p_hgmlDeviceGetMemoryInfo_v2 ? p_hgmlDeviceGetMemoryInfo_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetComputeMode(hgmlDevice_t a0, hgmlComputeMode_t * a1) { return p_hgmlDeviceGetComputeMode ? p_hgmlDeviceGetComputeMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHggcComputeCapability(hgmlDevice_t a0, int * a1, int * a2) { return p_hgmlDeviceGetHggcComputeCapability ? p_hgmlDeviceGetHggcComputeCapability(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetEccMode(hgmlDevice_t a0, hgmlEnableState_t * a1, hgmlEnableState_t * a2) { return p_hgmlDeviceGetEccMode ? p_hgmlDeviceGetEccMode(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDefaultEccMode(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetDefaultEccMode ? p_hgmlDeviceGetDefaultEccMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetBoardId(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetBoardId ? p_hgmlDeviceGetBoardId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMultiGpuBoard(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetMultiGpuBoard ? p_hgmlDeviceGetMultiGpuBoard(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetTotalEccErrors(hgmlDevice_t a0, hgmlMemoryErrorType_t a1, hgmlEccCounterType_t a2, unsigned long long * a3) { return p_hgmlDeviceGetTotalEccErrors ? p_hgmlDeviceGetTotalEccErrors(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDetailedEccErrors(hgmlDevice_t a0, hgmlMemoryErrorType_t a1, hgmlEccCounterType_t a2, hgmlEccErrorCounts_t * a3) { return p_hgmlDeviceGetDetailedEccErrors ? p_hgmlDeviceGetDetailedEccErrors(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemoryErrorCounter(hgmlDevice_t a0, hgmlMemoryErrorType_t a1, hgmlEccCounterType_t a2, hgmlMemoryLocation_t a3, unsigned long long * a4) { return p_hgmlDeviceGetMemoryErrorCounter ? p_hgmlDeviceGetMemoryErrorCounter(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetUtilizationRates(hgmlDevice_t a0, hgmlUtilization_t * a1) { return p_hgmlDeviceGetUtilizationRates ? p_hgmlDeviceGetUtilizationRates(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetEncoderUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetEncoderUtilization ? p_hgmlDeviceGetEncoderUtilization(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetEncoderCapacity(hgmlDevice_t a0, hgmlEncoderType_t a1, unsigned int * a2) { return p_hgmlDeviceGetEncoderCapacity ? p_hgmlDeviceGetEncoderCapacity(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetEncoderStats(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2, unsigned int * a3) { return p_hgmlDeviceGetEncoderStats ? p_hgmlDeviceGetEncoderStats(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetEncoderSessions(hgmlDevice_t a0, unsigned int * a1, hgmlEncoderSessionInfo_t * a2) { return p_hgmlDeviceGetEncoderSessions ? p_hgmlDeviceGetEncoderSessions(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDecoderUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetDecoderUtilization ? p_hgmlDeviceGetDecoderUtilization(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetJpgUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetJpgUtilization ? p_hgmlDeviceGetJpgUtilization(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetOfaUtilization(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetOfaUtilization ? p_hgmlDeviceGetOfaUtilization(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetFBCStats(hgmlDevice_t a0, hgmlFBCStats_t * a1) { return p_hgmlDeviceGetFBCStats ? p_hgmlDeviceGetFBCStats(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetFBCSessions(hgmlDevice_t a0, unsigned int * a1, hgmlFBCSessionInfo_t * a2) { return p_hgmlDeviceGetFBCSessions ? p_hgmlDeviceGetFBCSessions(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDriverModel(hgmlDevice_t a0, hgmlDriverModel_t * a1, hgmlDriverModel_t * a2) { return p_hgmlDeviceGetDriverModel ? p_hgmlDeviceGetDriverModel(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVbiosVersion(hgmlDevice_t a0, char * a1, unsigned int a2) { return p_hgmlDeviceGetVbiosVersion ? p_hgmlDeviceGetVbiosVersion(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetBridgeChipInfo(hgmlDevice_t a0, hgmlBridgeChipHierarchy_t * a1) { return p_hgmlDeviceGetBridgeChipInfo ? p_hgmlDeviceGetBridgeChipInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetComputeRunningProcesses_v3(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_t * a2) { return p_hgmlDeviceGetComputeRunningProcesses_v3 ? p_hgmlDeviceGetComputeRunningProcesses_v3(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGraphicsRunningProcesses_v3(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_t * a2) { return p_hgmlDeviceGetGraphicsRunningProcesses_v3 ? p_hgmlDeviceGetGraphicsRunningProcesses_v3(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMPSComputeRunningProcesses_v3(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_t * a2) { return p_hgmlDeviceGetMPSComputeRunningProcesses_v3 ? p_hgmlDeviceGetMPSComputeRunningProcesses_v3(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetRunningProcessDetailList(hgmlDevice_t a0, hgmlProcessDetailList_t * a1) { return p_hgmlDeviceGetRunningProcessDetailList ? p_hgmlDeviceGetRunningProcessDetailList(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceOnSameBoard(hgmlDevice_t a0, hgmlDevice_t a1, int * a2) { return p_hgmlDeviceOnSameBoard ? p_hgmlDeviceOnSameBoard(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAPIRestriction(hgmlDevice_t a0, hgmlRestrictedAPI_t a1, hgmlEnableState_t * a2) { return p_hgmlDeviceGetAPIRestriction ? p_hgmlDeviceGetAPIRestriction(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSamples(hgmlDevice_t a0, hgmlSamplingType_t a1, unsigned long long a2, hgmlValueType_t * a3, unsigned int * a4, hgmlSample_t * a5) { return p_hgmlDeviceGetSamples ? p_hgmlDeviceGetSamples(a0, a1, a2, a3, a4, a5) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetBAR1MemoryInfo(hgmlDevice_t a0, hgmlBAR1Memory_t * a1) { return p_hgmlDeviceGetBAR1MemoryInfo ? p_hgmlDeviceGetBAR1MemoryInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetViolationStatus(hgmlDevice_t a0, hgmlPerfPolicyType_t a1, hgmlViolationTime_t * a2) { return p_hgmlDeviceGetViolationStatus ? p_hgmlDeviceGetViolationStatus(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIrqNum(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetIrqNum ? p_hgmlDeviceGetIrqNum(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetNumGpuCores(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetNumGpuCores ? p_hgmlDeviceGetNumGpuCores(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPowerSource(hgmlDevice_t a0, hgmlPowerSource_t * a1) { return p_hgmlDeviceGetPowerSource ? p_hgmlDeviceGetPowerSource(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMemoryBusWidth(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetMemoryBusWidth ? p_hgmlDeviceGetMemoryBusWidth(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPcieLinkMaxSpeed(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetPcieLinkMaxSpeed ? p_hgmlDeviceGetPcieLinkMaxSpeed(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPcieSpeed(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetPcieSpeed ? p_hgmlDeviceGetPcieSpeed(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAdaptiveClockInfoStatus(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetAdaptiveClockInfoStatus ? p_hgmlDeviceGetAdaptiveClockInfoStatus(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetBusType(hgmlDevice_t a0, hgmlBusType_t * a1) { return p_hgmlDeviceGetBusType ? p_hgmlDeviceGetBusType(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuFabricInfo(hgmlDevice_t a0, hgmlGpuFabricInfo_t * a1) { return p_hgmlDeviceGetGpuFabricInfo ? p_hgmlDeviceGetGpuFabricInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetConfComputeCapabilities(hgmlConfComputeSystemCaps_t * a0) { return p_hgmlSystemGetConfComputeCapabilities ? p_hgmlSystemGetConfComputeCapabilities(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetConfComputeState(hgmlConfComputeSystemState_t * a0) { return p_hgmlSystemGetConfComputeState ? p_hgmlSystemGetConfComputeState(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetConfComputeMemSizeInfo(hgmlDevice_t a0, hgmlConfComputeMemSizeInfo_t * a1) { return p_hgmlDeviceGetConfComputeMemSizeInfo ? p_hgmlDeviceGetConfComputeMemSizeInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetConfComputeGpusReadyState(unsigned int * a0) { return p_hgmlSystemGetConfComputeGpusReadyState ? p_hgmlSystemGetConfComputeGpusReadyState(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetConfComputeProtectedMemoryUsage(hgmlDevice_t a0, hgmlMemory_t * a1) { return p_hgmlDeviceGetConfComputeProtectedMemoryUsage ? p_hgmlDeviceGetConfComputeProtectedMemoryUsage(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetConfComputeGpuCertificate(hgmlDevice_t a0, hgmlConfComputeGpuCertificate_t * a1) { return p_hgmlDeviceGetConfComputeGpuCertificate ? p_hgmlDeviceGetConfComputeGpuCertificate(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetConfComputeGpuAttestationReport(hgmlDevice_t a0, hgmlConfComputeGpuAttestationReport_t * a1) { return p_hgmlDeviceGetConfComputeGpuAttestationReport ? p_hgmlDeviceGetConfComputeGpuAttestationReport(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAccountingMode(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetAccountingMode ? p_hgmlDeviceGetAccountingMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAccountingStats(hgmlDevice_t a0, unsigned int a1, hgmlAccountingStats_t * a2) { return p_hgmlDeviceGetAccountingStats ? p_hgmlDeviceGetAccountingStats(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAccountingPids(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetAccountingPids ? p_hgmlDeviceGetAccountingPids(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAccountingBufferSize(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetAccountingBufferSize ? p_hgmlDeviceGetAccountingBufferSize(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetRetiredPages(hgmlDevice_t a0, hgmlPageRetirementCause_t a1, unsigned int * a2, unsigned long long * a3) { return p_hgmlDeviceGetRetiredPages ? p_hgmlDeviceGetRetiredPages(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetRetiredPages_v2(hgmlDevice_t a0, hgmlPageRetirementCause_t a1, unsigned int * a2, unsigned long long * a3, unsigned long long * a4) { return p_hgmlDeviceGetRetiredPages_v2 ? p_hgmlDeviceGetRetiredPages_v2(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetRetiredPagesPendingStatus(hgmlDevice_t a0, hgmlEnableState_t * a1) { return p_hgmlDeviceGetRetiredPagesPendingStatus ? p_hgmlDeviceGetRetiredPagesPendingStatus(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetRemappedRows(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2, unsigned int * a3, unsigned int * a4) { return p_hgmlDeviceGetRemappedRows ? p_hgmlDeviceGetRemappedRows(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetRowRemapperHistogram(hgmlDevice_t a0, hgmlRowRemapperHistogramValues_t * a1) { return p_hgmlDeviceGetRowRemapperHistogram ? p_hgmlDeviceGetRowRemapperHistogram(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetArchitecture(hgmlDevice_t a0, hgmlDeviceArchitecture_t * a1) { return p_hgmlDeviceGetArchitecture ? p_hgmlDeviceGetArchitecture(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetClkMonStatus(hgmlDevice_t a0, hgmlClkMonStatus_t * a1) { return p_hgmlDeviceGetClkMonStatus ? p_hgmlDeviceGetClkMonStatus(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetProcessUtilization(hgmlDevice_t a0, hgmlProcessUtilizationSample_t * a1, unsigned int * a2, unsigned long long a3) { return p_hgmlDeviceGetProcessUtilization ? p_hgmlDeviceGetProcessUtilization(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlUnitSetLedState(hgmlUnit_t a0, hgmlLedColor_t a1) { return p_hgmlUnitSetLedState ? p_hgmlUnitSetLedState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetPersistenceMode(hgmlDevice_t a0, hgmlEnableState_t a1) { return p_hgmlDeviceSetPersistenceMode ? p_hgmlDeviceSetPersistenceMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetComputeMode(hgmlDevice_t a0, hgmlComputeMode_t a1) { return p_hgmlDeviceSetComputeMode ? p_hgmlDeviceSetComputeMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetEccMode(hgmlDevice_t a0, hgmlEnableState_t a1) { return p_hgmlDeviceSetEccMode ? p_hgmlDeviceSetEccMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceClearEccErrorCounts(hgmlDevice_t a0, hgmlEccCounterType_t a1) { return p_hgmlDeviceClearEccErrorCounts ? p_hgmlDeviceClearEccErrorCounts(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetDriverModel(hgmlDevice_t a0, hgmlDriverModel_t a1, unsigned int a2) { return p_hgmlDeviceSetDriverModel ? p_hgmlDeviceSetDriverModel(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetGpuLockedClocks(hgmlDevice_t a0, unsigned int a1, unsigned int a2) { return p_hgmlDeviceSetGpuLockedClocks ? p_hgmlDeviceSetGpuLockedClocks(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceResetGpuLockedClocks(hgmlDevice_t a0) { return p_hgmlDeviceResetGpuLockedClocks ? p_hgmlDeviceResetGpuLockedClocks(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetMemoryLockedClocks(hgmlDevice_t a0, unsigned int a1, unsigned int a2) { return p_hgmlDeviceSetMemoryLockedClocks ? p_hgmlDeviceSetMemoryLockedClocks(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceResetMemoryLockedClocks(hgmlDevice_t a0) { return p_hgmlDeviceResetMemoryLockedClocks ? p_hgmlDeviceResetMemoryLockedClocks(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetApplicationsClocks(hgmlDevice_t a0, unsigned int a1, unsigned int a2) { return p_hgmlDeviceSetApplicationsClocks ? p_hgmlDeviceSetApplicationsClocks(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceResetApplicationsClocks(hgmlDevice_t a0) { return p_hgmlDeviceResetApplicationsClocks ? p_hgmlDeviceResetApplicationsClocks(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetAutoBoostedClocksEnabled(hgmlDevice_t a0, hgmlEnableState_t a1) { return p_hgmlDeviceSetAutoBoostedClocksEnabled ? p_hgmlDeviceSetAutoBoostedClocksEnabled(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetDefaultAutoBoostedClocksEnabled(hgmlDevice_t a0, hgmlEnableState_t a1, unsigned int a2) { return p_hgmlDeviceSetDefaultAutoBoostedClocksEnabled ? p_hgmlDeviceSetDefaultAutoBoostedClocksEnabled(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetDefaultFanSpeed_v2(hgmlDevice_t a0, unsigned int a1) { return p_hgmlDeviceSetDefaultFanSpeed_v2 ? p_hgmlDeviceSetDefaultFanSpeed_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetFanControlPolicy(hgmlDevice_t a0, unsigned int a1, hgmlFanControlPolicy_t a2) { return p_hgmlDeviceSetFanControlPolicy ? p_hgmlDeviceSetFanControlPolicy(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetTemperatureThreshold(hgmlDevice_t a0, hgmlTemperatureThresholds_t a1, int * a2) { return p_hgmlDeviceSetTemperatureThreshold ? p_hgmlDeviceSetTemperatureThreshold(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetPowerManagementLimit(hgmlDevice_t a0, unsigned int a1) { return p_hgmlDeviceSetPowerManagementLimit ? p_hgmlDeviceSetPowerManagementLimit(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetGpuOperationMode(hgmlDevice_t a0, hgmlGpuOperationMode_t a1) { return p_hgmlDeviceSetGpuOperationMode ? p_hgmlDeviceSetGpuOperationMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetAPIRestriction(hgmlDevice_t a0, hgmlRestrictedAPI_t a1, hgmlEnableState_t a2) { return p_hgmlDeviceSetAPIRestriction ? p_hgmlDeviceSetAPIRestriction(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetFanSpeed_v2(hgmlDevice_t a0, unsigned int a1, unsigned int a2) { return p_hgmlDeviceSetFanSpeed_v2 ? p_hgmlDeviceSetFanSpeed_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetGpcClkVfOffset(hgmlDevice_t a0, int a1) { return p_hgmlDeviceSetGpcClkVfOffset ? p_hgmlDeviceSetGpcClkVfOffset(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetMemClkVfOffset(hgmlDevice_t a0, int a1) { return p_hgmlDeviceSetMemClkVfOffset ? p_hgmlDeviceSetMemClkVfOffset(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetConfComputeUnprotectedMemSize(hgmlDevice_t a0, unsigned long long a1) { return p_hgmlDeviceSetConfComputeUnprotectedMemSize ? p_hgmlDeviceSetConfComputeUnprotectedMemSize(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemSetConfComputeGpusReadyState(unsigned int a0) { return p_hgmlSystemSetConfComputeGpusReadyState ? p_hgmlSystemSetConfComputeGpusReadyState(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetAccountingMode(hgmlDevice_t a0, hgmlEnableState_t a1) { return p_hgmlDeviceSetAccountingMode ? p_hgmlDeviceSetAccountingMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceClearAccountingPids(hgmlDevice_t a0) { return p_hgmlDeviceClearAccountingPids ? p_hgmlDeviceClearAccountingPids(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkState(hgmlDevice_t a0, unsigned int a1, hgmlEnableState_t * a2) { return p_hgmlDeviceGetIcnLinkState ? p_hgmlDeviceGetIcnLinkState(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkVersion(hgmlDevice_t a0, unsigned int a1, unsigned int * a2) { return p_hgmlDeviceGetIcnLinkVersion ? p_hgmlDeviceGetIcnLinkVersion(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkCapability(hgmlDevice_t a0, unsigned int a1, hgmlIcnLinkCapability_t a2, unsigned int * a3) { return p_hgmlDeviceGetIcnLinkCapability ? p_hgmlDeviceGetIcnLinkCapability(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkRemotePciInfo_v2(hgmlDevice_t a0, unsigned int a1, hgmlPciInfo_t * a2) { return p_hgmlDeviceGetIcnLinkRemotePciInfo_v2 ? p_hgmlDeviceGetIcnLinkRemotePciInfo_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkErrorCounter(hgmlDevice_t a0, unsigned int a1, hgmlIcnLinkErrorCounter_t a2, unsigned long long * a3) { return p_hgmlDeviceGetIcnLinkErrorCounter ? p_hgmlDeviceGetIcnLinkErrorCounter(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceResetIcnLinkErrorCounters(hgmlDevice_t a0, unsigned int a1) { return p_hgmlDeviceResetIcnLinkErrorCounters ? p_hgmlDeviceResetIcnLinkErrorCounters(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetIcnLinkUtilizationControl(hgmlDevice_t a0, unsigned int a1, unsigned int a2, hgmlIcnLinkUtilizationControl_t * a3, unsigned int a4) { return p_hgmlDeviceSetIcnLinkUtilizationControl ? p_hgmlDeviceSetIcnLinkUtilizationControl(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkUtilizationControl(hgmlDevice_t a0, unsigned int a1, unsigned int a2, hgmlIcnLinkUtilizationControl_t * a3) { return p_hgmlDeviceGetIcnLinkUtilizationControl ? p_hgmlDeviceGetIcnLinkUtilizationControl(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkUtilizationCounter(hgmlDevice_t a0, unsigned int a1, unsigned int a2, unsigned long long * a3, unsigned long long * a4) { return p_hgmlDeviceGetIcnLinkUtilizationCounter ? p_hgmlDeviceGetIcnLinkUtilizationCounter(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceFreezeIcnLinkUtilizationCounter(hgmlDevice_t a0, unsigned int a1, unsigned int a2, hgmlEnableState_t a3) { return p_hgmlDeviceFreezeIcnLinkUtilizationCounter ? p_hgmlDeviceFreezeIcnLinkUtilizationCounter(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceResetIcnLinkUtilizationCounter(hgmlDevice_t a0, unsigned int a1, unsigned int a2) { return p_hgmlDeviceResetIcnLinkUtilizationCounter ? p_hgmlDeviceResetIcnLinkUtilizationCounter(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkRemoteDeviceType(hgmlDevice_t a0, unsigned int a1, hgmlIntIcnLinkDeviceType_t * a2) { return p_hgmlDeviceGetIcnLinkRemoteDeviceType ? p_hgmlDeviceGetIcnLinkRemoteDeviceType(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlEventSetCreate(hgmlEventSet_t * a0) { return p_hgmlEventSetCreate ? p_hgmlEventSetCreate(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceRegisterEvents(hgmlDevice_t a0, unsigned long long a1, hgmlEventSet_t a2) { return p_hgmlDeviceRegisterEvents ? p_hgmlDeviceRegisterEvents(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedEventTypes(hgmlDevice_t a0, unsigned long long * a1) { return p_hgmlDeviceGetSupportedEventTypes ? p_hgmlDeviceGetSupportedEventTypes(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlEventSetWait_v2(hgmlEventSet_t a0, hgmlEventData_t * a1, unsigned int a2) { return p_hgmlEventSetWait_v2 ? p_hgmlEventSetWait_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlEventSetFree(hgmlEventSet_t a0) { return p_hgmlEventSetFree ? p_hgmlEventSetFree(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceModifyDrainState(hgmlPciInfo_t * a0, hgmlEnableState_t a1) { return p_hgmlDeviceModifyDrainState ? p_hgmlDeviceModifyDrainState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceQueryDrainState(hgmlPciInfo_t * a0, hgmlEnableState_t * a1) { return p_hgmlDeviceQueryDrainState ? p_hgmlDeviceQueryDrainState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceRemoveGpu_v2(hgmlPciInfo_t * a0, hgmlDetachGpuState_t a1, hgmlPcieLinkState_t a2) { return p_hgmlDeviceRemoveGpu_v2 ? p_hgmlDeviceRemoveGpu_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceDiscoverGpus(hgmlPciInfo_t * a0) { return p_hgmlDeviceDiscoverGpus ? p_hgmlDeviceDiscoverGpus(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetFieldValues(hgmlDevice_t a0, int a1, hgmlFieldValue_t * a2) { return p_hgmlDeviceGetFieldValues ? p_hgmlDeviceGetFieldValues(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceClearFieldValues(hgmlDevice_t a0, int a1, hgmlFieldValue_t * a2) { return p_hgmlDeviceClearFieldValues ? p_hgmlDeviceClearFieldValues(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVirtualizationMode(hgmlDevice_t a0, hgmlGpuVirtualizationMode_t * a1) { return p_hgmlDeviceGetVirtualizationMode ? p_hgmlDeviceGetVirtualizationMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHostVgpuMode(hgmlDevice_t a0, hgmlHostVgpuMode_t * a1) { return p_hgmlDeviceGetHostVgpuMode ? p_hgmlDeviceGetHostVgpuMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetVirtualizationMode(hgmlDevice_t a0, hgmlGpuVirtualizationMode_t a1) { return p_hgmlDeviceSetVirtualizationMode ? p_hgmlDeviceSetVirtualizationMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetVgpuDriverCapabilities(hgmlVgpuDriverCapability_t a0, unsigned int * a1) { return p_hgmlGetVgpuDriverCapabilities ? p_hgmlGetVgpuDriverCapabilities(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuCapabilities(hgmlDevice_t a0, hgmlDeviceVgpuCapability_t a1, unsigned int * a2) { return p_hgmlDeviceGetVgpuCapabilities ? p_hgmlDeviceGetVgpuCapabilities(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetSupportedVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuTypeId_t * a2) { return p_hgmlDeviceGetSupportedVgpus ? p_hgmlDeviceGetSupportedVgpus(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCreatableVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuTypeId_t * a2) { return p_hgmlDeviceGetCreatableVgpus ? p_hgmlDeviceGetCreatableVgpus(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceCreateVgpuInstance(hgmlDevice_t a0, hgmlVgpuProfileId_t a1, hgmlVgpuInstance_t* a2) { return p_hgmlDeviceCreateVgpuInstance ? p_hgmlDeviceCreateVgpuInstance(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceDestroyVgpuInstance(hgmlVgpuInstance_t a0, bool a1) { return p_hgmlDeviceDestroyVgpuInstance ? p_hgmlDeviceDestroyVgpuInstance(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetVgpuProfileId(hgmlVgpuTypeId_t a0, hgmlVgpuProfileId_t* a1) { return p_hgmlVgpuTypeGetVgpuProfileId ? p_hgmlVgpuTypeGetVgpuProfileId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetRemainingCapacity(hgmlVgpuTypeId_t a0, unsigned int * a1) { return p_hgmlVgpuTypeGetRemainingCapacity ? p_hgmlVgpuTypeGetRemainingCapacity(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetPciInfo(hgmlVgpuInstance_t a0, hgmlPciInfo_t * a1) { return p_hgmlVgpuInstanceGetPciInfo ? p_hgmlVgpuInstanceGetPciInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetClass(hgmlVgpuTypeId_t a0, char * a1, unsigned int * a2) { return p_hgmlVgpuTypeGetClass ? p_hgmlVgpuTypeGetClass(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetName(hgmlVgpuTypeId_t a0, char * a1, unsigned int * a2) { return p_hgmlVgpuTypeGetName ? p_hgmlVgpuTypeGetName(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetGpuInstanceProfileId(hgmlVgpuTypeId_t a0, unsigned int * a1) { return p_hgmlVgpuTypeGetGpuInstanceProfileId ? p_hgmlVgpuTypeGetGpuInstanceProfileId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetDeviceID(hgmlVgpuTypeId_t a0, unsigned long long * a1, unsigned long long * a2) { return p_hgmlVgpuTypeGetDeviceID ? p_hgmlVgpuTypeGetDeviceID(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetFramebufferSize(hgmlVgpuTypeId_t a0, unsigned long long * a1) { return p_hgmlVgpuTypeGetFramebufferSize ? p_hgmlVgpuTypeGetFramebufferSize(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetNumDisplayHeads(hgmlVgpuTypeId_t a0, unsigned int * a1) { return p_hgmlVgpuTypeGetNumDisplayHeads ? p_hgmlVgpuTypeGetNumDisplayHeads(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetResolution(hgmlVgpuTypeId_t a0, unsigned int a1, unsigned int * a2, unsigned int * a3) { return p_hgmlVgpuTypeGetResolution ? p_hgmlVgpuTypeGetResolution(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetLicense(hgmlVgpuTypeId_t a0, char * a1, unsigned int a2) { return p_hgmlVgpuTypeGetLicense ? p_hgmlVgpuTypeGetLicense(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetFrameRateLimit(hgmlVgpuTypeId_t a0, unsigned int * a1) { return p_hgmlVgpuTypeGetFrameRateLimit ? p_hgmlVgpuTypeGetFrameRateLimit(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetMaxInstances(hgmlDevice_t a0, hgmlVgpuTypeId_t a1, unsigned int * a2) { return p_hgmlVgpuTypeGetMaxInstances ? p_hgmlVgpuTypeGetMaxInstances(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetMaxInstancesPerVm(hgmlVgpuTypeId_t a0, unsigned int * a1) { return p_hgmlVgpuTypeGetMaxInstancesPerVm ? p_hgmlVgpuTypeGetMaxInstancesPerVm(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAliveVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuInstance_t * a2) { return p_hgmlDeviceGetAliveVgpus ? p_hgmlDeviceGetAliveVgpus(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetActiveVgpus(hgmlDevice_t a0, unsigned int * a1, hgmlVgpuInstance_t * a2) { return p_hgmlDeviceGetActiveVgpus ? p_hgmlDeviceGetActiveVgpus(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetVmID(hgmlVgpuInstance_t a0, char * a1, unsigned int a2, hgmlVgpuVmIdType_t * a3) { return p_hgmlVgpuInstanceGetVmID ? p_hgmlVgpuInstanceGetVmID(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetUUID(hgmlVgpuInstance_t a0, char * a1, unsigned int a2) { return p_hgmlVgpuInstanceGetUUID ? p_hgmlVgpuInstanceGetUUID(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetVmDriverVersion(hgmlVgpuInstance_t a0, char* a1, unsigned int a2) { return p_hgmlVgpuInstanceGetVmDriverVersion ? p_hgmlVgpuInstanceGetVmDriverVersion(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetFbUsage(hgmlVgpuInstance_t a0, unsigned long long * a1) { return p_hgmlVgpuInstanceGetFbUsage ? p_hgmlVgpuInstanceGetFbUsage(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetLicenseStatus(hgmlVgpuInstance_t a0, unsigned int * a1) { return p_hgmlVgpuInstanceGetLicenseStatus ? p_hgmlVgpuInstanceGetLicenseStatus(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetType(hgmlVgpuInstance_t a0, hgmlVgpuTypeId_t * a1) { return p_hgmlVgpuInstanceGetType ? p_hgmlVgpuInstanceGetType(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetFrameRateLimit(hgmlVgpuInstance_t a0, unsigned int * a1) { return p_hgmlVgpuInstanceGetFrameRateLimit ? p_hgmlVgpuInstanceGetFrameRateLimit(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetEccMode(hgmlVgpuInstance_t a0, hgmlEnableState_t * a1) { return p_hgmlVgpuInstanceGetEccMode ? p_hgmlVgpuInstanceGetEccMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetEncoderCapacity(hgmlVgpuInstance_t a0, unsigned int * a1) { return p_hgmlVgpuInstanceGetEncoderCapacity ? p_hgmlVgpuInstanceGetEncoderCapacity(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceSetEncoderCapacity(hgmlVgpuInstance_t a0, unsigned int a1) { return p_hgmlVgpuInstanceSetEncoderCapacity ? p_hgmlVgpuInstanceSetEncoderCapacity(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetEncoderStats(hgmlVgpuInstance_t a0, unsigned int * a1, unsigned int * a2, unsigned int * a3) { return p_hgmlVgpuInstanceGetEncoderStats ? p_hgmlVgpuInstanceGetEncoderStats(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetEncoderSessions(hgmlVgpuInstance_t a0, unsigned int * a1, hgmlEncoderSessionInfo_t * a2) { return p_hgmlVgpuInstanceGetEncoderSessions ? p_hgmlVgpuInstanceGetEncoderSessions(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetFBCStats(hgmlVgpuInstance_t a0, hgmlFBCStats_t * a1) { return p_hgmlVgpuInstanceGetFBCStats ? p_hgmlVgpuInstanceGetFBCStats(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetFBCSessions(hgmlVgpuInstance_t a0, unsigned int * a1, hgmlFBCSessionInfo_t * a2) { return p_hgmlVgpuInstanceGetFBCSessions ? p_hgmlVgpuInstanceGetFBCSessions(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetGpuInstanceId(hgmlVgpuInstance_t a0, unsigned int * a1) { return p_hgmlVgpuInstanceGetGpuInstanceId ? p_hgmlVgpuInstanceGetGpuInstanceId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetGpuPciId(hgmlVgpuInstance_t a0, char * a1, unsigned int * a2) { return p_hgmlVgpuInstanceGetGpuPciId ? p_hgmlVgpuInstanceGetGpuPciId(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuTypeGetCapabilities(hgmlVgpuTypeId_t a0, hgmlVgpuCapability_t a1, unsigned int * a2) { return p_hgmlVgpuTypeGetCapabilities ? p_hgmlVgpuTypeGetCapabilities(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetMdevUUID(hgmlVgpuInstance_t a0, char * a1, unsigned int a2) { return p_hgmlVgpuInstanceGetMdevUUID ? p_hgmlVgpuInstanceGetMdevUUID(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetMetadata(hgmlVgpuInstance_t a0, hgmlVgpuMetadata_t * a1, unsigned int * a2) { return p_hgmlVgpuInstanceGetMetadata ? p_hgmlVgpuInstanceGetMetadata(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuMetadata(hgmlDevice_t a0, hgmlVgpuPgpuMetadata_t * a1, unsigned int * a2) { return p_hgmlDeviceGetVgpuMetadata ? p_hgmlDeviceGetVgpuMetadata(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetVgpuCompatibility(hgmlVgpuMetadata_t * a0, hgmlVgpuPgpuMetadata_t * a1, hgmlVgpuPgpuCompatibility_t * a2) { return p_hgmlGetVgpuCompatibility ? p_hgmlGetVgpuCompatibility(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPgpuMetadataString(hgmlDevice_t a0, char * a1, unsigned int * a2) { return p_hgmlDeviceGetPgpuMetadataString ? p_hgmlDeviceGetPgpuMetadataString(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuSchedulerLog(hgmlDevice_t a0, hgmlVgpuSchedulerLog_t * a1) { return p_hgmlDeviceGetVgpuSchedulerLog ? p_hgmlDeviceGetVgpuSchedulerLog(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuSchedulerState(hgmlDevice_t a0, hgmlVgpuSchedulerGetState_t * a1) { return p_hgmlDeviceGetVgpuSchedulerState ? p_hgmlDeviceGetVgpuSchedulerState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuSchedulerCapabilities(hgmlDevice_t a0, hgmlVgpuSchedulerCapabilities_t * a1) { return p_hgmlDeviceGetVgpuSchedulerCapabilities ? p_hgmlDeviceGetVgpuSchedulerCapabilities(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetVgpuSchedulerState(hgmlDevice_t a0, hgmlVgpuSchedulerSetState_t * a1) { return p_hgmlDeviceSetVgpuSchedulerState ? p_hgmlDeviceSetVgpuSchedulerState(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetVgpuVersion(hgmlVgpuVersion_t * a0, hgmlVgpuVersion_t * a1) { return p_hgmlGetVgpuVersion ? p_hgmlGetVgpuVersion(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSetVgpuVersion(hgmlVgpuVersion_t * a0) { return p_hgmlSetVgpuVersion ? p_hgmlSetVgpuVersion(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuUtilization(hgmlDevice_t a0, unsigned long long a1, hgmlValueType_t * a2, unsigned int * a3, hgmlVgpuInstanceUtilizationSample_t * a4) { return p_hgmlDeviceGetVgpuUtilization ? p_hgmlDeviceGetVgpuUtilization(a0, a1, a2, a3, a4) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetVgpuProcessUtilization(hgmlDevice_t a0, unsigned long long a1, unsigned int * a2, hgmlVgpuProcessUtilizationSample_t * a3) { return p_hgmlDeviceGetVgpuProcessUtilization ? p_hgmlDeviceGetVgpuProcessUtilization(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetAccountingMode(hgmlVgpuInstance_t a0, hgmlEnableState_t * a1) { return p_hgmlVgpuInstanceGetAccountingMode ? p_hgmlVgpuInstanceGetAccountingMode(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetAccountingPids(hgmlVgpuInstance_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlVgpuInstanceGetAccountingPids ? p_hgmlVgpuInstanceGetAccountingPids(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetAccountingStats(hgmlVgpuInstance_t a0, unsigned int a1, hgmlAccountingStats_t * a2) { return p_hgmlVgpuInstanceGetAccountingStats ? p_hgmlVgpuInstanceGetAccountingStats(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceClearAccountingPids(hgmlVgpuInstance_t a0) { return p_hgmlVgpuInstanceClearAccountingPids ? p_hgmlVgpuInstanceClearAccountingPids(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetLicenseInfo_v2(hgmlVgpuInstance_t a0, hgmlVgpuLicenseInfo_t * a1) { return p_hgmlVgpuInstanceGetLicenseInfo_v2 ? p_hgmlVgpuInstanceGetLicenseInfo_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetExcludedDeviceCount(unsigned int * a0) { return p_hgmlGetExcludedDeviceCount ? p_hgmlGetExcludedDeviceCount(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetExcludedDeviceInfoByIndex(unsigned int a0, hgmlExcludedDeviceInfo_t * a1) { return p_hgmlGetExcludedDeviceInfoByIndex ? p_hgmlGetExcludedDeviceInfoByIndex(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetMigMode(hgmlDevice_t a0, unsigned int a1, hgmlReturn_t * a2) { return p_hgmlDeviceSetMigMode ? p_hgmlDeviceSetMigMode(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMigMode(hgmlDevice_t a0, unsigned int * a1, unsigned int * a2) { return p_hgmlDeviceGetMigMode ? p_hgmlDeviceGetMigMode(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstanceProfileInfo(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstanceProfileInfo_t * a2) { return p_hgmlDeviceGetGpuInstanceProfileInfo ? p_hgmlDeviceGetGpuInstanceProfileInfo(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstancePossiblePlacements(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstancePlacement_t * a2, unsigned int * a3) { return p_hgmlDeviceGetGpuInstancePossiblePlacements ? p_hgmlDeviceGetGpuInstancePossiblePlacements(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstanceProfileInfoV(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstanceProfileInfo_v2_t * a2) { return p_hgmlDeviceGetGpuInstanceProfileInfoV ? p_hgmlDeviceGetGpuInstanceProfileInfoV(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstancePossiblePlacements_v2(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstancePlacement_t * a2, unsigned int * a3) { return p_hgmlDeviceGetGpuInstancePossiblePlacements_v2 ? p_hgmlDeviceGetGpuInstancePossiblePlacements_v2(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstanceRemainingCapacity(hgmlDevice_t a0, unsigned int a1, unsigned int * a2) { return p_hgmlDeviceGetGpuInstanceRemainingCapacity ? p_hgmlDeviceGetGpuInstanceRemainingCapacity(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceCreateGpuInstance(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstance_t * a2) { return p_hgmlDeviceCreateGpuInstance ? p_hgmlDeviceCreateGpuInstance(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceCreateGpuInstanceWithPlacement(hgmlDevice_t a0, unsigned int a1, const hgmlGpuInstancePlacement_t * a2, hgmlGpuInstance_t * a3) { return p_hgmlDeviceCreateGpuInstanceWithPlacement ? p_hgmlDeviceCreateGpuInstanceWithPlacement(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceDestroy(hgmlGpuInstance_t a0) { return p_hgmlGpuInstanceDestroy ? p_hgmlGpuInstanceDestroy(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstances(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstance_t * a2, unsigned int * a3) { return p_hgmlDeviceGetGpuInstances ? p_hgmlDeviceGetGpuInstances(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstanceById(hgmlDevice_t a0, unsigned int a1, hgmlGpuInstance_t * a2) { return p_hgmlDeviceGetGpuInstanceById ? p_hgmlDeviceGetGpuInstanceById(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetInfo(hgmlGpuInstance_t a0, hgmlGpuInstanceInfo_t * a1) { return p_hgmlGpuInstanceGetInfo ? p_hgmlGpuInstanceGetInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceProfileInfo(hgmlGpuInstance_t a0, unsigned int a1, unsigned int a2, hgmlComputeInstanceProfileInfo_t * a3) { return p_hgmlGpuInstanceGetComputeInstanceProfileInfo ? p_hgmlGpuInstanceGetComputeInstanceProfileInfo(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceProfileInfoV(hgmlGpuInstance_t a0, unsigned int a1, unsigned int a2, hgmlComputeInstanceProfileInfo_v2_t * a3) { return p_hgmlGpuInstanceGetComputeInstanceProfileInfoV ? p_hgmlGpuInstanceGetComputeInstanceProfileInfoV(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceRemainingCapacity(hgmlGpuInstance_t a0, unsigned int a1, unsigned int * a2) { return p_hgmlGpuInstanceGetComputeInstanceRemainingCapacity ? p_hgmlGpuInstanceGetComputeInstanceRemainingCapacity(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstancePossiblePlacements(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstancePlacement_t * a2, unsigned int * a3) { return p_hgmlGpuInstanceGetComputeInstancePossiblePlacements ? p_hgmlGpuInstanceGetComputeInstancePossiblePlacements(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceCreateComputeInstance(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstance_t * a2) { return p_hgmlGpuInstanceCreateComputeInstance ? p_hgmlGpuInstanceCreateComputeInstance(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceCreateComputeInstanceWithPlacement(hgmlGpuInstance_t a0, unsigned int a1, const hgmlComputeInstancePlacement_t * a2, hgmlComputeInstance_t * a3) { return p_hgmlGpuInstanceCreateComputeInstanceWithPlacement ? p_hgmlGpuInstanceCreateComputeInstanceWithPlacement(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlComputeInstanceDestroy(hgmlComputeInstance_t a0) { return p_hgmlComputeInstanceDestroy ? p_hgmlComputeInstanceDestroy(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstances(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstance_t * a2, unsigned int * a3) { return p_hgmlGpuInstanceGetComputeInstances ? p_hgmlGpuInstanceGetComputeInstances(a0, a1, a2, a3) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpuInstanceGetComputeInstanceById(hgmlGpuInstance_t a0, unsigned int a1, hgmlComputeInstance_t * a2) { return p_hgmlGpuInstanceGetComputeInstanceById ? p_hgmlGpuInstanceGetComputeInstanceById(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlComputeInstanceGetInfo_v2(hgmlComputeInstance_t a0, hgmlComputeInstanceInfo_t * a1) { return p_hgmlComputeInstanceGetInfo_v2 ? p_hgmlComputeInstanceGetInfo_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceIsMigDeviceHandle(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceIsMigDeviceHandle ? p_hgmlDeviceIsMigDeviceHandle(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGpuInstanceId(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetGpuInstanceId ? p_hgmlDeviceGetGpuInstanceId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetComputeInstanceId(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetComputeInstanceId ? p_hgmlDeviceGetComputeInstanceId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMaxMigDeviceCount(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlDeviceGetMaxMigDeviceCount ? p_hgmlDeviceGetMaxMigDeviceCount(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMigDeviceHandleByIndex(hgmlDevice_t a0, unsigned int a1, hgmlDevice_t * a2) { return p_hgmlDeviceGetMigDeviceHandleByIndex ? p_hgmlDeviceGetMigDeviceHandleByIndex(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetDeviceHandleFromMigDeviceHandle(hgmlDevice_t a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetDeviceHandleFromMigDeviceHandle ? p_hgmlDeviceGetDeviceHandleFromMigDeviceHandle(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmMetricsGet(hgmlGpmMetricsGet_t * a0) { return p_hgmlGpmMetricsGet ? p_hgmlGpmMetricsGet(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmSampleFree(hgmlGpmSample_t a0) { return p_hgmlGpmSampleFree ? p_hgmlGpmSampleFree(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmSampleAlloc(hgmlGpmSample_t * a0) { return p_hgmlGpmSampleAlloc ? p_hgmlGpmSampleAlloc(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmSampleGet(hgmlDevice_t a0, hgmlGpmSample_t a1) { return p_hgmlGpmSampleGet ? p_hgmlGpmSampleGet(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmMigSampleGet(hgmlDevice_t a0, unsigned int a1, hgmlGpmSample_t a2) { return p_hgmlGpmMigSampleGet ? p_hgmlGpmMigSampleGet(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmQueryDeviceSupport(hgmlDevice_t a0, hgmlGpmSupport_t * a1) { return p_hgmlGpmQueryDeviceSupport ? p_hgmlGpmQueryDeviceSupport(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmQueryIfStreamingEnabled(hgmlDevice_t a0, unsigned int * a1) { return p_hgmlGpmQueryIfStreamingEnabled ? p_hgmlGpmQueryIfStreamingEnabled(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGpmSetStreamingEnabled(hgmlDevice_t a0, unsigned int a1) { return p_hgmlGpmSetStreamingEnabled ? p_hgmlGpmSetStreamingEnabled(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetIcnLinkDeviceLowPowerThreshold(hgmlDevice_t a0, hgmlIcnLinkPowerThres_t * a1) { return p_hgmlDeviceSetIcnLinkDeviceLowPowerThreshold ? p_hgmlDeviceSetIcnLinkDeviceLowPowerThreshold(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemSetIcnLinkBwMode(unsigned int a0) { return p_hgmlSystemSetIcnLinkBwMode ? p_hgmlSystemSetIcnLinkBwMode(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlSystemGetIcnLinkBwMode(unsigned int * a0) { return p_hgmlSystemGetIcnLinkBwMode ? p_hgmlSystemGetIcnLinkBwMode(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceSetPowerManagementLimit_v2(hgmlDevice_t a0, hgmlPowerValue_v2_t * a1) { return p_hgmlDeviceSetPowerManagementLimit_v2 ? p_hgmlDeviceSetPowerManagementLimit_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlInit(void) { return p_hgmlInit ? p_hgmlInit() : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetCount(unsigned int * a0) { return p_hgmlDeviceGetCount ? p_hgmlDeviceGetCount(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHandleByIndex(unsigned int a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetHandleByIndex ? p_hgmlDeviceGetHandleByIndex(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetHandleByPciBusId(const char * a0, hgmlDevice_t * a1) { return p_hgmlDeviceGetHandleByPciBusId ? p_hgmlDeviceGetHandleByPciBusId(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPciInfo(hgmlDevice_t a0, hgmlPciInfo_t * a1) { return p_hgmlDeviceGetPciInfo ? p_hgmlDeviceGetPciInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetIcnLinkRemotePciInfo(hgmlDevice_t a0, unsigned int a1, hgmlPciInfo_t * a2) { return p_hgmlDeviceGetIcnLinkRemotePciInfo ? p_hgmlDeviceGetIcnLinkRemotePciInfo(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceRemoveGpu(hgmlPciInfo_t * a0) { return p_hgmlDeviceRemoveGpu ? p_hgmlDeviceRemoveGpu(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlEventSetWait(hgmlEventSet_t a0, hgmlEventData_t * a1, unsigned int a2) { return p_hgmlEventSetWait ? p_hgmlEventSetWait(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetAttributes(hgmlDevice_t a0, hgmlDeviceAttributes_t * a1) { return p_hgmlDeviceGetAttributes ? p_hgmlDeviceGetAttributes(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlComputeInstanceGetInfo(hgmlComputeInstance_t a0, hgmlComputeInstanceInfo_t * a1) { return p_hgmlComputeInstanceGetInfo ? p_hgmlComputeInstanceGetInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetComputeRunningProcesses(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v1_t * a2) { return p_hgmlDeviceGetComputeRunningProcesses ? p_hgmlDeviceGetComputeRunningProcesses(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGraphicsRunningProcesses(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v1_t * a2) { return p_hgmlDeviceGetGraphicsRunningProcesses ? p_hgmlDeviceGetGraphicsRunningProcesses(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMPSComputeRunningProcesses(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v1_t * a2) { return p_hgmlDeviceGetMPSComputeRunningProcesses ? p_hgmlDeviceGetMPSComputeRunningProcesses(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlVgpuInstanceGetLicenseInfo(hgmlVgpuInstance_t a0, hgmlVgpuLicenseInfo_t * a1) { return p_hgmlVgpuInstanceGetLicenseInfo ? p_hgmlVgpuInstanceGetLicenseInfo(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetPciInfo_v2(hgmlDevice_t a0, hgmlPciInfo_t * a1) { return p_hgmlDeviceGetPciInfo_v2 ? p_hgmlDeviceGetPciInfo_v2(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetComputeRunningProcesses_v2(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v2_t * a2) { return p_hgmlDeviceGetComputeRunningProcesses_v2 ? p_hgmlDeviceGetComputeRunningProcesses_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetGraphicsRunningProcesses_v2(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v2_t * a2) { return p_hgmlDeviceGetGraphicsRunningProcesses_v2 ? p_hgmlDeviceGetGraphicsRunningProcesses_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlDeviceGetMPSComputeRunningProcesses_v2(hgmlDevice_t a0, unsigned int * a1, hgmlProcessInfo_v2_t * a2) { return p_hgmlDeviceGetMPSComputeRunningProcesses_v2 ? p_hgmlDeviceGetMPSComputeRunningProcesses_v2(a0, a1, a2) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetBlacklistDeviceCount(unsigned int * a0) { return p_hgmlGetBlacklistDeviceCount ? p_hgmlGetBlacklistDeviceCount(a0) : HGML_ERROR_FUNCTION_NOT_FOUND; }
hgmlReturn_t w_hgmlGetBlacklistDeviceInfoByIndex(unsigned int a0, hgmlBlacklistDeviceInfo_t * a1) { return p_hgmlGetBlacklistDeviceInfoByIndex ? p_hgmlGetBlacklistDeviceInfoByIndex(a0, a1) : HGML_ERROR_FUNCTION_NOT_FOUND; }
