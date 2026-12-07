/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// SystemInfo is a one-shot snapshot of the system-level state, produced by
// Library.Describe. The required fields (DriverVersion, Version, DeviceCount)
// always carry valid values on success. Optional fields degrade gracefully: when
// the underlying query reports NotSupported, FunctionNotFound or InvalidArgument
// the field keeps its zero value and its name is appended to Unsupported, so one
// missing capability never hides the rest of the description. Any other query error fails
// the whole call. New fields may be added over time; consumers should tolerate
// zero values.
type SystemInfo struct {
	// DriverVersion is the loaded PPU driver version string
	// (hgmlSystemGetDriverVersion).
	DriverVersion string
	// Version is the HGML library version string (hgmlSystemGetHGMLVersion).
	Version string
	// DeviceCount is the number of PPU devices visible to HGML
	// (hgmlDeviceGetCount_v2).
	DeviceCount int

	// HGGCDriverVersion is the HGGC driver version as a packed integer
	// (hgmlSystemGetHggcDriverVersion_v2); 0 when unsupported.
	HGGCDriverVersion int `json:",omitempty"`
	// HICFirmware lists the hardware bridge controller (HIC) firmware entries
	// (hgmlSystemGetHicVersion); nil when unsupported.
	HICFirmware []HwbcEntry `json:",omitempty"`
	// ChassisCount is the number of chassis units in the system
	// (hgmlUnitGetCount); 0 when unsupported.
	ChassisCount uint `json:",omitempty"`

	// SDKVersion is the SDK version string. It is deferred: the underlying
	// version query is an undocumented export with no authoritative
	// declaration, so this field is always empty and "SDKVersion" is always
	// listed in Unsupported. It is reserved for a future library upgrade.
	SDKVersion string `json:",omitempty"`

	// Unsupported names the optional fields whose queries reported NotSupported,
	// FunctionNotFound or InvalidArgument. "SDKVersion" is always present
	// (deferred); the other entries appear only when their queries degrade.
	Unsupported []string `json:",omitempty"`
}

// Describe collects a system-wide snapshot in one call. The driver version, HGML
// version and device count are required: any failure there fails the whole call
// and returns a zero SystemInfo. The HGGC driver version, HIC firmware and chassis
// count are best-effort: a NotSupported, FunctionNotFound or InvalidArgument
// result leaves the field at its zero value and records its name in
// SystemInfo.Unsupported, while any other error fails the whole call. SDKVersion is deferred and always
// reported as unsupported.
func (l *Library) Describe() (SystemInfo, error) {
	var info SystemInfo
	var err error
	if info.DriverVersion, err = l.DriverVersion(); err != nil {
		return SystemInfo{}, err
	}
	if info.Version, err = l.Version(); err != nil {
		return SystemInfo{}, err
	}
	if info.DeviceCount, err = l.DeviceCount(); err != nil {
		return SystemInfo{}, err
	}

	var o optionalFields
	info.HGGCDriverVersion = optionalValue(&o, "HGGCDriverVersion", l.HGGCDriverVersion)
	info.HICFirmware = optionalValue(&o, "HICFirmware", l.HICFirmware)
	info.ChassisCount = optionalValue(&o, "ChassisCount", l.ChassisCount)
	if o.err != nil {
		return SystemInfo{}, o.err
	}
	// SDKVersion is deferred (no authoritative declaration), so it is always
	// reported as unsupported ahead of any runtime-degraded optional fields.
	info.Unsupported = append([]string{"SDKVersion"}, o.unsupported...)
	return info, nil
}
