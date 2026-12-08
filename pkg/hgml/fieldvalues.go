/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// FieldValues queries bulk field-value telemetry at scope 0
// (hgmlDeviceGetFieldValues). fieldIDs lists the HGML_FI_DEV_* field IDs to
// read; the returned slice has one FieldValue per requested ID, in request
// order. Each sample carries its own Return: the call can return a nil error
// while individual samples report NotSupported for unsupported fields, so
// callers must inspect each FieldValue.Return. An empty fieldIDs slice returns
// (nil, nil). For scope-aware ICN link fields, scope 0 is link 0, not a
// device-wide aggregate; use FieldValuesForScope to read other links.
func (d *Device) FieldValues(fieldIDs []int) ([]FieldValue, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetFieldValues(fieldIDs)
	return v, wrap("FieldValues", d.label, ret)
}

// FieldValuesForScope queries field-value telemetry at a specific scope ID
// (hgmlDeviceGetFieldValues with scopeId set). scopeID is a uint32 matching the
// C ABI. The scope selects the link index for scope-aware ICN link fields (for
// example the per-link packet totals 508/509 and raw byte throughput 140/141)
// and is ignored for non-ICN fields and for ICN fields whose link is encoded in
// the field ID. scope 0 selects link 0, not a device-wide aggregate; the
// device-wide total is the sum across present link scopes (see ICNCounters).
// Bound scopeID by the actual link count: firmware silently returns zero for
// absent links and masks the scope, so an out-of-range scope can alias a valid
// link. Each sample carries its own Return; an empty fieldIDs slice returns
// (nil, nil).
func (d *Device) FieldValuesForScope(fieldIDs []int, scopeID uint32) ([]FieldValue, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	v, ret := d.raw.GetFieldValuesForScope(fieldIDs, scopeID)
	return v, wrap("FieldValuesForScope", d.label, ret)
}
