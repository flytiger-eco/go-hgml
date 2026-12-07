/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// versionWord captures a struct version macro and the sizeof|ver<<24 word the
// raw callsites set, for the version-word convention guard.
type versionWord struct {
	macro      uint32
	sizeofWord uint32
}

// versionWordValues returns the version macros and computed sizeof words for the
// versioned structs used by the raw layer, plus the plain GPM version constants.
func versionWordValues() map[string]versionWord {
	return map[string]versionWord{
		"Memory_v2":                     {uint32(C.hgmlMemory_v2), uint32(C.sizeof_hgmlMemory_v2_t | (2 << 24))},
		"PowerValue_v2":                 {uint32(C.hgmlPowerValue_v2), uint32(C.sizeof_hgmlPowerValue_v2_t | (2 << 24))},
		"ProcessDetailList_v1":          {uint32(C.hgmlProcessDetailList_v1), uint32(C.sizeof_hgmlProcessDetailList_v1_t | (1 << 24))},
		"GpuInstanceProfileInfo_v2":     {uint32(C.hgmlGpuInstanceProfileInfo_v2), uint32(C.sizeof_hgmlGpuInstanceProfileInfo_v2_t | (2 << 24))},
		"ComputeInstanceProfileInfo_v2": {uint32(C.hgmlComputeInstanceProfileInfo_v2), uint32(C.sizeof_hgmlComputeInstanceProfileInfo_v2_t | (2 << 24))},
		"GPM_METRICS_GET":               {uint32(C.HGML_GPM_METRICS_GET_VERSION), 0},
		"GPM_SUPPORT":                   {uint32(C.HGML_GPM_SUPPORT_VERSION), 0},
	}
}
