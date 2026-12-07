/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// EventData is one device event (hgmlEventData_t).
type EventData struct {
	Device            DeviceHandle
	EventType         uint64
	EventData         uint64
	GpuInstanceID     uint32
	ComputeInstanceID uint32
}

func eventDataFromC(c *C.hgmlEventData_t) EventData {
	return EventData{
		Device:            goDevice(c.device),
		EventType:         uint64(c.eventType),
		EventData:         uint64(c.eventData),
		GpuInstanceID:     uint32(c.gpuInstanceId),
		ComputeInstanceID: uint32(c.computeInstanceId),
	}
}

// EventSetWait waits for an event on the set (hgmlEventSetWait), timeout in ms.
func EventSetWait(es EventSetHandle, timeoutMs uint) (EventData, Status) {
	var c C.hgmlEventData_t
	ret := status(C.w_hgmlEventSetWait(cEventSet(es), &c, C.uint(timeoutMs)))
	return eventDataFromC(&c), ret
}

// EventSetWaitV2 waits for an event on the set (hgmlEventSetWait_v2), timeout in ms.
func EventSetWaitV2(es EventSetHandle, timeoutMs uint) (EventData, Status) {
	var c C.hgmlEventData_t
	ret := status(C.w_hgmlEventSetWait_v2(cEventSet(es), &c, C.uint(timeoutMs)))
	return eventDataFromC(&c), ret
}
