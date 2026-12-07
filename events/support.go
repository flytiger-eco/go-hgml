/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import "github.com/flytiger-eco/go-hgml/abi"

// Supported reports whether the driver exposes the event API. It probes the
// domain by creating and immediately freeing an event set
// (hgmlEventSetCreate + hgmlEventSetFree) as a canary:
//
//   - OK: the event symbols are available; returns (true, nil). Use
//     SupportedEventTypes to inspect which types a device supports.
//   - abi.FunctionNotFound (symbol absent, or libhgml.so not loaded) or
//     abi.NotSupported (driver without event support): returns (false, nil).
//   - Any other status (for example abi.Uninitialized before Init, or a
//     failing probe free): the probe is inconclusive; returns (false, error)
//     so callers can distinguish "unsupported" from "not ready".
//
// Availability of the canary does not guarantee every individual symbol is
// exported; functions still degrade to ErrSymbolMissing per call.
func Supported() (bool, error) {
	return supported(realBackend)
}

func supported(b backend) (bool, error) {
	h, ret := b.eventSetCreate()
	switch ret {
	case abi.OK:
		if fret := b.eventSetFree(h); fret != abi.OK {
			return false, wrap("Supported", fret)
		}
		return true, nil
	case abi.FunctionNotFound, abi.NotSupported:
		return false, nil
	default:
		return false, wrap("Supported", ret)
	}
}
