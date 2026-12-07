/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package vgpu provides an idiomatic, error-based API for the vGPU management
// domain of the T-Head SAIL HGML library: per-instance queries and mutators
// (hgmlVgpuInstance*) and per-type queries (hgmlVgpuType*). It wraps the raw
// bindings of github.com/flytiger-eco/go-hgml/abi; every method returns an
// error instead of a status code, and opaque handles stay abi types.
//
// # Capability gating
//
// vGPU support depends on the driver and on the symbols exported by the loaded
// libhgml.so. Supported probes the domain once so callers can detect driver
// support before using it; an absent symbol (abi.FunctionNotFound, including
// the case where libhgml.so is not loaded) reports (false, nil) rather than an
// error. Individual methods on an unsupported driver return errors that match
// ErrSymbolMissing or ErrNotSupported via errors.Is.
//
// # Handles
//
// Instance and Type wrap the opaque integer handles abi.VgpuInstanceHandle
// and abi.VgpuTypeHandle. Obtain handles from the abi raw layer (for example
// abi.DeviceCreateVgpuInstance, abi.DeviceGetActiveVgpus or
// abi.DeviceGetSupportedVgpus), then wrap them:
//
//	if ok, err := vgpu.Supported(); err == nil && ok {
//	    inst := vgpu.NewInstance(handle)
//	    uuid, err := inst.UUID()
//	    ...
//	}
//
// The library must be loaded and initialized (abi.Load + abi.Init, or the hgml
// product Library) before methods succeed; before that they fail with
// ErrSymbolMissing or ErrNotInitialized.
//
// # Error model
//
// Errors wrap *abi.StatusError with the operation name. Use errors.Is with the
// package sentinels (ErrNotSupported, ErrSymbolMissing, ErrNotInitialized) to
// classify failures and StatusOf to recover the raw abi.Status code.
//
// Building and unit-testing this package requires neither libhgml nor PPU
// hardware; both are needed only at run time on a PPU node.
package vgpu
