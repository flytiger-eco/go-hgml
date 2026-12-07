/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// EncoderSessionInfo is one encoder session (hgmlEncoderSessionInfo_t).
type EncoderSessionInfo struct {
	SessionID      uint32
	PID            uint32
	VgpuInstance   VgpuInstanceHandle
	CodecType      uint32
	HResolution    uint32
	VResolution    uint32
	AverageFps     uint32
	AverageLatency uint32
}

func encoderSessionsFromC(cs []C.hgmlEncoderSessionInfo_t) []EncoderSessionInfo {
	out := make([]EncoderSessionInfo, len(cs))
	for i, c := range cs {
		out[i] = EncoderSessionInfo{
			SessionID: uint32(c.sessionId), PID: uint32(c.pid),
			VgpuInstance: VgpuInstanceHandle(c.vgpuInstance), CodecType: uint32(c.codecType),
			HResolution: uint32(c.hResolution), VResolution: uint32(c.vResolution),
			AverageFps: uint32(c.averageFps), AverageLatency: uint32(c.averageLatency),
		}
	}
	return out
}

// DeviceGetEncoderSessions wraps hgmlDeviceGetEncoderSessions.
func DeviceGetEncoderSessions(d DeviceHandle) ([]EncoderSessionInfo, Status) {
	cs, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetEncoderSessions(cDevice(d), c, nil) },
		func(p *C.hgmlEncoderSessionInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetEncoderSessions(cDevice(d), c, p)
		})
	return encoderSessionsFromC(cs), ret
}

// VgpuInstanceGetEncoderSessions wraps hgmlVgpuInstanceGetEncoderSessions.
func VgpuInstanceGetEncoderSessions(vi VgpuInstanceHandle) ([]EncoderSessionInfo, Status) {
	cs, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlVgpuInstanceGetEncoderSessions(C.hgmlVgpuInstance_t(vi), c, nil)
		},
		func(p *C.hgmlEncoderSessionInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlVgpuInstanceGetEncoderSessions(C.hgmlVgpuInstance_t(vi), c, p)
		})
	return encoderSessionsFromC(cs), ret
}

// FBCSessionInfo is one frame-buffer capture session (hgmlFBCSessionInfo_t).
type FBCSessionInfo struct {
	SessionID      uint32
	PID            uint32
	VgpuInstance   VgpuInstanceHandle
	DisplayOrdinal uint32
	SessionType    uint32
	SessionFlags   uint32
	HMaxResolution uint32
	VMaxResolution uint32
	HResolution    uint32
	VResolution    uint32
	AverageFPS     uint32
	AverageLatency uint32
}

func fbcSessionsFromC(cs []C.hgmlFBCSessionInfo_t) []FBCSessionInfo {
	out := make([]FBCSessionInfo, len(cs))
	for i, c := range cs {
		out[i] = FBCSessionInfo{
			SessionID: uint32(c.sessionId), PID: uint32(c.pid),
			VgpuInstance: VgpuInstanceHandle(c.vgpuInstance), DisplayOrdinal: uint32(c.displayOrdinal),
			SessionType: uint32(c.sessionType), SessionFlags: uint32(c.sessionFlags),
			HMaxResolution: uint32(c.hMaxResolution), VMaxResolution: uint32(c.vMaxResolution),
			HResolution: uint32(c.hResolution), VResolution: uint32(c.vResolution),
			AverageFPS: uint32(c.averageFPS), AverageLatency: uint32(c.averageLatency),
		}
	}
	return out
}

// DeviceGetFBCSessions wraps hgmlDeviceGetFBCSessions.
func DeviceGetFBCSessions(d DeviceHandle) ([]FBCSessionInfo, Status) {
	cs, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t { return C.w_hgmlDeviceGetFBCSessions(cDevice(d), c, nil) },
		func(p *C.hgmlFBCSessionInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlDeviceGetFBCSessions(cDevice(d), c, p)
		})
	return fbcSessionsFromC(cs), ret
}

// VgpuInstanceGetFBCSessions wraps hgmlVgpuInstanceGetFBCSessions.
func VgpuInstanceGetFBCSessions(vi VgpuInstanceHandle) ([]FBCSessionInfo, Status) {
	cs, ret := queryArray(
		func(c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlVgpuInstanceGetFBCSessions(C.hgmlVgpuInstance_t(vi), c, nil)
		},
		func(p *C.hgmlFBCSessionInfo_t, c *C.uint) C.hgmlReturn_t {
			return C.w_hgmlVgpuInstanceGetFBCSessions(C.hgmlVgpuInstance_t(vi), c, p)
		})
	return fbcSessionsFromC(cs), ret
}
