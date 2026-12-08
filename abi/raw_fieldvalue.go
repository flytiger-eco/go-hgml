/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// FieldValueData holds the C hgmlValue_t union decoded into independent Go
// fields. Each field is the same C union storage read as a different type
// (DVal as a double, SiVal as an int, and so on); the Go fields do NOT share
// storage or alias one another, so writing UllVal does not change UIVal. Read
// the field selected by FieldValue.ValueType (hgmlValueType_t); the others are
// alternate decodings of the same sample, not separately stored values.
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
// Every sample is read at scope 0; for scope-aware ICN link fields that is link
// 0, not a device-wide aggregate (see DeviceGetFieldValuesForScope).
//
// An empty fieldIDs slice is a no-op returning (nil, OK); the C entry point
// itself rejects a zero count with InvalidArgument. The returned Status is the
// overall result and can be OK while individual samples carry a non-OK
// FieldValue.Return; callers must inspect each sample's Return.
func DeviceGetFieldValues(d DeviceHandle, fieldIDs []int) ([]FieldValue, Status) {
	return DeviceGetFieldValuesForScope(d, fieldIDs, 0)
}

// DeviceGetFieldValuesForScope queries field values at a specific scope ID.
//
// scopeID is a uint32 to match the C ABI (hgmlFieldValue_t.scopeId is an
// unsigned int); a wider Go type would silently truncate when narrowed to C.
//
// The scope is meaningful only for scope-aware ICN link fields, such as the
// per-link packet totals (HGML_FI_DEV_ICNLINK_PACKET_TOTAL_TX/RX, 508/509) and
// the raw byte throughput (HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_TX/RX, 140/141).
// For those fields scopeID selects the link index, and scope 0 selects link 0:
// it is NOT a device-wide aggregate. The device-wide total is the sum across all
// present link scopes; bound the iteration by the actual present links (for
// example the link-count field HGML_FI_DEV_ICNLINK_LINK_COUNT, 91, or link-state
// enumeration), not by IcnLinkMaxLinks. Firmware silently
// returns zero for absent link indices and masks the scope to the link field
// width, so an out-of-range scope can alias a valid link instead of failing.
//
// For non-ICN fields, and for ICN fields whose link is encoded in the field ID
// (for example HGML_FI_DEV_ICNLINK_SPEED_MBPS_L0..L5), the scope is ignored.
//
// fieldIDs are HGML_FI_DEV_* field identifiers: non-negative values that fit
// the C unsigned int; an out-of-range ID is narrowed by the C ABI.
//
// An empty fieldIDs slice is a no-op returning (nil, OK), matching
// DeviceGetFieldValues and DeviceClearFieldValues; the C entry point itself
// rejects a zero count with InvalidArgument.
//
// The returned Status is the overall call result. It can be OK while individual
// samples carry a non-OK FieldValue.Return (for example NotSupported for an
// unsupported field); callers must inspect each sample's Return.
func DeviceGetFieldValuesForScope(d DeviceHandle, fieldIDs []int, scopeID uint32) ([]FieldValue, Status) {
	if len(fieldIDs) == 0 {
		return nil, OK
	}
	carr := make([]C.hgmlFieldValue_t, len(fieldIDs))
	for i, id := range fieldIDs {
		carr[i].fieldId = C.uint(id)
		carr[i].scopeId = C.uint(scopeID)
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

// GetFieldValues queries bulk field-value telemetry at scope 0
// (hgmlDeviceGetFieldValues). It is the Device-interface seam over the
// package-level DeviceGetFieldValues; each sample carries its own Return.
func (d *device) GetFieldValues(fieldIDs []int) ([]FieldValue, Status) {
	return DeviceGetFieldValues(d.handle, fieldIDs)
}

// GetFieldValuesForScope queries field values at a specific scope ID
// (hgmlDeviceGetFieldValues with scopeId set). It is the Device-interface seam
// over the package-level DeviceGetFieldValuesForScope; see that function for the
// scope contract (link selection, ignored scopes, per-sample Return).
func (d *device) GetFieldValuesForScope(fieldIDs []int, scopeID uint32) ([]FieldValue, Status) {
	return DeviceGetFieldValuesForScope(d.handle, fieldIDs, scopeID)
}
