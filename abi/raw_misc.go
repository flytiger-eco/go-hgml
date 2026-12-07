/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// ComputeInstanceGetInfo wraps the legacy hgmlComputeInstanceGetInfo.
func ComputeInstanceGetInfo(cs ComputeSliceHandle) (ComputeInstanceInfo, Status) {
	var info C.hgmlComputeInstanceInfo_t
	ret := status(C.w_hgmlComputeInstanceGetInfo(cComputeSlice(cs), &info))
	return ComputeInstanceInfo{
		ID:        uint32(info.id),
		ProfileID: uint32(info.profileId),
		Placement: ComputeInstancePlacement{Start: uint32(info.placement.start), Size: uint32(info.placement.size)},
	}, ret
}

// DeviceGetAttributes wraps the legacy hgmlDeviceGetAttributes.
func DeviceGetAttributes(d DeviceHandle) (DeviceAttributes, Status) {
	var a C.hgmlDeviceAttributes_t
	ret := status(C.w_hgmlDeviceGetAttributes(cDevice(d), &a))
	return DeviceAttributes{
		MultiprocessorCount:       uint32(a.multiprocessorCount),
		SharedCopyEngineCount:     uint32(a.sharedCopyEngineCount),
		SharedDecoderCount:        uint32(a.sharedDecoderCount),
		SharedEncoderCount:        uint32(a.sharedEncoderCount),
		SharedJpegCount:           uint32(a.sharedJpegCount),
		SharedOfaCount:            uint32(a.sharedOfaCount),
		GpuInstanceSliceCount:     uint32(a.gpuInstanceSliceCount),
		ComputeInstanceSliceCount: uint32(a.computeInstanceSliceCount),
		MemorySizeMB:              uint64(a.memorySizeMB),
	}, ret
}

// DeviceGetConfComputeProtectedMemoryUsage wraps hgmlDeviceGetConfComputeProtectedMemoryUsage.
func DeviceGetConfComputeProtectedMemoryUsage(d DeviceHandle) (MemoryInfo, Status) {
	var m C.hgmlMemory_t
	ret := status(C.w_hgmlDeviceGetConfComputeProtectedMemoryUsage(cDevice(d), &m))
	return MemoryInfo{Total: uint64(m.total), Free: uint64(m.free), Used: uint64(m.used)}, ret
}

// VgpuInstanceGetAccountingStats wraps hgmlVgpuInstanceGetAccountingStats.
func VgpuInstanceGetAccountingStats(vi VgpuInstanceHandle, pid uint) (AccountingStats, Status) {
	var a C.hgmlAccountingStats_t
	ret := status(C.w_hgmlVgpuInstanceGetAccountingStats(C.hgmlVgpuInstance_t(vi), C.uint(pid), &a))
	return AccountingStats{
		GPUUtilization:    uint32(a.gpuUtilization),
		MemoryUtilization: uint32(a.memoryUtilization),
		MaxMemoryUsage:    uint64(a.maxMemoryUsage),
		Time:              uint64(a.time),
		StartTime:         uint64(a.startTime),
		IsRunning:         a.isRunning != 0,
	}, ret
}

// DeviceGetGpuInstancePossiblePlacements wraps hgmlDeviceGetGpuInstancePossiblePlacements.
func DeviceGetGpuInstancePossiblePlacements(d DeviceHandle, profileID uint) ([]GpuInstancePlacement, Status) {
	ps, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGpuInstancePossiblePlacements(cDevice(d), C.uint(profileID), nil, c)
		},
		func(p *C.hgmlGpuInstancePlacement_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGpuInstancePossiblePlacements(cDevice(d), C.uint(profileID), p, c)
		},
	)
	return gpuPlacementsFromC(ps), ret
}

func gpuPlacementsFromC(ps []C.hgmlGpuInstancePlacement_t) []GpuInstancePlacement {
	out := make([]GpuInstancePlacement, len(ps))
	for i, p := range ps {
		out[i] = GpuInstancePlacement{Start: uint32(p.start), Size: uint32(p.size)}
	}
	return out
}

// DeviceGetGpuInstancePossiblePlacementsV2 wraps hgmlDeviceGetGpuInstancePossiblePlacements_v2.
func DeviceGetGpuInstancePossiblePlacementsV2(d DeviceHandle, profileID uint) ([]GpuInstancePlacement, Status) {
	ps, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGpuInstancePossiblePlacements_v2(cDevice(d), C.uint(profileID), nil, c)
		},
		func(p *C.hgmlGpuInstancePlacement_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGpuInstancePossiblePlacements_v2(cDevice(d), C.uint(profileID), p, c)
		},
	)
	return gpuPlacementsFromC(ps), ret
}

// GpuInstanceGetComputeInstancePossiblePlacements wraps hgmlGpuInstanceGetComputeInstancePossiblePlacements.
func GpuInstanceGetComputeInstancePossiblePlacements(g SliceHandle, profileID uint) ([]ComputeInstancePlacement, Status) {
	ps, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlGpuInstanceGetComputeInstancePossiblePlacements(cSlice(g), C.uint(profileID), nil, c)
		},
		func(p *C.hgmlComputeInstancePlacement_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlGpuInstanceGetComputeInstancePossiblePlacements(cSlice(g), C.uint(profileID), p, c)
		},
	)
	out := make([]ComputeInstancePlacement, len(ps))
	for i, p := range ps {
		out[i] = ComputeInstancePlacement{Start: uint32(p.start), Size: uint32(p.size)}
	}
	return out, ret
}

// GpuInstanceCreateComputeInstanceWithPlacement wraps hgmlGpuInstanceCreateComputeInstanceWithPlacement.
// Nil handle on non-OK (MF-6).
func GpuInstanceCreateComputeInstanceWithPlacement(g SliceHandle, profileID uint, placement ComputeInstancePlacement) (ComputeSliceHandle, Status) {
	p := C.hgmlComputeInstancePlacement_t{start: C.uint(placement.Start), size: C.uint(placement.Size)}
	var h C.hgmlComputeInstance_t
	ret := status(C.w_hgmlGpuInstanceCreateComputeInstanceWithPlacement(cSlice(g), C.uint(profileID), &p, &h))
	if ret != OK {
		return 0, ret
	}
	return goComputeSlice(h), ret
}

// ProcessInfoV1 is the legacy process info (hgmlProcessInfo_v1_t).
type ProcessInfoV1 struct {
	PID           uint32
	UsedGpuMemory uint64
}

func runningProcessesV1(sizeFn func(*C.uint) C.hgmlReturn_t, fillFn func(*C.hgmlProcessInfo_v1_t, *C.uint) C.hgmlReturn_t) ([]ProcessInfoV1, Status) {
	infos, ret := queryArray(sizeFn, fillFn)
	if ret != OK {
		return nil, ret
	}
	out := make([]ProcessInfoV1, len(infos))
	for i, p := range infos {
		out[i] = ProcessInfoV1{PID: uint32(p.pid), UsedGpuMemory: uint64(p.usedGpuMemory)}
	}
	return out, ret
}

func runningProcessesV2(sizeFn func(*C.uint) C.hgmlReturn_t, fillFn func(*C.hgmlProcessInfo_v2_t, *C.uint) C.hgmlReturn_t) ([]ProcessInfo, Status) {
	infos, ret := queryArray(sizeFn, fillFn)
	if ret != OK {
		return nil, ret
	}
	out := make([]ProcessInfo, len(infos))
	for i, p := range infos {
		out[i] = ProcessInfo{PID: uint32(p.pid), UsedGpuMemory: uint64(p.usedGpuMemory), GpuInstanceID: uint32(p.gpuInstanceId), ComputeInstanceID: uint32(p.computeInstanceId)}
	}
	return out, ret
}

// DeviceGetComputeRunningProcesses wraps the legacy hgmlDeviceGetComputeRunningProcesses.
func DeviceGetComputeRunningProcesses(d DeviceHandle) ([]ProcessInfoV1, Status) {
	return runningProcessesV1(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetComputeRunningProcesses(cDevice(d), c, nil) },
		func(p *C.hgmlProcessInfo_v1_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetComputeRunningProcesses(cDevice(d), c, p)
		})
}

// DeviceGetGraphicsRunningProcesses wraps the legacy hgmlDeviceGetGraphicsRunningProcesses.
func DeviceGetGraphicsRunningProcesses(d DeviceHandle) ([]ProcessInfoV1, Status) {
	return runningProcessesV1(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetGraphicsRunningProcesses(cDevice(d), c, nil) },
		func(p *C.hgmlProcessInfo_v1_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGraphicsRunningProcesses(cDevice(d), c, p)
		})
}

// DeviceGetMPSComputeRunningProcesses wraps the legacy hgmlDeviceGetMPSComputeRunningProcesses.
func DeviceGetMPSComputeRunningProcesses(d DeviceHandle) ([]ProcessInfoV1, Status) {
	return runningProcessesV1(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetMPSComputeRunningProcesses(cDevice(d), c, nil) },
		func(p *C.hgmlProcessInfo_v1_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetMPSComputeRunningProcesses(cDevice(d), c, p)
		})
}

// DeviceGetComputeRunningProcessesV2 wraps hgmlDeviceGetComputeRunningProcesses_v2.
func DeviceGetComputeRunningProcessesV2(d DeviceHandle) ([]ProcessInfo, Status) {
	return runningProcessesV2(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetComputeRunningProcesses_v2(cDevice(d), c, nil) },
		func(p *C.hgmlProcessInfo_v2_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetComputeRunningProcesses_v2(cDevice(d), c, p)
		})
}

// DeviceGetGraphicsRunningProcessesV2 wraps hgmlDeviceGetGraphicsRunningProcesses_v2.
func DeviceGetGraphicsRunningProcessesV2(d DeviceHandle) ([]ProcessInfo, Status) {
	return runningProcessesV2(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGraphicsRunningProcesses_v2(cDevice(d), c, nil)
		},
		func(p *C.hgmlProcessInfo_v2_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetGraphicsRunningProcesses_v2(cDevice(d), c, p)
		})
}

// DeviceGetMPSComputeRunningProcessesV2 wraps hgmlDeviceGetMPSComputeRunningProcesses_v2.
func DeviceGetMPSComputeRunningProcessesV2(d DeviceHandle) ([]ProcessInfo, Status) {
	return runningProcessesV2(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetMPSComputeRunningProcesses_v2(cDevice(d), c, nil)
		},
		func(p *C.hgmlProcessInfo_v2_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetMPSComputeRunningProcesses_v2(cDevice(d), c, p)
		})
}

// ConfComputeMemSizeInfo is protected/unprotected memory size (hgmlConfComputeMemSizeInfo_t).
type ConfComputeMemSizeInfo struct {
	ProtectedMemSizeKib   uint64
	UnprotectedMemSizeKib uint64
}

// DeviceGetConfComputeMemSizeInfo wraps hgmlDeviceGetConfComputeMemSizeInfo.
func DeviceGetConfComputeMemSizeInfo(d DeviceHandle) (ConfComputeMemSizeInfo, Status) {
	var c C.hgmlConfComputeMemSizeInfo_t
	ret := status(C.w_hgmlDeviceGetConfComputeMemSizeInfo(cDevice(d), &c))
	return ConfComputeMemSizeInfo{ProtectedMemSizeKib: uint64(c.protectedMemSizeKib), UnprotectedMemSizeKib: uint64(c.unprotectedMemSizeKib)}, ret
}

// ConfComputeSystemCaps is confidential-compute system caps (hgmlConfComputeSystemCaps_t).
type ConfComputeSystemCaps struct {
	CPUCaps  uint32
	GPUsCaps uint32
}

// SystemGetConfComputeCapabilities wraps hgmlSystemGetConfComputeCapabilities.
func SystemGetConfComputeCapabilities() (ConfComputeSystemCaps, Status) {
	var c C.hgmlConfComputeSystemCaps_t
	ret := status(C.w_hgmlSystemGetConfComputeCapabilities(&c))
	return ConfComputeSystemCaps{CPUCaps: uint32(c.cpuCaps), GPUsCaps: uint32(c.gpusCaps)}, ret
}

// ConfComputeSystemState is confidential-compute system state (hgmlConfComputeSystemState_t).
type ConfComputeSystemState struct {
	Environment  uint32
	CCFeature    uint32
	DevToolsMode uint32
}

// SystemGetConfComputeState wraps hgmlSystemGetConfComputeState.
func SystemGetConfComputeState() (ConfComputeSystemState, Status) {
	var c C.hgmlConfComputeSystemState_t
	ret := status(C.w_hgmlSystemGetConfComputeState(&c))
	return ConfComputeSystemState{Environment: uint32(c.environment), CCFeature: uint32(c.ccFeature), DevToolsMode: uint32(c.devToolsMode)}, ret
}

// FBCStats is frame-buffer capture stats (hgmlFBCStats_t).
type FBCStats struct {
	SessionsCount  uint32
	AverageFPS     uint32
	AverageLatency uint32
}

func fbcStatsFromC(c *C.hgmlFBCStats_t) FBCStats {
	return FBCStats{SessionsCount: uint32(c.sessionsCount), AverageFPS: uint32(c.averageFPS), AverageLatency: uint32(c.averageLatency)}
}

// DeviceGetFBCStats wraps hgmlDeviceGetFBCStats.
func DeviceGetFBCStats(d DeviceHandle) (FBCStats, Status) {
	var c C.hgmlFBCStats_t
	ret := status(C.w_hgmlDeviceGetFBCStats(cDevice(d), &c))
	return fbcStatsFromC(&c), ret
}

// VgpuInstanceGetFBCStats wraps hgmlVgpuInstanceGetFBCStats.
func VgpuInstanceGetFBCStats(vi VgpuInstanceHandle) (FBCStats, Status) {
	var c C.hgmlFBCStats_t
	ret := status(C.w_hgmlVgpuInstanceGetFBCStats(C.hgmlVgpuInstance_t(vi), &c))
	return fbcStatsFromC(&c), ret
}

// RowRemapperHistogramValues is the row-remapper histogram (hgmlRowRemapperHistogramValues_t).
type RowRemapperHistogramValues struct {
	Max     uint32
	High    uint32
	Partial uint32
	Low     uint32
	None    uint32
}

// DeviceGetRowRemapperHistogram wraps hgmlDeviceGetRowRemapperHistogram.
func DeviceGetRowRemapperHistogram(d DeviceHandle) (RowRemapperHistogramValues, Status) {
	var c C.hgmlRowRemapperHistogramValues_t
	ret := status(C.w_hgmlDeviceGetRowRemapperHistogram(cDevice(d), &c))
	return RowRemapperHistogramValues{Max: uint32(c.max), High: uint32(c.high), Partial: uint32(c.partial), Low: uint32(c.low), None: uint32(c.none)}, ret
}

// VgpuVersion is a vGPU version range (hgmlVgpuVersion_t).
type VgpuVersion struct {
	MinVersion uint32
	MaxVersion uint32
}

// GetVgpuVersion wraps hgmlGetVgpuVersion.
func GetVgpuVersion() (supported, current VgpuVersion, ret Status) {
	var s, c C.hgmlVgpuVersion_t
	ret = status(C.w_hgmlGetVgpuVersion(&s, &c))
	return VgpuVersion{MinVersion: uint32(s.minVersion), MaxVersion: uint32(s.maxVersion)},
		VgpuVersion{MinVersion: uint32(c.minVersion), MaxVersion: uint32(c.maxVersion)}, ret
}

// SetVgpuVersion wraps hgmlSetVgpuVersion.
func SetVgpuVersion(v VgpuVersion) Status {
	c := C.hgmlVgpuVersion_t{minVersion: C.uint(v.MinVersion), maxVersion: C.uint(v.MaxVersion)}
	return status(C.w_hgmlSetVgpuVersion(&c))
}

// BlacklistDeviceInfo is a blacklisted device (hgmlBlacklistDeviceInfo_t).
type BlacklistDeviceInfo struct {
	PCIInfo PciInfo
	UUID    string
}

// GetBlacklistDeviceInfoByIndex wraps hgmlGetBlacklistDeviceInfoByIndex.
func GetBlacklistDeviceInfoByIndex(index uint) (BlacklistDeviceInfo, Status) {
	var c C.hgmlBlacklistDeviceInfo_t
	ret := status(C.w_hgmlGetBlacklistDeviceInfoByIndex(C.uint(index), &c))
	return BlacklistDeviceInfo{PCIInfo: pciInfoFromC(&c.pciInfo), UUID: C.GoString(&c.uuid[0])}, ret
}

// ExcludedDeviceInfo is an excluded device (hgmlExcludedDeviceInfo_t).
type ExcludedDeviceInfo struct {
	PCIInfo PciInfo
	UUID    string
}

// GetExcludedDeviceInfoByIndex wraps hgmlGetExcludedDeviceInfoByIndex.
func GetExcludedDeviceInfoByIndex(index uint) (ExcludedDeviceInfo, Status) {
	var c C.hgmlExcludedDeviceInfo_t
	ret := status(C.w_hgmlGetExcludedDeviceInfoByIndex(C.uint(index), &c))
	return ExcludedDeviceInfo{PCIInfo: pciInfoFromC(&c.pciInfo), UUID: C.GoString(&c.uuid[0])}, ret
}
