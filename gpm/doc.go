/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package gpm provides an idiomatic, error-based API for the GPU Performance
// Monitoring (GPM) domain of the T-Head SAIL HGML library: sample capture
// (hgmlGpmSample*), metrics computation (hgmlGpmMetricsGet), per-device
// support (hgmlGpmQueryDeviceSupport) and streaming state
// (hgmlGpmQueryIfStreamingEnabled / hgmlGpmSetStreamingEnabled). It wraps the
// raw bindings of github.com/flytiger-eco/go-hgml/abi.
//
// # Capability gating
//
// GPM support is per device. Supported queries hgmlGpmQueryDeviceSupport so
// callers can detect driver and device support before capturing samples; an
// absent symbol (abi.FunctionNotFound, including the case where libhgml.so is
// not loaded) or an explicit NotSupported reports (false, nil).
//
// # Usage
//
// The library must be loaded and initialized (abi.Load + abi.Init, or the
// hgml product Library) before calls succeed. A typical metrics flow captures
// two samples and computes the rate metrics between them:
//
//	if ok, err := gpm.Supported(dev); err == nil && ok {
//	    s1, _ := gpm.NewSample()
//	    defer s1.Free()
//	    s2, _ := gpm.NewSample()
//	    defer s2.Free()
//	    s1.Capture(dev)
//	    time.Sleep(time.Second)
//	    s2.Capture(dev)
//	    metrics, _ := gpm.Metrics(s1, s2, []uint32{gpm.MetricSMUtil})
//	    ...
//	}
//
// # Version words
//
// Unlike the versioned HGML structs (sizeof|ver<<24), GPM uses plain version
// constants: MetricsGetVersion (HGML_GPM_METRICS_GET_VERSION = 1) and
// SupportVersion (HGML_GPM_SUPPORT_VERSION = 2). The raw layer fills these
// internally; they are exported for parity checks and documentation.
//
// # Error model
//
// Errors wrap *abi.StatusError with the operation name; use errors.Is with
// the package sentinels and StatusOf to recover the raw code. Metrics returns
// a per-metric Err because the library reports a separate status per metric.
//
// Building and unit-testing this package requires neither libhgml nor PPU
// hardware.
package gpm
