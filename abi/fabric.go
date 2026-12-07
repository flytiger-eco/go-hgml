/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GetGpuFabricInfo returns the device's fabric (multi-node interconnect) state.
func (d *device) GetGpuFabricInfo() (GpuFabricInfo, Status) {
	var f C.hgmlGpuFabricInfo_t
	ret := status(C.w_hgmlDeviceGetGpuFabricInfo(cDevice(d.handle), &f))
	out := GpuFabricInfo{
		Status:   Status(f.status),
		CliqueID: uint32(f.cliqueId),
		State:    GpuFabricState(f.state),
	}
	for i := 0; i < len(out.ClusterUUID) && i < len(f.clusterUuid); i++ {
		out.ClusterUUID[i] = byte(f.clusterUuid[i])
	}
	return out, ret
}
