/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import "github.com/flytiger-eco/go-hgml/abi"

// Supported reports whether the driver exposes the vGPU management API. It
// probes the handle-free domain query hgmlGetVgpuVersion as a canary:
//
//   - OK: the vGPU symbols are available; returns (true, nil).
//   - abi.FunctionNotFound (symbol absent, or libhgml.so not loaded) or
//     abi.NotSupported (driver without vGPU support): returns (false, nil).
//   - Any other status (for example abi.Uninitialized before Init): the probe
//     is inconclusive; returns (false, error) so callers can distinguish
//     "unsupported" from "not ready".
//
// Availability of the canary does not guarantee every individual symbol is
// exported; methods still degrade to ErrSymbolMissing per call.
func Supported() (bool, error) {
	return supported(realBackend)
}

func supported(b backend) (bool, error) {
	_, _, ret := b.getVgpuVersion()
	switch ret {
	case abi.OK:
		return true, nil
	case abi.FunctionNotFound, abi.NotSupported:
		return false, nil
	default:
		return false, wrap("Supported", ret)
	}
}
