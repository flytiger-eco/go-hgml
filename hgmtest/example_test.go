/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest_test

import (
	"fmt"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// Example wires a one-device machine and reads it through the abi seam,
// without PPU hardware.
func Example() {
	dev := hgmtest.NewDevice()
	dev.GetPowerUsageFunc = func() (uint, abi.Status) { return 42000, abi.OK }

	lib := hgmtest.NewLibrary()
	lib.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	lib.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return dev, abi.OK }

	var b abi.Interface = lib
	n, _ := b.DeviceGetCount()
	d, _ := b.DeviceGetHandleByIndex(0)
	uuid, _ := d.GetUUID()
	power, _ := d.GetPowerUsage()
	fmt.Printf("%d device(s)\n%s: %d mW\n", n, uuid, power)
	// Output:
	// 1 device(s)
	// GPU-00000000-0000-0000-0000-000000000000: 42000 mW
}
