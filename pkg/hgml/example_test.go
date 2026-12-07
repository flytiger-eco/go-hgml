/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"fmt"

	"github.com/flytiger-eco/go-hgml/abi"
)

// ExampleOpen shows the real lifecycle: Open the library, enumerate devices and
// Close when done. It is compiled but not run here because it requires libhgml.so
// and PPU hardware.
func ExampleOpen() {
	lib, err := Open()
	if err != nil {
		// Classify the failure, e.g. errors.Is(err, ErrLibraryNotFound).
		panic(err)
	}
	defer lib.Close()

	devs, err := lib.Devices()
	if err != nil {
		panic(err)
	}
	for _, dev := range devs {
		mem, err := dev.Memory()
		if err != nil {
			panic(err)
		}
		fmt.Printf("%d/%d bytes used\n", mem.Used, mem.Total)
	}
}

// simulatedLibrary returns a Library backed by a simulated device so the
// runnable examples below need no hardware.
func simulatedLibrary() *Library {
	fd := &fakeDevice{
		nameFn: func() (string, abi.Status) { return "PPU-9000", abi.OK },
		memoryV2Fn: func() (abi.MemoryInfoV2, abi.Status) {
			return abi.MemoryInfoV2{Total: 64 << 30, Used: 8 << 30, Free: 56 << 30}, abi.OK
		},
		temperatureFn: func(abi.TemperatureSensors) (uint, abi.Status) { return 42, abi.OK },
		pciInfoFn:     func() (abi.PciInfo, abi.Status) { return abi.PciInfo{BusID: "00000001:03:00.0"}, abi.OK },
	}
	fi := &fakeInterface{
		byIndexFn: func(int) (abi.Device, abi.Status) { return fd, abi.OK },
		byPCIFn:   func(string) (abi.Device, abi.Status) { return fd, abi.OK },
	}
	return newLibrary(fi)
}

// ExampleDevice_Memory reads framebuffer usage from a simulated device.
func ExampleDevice_Memory() {
	lib := simulatedLibrary()
	defer lib.Close()

	dev, err := lib.Device(Index(0))
	if err != nil {
		panic(err)
	}
	mem, err := dev.Memory()
	if err != nil {
		panic(err)
	}
	fmt.Printf("total=%d used=%d\n", mem.Total, mem.Used)
	// Output: total=68719476736 used=8589934592
}

// ExampleDevice_Temperature reads a temperature sensor from a simulated device.
func ExampleDevice_Temperature() {
	lib := simulatedLibrary()
	defer lib.Close()

	dev, err := lib.Device(Index(0))
	if err != nil {
		panic(err)
	}
	temp, err := dev.Temperature(TempSensorGPU)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d C\n", temp)
	// Output: 42 C
}

// ExampleDevice_PCI resolves a device by PCI bus ID and reads its PCI info.
func ExampleDevice_PCI() {
	lib := simulatedLibrary()
	defer lib.Close()

	dev, err := lib.Device(PCI("00000001:03:00.0"))
	if err != nil {
		panic(err)
	}
	info, err := dev.PCI()
	if err != nil {
		panic(err)
	}
	fmt.Println(info.BusID)
	// Output: 00000001:03:00.0
}

// ExampleStatusOf extracts the raw status code from a product error.
func ExampleStatusOf() {
	err := &Error{Op: "Memory", Device: "index 0", Code: NotSupported}
	code, ok := StatusOf(err)
	fmt.Println(code, ok)
	// Output: Not supported true
}

// ExampleError_Is classifies an error with a package sentinel.
func ExampleError_Is() {
	err := &Error{Op: "Memory", Device: "index 0", Code: DeviceLost}
	fmt.Println(errors.Is(err, ErrDeviceLost))
	fmt.Println(errors.Is(err, ErrNotSupported))
	// Output:
	// true
	// false
}
