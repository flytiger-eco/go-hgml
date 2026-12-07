/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
	"github.com/flytiger-eco/go-hgml/host"
)

// snapshotFake returns an hgmtest.Device wired with deterministic OK responses
// for every query the composed APIs issue: the hgmtest.NewDevice identity
// defaults, 64 GiB memory (7 GiB used), PCI 00000001:03:00.0, Zhenwu brand
// and architecture, compute capability 9.1, 128 cores, 4096-bit bus, 40%/25%
// utilization, 42 degrees C, 30% fan, 42 W draw against a 300 W limit, clocks
// 1500/1500/800/900 MHz, PCIe gen5 x16 at 100/200 KB/s, ECC enabled with
// counters 1/2/3/4, fabric clique 7 completed, no ICN links and CPU affinity
// 0-3. Tests override individual Func fields to inject failures.
func snapshotFake() *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.GetMemoryInfoV2Func = func() (abi.MemoryInfoV2, abi.Status) {
		return abi.MemoryInfoV2{Total: 64 << 30, Reserved: 1 << 30, Free: 56 << 30, Used: 7 << 30}, abi.OK
	}
	fd.GetPciInfoFunc = func() (abi.PciInfo, abi.Status) {
		return abi.PciInfo{BusID: "00000001:03:00.0"}, abi.OK
	}
	fd.GetBrandFunc = func() (abi.Brand, abi.Status) { return abi.BrandZhenwu, abi.OK }
	fd.GetArchitectureFunc = func() (abi.DeviceArchitecture, abi.Status) { return abi.ArchZhenwu, abi.OK }
	fd.GetHggcComputeCapabilityFunc = func() (int, int, abi.Status) { return 9, 1, abi.OK }
	fd.GetNumGpuCoresFunc = func() (uint, abi.Status) { return 128, abi.OK }
	fd.GetMemoryBusWidthFunc = func() (uint, abi.Status) { return 4096, abi.OK }
	fd.GetUtilizationRatesFunc = func() (abi.Utilization, abi.Status) {
		return abi.Utilization{GPU: 40, Memory: 25}, abi.OK
	}
	fd.GetTemperatureFunc = func(abi.TemperatureSensors) (uint, abi.Status) { return 42, abi.OK }
	fd.GetFanSpeedFunc = func() (uint, abi.Status) { return 30, abi.OK }
	fd.GetPowerUsageFunc = func() (uint, abi.Status) { return 42000, abi.OK }
	fd.GetPowerManagementLimitFunc = func() (uint, abi.Status) { return 300000, abi.OK }
	fd.GetClockInfoFunc = func(c abi.ClockType) (uint, abi.Status) {
		switch c {
		case abi.ClockGraphics:
			return 1500, abi.OK
		case abi.ClockSM:
			return 1500, abi.OK
		case abi.ClockMem:
			return 800, abi.OK
		case abi.ClockVideo:
			return 900, abi.OK
		}
		return 0, abi.InvalidArgument
	}
	fd.GetCurrPcieLinkGenerationFunc = func() (uint, abi.Status) { return 5, abi.OK }
	fd.GetCurrPcieLinkWidthFunc = func() (uint, abi.Status) { return 16, abi.OK }
	fd.GetPcieThroughputFunc = func(c abi.PcieUtilCounter) (uint, abi.Status) {
		if c == abi.PcieUtilTxBytes {
			return 100, abi.OK
		}
		return 200, abi.OK
	}
	fd.GetEccModeFunc = func() (abi.EnableState, abi.EnableState, abi.Status) {
		return abi.FeatureEnabled, abi.FeatureEnabled, abi.OK
	}
	fd.GetTotalEccErrorsFunc = func(kind abi.MemoryErrorType, scope abi.EccCounterType) (uint64, abi.Status) {
		switch {
		case kind == abi.MemoryErrorCorrected && scope == abi.EccVolatile:
			return 1, abi.OK
		case kind == abi.MemoryErrorUncorrected && scope == abi.EccVolatile:
			return 2, abi.OK
		case kind == abi.MemoryErrorCorrected && scope == abi.EccAggregate:
			return 3, abi.OK
		default:
			return 4, abi.OK
		}
	}
	fd.GetGpuFabricInfoFunc = func() (abi.GpuFabricInfo, abi.Status) {
		return abi.GpuFabricInfo{CliqueID: 7, State: abi.FabricStateCompleted}, abi.OK
	}
	fd.ICNLinkFunc = func(uint) abi.ICNLink {
		l := hgmtest.NewICNLink()
		l.UpFunc = func() (abi.EnableState, abi.Status) { return 0, abi.NotSupported }
		return l
	}
	fd.GetCPUAffinityFunc = func(uint) ([]uint64, abi.Status) { return []uint64{0xF}, abi.OK }
	return fd
}

// composedLibrary wires fd as the single device of an isolated Library backed
// by a fake sysfs tree whose NUMA node for 00000001:03:00.0 is 1. The Library
// is closed via t.Cleanup.
func composedLibrary(t *testing.T, fd *hgmtest.Device) *Library {
	t.Helper()
	fl := hgmtest.NewLibrary()
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
	fl.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return fd, abi.OK }
	lib := newLibrary(fl)
	root := t.TempDir()
	dir := filepath.Join(root, "bus", "pci", "devices", "0001:03:00.0")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "numa_node"), []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lib.hostFS = host.New(host.WithRoot(root))
	t.Cleanup(func() { _ = lib.Close() })
	return lib
}

// composedDevice returns the single product Device of composedLibrary.
func composedDevice(t *testing.T, fd *hgmtest.Device) *Device {
	t.Helper()
	devs, err := composedLibrary(t, fd).Devices()
	if err != nil {
		t.Fatal(err)
	}
	return devs[0]
}

// composedDevices enumerates fds as the devices of one isolated Library, which
// is closed via t.Cleanup.
func composedDevices(t *testing.T, fds ...*hgmtest.Device) []*Device {
	t.Helper()
	fl := hgmtest.NewLibrary()
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return len(fds), abi.OK }
	fl.DeviceGetHandleByIndexFunc = func(i int) (abi.Device, abi.Status) { return fds[i], abi.OK }
	lib := newLibrary(fl)
	t.Cleanup(func() { _ = lib.Close() })
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	return devs
}
