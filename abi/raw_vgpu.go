/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// VgpuMetadata is the vGPU guest metadata (hgmlVgpuMetadata_t).
type VgpuMetadata struct {
	Version                uint32
	Revision               uint32
	GuestInfoState         uint32
	GuestDriverVersion     string
	HostDriverVersion      string
	Reserved               [6]uint32
	VgpuVirtualizationCaps uint32
	GuestVgpuVersion       uint32
	OpaqueDataSize         uint32
	OpaqueData             []byte
}

func vgpuMetadataFromC(c *C.hgmlVgpuMetadata_t) VgpuMetadata {
	m := VgpuMetadata{
		Version: uint32(c.version), Revision: uint32(c.revision),
		GuestInfoState:         uint32(c.guestInfoState),
		GuestDriverVersion:     C.GoString(&c.guestDriverVersion[0]),
		HostDriverVersion:      C.GoString(&c.hostDriverVersion[0]),
		VgpuVirtualizationCaps: uint32(c.vgpuVirtualizationCaps),
		GuestVgpuVersion:       uint32(c.guestVgpuVersion),
		OpaqueDataSize:         uint32(c.opaqueDataSize),
	}
	for i := range c.reserved {
		m.Reserved[i] = uint32(c.reserved[i])
	}
	m.OpaqueData = []byte(C.GoStringN(&c.opaqueData[0], C.int(len(c.opaqueData))))
	return m
}

// VgpuInstanceGetMetadata wraps hgmlVgpuInstanceGetMetadata.
func VgpuInstanceGetMetadata(vi VgpuInstanceHandle) (VgpuMetadata, Status) {
	var c C.hgmlVgpuMetadata_t
	c.version = C.uint(C.sizeof_hgmlVgpuMetadata_t | (1 << 24))
	var size C.uint = C.uint(C.sizeof_hgmlVgpuMetadata_t)
	ret := status(C.w_hgmlVgpuInstanceGetMetadata(C.hgmlVgpuInstance_t(vi), &c, &size))
	return vgpuMetadataFromC(&c), ret
}

// VgpuPgpuMetadata is the physical-GPU vGPU host metadata (hgmlVgpuPgpuMetadata_t).
type VgpuPgpuMetadata struct {
	Version                uint32
	Revision               uint32
	HostDriverVersion      string
	PgpuVirtualizationCaps uint32
	Reserved               [5]uint32
	HostSupportedVgpuRange VgpuVersion
	OpaqueDataSize         uint32
	OpaqueData             []byte
}

func vgpuPgpuMetadataFromC(c *C.hgmlVgpuPgpuMetadata_t) VgpuPgpuMetadata {
	m := VgpuPgpuMetadata{
		Version: uint32(c.version), Revision: uint32(c.revision),
		HostDriverVersion:      C.GoString(&c.hostDriverVersion[0]),
		PgpuVirtualizationCaps: uint32(c.pgpuVirtualizationCaps),
		HostSupportedVgpuRange: VgpuVersion{MinVersion: uint32(c.hostSupportedVgpuRange.minVersion), MaxVersion: uint32(c.hostSupportedVgpuRange.maxVersion)},
		OpaqueDataSize:         uint32(c.opaqueDataSize),
	}
	for i := range c.reserved {
		m.Reserved[i] = uint32(c.reserved[i])
	}
	m.OpaqueData = []byte(C.GoStringN(&c.opaqueData[0], C.int(len(c.opaqueData))))
	return m
}

// DeviceGetVgpuMetadata wraps hgmlDeviceGetVgpuMetadata.
func DeviceGetVgpuMetadata(d DeviceHandle) (VgpuPgpuMetadata, Status) {
	var c C.hgmlVgpuPgpuMetadata_t
	c.version = C.uint(C.sizeof_hgmlVgpuPgpuMetadata_t | (1 << 24))
	var size C.uint = C.uint(C.sizeof_hgmlVgpuPgpuMetadata_t)
	ret := status(C.w_hgmlDeviceGetVgpuMetadata(cDevice(d), &c, &size))
	return vgpuPgpuMetadataFromC(&c), ret
}

// VgpuPgpuCompatibility is the vGPU/physical-GPU compatibility result
// (hgmlVgpuPgpuCompatibility_t).
type VgpuPgpuCompatibility struct {
	VgpuVMCompatibility    uint32
	CompatibilityLimitCode uint32
}

// GetVgpuCompatibility wraps hgmlGetVgpuCompatibility.
func GetVgpuCompatibility(vgpu VgpuMetadata, pgpu VgpuPgpuMetadata) (VgpuPgpuCompatibility, Status) {
	var cv C.hgmlVgpuMetadata_t
	cv.version = C.uint(vgpu.Version)
	cv.revision = C.uint(vgpu.Revision)
	cv.guestInfoState = C.hgmlVgpuGuestInfoState_t(vgpu.GuestInfoState)
	ccharCopy(cv.guestDriverVersion[:], vgpu.GuestDriverVersion)
	ccharCopy(cv.hostDriverVersion[:], vgpu.HostDriverVersion)
	cv.vgpuVirtualizationCaps = C.uint(vgpu.VgpuVirtualizationCaps)
	cv.guestVgpuVersion = C.uint(vgpu.GuestVgpuVersion)
	var cp C.hgmlVgpuPgpuMetadata_t
	cp.version = C.uint(pgpu.Version)
	cp.revision = C.uint(pgpu.Revision)
	ccharCopy(cp.hostDriverVersion[:], pgpu.HostDriverVersion)
	cp.pgpuVirtualizationCaps = C.uint(pgpu.PgpuVirtualizationCaps)
	cp.hostSupportedVgpuRange.minVersion = C.uint(pgpu.HostSupportedVgpuRange.MinVersion)
	cp.hostSupportedVgpuRange.maxVersion = C.uint(pgpu.HostSupportedVgpuRange.MaxVersion)
	var out C.hgmlVgpuPgpuCompatibility_t
	ret := status(C.w_hgmlGetVgpuCompatibility(&cv, &cp, &out))
	return VgpuPgpuCompatibility{VgpuVMCompatibility: uint32(out.vgpuVmCompatibility), CompatibilityLimitCode: uint32(out.compatibilityLimitCode)}, ret
}

// VgpuLicenseExpiry is the vGPU license expiry (hgmlVgpuLicenseExpiry_t).
type VgpuLicenseExpiry struct {
	Year   uint32
	Month  uint16
	Day    uint16
	Hour   uint16
	Min    uint16
	Sec    uint16
	Status uint8
}

// VgpuLicenseInfo is the vGPU license info (hgmlVgpuLicenseInfo_t).
type VgpuLicenseInfo struct {
	IsLicensed    uint8
	LicenseExpiry VgpuLicenseExpiry
	CurrentState  uint32
}

func vgpuLicenseInfoFromC(c *C.hgmlVgpuLicenseInfo_t) VgpuLicenseInfo {
	return VgpuLicenseInfo{
		IsLicensed: uint8(c.isLicensed),
		LicenseExpiry: VgpuLicenseExpiry{
			Year: uint32(c.licenseExpiry.year), Month: uint16(c.licenseExpiry.month),
			Day: uint16(c.licenseExpiry.day), Hour: uint16(c.licenseExpiry.hour),
			Min: uint16(c.licenseExpiry.min), Sec: uint16(c.licenseExpiry.sec),
			Status: uint8(c.licenseExpiry.status),
		},
		CurrentState: uint32(c.currentState),
	}
}

// VgpuInstanceGetLicenseInfo wraps the legacy hgmlVgpuInstanceGetLicenseInfo.
func VgpuInstanceGetLicenseInfo(vi VgpuInstanceHandle) (VgpuLicenseInfo, Status) {
	var c C.hgmlVgpuLicenseInfo_t
	ret := status(C.w_hgmlVgpuInstanceGetLicenseInfo(C.hgmlVgpuInstance_t(vi), &c))
	return vgpuLicenseInfoFromC(&c), ret
}

// VgpuInstanceGetLicenseInfoV2 wraps hgmlVgpuInstanceGetLicenseInfo_v2.
func VgpuInstanceGetLicenseInfoV2(vi VgpuInstanceHandle) (VgpuLicenseInfo, Status) {
	var c C.hgmlVgpuLicenseInfo_t
	ret := status(C.w_hgmlVgpuInstanceGetLicenseInfo_v2(C.hgmlVgpuInstance_t(vi), &c))
	return vgpuLicenseInfoFromC(&c), ret
}

// VgpuSchedulerCapabilities is the vGPU scheduler capabilities
// (hgmlVgpuSchedulerCapabilities_t).
type VgpuSchedulerCapabilities struct {
	SupportedSchedulers [3]uint32
	MaxTimeslice        uint32
	MinTimeslice        uint32
	IsArrModeSupported  uint32
	MaxFrequencyForARR  uint32
	MinFrequencyForARR  uint32
	MaxAvgFactorForARR  uint32
	MinAvgFactorForARR  uint32
}

// DeviceGetVgpuSchedulerCapabilities wraps hgmlDeviceGetVgpuSchedulerCapabilities.
func DeviceGetVgpuSchedulerCapabilities(d DeviceHandle) (VgpuSchedulerCapabilities, Status) {
	var c C.hgmlVgpuSchedulerCapabilities_t
	ret := status(C.w_hgmlDeviceGetVgpuSchedulerCapabilities(cDevice(d), &c))
	out := VgpuSchedulerCapabilities{
		MaxTimeslice: uint32(c.maxTimeslice), MinTimeslice: uint32(c.minTimeslice),
		IsArrModeSupported: uint32(c.isArrModeSupported),
		MaxFrequencyForARR: uint32(c.maxFrequencyForARR), MinFrequencyForARR: uint32(c.minFrequencyForARR),
		MaxAvgFactorForARR: uint32(c.maxAvgFactorForARR), MinAvgFactorForARR: uint32(c.minAvgFactorForARR),
	}
	for i := range c.supportedSchedulers {
		out.SupportedSchedulers[i] = uint32(c.supportedSchedulers[i])
	}
	return out, ret
}

// VgpuSchedulerParams is the vGPU scheduler parameter union
// (hgmlVgpuSchedulerParams_t). In ARR mode AvgFactor+Timeslice apply; otherwise
// Timeslice applies.
type VgpuSchedulerParams struct {
	AvgFactor uint32
	Timeslice uint32
}

// VgpuSchedulerGetState is the vGPU scheduler state (hgmlVgpuSchedulerGetState_t).
type VgpuSchedulerGetState struct {
	SchedulerPolicy uint32
	ArrMode         uint32
	SchedulerParams VgpuSchedulerParams
}

// DeviceGetVgpuSchedulerState wraps hgmlDeviceGetVgpuSchedulerState.
func DeviceGetVgpuSchedulerState(d DeviceHandle) (VgpuSchedulerGetState, Status) {
	var c C.hgmlVgpuSchedulerGetState_t
	ret := status(C.w_hgmlDeviceGetVgpuSchedulerState(cDevice(d), &c))
	return VgpuSchedulerGetState{
		SchedulerPolicy: uint32(c.schedulerPolicy), ArrMode: uint32(c.arrMode),
		SchedulerParams: VgpuSchedulerParams{
			AvgFactor: uint32(C.hgml_bind_sched_params_avg_factor(&c.schedulerParams)),
			Timeslice: uint32(C.hgml_bind_sched_params_timeslice(&c.schedulerParams)),
		},
	}, ret
}

// VgpuSchedulerSetState is the vGPU scheduler state to set
// (hgmlVgpuSchedulerSetState_t). When EnableARRMode is non-zero, AvgFactor and
// Frequency apply; otherwise Timeslice applies.
type VgpuSchedulerSetState struct {
	SchedulerPolicy uint32
	EnableARRMode   uint32
	AvgFactor       uint32
	Frequency       uint32
	Timeslice       uint32
}

// DeviceSetVgpuSchedulerState wraps hgmlDeviceSetVgpuSchedulerState.
func DeviceSetVgpuSchedulerState(d DeviceHandle, s VgpuSchedulerSetState) Status {
	var c C.hgmlVgpuSchedulerSetState_t
	c.schedulerPolicy = C.uint(s.SchedulerPolicy)
	c.enableARRMode = C.uint(s.EnableARRMode)
	if s.EnableARRMode != 0 {
		C.hgml_bind_sched_set_params_set_arr(&c.schedulerParams, C.uint(s.AvgFactor), C.uint(s.Frequency))
	} else {
		C.hgml_bind_sched_set_params_set_ts(&c.schedulerParams, C.uint(s.Timeslice))
	}
	return status(C.w_hgmlDeviceSetVgpuSchedulerState(cDevice(d), &c))
}

// VgpuSchedulerLogEntry is one vGPU scheduler log entry (hgmlVgpuSchedulerLogEntry_t).
type VgpuSchedulerLogEntry struct {
	Timestamp                uint64
	TimeRunTotal             uint64
	TimeRun                  uint64
	SwRunlistID              uint32
	TargetTimeSlice          uint64
	CumulativePreemptionTime uint64
}

// VgpuSchedulerLog is the vGPU scheduler log (hgmlVgpuSchedulerLog_t).
type VgpuSchedulerLog struct {
	EngineID        uint32
	SchedulerPolicy uint32
	ArrMode         uint32
	SchedulerParams VgpuSchedulerParams
	EntriesCount    uint32
	LogEntries      []VgpuSchedulerLogEntry
}

// DeviceGetVgpuSchedulerLog wraps hgmlDeviceGetVgpuSchedulerLog.
func DeviceGetVgpuSchedulerLog(d DeviceHandle) (VgpuSchedulerLog, Status) {
	var c C.hgmlVgpuSchedulerLog_t
	ret := status(C.w_hgmlDeviceGetVgpuSchedulerLog(cDevice(d), &c))
	out := VgpuSchedulerLog{
		EngineID: uint32(c.engineId), SchedulerPolicy: uint32(c.schedulerPolicy), ArrMode: uint32(c.arrMode),
		SchedulerParams: VgpuSchedulerParams{
			AvgFactor: uint32(C.hgml_bind_sched_params_avg_factor(&c.schedulerParams)),
			Timeslice: uint32(C.hgml_bind_sched_params_timeslice(&c.schedulerParams)),
		},
		EntriesCount: uint32(c.entriesCount),
	}
	n := int(c.entriesCount)
	if n > len(c.logEntries) {
		n = len(c.logEntries)
	}
	for i := 0; i < n; i++ {
		out.LogEntries = append(out.LogEntries, VgpuSchedulerLogEntry{
			Timestamp: uint64(c.logEntries[i].timestamp), TimeRunTotal: uint64(c.logEntries[i].timeRunTotal),
			TimeRun: uint64(c.logEntries[i].timeRun), SwRunlistID: uint32(c.logEntries[i].swRunlistId),
			TargetTimeSlice: uint64(c.logEntries[i].targetTimeSlice), CumulativePreemptionTime: uint64(c.logEntries[i].cumulativePreemptionTime),
		})
	}
	return out, ret
}

// GpuDynamicPstatesInfo is the dynamic P-states utilization info
// (hgmlGpuDynamicPstatesInfo_t).
type GpuDynamicPstatesInfo struct {
	Flags       uint32
	Utilization []GpuDynamicPstateUtilization
}

// GpuDynamicPstateUtilization is one utilization domain entry.
type GpuDynamicPstateUtilization struct {
	IsPresent    uint32
	Percentage   uint32
	IncThreshold uint32
	DecThreshold uint32
}

// DeviceGetDynamicPstatesInfo wraps hgmlDeviceGetDynamicPstatesInfo.
func DeviceGetDynamicPstatesInfo(d DeviceHandle) (GpuDynamicPstatesInfo, Status) {
	var c C.hgmlGpuDynamicPstatesInfo_t
	ret := status(C.w_hgmlDeviceGetDynamicPstatesInfo(cDevice(d), &c))
	out := GpuDynamicPstatesInfo{Flags: uint32(c.flags)}
	for i := range c.utilization {
		out.Utilization = append(out.Utilization, GpuDynamicPstateUtilization{
			IsPresent: uint32(c.utilization[i].bIsPresent), Percentage: uint32(c.utilization[i].percentage),
			IncThreshold: uint32(c.utilization[i].incThreshold), DecThreshold: uint32(c.utilization[i].decThreshold),
		})
	}
	return out, ret
}

// ClkMonFaultInfo is one clock-monitor fault entry (hgmlClkMonFaultInfo_t).
type ClkMonFaultInfo struct {
	ClkAPIDomain       uint32
	ClkDomainFaultMask uint32
}

// ClkMonStatus is the clock-monitor status (hgmlClkMonStatus_t).
type ClkMonStatus struct {
	GlobalStatus   uint32
	ClkMonListSize uint32
	ClkMonList     []ClkMonFaultInfo
}

// DeviceGetClkMonStatus wraps hgmlDeviceGetClkMonStatus.
func DeviceGetClkMonStatus(d DeviceHandle) (ClkMonStatus, Status) {
	var c C.hgmlClkMonStatus_t
	ret := status(C.w_hgmlDeviceGetClkMonStatus(cDevice(d), &c))
	out := ClkMonStatus{GlobalStatus: uint32(c.bGlobalStatus), ClkMonListSize: uint32(c.clkMonListSize)}
	n := int(c.clkMonListSize)
	if n > len(c.clkMonList) {
		n = len(c.clkMonList)
	}
	for i := 0; i < n; i++ {
		out.ClkMonList = append(out.ClkMonList, ClkMonFaultInfo{
			ClkAPIDomain: uint32(c.clkMonList[i].clkApiDomain), ClkDomainFaultMask: uint32(c.clkMonList[i].clkDomainFaultMask),
		})
	}
	return out, ret
}
