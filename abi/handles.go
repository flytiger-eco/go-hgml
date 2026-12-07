/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

// Opaque handle types. The raw layer owns all cgo; handles that cross package
// boundaries are these plain Go integers, never cgo types. Pointer-valued C
// handles (hgmlDevice_t, hgmlGpuInstance_t, ...) are carried as uintptr; the
// integer-valued C handles (hgmlVgpuInstance_t, hgmlVgpuTypeId_t) as uint32.
//
// A zero handle is invalid. Handles are produced by the constructor functions
// and are only meaningful while the library is loaded and initialized.
type (
	// DeviceHandle is an opaque hgmlDevice_t (whole card or MIG device).
	DeviceHandle uintptr
	// SliceHandle is an opaque hgmlGpuInstance_t (MIG GPU instance).
	SliceHandle uintptr
	// ComputeSliceHandle is an opaque hgmlComputeInstance_t (MIG compute instance).
	ComputeSliceHandle uintptr
	// ChassisHandle is an opaque hgmlUnit_t (chassis unit).
	ChassisHandle uintptr
	// EventSetHandle is an opaque hgmlEventSet_t.
	EventSetHandle uintptr
	// GpmSampleHandle is an opaque hgmlGpmSample_t.
	GpmSampleHandle uintptr
	// VgpuInstanceHandle is the integer hgmlVgpuInstance_t.
	VgpuInstanceHandle uint32
	// VgpuTypeHandle is the integer hgmlVgpuTypeId_t.
	VgpuTypeHandle uint32
)
