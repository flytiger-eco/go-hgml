/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// FieldValueData mirrors the hgmlValue_t union. The members share storage; the
// caller reads the one selected by FieldValue.ValueType (hgmlValueType_t).
type FieldValueData struct {
	DVal   float64
	SiVal  int32
	UIVal  uint32
	UlVal  uint64
	UllVal uint64
	SllVal int64
}

// FieldValue is one field-value telemetry sample (hgmlFieldValue_t).
type FieldValue struct {
	FieldID     uint32
	ScopeID     uint32
	Timestamp   int64
	LatencyUsec int64
	ValueType   uint32
	Return      Status
	Value       FieldValueData
}

func fieldValueFromC(c *C.hgmlFieldValue_t) FieldValue {
	return FieldValue{
		FieldID:     uint32(c.fieldId),
		ScopeID:     uint32(c.scopeId),
		Timestamp:   int64(c.timestamp),
		LatencyUsec: int64(c.latencyUsec),
		ValueType:   uint32(c.valueType),
		Return:      status(c.hgmlReturn),
		Value: FieldValueData{
			DVal:   float64(C.hgml_bind_value_d(&c.value)),
			SiVal:  int32(C.hgml_bind_value_si(&c.value)),
			UIVal:  uint32(C.hgml_bind_value_ui(&c.value)),
			UlVal:  uint64(C.hgml_bind_value_ul(&c.value)),
			UllVal: uint64(C.hgml_bind_value_ull(&c.value)),
			SllVal: int64(C.hgml_bind_value_sll(&c.value)),
		},
	}
}

// DeviceGetFieldValues queries bulk field-value telemetry (hgmlDeviceGetFieldValues).
// The caller supplies the field IDs to query; the library fills each sample.
func DeviceGetFieldValues(d DeviceHandle, fieldIDs []int) ([]FieldValue, Status) {
	if len(fieldIDs) == 0 {
		return nil, OK
	}
	carr := make([]C.hgmlFieldValue_t, len(fieldIDs))
	for i, id := range fieldIDs {
		carr[i].fieldId = C.uint(id)
	}
	ret := status(C.w_hgmlDeviceGetFieldValues(cDevice(d), C.int(len(fieldIDs)), &carr[0]))
	out := make([]FieldValue, len(fieldIDs))
	for i := range carr {
		out[i] = fieldValueFromC(&carr[i])
	}
	return out, ret
}

// DeviceClearFieldValues clears the listed field values (hgmlDeviceClearFieldValues).
func DeviceClearFieldValues(d DeviceHandle, fieldIDs []int) Status {
	if len(fieldIDs) == 0 {
		return OK
	}
	carr := make([]C.hgmlFieldValue_t, len(fieldIDs))
	for i, id := range fieldIDs {
		carr[i].fieldId = C.uint(id)
	}
	return status(C.w_hgmlDeviceClearFieldValues(cDevice(d), C.int(len(fieldIDs)), &carr[0]))
}
