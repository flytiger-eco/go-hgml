/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// valueDataFromC reads the hgmlValue_t union members via the clean-room accessors.
func valueDataFromC(v *C.hgmlValue_t) FieldValueData {
	return FieldValueData{
		DVal:   float64(C.hgml_bind_value_d(v)),
		SiVal:  int32(C.hgml_bind_value_si(v)),
		UIVal:  uint32(C.hgml_bind_value_ui(v)),
		UlVal:  uint64(C.hgml_bind_value_ul(v)),
		UllVal: uint64(C.hgml_bind_value_ull(v)),
		SllVal: int64(C.hgml_bind_value_sll(v)),
	}
}

// Sample is a device utilization sample (hgmlSample_t). SampleValue is a union;
// read the member selected by the returned value type.
type Sample struct {
	TimeStamp   uint64
	SampleValue FieldValueData
}

// DeviceGetSamples wraps hgmlDeviceGetSamples. It returns the sample value type
// and the samples since lastSeenTimeStamp.
func DeviceGetSamples(d DeviceHandle, samplingType uint32, lastSeenTimeStamp uint64) (uint32, []Sample, Status) {
	var vt C.hgmlValueType_t
	var count C.uint
	ret := status(C.w_hgmlDeviceGetSamples(cDevice(d), C.hgmlSamplingType_t(samplingType), C.ulonglong(lastSeenTimeStamp), &vt, &count, nil))
	if ret != OK && ret != InsufficientSize {
		return 0, nil, ret
	}
	n := int(count)
	if n == 0 {
		return uint32(vt), nil, ret
	}
	carr := make([]C.hgmlSample_t, n)
	ret = status(C.w_hgmlDeviceGetSamples(cDevice(d), C.hgmlSamplingType_t(samplingType), C.ulonglong(lastSeenTimeStamp), &vt, &count, &carr[0]))
	written := int(count)
	if written > n {
		written = n
	}
	out := make([]Sample, written)
	for i := 0; i < written; i++ {
		out[i] = Sample{TimeStamp: uint64(carr[i].timeStamp), SampleValue: valueDataFromC(&carr[i].sampleValue)}
	}
	return uint32(vt), out, ret
}

// ProcessUtilizationSample is per-process utilization (hgmlProcessUtilizationSample_t).
type ProcessUtilizationSample struct {
	PID       uint32
	TimeStamp uint64
	SmUtil    uint32
	MemUtil   uint32
	EncUtil   uint32
	DecUtil   uint32
}

// DeviceGetProcessUtilization wraps hgmlDeviceGetProcessUtilization. buf is the
// caller-allocated sample array; the returned int is the number written.
func DeviceGetProcessUtilization(d DeviceHandle, buf []ProcessUtilizationSample, lastSeenTimeStamp uint64) (int, Status) {
	n := len(buf)
	var carr []C.hgmlProcessUtilizationSample_t
	var count C.uint = C.uint(n)
	var ptr *C.hgmlProcessUtilizationSample_t
	if n > 0 {
		carr = make([]C.hgmlProcessUtilizationSample_t, n)
		ptr = &carr[0]
	}
	ret := status(C.w_hgmlDeviceGetProcessUtilization(cDevice(d), ptr, &count, C.ulonglong(lastSeenTimeStamp)))
	written := int(count)
	if written > n {
		written = n
	}
	for i := 0; i < written; i++ {
		buf[i] = ProcessUtilizationSample{
			PID: uint32(carr[i].pid), TimeStamp: uint64(carr[i].timeStamp),
			SmUtil: uint32(carr[i].smUtil), MemUtil: uint32(carr[i].memUtil),
			EncUtil: uint32(carr[i].encUtil), DecUtil: uint32(carr[i].decUtil),
		}
	}
	return written, ret
}

// VgpuInstanceUtilizationSample is per-vGPU utilization
// (hgmlVgpuInstanceUtilizationSample_t). The utilization fields are unions.
type VgpuInstanceUtilizationSample struct {
	VgpuInstance VgpuInstanceHandle
	TimeStamp    uint64
	SmUtil       FieldValueData
	MemUtil      FieldValueData
	EncUtil      FieldValueData
	DecUtil      FieldValueData
}

// DeviceGetVgpuUtilization wraps hgmlDeviceGetVgpuUtilization.
func DeviceGetVgpuUtilization(d DeviceHandle, lastSeenTimeStamp uint64) (uint32, []VgpuInstanceUtilizationSample, Status) {
	var vt C.hgmlValueType_t
	var count C.uint
	ret := status(C.w_hgmlDeviceGetVgpuUtilization(cDevice(d), C.ulonglong(lastSeenTimeStamp), &vt, &count, nil))
	if ret != OK && ret != InsufficientSize {
		return 0, nil, ret
	}
	n := int(count)
	if n == 0 {
		return uint32(vt), nil, ret
	}
	carr := make([]C.hgmlVgpuInstanceUtilizationSample_t, n)
	ret = status(C.w_hgmlDeviceGetVgpuUtilization(cDevice(d), C.ulonglong(lastSeenTimeStamp), &vt, &count, &carr[0]))
	written := int(count)
	if written > n {
		written = n
	}
	out := make([]VgpuInstanceUtilizationSample, written)
	for i := 0; i < written; i++ {
		out[i] = VgpuInstanceUtilizationSample{
			VgpuInstance: VgpuInstanceHandle(carr[i].vgpuInstance), TimeStamp: uint64(carr[i].timeStamp),
			SmUtil: valueDataFromC(&carr[i].smUtil), MemUtil: valueDataFromC(&carr[i].memUtil),
			EncUtil: valueDataFromC(&carr[i].encUtil), DecUtil: valueDataFromC(&carr[i].decUtil),
		}
	}
	return uint32(vt), out, ret
}

// VgpuProcessUtilizationSample is per-vGPU-process utilization
// (hgmlVgpuProcessUtilizationSample_t).
type VgpuProcessUtilizationSample struct {
	VgpuInstance VgpuInstanceHandle
	PID          uint32
	ProcessName  string
	TimeStamp    uint64
	SmUtil       uint32
	MemUtil      uint32
	EncUtil      uint32
	DecUtil      uint32
}

// DeviceGetVgpuProcessUtilization wraps hgmlDeviceGetVgpuProcessUtilization.
func DeviceGetVgpuProcessUtilization(d DeviceHandle, lastSeenTimeStamp uint64, buf []VgpuProcessUtilizationSample) (int, Status) {
	n := len(buf)
	var carr []C.hgmlVgpuProcessUtilizationSample_t
	var count C.uint = C.uint(n)
	var ptr *C.hgmlVgpuProcessUtilizationSample_t
	if n > 0 {
		carr = make([]C.hgmlVgpuProcessUtilizationSample_t, n)
		ptr = &carr[0]
	}
	ret := status(C.w_hgmlDeviceGetVgpuProcessUtilization(cDevice(d), C.ulonglong(lastSeenTimeStamp), &count, ptr))
	written := int(count)
	if written > n {
		written = n
	}
	for i := 0; i < written; i++ {
		buf[i] = VgpuProcessUtilizationSample{
			VgpuInstance: VgpuInstanceHandle(carr[i].vgpuInstance), PID: uint32(carr[i].pid),
			ProcessName: C.GoString(&carr[i].processName[0]), TimeStamp: uint64(carr[i].timeStamp),
			SmUtil: uint32(carr[i].smUtil), MemUtil: uint32(carr[i].memUtil),
			EncUtil: uint32(carr[i].encUtil), DecUtil: uint32(carr[i].decUtil),
		}
	}
	return written, ret
}
