/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package gpm

import "github.com/flytiger-eco/go-hgml/abi"

// Supported reports whether GPM is supported on the device. It queries
// hgmlGpmQueryDeviceSupport (with the plain SupportVersion word):
//
//   - OK: returns whether the device reports GPM support.
//   - abi.FunctionNotFound (symbol absent, or libhgml.so not loaded) or
//     abi.NotSupported: returns (false, nil).
//   - Any other status (for example abi.Uninitialized before Init): the probe
//     is inconclusive; returns (false, error) so callers can distinguish
//     "unsupported" from "not ready".
func Supported(d abi.DeviceHandle) (bool, error) {
	return supported(realBackend, d)
}

func supported(b backend, d abi.DeviceHandle) (bool, error) {
	sup, ret := b.gpmQueryDeviceSupport(d)
	switch ret {
	case abi.OK:
		return sup.IsSupportedDevice != 0, nil
	case abi.FunctionNotFound, abi.NotSupported:
		return false, nil
	default:
		return false, wrap("Supported", ret)
	}
}
