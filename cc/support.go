/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package cc

import "github.com/flytiger-eco/go-hgml/abi"

// Supported reports whether the platform exposes the confidential-compute
// API. It probes hgmlSystemGetConfComputeCapabilities as a canary:
//
//   - OK: the ConfCompute symbols are available; returns (true, nil). Use
//     Capabilities to inspect which CPU/GPU capabilities are present.
//   - abi.FunctionNotFound (symbol absent, or libhgml.so not loaded) or
//     abi.NotSupported (platform without confidential compute): returns
//     (false, nil).
//   - Any other status (for example abi.Uninitialized before Init): the probe
//     is inconclusive; returns (false, error) so callers can distinguish
//     "unsupported" from "not ready".
//
// Availability of the canary does not guarantee every individual symbol is
// exported; functions still degrade to ErrSymbolMissing per call.
func Supported() (bool, error) {
	return supported(realBackend)
}

func supported(b backend) (bool, error) {
	_, ret := b.systemGetConfComputeCapabilities()
	switch ret {
	case abi.OK:
		return true, nil
	case abi.FunctionNotFound, abi.NotSupported:
		return false, nil
	default:
		return false, wrap("Supported", ret)
	}
}
