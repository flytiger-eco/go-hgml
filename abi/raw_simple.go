/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include <stdlib.h>
#include "binding.h"
*/
import "C"

import "unsafe"

// Raw 1:1 wrappers for the bound symbols not covered by the handle interfaces.
// Each mirrors its C symbol (name minus the hgml prefix) and returns a Status.
// Optional symbols degrade to FunctionNotFound when the library is unloaded.

// DeviceClearCPUAffinity wraps hgmlDeviceClearCpuAffinity.
func DeviceClearCPUAffinity(d0 DeviceHandle) Status {
	return status(C.w_hgmlDeviceClearCpuAffinity(cDevice(d0)))
}

// DeviceCreateVgpuInstance wraps hgmlDeviceCreateVgpuInstance.
func DeviceCreateVgpuInstance(d0 DeviceHandle, e1 uint32) (VgpuInstanceHandle, Status) {
	var oA2 C.hgmlVgpuInstance_t
	ret := status(C.w_hgmlDeviceCreateVgpuInstance(cDevice(d0), C.hgmlVgpuProfileId_t(e1), &oA2))
	return VgpuInstanceHandle(oA2), ret
}

// DeviceDestroyVgpuInstance wraps hgmlDeviceDestroyVgpuInstance.
func DeviceDestroyVgpuInstance(vi0 VgpuInstanceHandle, a1 bool) Status {
	return status(C.w_hgmlDeviceDestroyVgpuInstance(C.hgmlVgpuInstance_t(vi0), C.bool(a1)))
}

// DeviceGetAPIRestriction wraps hgmlDeviceGetAPIRestriction.
func DeviceGetAPIRestriction(d0 DeviceHandle, e1 uint32) (uint32, Status) {
	var oA2 C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetAPIRestriction(cDevice(d0), C.hgmlRestrictedAPI_t(e1), &oA2))
	return uint32(oA2), ret
}

// DeviceGetActiveVgpus wraps hgmlDeviceGetActiveVgpus.
func DeviceGetActiveVgpus(d0 DeviceHandle) (uint, VgpuInstanceHandle, Status) {
	var oA1 C.uint
	var oA2 C.hgmlVgpuInstance_t
	ret := status(C.w_hgmlDeviceGetActiveVgpus(cDevice(d0), &oA1, &oA2))
	return uint(oA1), VgpuInstanceHandle(oA2), ret
}

// DeviceGetAdaptiveClockInfoStatus wraps hgmlDeviceGetAdaptiveClockInfoStatus.
func DeviceGetAdaptiveClockInfoStatus(d0 DeviceHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlDeviceGetAdaptiveClockInfoStatus(cDevice(d0), &oA1))
	return uint(oA1), ret
}

// DeviceGetAliveVgpus wraps hgmlDeviceGetAliveVgpus.
func DeviceGetAliveVgpus(d0 DeviceHandle) (uint, VgpuInstanceHandle, Status) {
	var oA1 C.uint
	var oA2 C.hgmlVgpuInstance_t
	ret := status(C.w_hgmlDeviceGetAliveVgpus(cDevice(d0), &oA1, &oA2))
	return uint(oA1), VgpuInstanceHandle(oA2), ret
}

// DeviceGetAutoBoostedClocksEnabled wraps hgmlDeviceGetAutoBoostedClocksEnabled.
func DeviceGetAutoBoostedClocksEnabled(d0 DeviceHandle) (uint32, uint32, Status) {
	var oA1 C.hgmlEnableState_t
	var oA2 C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetAutoBoostedClocksEnabled(cDevice(d0), &oA1, &oA2))
	return uint32(oA1), uint32(oA2), ret
}

// DeviceGetBusType wraps hgmlDeviceGetBusType.
func DeviceGetBusType(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlBusType_t
	ret := status(C.w_hgmlDeviceGetBusType(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetCount wraps hgmlDeviceGetCount.
func DeviceGetCount() (uint, Status) {
	var oA0 C.uint
	ret := status(C.w_hgmlDeviceGetCount(&oA0))
	return uint(oA0), ret
}

// DeviceGetCreatableVgpus wraps hgmlDeviceGetCreatableVgpus.
func DeviceGetCreatableVgpus(d0 DeviceHandle) (uint, VgpuTypeHandle, Status) {
	var oA1 C.uint
	var oA2 C.hgmlVgpuTypeId_t
	ret := status(C.w_hgmlDeviceGetCreatableVgpus(cDevice(d0), &oA1, &oA2))
	return uint(oA1), VgpuTypeHandle(oA2), ret
}

// DeviceGetCurrentClocksThrottleReasons wraps hgmlDeviceGetCurrentClocksThrottleReasons.
func DeviceGetCurrentClocksThrottleReasons(d0 DeviceHandle) (uint64, Status) {
	var oA1 C.ulonglong
	ret := status(C.w_hgmlDeviceGetCurrentClocksThrottleReasons(cDevice(d0), &oA1))
	return uint64(oA1), ret
}

// DeviceGetDefaultApplicationsClock wraps hgmlDeviceGetDefaultApplicationsClock.
func DeviceGetDefaultApplicationsClock(d0 DeviceHandle, e1 uint32) (uint, Status) {
	var oA2 C.uint
	ret := status(C.w_hgmlDeviceGetDefaultApplicationsClock(cDevice(d0), C.hgmlClockType_t(e1), &oA2))
	return uint(oA2), ret
}

// DeviceGetDefaultEccMode wraps hgmlDeviceGetDefaultEccMode.
func DeviceGetDefaultEccMode(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetDefaultEccMode(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetEncoderCapacity wraps hgmlDeviceGetEncoderCapacity.
func DeviceGetEncoderCapacity(d0 DeviceHandle, e1 uint32) (uint, Status) {
	var oA2 C.uint
	ret := status(C.w_hgmlDeviceGetEncoderCapacity(cDevice(d0), C.hgmlEncoderType_t(e1), &oA2))
	return uint(oA2), ret
}

// DeviceGetEncoderStats wraps hgmlDeviceGetEncoderStats.
func DeviceGetEncoderStats(d0 DeviceHandle) (uint, uint, uint, Status) {
	var oA1 C.uint
	var oA2 C.uint
	var oA3 C.uint
	ret := status(C.w_hgmlDeviceGetEncoderStats(cDevice(d0), &oA1, &oA2, &oA3))
	return uint(oA1), uint(oA2), uint(oA3), ret
}

// DeviceGetFanControlPolicyV2 wraps hgmlDeviceGetFanControlPolicy_v2.
func DeviceGetFanControlPolicyV2(d0 DeviceHandle, a1 uint) (uint32, Status) {
	var oA2 C.hgmlFanControlPolicy_t
	ret := status(C.w_hgmlDeviceGetFanControlPolicy_v2(cDevice(d0), C.uint(a1), &oA2))
	return uint32(oA2), ret
}

// DeviceGetGpcClkMinMaxVfOffset wraps hgmlDeviceGetGpcClkMinMaxVfOffset.
func DeviceGetGpcClkMinMaxVfOffset(d0 DeviceHandle) (int, int, Status) {
	var oA1 C.int
	var oA2 C.int
	ret := status(C.w_hgmlDeviceGetGpcClkMinMaxVfOffset(cDevice(d0), &oA1, &oA2))
	return int(oA1), int(oA2), ret
}

// DeviceGetGpcClkVfOffset wraps hgmlDeviceGetGpcClkVfOffset.
func DeviceGetGpcClkVfOffset(d0 DeviceHandle) (int, Status) {
	var oA1 C.int
	ret := status(C.w_hgmlDeviceGetGpcClkVfOffset(cDevice(d0), &oA1))
	return int(oA1), ret
}

// DeviceGetHandleByIndex wraps hgmlDeviceGetHandleByIndex.
func DeviceGetHandleByIndex(a0 uint) (DeviceHandle, Status) {
	var oA1 C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetHandleByIndex(C.uint(a0), &oA1))
	if ret != OK {
		return 0, ret
	}
	return goDevice(oA1), ret
}

// DeviceGetHandleByPciBusID wraps hgmlDeviceGetHandleByPciBusId.
func DeviceGetHandleByPciBusID(s0 string) (DeviceHandle, Status) {
	csA0 := C.CString(s0)
	defer C.free(unsafe.Pointer(csA0))
	var oA1 C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetHandleByPciBusId(csA0, &oA1))
	if ret != OK {
		return 0, ret
	}
	return goDevice(oA1), ret
}

// DeviceGetHostVgpuMode wraps hgmlDeviceGetHostVgpuMode.
func DeviceGetHostVgpuMode(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlHostVgpuMode_t
	ret := status(C.w_hgmlDeviceGetHostVgpuMode(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetInforomConfigurationChecksum wraps hgmlDeviceGetInforomConfigurationChecksum.
func DeviceGetInforomConfigurationChecksum(d0 DeviceHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlDeviceGetInforomConfigurationChecksum(cDevice(d0), &oA1))
	return uint(oA1), ret
}

// DeviceGetJpgUtilization wraps hgmlDeviceGetJpgUtilization.
func DeviceGetJpgUtilization(d0 DeviceHandle) (uint, uint, Status) {
	var oA1 C.uint
	var oA2 C.uint
	ret := status(C.w_hgmlDeviceGetJpgUtilization(cDevice(d0), &oA1, &oA2))
	return uint(oA1), uint(oA2), ret
}

// DeviceGetLastBBXFlushTime wraps hgmlDeviceGetLastBBXFlushTime.
func DeviceGetLastBBXFlushTime(d0 DeviceHandle) (uint64, uint64, Status) {
	var oA1 C.ulonglong
	var oA2 C.ulong
	ret := status(C.w_hgmlDeviceGetLastBBXFlushTime(cDevice(d0), &oA1, &oA2))
	return uint64(oA1), uint64(oA2), ret
}

// DeviceGetMaxCustomerBoostClock wraps hgmlDeviceGetMaxCustomerBoostClock.
func DeviceGetMaxCustomerBoostClock(d0 DeviceHandle, e1 uint32) (uint, Status) {
	var oA2 C.uint
	ret := status(C.w_hgmlDeviceGetMaxCustomerBoostClock(cDevice(d0), C.hgmlClockType_t(e1), &oA2))
	return uint(oA2), ret
}

// DeviceGetMemClkMinMaxVfOffset wraps hgmlDeviceGetMemClkMinMaxVfOffset.
func DeviceGetMemClkMinMaxVfOffset(d0 DeviceHandle) (int, int, Status) {
	var oA1 C.int
	var oA2 C.int
	ret := status(C.w_hgmlDeviceGetMemClkMinMaxVfOffset(cDevice(d0), &oA1, &oA2))
	return int(oA1), int(oA2), ret
}

// DeviceGetMemClkVfOffset wraps hgmlDeviceGetMemClkVfOffset.
func DeviceGetMemClkVfOffset(d0 DeviceHandle) (int, Status) {
	var oA1 C.int
	ret := status(C.w_hgmlDeviceGetMemClkVfOffset(cDevice(d0), &oA1))
	return int(oA1), ret
}

// DeviceGetOfaUtilization wraps hgmlDeviceGetOfaUtilization.
func DeviceGetOfaUtilization(d0 DeviceHandle) (uint, uint, Status) {
	var oA1 C.uint
	var oA2 C.uint
	ret := status(C.w_hgmlDeviceGetOfaUtilization(cDevice(d0), &oA1, &oA2))
	return uint(oA1), uint(oA2), ret
}

// DeviceGetPowerManagementMode wraps hgmlDeviceGetPowerManagementMode.
func DeviceGetPowerManagementMode(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetPowerManagementMode(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetPowerSource wraps hgmlDeviceGetPowerSource.
func DeviceGetPowerSource(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlPowerSource_t
	ret := status(C.w_hgmlDeviceGetPowerSource(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetPowerState wraps hgmlDeviceGetPowerState.
func DeviceGetPowerState(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlPstates_t
	ret := status(C.w_hgmlDeviceGetPowerState(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetRemappedRows wraps hgmlDeviceGetRemappedRows.
func DeviceGetRemappedRows(d0 DeviceHandle) (uint, uint, uint, uint, Status) {
	var oA1 C.uint
	var oA2 C.uint
	var oA3 C.uint
	var oA4 C.uint
	ret := status(C.w_hgmlDeviceGetRemappedRows(cDevice(d0), &oA1, &oA2, &oA3, &oA4))
	return uint(oA1), uint(oA2), uint(oA3), uint(oA4), ret
}

// DeviceGetRetiredPages wraps hgmlDeviceGetRetiredPages.
func DeviceGetRetiredPages(d0 DeviceHandle, e1 uint32) (uint, uint64, Status) {
	var oA2 C.uint
	var oA3 C.ulonglong
	ret := status(C.w_hgmlDeviceGetRetiredPages(cDevice(d0), C.hgmlPageRetirementCause_t(e1), &oA2, &oA3))
	return uint(oA2), uint64(oA3), ret
}

// DeviceGetRetiredPagesPendingStatus wraps hgmlDeviceGetRetiredPagesPendingStatus.
func DeviceGetRetiredPagesPendingStatus(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetRetiredPagesPendingStatus(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceGetRetiredPagesV2 wraps hgmlDeviceGetRetiredPages_v2.
func DeviceGetRetiredPagesV2(d0 DeviceHandle, e1 uint32) (uint, uint64, uint64, Status) {
	var oA2 C.uint
	var oA3 C.ulonglong
	var oA4 C.ulonglong
	ret := status(C.w_hgmlDeviceGetRetiredPages_v2(cDevice(d0), C.hgmlPageRetirementCause_t(e1), &oA2, &oA3, &oA4))
	return uint(oA2), uint64(oA3), uint64(oA4), ret
}

// DeviceGetSupportedClocksEventReasons wraps hgmlDeviceGetSupportedClocksEventReasons.
func DeviceGetSupportedClocksEventReasons(d0 DeviceHandle) (uint64, Status) {
	var oA1 C.ulonglong
	ret := status(C.w_hgmlDeviceGetSupportedClocksEventReasons(cDevice(d0), &oA1))
	return uint64(oA1), ret
}

// DeviceGetSupportedClocksThrottleReasons wraps hgmlDeviceGetSupportedClocksThrottleReasons.
func DeviceGetSupportedClocksThrottleReasons(d0 DeviceHandle) (uint64, Status) {
	var oA1 C.ulonglong
	ret := status(C.w_hgmlDeviceGetSupportedClocksThrottleReasons(cDevice(d0), &oA1))
	return uint64(oA1), ret
}

// DeviceGetSupportedEventTypes wraps hgmlDeviceGetSupportedEventTypes.
func DeviceGetSupportedEventTypes(d0 DeviceHandle) (uint64, Status) {
	var oA1 C.ulonglong
	ret := status(C.w_hgmlDeviceGetSupportedEventTypes(cDevice(d0), &oA1))
	return uint64(oA1), ret
}

// DeviceGetSupportedPerformanceStates wraps hgmlDeviceGetSupportedPerformanceStates.
func DeviceGetSupportedPerformanceStates(d0 DeviceHandle, a2 uint) (uint32, Status) {
	var oA1 C.hgmlPstates_t
	ret := status(C.w_hgmlDeviceGetSupportedPerformanceStates(cDevice(d0), &oA1, C.uint(a2)))
	return uint32(oA1), ret
}

// DeviceGetSupportedVgpus wraps hgmlDeviceGetSupportedVgpus.
func DeviceGetSupportedVgpus(d0 DeviceHandle) (uint, VgpuTypeHandle, Status) {
	var oA1 C.uint
	var oA2 C.hgmlVgpuTypeId_t
	ret := status(C.w_hgmlDeviceGetSupportedVgpus(cDevice(d0), &oA1, &oA2))
	return uint(oA1), VgpuTypeHandle(oA2), ret
}

// DeviceGetVgpuCapabilities wraps hgmlDeviceGetVgpuCapabilities.
func DeviceGetVgpuCapabilities(d0 DeviceHandle, e1 uint32) (uint, Status) {
	var oA2 C.uint
	ret := status(C.w_hgmlDeviceGetVgpuCapabilities(cDevice(d0), C.hgmlDeviceVgpuCapability_t(e1), &oA2))
	return uint(oA2), ret
}

// DeviceGetVirtualizationMode wraps hgmlDeviceGetVirtualizationMode.
func DeviceGetVirtualizationMode(d0 DeviceHandle) (uint32, Status) {
	var oA1 C.hgmlGpuVirtualizationMode_t
	ret := status(C.w_hgmlDeviceGetVirtualizationMode(cDevice(d0), &oA1))
	return uint32(oA1), ret
}

// DeviceOnSameBoard wraps hgmlDeviceOnSameBoard.
func DeviceOnSameBoard(d0 DeviceHandle, d1 DeviceHandle) (int, Status) {
	var oA2 C.int
	ret := status(C.w_hgmlDeviceOnSameBoard(cDevice(d0), cDevice(d1), &oA2))
	return int(oA2), ret
}

// DeviceRegisterEvents wraps hgmlDeviceRegisterEvents.
func DeviceRegisterEvents(d0 DeviceHandle, a1 uint64, es2 EventSetHandle) Status {
	return status(C.w_hgmlDeviceRegisterEvents(cDevice(d0), C.ulonglong(a1), cEventSet(es2)))
}

// DeviceResetApplicationsClocks wraps hgmlDeviceResetApplicationsClocks.
func DeviceResetApplicationsClocks(d0 DeviceHandle) Status {
	return status(C.w_hgmlDeviceResetApplicationsClocks(cDevice(d0)))
}

// DeviceResetGpuLockedClocks wraps hgmlDeviceResetGpuLockedClocks.
func DeviceResetGpuLockedClocks(d0 DeviceHandle) Status {
	return status(C.w_hgmlDeviceResetGpuLockedClocks(cDevice(d0)))
}

// DeviceResetMemoryLockedClocks wraps hgmlDeviceResetMemoryLockedClocks.
func DeviceResetMemoryLockedClocks(d0 DeviceHandle) Status {
	return status(C.w_hgmlDeviceResetMemoryLockedClocks(cDevice(d0)))
}

// DeviceSetAPIRestriction wraps hgmlDeviceSetAPIRestriction.
func DeviceSetAPIRestriction(d0 DeviceHandle, e1 uint32, e2 uint32) Status {
	return status(C.w_hgmlDeviceSetAPIRestriction(cDevice(d0), C.hgmlRestrictedAPI_t(e1), C.hgmlEnableState_t(e2)))
}

// DeviceSetApplicationsClocks wraps hgmlDeviceSetApplicationsClocks.
func DeviceSetApplicationsClocks(d0 DeviceHandle, a1 uint, a2 uint) Status {
	return status(C.w_hgmlDeviceSetApplicationsClocks(cDevice(d0), C.uint(a1), C.uint(a2)))
}

// DeviceSetAutoBoostedClocksEnabled wraps hgmlDeviceSetAutoBoostedClocksEnabled.
func DeviceSetAutoBoostedClocksEnabled(d0 DeviceHandle, e1 uint32) Status {
	return status(C.w_hgmlDeviceSetAutoBoostedClocksEnabled(cDevice(d0), C.hgmlEnableState_t(e1)))
}

// DeviceSetConfComputeUnprotectedMemSize wraps hgmlDeviceSetConfComputeUnprotectedMemSize.
func DeviceSetConfComputeUnprotectedMemSize(d0 DeviceHandle, a1 uint64) Status {
	return status(C.w_hgmlDeviceSetConfComputeUnprotectedMemSize(cDevice(d0), C.ulonglong(a1)))
}

// DeviceSetCPUAffinity wraps hgmlDeviceSetCpuAffinity.
func DeviceSetCPUAffinity(d0 DeviceHandle) Status {
	return status(C.w_hgmlDeviceSetCpuAffinity(cDevice(d0)))
}

// DeviceSetDefaultAutoBoostedClocksEnabled wraps hgmlDeviceSetDefaultAutoBoostedClocksEnabled.
func DeviceSetDefaultAutoBoostedClocksEnabled(d0 DeviceHandle, e1 uint32, a2 uint) Status {
	return status(C.w_hgmlDeviceSetDefaultAutoBoostedClocksEnabled(cDevice(d0), C.hgmlEnableState_t(e1), C.uint(a2)))
}

// DeviceSetDefaultFanSpeedV2 wraps hgmlDeviceSetDefaultFanSpeed_v2.
func DeviceSetDefaultFanSpeedV2(d0 DeviceHandle, a1 uint) Status {
	return status(C.w_hgmlDeviceSetDefaultFanSpeed_v2(cDevice(d0), C.uint(a1)))
}

// DeviceSetDriverModel wraps hgmlDeviceSetDriverModel.
func DeviceSetDriverModel(d0 DeviceHandle, e1 uint32, a2 uint) Status {
	return status(C.w_hgmlDeviceSetDriverModel(cDevice(d0), C.hgmlDriverModel_t(e1), C.uint(a2)))
}

// DeviceSetFanControlPolicy wraps hgmlDeviceSetFanControlPolicy.
func DeviceSetFanControlPolicy(d0 DeviceHandle, a1 uint, e2 uint32) Status {
	return status(C.w_hgmlDeviceSetFanControlPolicy(cDevice(d0), C.uint(a1), C.hgmlFanControlPolicy_t(e2)))
}

// DeviceSetFanSpeedV2 wraps hgmlDeviceSetFanSpeed_v2.
func DeviceSetFanSpeedV2(d0 DeviceHandle, a1 uint, a2 uint) Status {
	return status(C.w_hgmlDeviceSetFanSpeed_v2(cDevice(d0), C.uint(a1), C.uint(a2)))
}

// DeviceSetGpcClkVfOffset wraps hgmlDeviceSetGpcClkVfOffset.
func DeviceSetGpcClkVfOffset(d0 DeviceHandle, a1 int) Status {
	return status(C.w_hgmlDeviceSetGpcClkVfOffset(cDevice(d0), C.int(a1)))
}

// DeviceSetGpuLockedClocks wraps hgmlDeviceSetGpuLockedClocks.
func DeviceSetGpuLockedClocks(d0 DeviceHandle, a1 uint, a2 uint) Status {
	return status(C.w_hgmlDeviceSetGpuLockedClocks(cDevice(d0), C.uint(a1), C.uint(a2)))
}

// DeviceSetGpuOperationMode wraps hgmlDeviceSetGpuOperationMode.
func DeviceSetGpuOperationMode(d0 DeviceHandle, e1 uint32) Status {
	return status(C.w_hgmlDeviceSetGpuOperationMode(cDevice(d0), C.hgmlGpuOperationMode_t(e1)))
}

// DeviceSetMemClkVfOffset wraps hgmlDeviceSetMemClkVfOffset.
func DeviceSetMemClkVfOffset(d0 DeviceHandle, a1 int) Status {
	return status(C.w_hgmlDeviceSetMemClkVfOffset(cDevice(d0), C.int(a1)))
}

// DeviceSetMemoryLockedClocks wraps hgmlDeviceSetMemoryLockedClocks.
func DeviceSetMemoryLockedClocks(d0 DeviceHandle, a1 uint, a2 uint) Status {
	return status(C.w_hgmlDeviceSetMemoryLockedClocks(cDevice(d0), C.uint(a1), C.uint(a2)))
}

// DeviceSetPowerManagementLimit wraps hgmlDeviceSetPowerManagementLimit.
func DeviceSetPowerManagementLimit(d0 DeviceHandle, a1 uint) Status {
	return status(C.w_hgmlDeviceSetPowerManagementLimit(cDevice(d0), C.uint(a1)))
}

// DeviceSetTemperatureThreshold wraps hgmlDeviceSetTemperatureThreshold.
func DeviceSetTemperatureThreshold(d0 DeviceHandle, e1 uint32) (int, Status) {
	var oA2 C.int
	ret := status(C.w_hgmlDeviceSetTemperatureThreshold(cDevice(d0), C.hgmlTemperatureThresholds_t(e1), &oA2))
	return int(oA2), ret
}

// DeviceSetVirtualizationMode wraps hgmlDeviceSetVirtualizationMode.
func DeviceSetVirtualizationMode(d0 DeviceHandle, e1 uint32) Status {
	return status(C.w_hgmlDeviceSetVirtualizationMode(cDevice(d0), C.hgmlGpuVirtualizationMode_t(e1)))
}

// DeviceValidateInforom wraps hgmlDeviceValidateInforom.
func DeviceValidateInforom(d0 DeviceHandle) Status {
	return status(C.w_hgmlDeviceValidateInforom(cDevice(d0)))
}

// EventSetCreate wraps hgmlEventSetCreate.
func EventSetCreate() (EventSetHandle, Status) {
	var oA0 C.hgmlEventSet_t
	ret := status(C.w_hgmlEventSetCreate(&oA0))
	if ret != OK {
		return 0, ret
	}
	return goEventSet(oA0), ret
}

// EventSetFree wraps hgmlEventSetFree.
func EventSetFree(es0 EventSetHandle) Status {
	return status(C.w_hgmlEventSetFree(cEventSet(es0)))
}

// GetBlacklistDeviceCount wraps hgmlGetBlacklistDeviceCount.
func GetBlacklistDeviceCount() (uint, Status) {
	var oA0 C.uint
	ret := status(C.w_hgmlGetBlacklistDeviceCount(&oA0))
	return uint(oA0), ret
}

// GetExcludedDeviceCount wraps hgmlGetExcludedDeviceCount.
func GetExcludedDeviceCount() (uint, Status) {
	var oA0 C.uint
	ret := status(C.w_hgmlGetExcludedDeviceCount(&oA0))
	return uint(oA0), ret
}

// GetVgpuDriverCapabilities wraps hgmlGetVgpuDriverCapabilities.
func GetVgpuDriverCapabilities(e0 uint32) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlGetVgpuDriverCapabilities(C.hgmlVgpuDriverCapability_t(e0), &oA1))
	return uint(oA1), ret
}

// Init wraps hgmlInit.
func Init() Status {
	return status(C.w_hgmlInit())
}

// SystemGetConfComputeGpusReadyState wraps hgmlSystemGetConfComputeGpusReadyState.
func SystemGetConfComputeGpusReadyState() (uint, Status) {
	var oA0 C.uint
	ret := status(C.w_hgmlSystemGetConfComputeGpusReadyState(&oA0))
	return uint(oA0), ret
}

// SystemSetConfComputeGpusReadyState wraps hgmlSystemSetConfComputeGpusReadyState.
func SystemSetConfComputeGpusReadyState(a0 uint) Status {
	return status(C.w_hgmlSystemSetConfComputeGpusReadyState(C.uint(a0)))
}

// VgpuInstanceClearAccountingPids wraps hgmlVgpuInstanceClearAccountingPids.
func VgpuInstanceClearAccountingPids(vi0 VgpuInstanceHandle) Status {
	return status(C.w_hgmlVgpuInstanceClearAccountingPids(C.hgmlVgpuInstance_t(vi0)))
}

// VgpuInstanceGetAccountingMode wraps hgmlVgpuInstanceGetAccountingMode.
func VgpuInstanceGetAccountingMode(vi0 VgpuInstanceHandle) (uint32, Status) {
	var oA1 C.hgmlEnableState_t
	ret := status(C.w_hgmlVgpuInstanceGetAccountingMode(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint32(oA1), ret
}

// VgpuInstanceGetAccountingPids wraps hgmlVgpuInstanceGetAccountingPids.
func VgpuInstanceGetAccountingPids(vi0 VgpuInstanceHandle) (uint, uint, Status) {
	var oA1 C.uint
	var oA2 C.uint
	ret := status(C.w_hgmlVgpuInstanceGetAccountingPids(C.hgmlVgpuInstance_t(vi0), &oA1, &oA2))
	return uint(oA1), uint(oA2), ret
}

// VgpuInstanceGetEccMode wraps hgmlVgpuInstanceGetEccMode.
func VgpuInstanceGetEccMode(vi0 VgpuInstanceHandle) (uint32, Status) {
	var oA1 C.hgmlEnableState_t
	ret := status(C.w_hgmlVgpuInstanceGetEccMode(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint32(oA1), ret
}

// VgpuInstanceGetEncoderCapacity wraps hgmlVgpuInstanceGetEncoderCapacity.
func VgpuInstanceGetEncoderCapacity(vi0 VgpuInstanceHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuInstanceGetEncoderCapacity(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint(oA1), ret
}

// VgpuInstanceGetEncoderStats wraps hgmlVgpuInstanceGetEncoderStats.
func VgpuInstanceGetEncoderStats(vi0 VgpuInstanceHandle) (uint, uint, uint, Status) {
	var oA1 C.uint
	var oA2 C.uint
	var oA3 C.uint
	ret := status(C.w_hgmlVgpuInstanceGetEncoderStats(C.hgmlVgpuInstance_t(vi0), &oA1, &oA2, &oA3))
	return uint(oA1), uint(oA2), uint(oA3), ret
}

// VgpuInstanceGetFbUsage wraps hgmlVgpuInstanceGetFbUsage.
func VgpuInstanceGetFbUsage(vi0 VgpuInstanceHandle) (uint64, Status) {
	var oA1 C.ulonglong
	ret := status(C.w_hgmlVgpuInstanceGetFbUsage(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint64(oA1), ret
}

// VgpuInstanceGetFrameRateLimit wraps hgmlVgpuInstanceGetFrameRateLimit.
func VgpuInstanceGetFrameRateLimit(vi0 VgpuInstanceHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuInstanceGetFrameRateLimit(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint(oA1), ret
}

// VgpuInstanceGetGpuInstanceID wraps hgmlVgpuInstanceGetGpuInstanceId.
func VgpuInstanceGetGpuInstanceID(vi0 VgpuInstanceHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuInstanceGetGpuInstanceId(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint(oA1), ret
}

// VgpuInstanceGetGpuPciID wraps hgmlVgpuInstanceGetGpuPciId.
func VgpuInstanceGetGpuPciID(vi0 VgpuInstanceHandle) (string, Status) {
	var szA2 C.uint
	bufA1 := make([]C.char, 256)
	szA2 = C.uint(len(bufA1))
	ret := status(C.w_hgmlVgpuInstanceGetGpuPciId(C.hgmlVgpuInstance_t(vi0), &bufA1[0], &szA2))
	return C.GoString(&bufA1[0]), ret
}

// VgpuInstanceGetLicenseStatus wraps hgmlVgpuInstanceGetLicenseStatus.
func VgpuInstanceGetLicenseStatus(vi0 VgpuInstanceHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuInstanceGetLicenseStatus(C.hgmlVgpuInstance_t(vi0), &oA1))
	return uint(oA1), ret
}

// VgpuInstanceGetMdevUUID wraps hgmlVgpuInstanceGetMdevUUID.
func VgpuInstanceGetMdevUUID(vi0 VgpuInstanceHandle, a2 uint) (string, Status) {
	bufA1 := make([]C.char, a2)
	ret := status(C.w_hgmlVgpuInstanceGetMdevUUID(C.hgmlVgpuInstance_t(vi0), &bufA1[0], C.uint(a2)))
	return C.GoString(&bufA1[0]), ret
}

// VgpuInstanceGetType wraps hgmlVgpuInstanceGetType.
func VgpuInstanceGetType(vi0 VgpuInstanceHandle) (VgpuTypeHandle, Status) {
	var oA1 C.hgmlVgpuTypeId_t
	ret := status(C.w_hgmlVgpuInstanceGetType(C.hgmlVgpuInstance_t(vi0), &oA1))
	return VgpuTypeHandle(oA1), ret
}

// VgpuInstanceGetUUID wraps hgmlVgpuInstanceGetUUID.
func VgpuInstanceGetUUID(vi0 VgpuInstanceHandle, a2 uint) (string, Status) {
	bufA1 := make([]C.char, a2)
	ret := status(C.w_hgmlVgpuInstanceGetUUID(C.hgmlVgpuInstance_t(vi0), &bufA1[0], C.uint(a2)))
	return C.GoString(&bufA1[0]), ret
}

// VgpuInstanceGetVMDriverVersion wraps hgmlVgpuInstanceGetVmDriverVersion.
func VgpuInstanceGetVMDriverVersion(vi0 VgpuInstanceHandle, a2 uint) (string, Status) {
	bufA1 := make([]C.char, a2)
	ret := status(C.w_hgmlVgpuInstanceGetVmDriverVersion(C.hgmlVgpuInstance_t(vi0), &bufA1[0], C.uint(a2)))
	return C.GoString(&bufA1[0]), ret
}

// VgpuInstanceGetVMID wraps hgmlVgpuInstanceGetVmID.
func VgpuInstanceGetVMID(vi0 VgpuInstanceHandle, a2 uint) (string, uint32, Status) {
	bufA1 := make([]C.char, a2)
	var oA3 C.hgmlVgpuVmIdType_t
	ret := status(C.w_hgmlVgpuInstanceGetVmID(C.hgmlVgpuInstance_t(vi0), &bufA1[0], C.uint(a2), &oA3))
	return C.GoString(&bufA1[0]), uint32(oA3), ret
}

// VgpuInstanceSetEncoderCapacity wraps hgmlVgpuInstanceSetEncoderCapacity.
func VgpuInstanceSetEncoderCapacity(vi0 VgpuInstanceHandle, a1 uint) Status {
	return status(C.w_hgmlVgpuInstanceSetEncoderCapacity(C.hgmlVgpuInstance_t(vi0), C.uint(a1)))
}

// VgpuTypeGetCapabilities wraps hgmlVgpuTypeGetCapabilities.
func VgpuTypeGetCapabilities(vt0 VgpuTypeHandle, e1 uint32) (uint, Status) {
	var oA2 C.uint
	ret := status(C.w_hgmlVgpuTypeGetCapabilities(C.hgmlVgpuTypeId_t(vt0), C.hgmlVgpuCapability_t(e1), &oA2))
	return uint(oA2), ret
}

// VgpuTypeGetClass wraps hgmlVgpuTypeGetClass.
func VgpuTypeGetClass(vt0 VgpuTypeHandle) (string, Status) {
	var szA2 C.uint
	bufA1 := make([]C.char, 256)
	szA2 = C.uint(len(bufA1))
	ret := status(C.w_hgmlVgpuTypeGetClass(C.hgmlVgpuTypeId_t(vt0), &bufA1[0], &szA2))
	return C.GoString(&bufA1[0]), ret
}

// VgpuTypeGetDeviceID wraps hgmlVgpuTypeGetDeviceID.
func VgpuTypeGetDeviceID(vt0 VgpuTypeHandle) (uint64, uint64, Status) {
	var oA1 C.ulonglong
	var oA2 C.ulonglong
	ret := status(C.w_hgmlVgpuTypeGetDeviceID(C.hgmlVgpuTypeId_t(vt0), &oA1, &oA2))
	return uint64(oA1), uint64(oA2), ret
}

// VgpuTypeGetFrameRateLimit wraps hgmlVgpuTypeGetFrameRateLimit.
func VgpuTypeGetFrameRateLimit(vt0 VgpuTypeHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuTypeGetFrameRateLimit(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint(oA1), ret
}

// VgpuTypeGetFramebufferSize wraps hgmlVgpuTypeGetFramebufferSize.
func VgpuTypeGetFramebufferSize(vt0 VgpuTypeHandle) (uint64, Status) {
	var oA1 C.ulonglong
	ret := status(C.w_hgmlVgpuTypeGetFramebufferSize(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint64(oA1), ret
}

// VgpuTypeGetGpuInstanceProfileID wraps hgmlVgpuTypeGetGpuInstanceProfileId.
func VgpuTypeGetGpuInstanceProfileID(vt0 VgpuTypeHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuTypeGetGpuInstanceProfileId(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint(oA1), ret
}

// VgpuTypeGetLicense wraps hgmlVgpuTypeGetLicense.
func VgpuTypeGetLicense(vt0 VgpuTypeHandle, a2 uint) (string, Status) {
	bufA1 := make([]C.char, a2)
	ret := status(C.w_hgmlVgpuTypeGetLicense(C.hgmlVgpuTypeId_t(vt0), &bufA1[0], C.uint(a2)))
	return C.GoString(&bufA1[0]), ret
}

// VgpuTypeGetMaxInstances wraps hgmlVgpuTypeGetMaxInstances.
func VgpuTypeGetMaxInstances(d0 DeviceHandle, vt1 VgpuTypeHandle) (uint, Status) {
	var oA2 C.uint
	ret := status(C.w_hgmlVgpuTypeGetMaxInstances(cDevice(d0), C.hgmlVgpuTypeId_t(vt1), &oA2))
	return uint(oA2), ret
}

// VgpuTypeGetMaxInstancesPerVM wraps hgmlVgpuTypeGetMaxInstancesPerVm.
func VgpuTypeGetMaxInstancesPerVM(vt0 VgpuTypeHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuTypeGetMaxInstancesPerVm(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint(oA1), ret
}

// VgpuTypeGetName wraps hgmlVgpuTypeGetName.
func VgpuTypeGetName(vt0 VgpuTypeHandle) (string, Status) {
	var szA2 C.uint
	bufA1 := make([]C.char, 256)
	szA2 = C.uint(len(bufA1))
	ret := status(C.w_hgmlVgpuTypeGetName(C.hgmlVgpuTypeId_t(vt0), &bufA1[0], &szA2))
	return C.GoString(&bufA1[0]), ret
}

// VgpuTypeGetNumDisplayHeads wraps hgmlVgpuTypeGetNumDisplayHeads.
func VgpuTypeGetNumDisplayHeads(vt0 VgpuTypeHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuTypeGetNumDisplayHeads(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint(oA1), ret
}

// VgpuTypeGetRemainingCapacity wraps hgmlVgpuTypeGetRemainingCapacity.
func VgpuTypeGetRemainingCapacity(vt0 VgpuTypeHandle) (uint, Status) {
	var oA1 C.uint
	ret := status(C.w_hgmlVgpuTypeGetRemainingCapacity(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint(oA1), ret
}

// VgpuTypeGetResolution wraps hgmlVgpuTypeGetResolution.
func VgpuTypeGetResolution(vt0 VgpuTypeHandle, a1 uint) (uint, uint, Status) {
	var oA2 C.uint
	var oA3 C.uint
	ret := status(C.w_hgmlVgpuTypeGetResolution(C.hgmlVgpuTypeId_t(vt0), C.uint(a1), &oA2, &oA3))
	return uint(oA2), uint(oA3), ret
}

// VgpuTypeGetVgpuProfileID wraps hgmlVgpuTypeGetVgpuProfileId.
func VgpuTypeGetVgpuProfileID(vt0 VgpuTypeHandle) (uint32, Status) {
	var oA1 C.hgmlVgpuProfileId_t
	ret := status(C.w_hgmlVgpuTypeGetVgpuProfileId(C.hgmlVgpuTypeId_t(vt0), &oA1))
	return uint32(oA1), ret
}
