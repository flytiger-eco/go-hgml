/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package cc provides an idiomatic, error-based API for the confidential
// compute (ConfCompute) domain of the T-Head SAIL HGML library: system
// capabilities and state (hgmlSystemGetConfCompute*), the GPUs-ready flag
// (hgmlSystemGet/SetConfComputeGpusReadyState), protected/unprotected memory
// sizing (hgmlDeviceGetConfComputeMemSizeInfo,
// hgmlDeviceGetConfComputeProtectedMemoryUsage,
// hgmlDeviceSetConfComputeUnprotectedMemSize) and GPU attestation
// (hgmlDeviceGetConfComputeGpuCertificate,
// hgmlDeviceGetConfComputeGpuAttestationReport). It wraps the raw bindings of
// github.com/flytiger-eco/go-hgml/abi.
//
// # Capability gating
//
// Confidential compute support depends on the platform and driver. Supported
// probes hgmlSystemGetConfComputeCapabilities so callers can detect support
// before using the domain; an absent symbol (abi.FunctionNotFound, including
// the case where libhgml.so is not loaded) or an explicit NotSupported
// reports (false, nil).
//
// # Usage
//
// The library must be loaded and initialized (abi.Load + abi.Init, or the
// hgml product Library) before calls succeed. Device-scoped functions take
// the opaque abi.DeviceHandle obtained from the abi raw layer or the hgml
// product layer:
//
//	if ok, err := cc.Supported(); err == nil && ok {
//	    state, _ := cc.State()
//	    cert, _ := cc.GPUCertificate(dev)
//	    ...
//	}
//
// # Error model
//
// Errors wrap *abi.StatusError with the operation name; use errors.Is with
// the package sentinels and StatusOf to recover the raw code.
//
// Building and unit-testing this package requires neither libhgml nor PPU
// hardware.
package cc
