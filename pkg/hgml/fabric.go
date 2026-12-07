/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// Fabric returns the device's fabric (multi-node interconnect) state.
//
// Deprecated: the underlying hgmlDeviceGetGpuFabricInfo is deprecated in HGML
// 13.0. The modern variant is declared in the API-13 header but not exported by
// the current library, so the product uses the deprecated v1
// symbol until a library upgrade exports the modern one.
func (d *Device) Fabric() (FabricInfo, error) {
	if err := d.check(); err != nil {
		return FabricInfo{}, err
	}
	v, ret := d.raw.GetGpuFabricInfo()
	return v, wrap("Fabric", d.label, ret)
}
