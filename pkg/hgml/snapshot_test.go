/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
	"github.com/flytiger-eco/go-hgml/host"
)

func TestDescribeSuccess(t *testing.T) {
	info, err := composedDevice(t, snapshotFake()).Describe()
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if info.Index != 0 || info.UUID != "GPU-00000000-0000-0000-0000-000000000000" || info.Name != "hgmtest PPU" {
		t.Errorf("identity = (%d, %q, %q)", info.Index, info.UUID, info.Name)
	}
	if info.Memory != (MemoryUsage{Total: 64 << 30, Reserved: 1 << 30, Free: 56 << 30, Used: 7 << 30}) {
		t.Errorf("Memory = %+v", info.Memory)
	}
	if info.PCI.BusID != "00000001:03:00.0" {
		t.Errorf("PCI.BusID = %q", info.PCI.BusID)
	}
	if info.Serial != "HGMTEST0" || info.Brand != BrandZhenwu || info.Architecture != ArchZhenwu {
		t.Errorf("optional identity = (%q, %v, %v)", info.Serial, info.Brand, info.Architecture)
	}
	if info.ComputeCapability == nil || *info.ComputeCapability != (ComputeCapability{Major: 9, Minor: 1}) {
		t.Errorf("ComputeCapability = %+v", info.ComputeCapability)
	}
	if info.CoreCount != 128 || info.MemoryBusWidth != 4096 {
		t.Errorf("cores/bus = (%d, %d)", info.CoreCount, info.MemoryBusWidth)
	}
	if info.Usage == nil || *info.Usage != (Usage{Compute: 40, Memory: 25}) {
		t.Errorf("Usage = %+v", info.Usage)
	}
	if info.Temperature != 42 || info.FanSpeed != 30 {
		t.Errorf("thermal = (%d, %d)", info.Temperature, info.FanSpeed)
	}
	if info.PowerUsage != 42000 || info.PowerLimit != 300000 {
		t.Errorf("power = (%d, %d)", info.PowerUsage, info.PowerLimit)
	}
	if info.Clocks == nil || *info.Clocks != (ClockSnapshot{Graphics: 1500, SM: 1500, Memory: 800, Video: 900}) {
		t.Errorf("Clocks = %+v", info.Clocks)
	}
	if info.PCIeLink == nil || *info.PCIeLink != (PCIeLinkInfo{Generation: 5, Width: 16}) {
		t.Errorf("PCIeLink = %+v", info.PCIeLink)
	}
	wantECC := ECCSnapshot{
		Mode: FeatureEnabled, PendingMode: FeatureEnabled,
		VolatileCorrected: 1, VolatileUncorrected: 2,
		AggregateCorrected: 3, AggregateUncorrected: 4,
	}
	if info.ECC == nil || *info.ECC != wantECC {
		t.Errorf("ECC = %+v", info.ECC)
	}
	if info.Fabric == nil || info.Fabric.CliqueID != 7 || info.Fabric.State != FabricStateCompleted {
		t.Errorf("Fabric = %+v", info.Fabric)
	}
	if len(info.ICNLinks) != 0 {
		t.Errorf("ICNLinks = %+v, want none", info.ICNLinks)
	}
	if info.NUMANode != 1 {
		t.Errorf("NUMANode = %d, want 1", info.NUMANode)
	}
	if !slices.Equal(info.CPUs, []int{0, 1, 2, 3}) {
		t.Errorf("CPUs = %v", info.CPUs)
	}
	if len(info.Unsupported) != 0 {
		t.Errorf("Unsupported = %v, want none", info.Unsupported)
	}
}

func TestDescribeOptionalDegrades(t *testing.T) {
	cases := []struct {
		field string
		wire  func(*hgmtest.Device, abi.Status)
		check func(*testing.T, DeviceInfo)
	}{
		{"Serial",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetSerialFunc = func() (string, abi.Status) { return "", s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Serial != "" {
					t.Errorf("Serial = %q", i.Serial)
				}
			}},
		{"Brand",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetBrandFunc = func() (abi.Brand, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Brand != BrandUnknown {
					t.Errorf("Brand = %v", i.Brand)
				}
			}},
		{"Architecture",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetArchitectureFunc = func() (abi.DeviceArchitecture, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Architecture != ArchUnknown {
					t.Errorf("Architecture = %v", i.Architecture)
				}
			}},
		{"ComputeCapability",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetHggcComputeCapabilityFunc = func() (int, int, abi.Status) { return 0, 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.ComputeCapability != nil {
					t.Errorf("ComputeCapability = %+v", i.ComputeCapability)
				}
			}},
		{"CoreCount",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetNumGpuCoresFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.CoreCount != 0 {
					t.Errorf("CoreCount = %d", i.CoreCount)
				}
			}},
		{"MemoryBusWidth",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetMemoryBusWidthFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.MemoryBusWidth != 0 {
					t.Errorf("MemoryBusWidth = %d", i.MemoryBusWidth)
				}
			}},
		{"Usage",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetUtilizationRatesFunc = func() (abi.Utilization, abi.Status) { return abi.Utilization{}, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Usage != nil {
					t.Errorf("Usage = %+v", i.Usage)
				}
			}},
		{"Temperature",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetTemperatureFunc = func(abi.TemperatureSensors) (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Temperature != 0 {
					t.Errorf("Temperature = %d", i.Temperature)
				}
			}},
		{"FanSpeed",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetFanSpeedFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.FanSpeed != 0 {
					t.Errorf("FanSpeed = %d", i.FanSpeed)
				}
			}},
		{"PowerUsage",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetPowerUsageFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.PowerUsage != 0 {
					t.Errorf("PowerUsage = %d", i.PowerUsage)
				}
			}},
		{"PowerLimit",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetPowerManagementLimitFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.PowerLimit != 0 {
					t.Errorf("PowerLimit = %d", i.PowerLimit)
				}
			}},
		{"Clocks.Graphics",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetClockInfoFunc = func(abi.ClockType) (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Clocks != nil {
					t.Errorf("Clocks = %+v, want nil", i.Clocks)
				}
				for _, f := range []string{"Clocks.Graphics", "Clocks.SM", "Clocks.Memory", "Clocks.Video"} {
					if !slices.Contains(i.Unsupported, f) {
						t.Errorf("Unsupported %v missing %s", i.Unsupported, f)
					}
				}
			}},
		{"PCIeLink",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetCurrPcieLinkGenerationFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.PCIeLink != nil {
					t.Errorf("PCIeLink = %+v", i.PCIeLink)
				}
			}},
		{"ECC",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetEccModeFunc = func() (abi.EnableState, abi.EnableState, abi.Status) { return 0, 0, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.ECC != nil {
					t.Errorf("ECC = %+v", i.ECC)
				}
			}},
		{"Fabric",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetGpuFabricInfoFunc = func() (abi.GpuFabricInfo, abi.Status) { return abi.GpuFabricInfo{}, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.Fabric != nil {
					t.Errorf("Fabric = %+v", i.Fabric)
				}
			}},
		{"CPUs",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetCPUAffinityFunc = func(uint) ([]uint64, abi.Status) { return nil, s }
			},
			func(t *testing.T, i DeviceInfo) {
				if i.CPUs != nil {
					t.Errorf("CPUs = %v", i.CPUs)
				}
			}},
	}
	for _, tc := range cases {
		for _, code := range []abi.Status{abi.NotSupported, abi.FunctionNotFound, abi.InvalidArgument} {
			t.Run(tc.field+"/"+code.String(), func(t *testing.T) {
				fd := snapshotFake()
				tc.wire(fd, code)
				info, err := composedDevice(t, fd).Describe()
				if err != nil {
					t.Fatalf("Describe: %v", err)
				}
				if !slices.Contains(info.Unsupported, tc.field) {
					t.Errorf("Unsupported %v missing %s", info.Unsupported, tc.field)
				}
				tc.check(t, info)
				if info.Name != "hgmtest PPU" || info.Memory.Total != 64<<30 {
					t.Errorf("required fields lost: %+v", info)
				}
			})
		}
	}
}

func TestDescribeOptionalHardError(t *testing.T) {
	cases := []struct {
		name string
		wire func(*hgmtest.Device, abi.Status)
	}{
		{"Serial", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetSerialFunc = func() (string, abi.Status) { return "", s }
		}},
		{"Temperature", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetTemperatureFunc = func(abi.TemperatureSensors) (uint, abi.Status) { return 0, s }
		}},
		{"Clock", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetClockInfoFunc = func(abi.ClockType) (uint, abi.Status) { return 0, s }
		}},
		{"ECCMode", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetEccModeFunc = func() (abi.EnableState, abi.EnableState, abi.Status) { return 0, 0, s }
		}},
		{"ECCCounter", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetTotalEccErrorsFunc = func(abi.MemoryErrorType, abi.EccCounterType) (uint64, abi.Status) { return 0, s }
		}},
		{"CPUAffinity", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetCPUAffinityFunc = func(uint) ([]uint64, abi.Status) { return nil, s }
		}},
		{"PCIeWidth", func(fd *hgmtest.Device, s abi.Status) {
			fd.GetCurrPcieLinkWidthFunc = func() (uint, abi.Status) { return 0, s }
		}},
	}
	for _, tc := range cases {
		for _, code := range []abi.Status{abi.DeviceLost, abi.NoPermission} {
			t.Run(tc.name+"/"+code.String(), func(t *testing.T) {
				fd := snapshotFake()
				tc.wire(fd, code)
				info, err := composedDevice(t, fd).Describe()
				if !errors.Is(err, &Error{Code: code}) {
					t.Fatalf("Describe error = %v, want code %v", err, code)
				}
				if !reflect.DeepEqual(info, DeviceInfo{}) {
					t.Errorf("info = %+v, want zero", info)
				}
			})
		}
	}
}

// TestDescribeRequiredInvalidArgument pins that InvalidArgument on a required
// field still fails the whole call: only optional fields degrade.
func TestDescribeRequiredInvalidArgument(t *testing.T) {
	fd := snapshotFake()
	fd.GetMemoryInfoV2Func = func() (abi.MemoryInfoV2, abi.Status) { return abi.MemoryInfoV2{}, abi.InvalidArgument }
	info, err := composedDevice(t, fd).Describe()
	if !errors.Is(err, &Error{Code: InvalidArgument}) {
		t.Fatalf("Describe error = %v, want InvalidArgument", err)
	}
	if !reflect.DeepEqual(info, DeviceInfo{}) {
		t.Errorf("info = %+v, want zero", info)
	}
}

func TestDescribeRequiredError(t *testing.T) {
	cases := []struct {
		name string
		wire func(*hgmtest.Device)
	}{
		{"Index", func(fd *hgmtest.Device) {
			fd.GetIndexFunc = func() (int, abi.Status) { return 0, abi.DeviceLost }
		}},
		{"UUID", func(fd *hgmtest.Device) {
			fd.GetUUIDFunc = func() (string, abi.Status) { return "", abi.DeviceLost }
		}},
		{"Name", func(fd *hgmtest.Device) {
			fd.GetNameFunc = func() (string, abi.Status) { return "", abi.DeviceLost }
		}},
		{"Memory", func(fd *hgmtest.Device) {
			fd.GetMemoryInfoV2Func = func() (abi.MemoryInfoV2, abi.Status) { return abi.MemoryInfoV2{}, abi.DeviceLost }
		}},
		{"PCI", func(fd *hgmtest.Device) {
			fd.GetPciInfoFunc = func() (abi.PciInfo, abi.Status) { return abi.PciInfo{}, abi.DeviceLost }
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fd := snapshotFake()
			tc.wire(fd)
			info, err := composedDevice(t, fd).Describe()
			if !errors.Is(err, ErrDeviceLost) {
				t.Fatalf("Describe error = %v, want ErrDeviceLost", err)
			}
			if !reflect.DeepEqual(info, DeviceInfo{}) {
				t.Errorf("info = %+v, want zero", info)
			}
		})
	}
}

func TestDescribePartialGroups(t *testing.T) {
	fd := snapshotFake()
	fd.GetClockInfoFunc = func(c abi.ClockType) (uint, abi.Status) {
		if c == abi.ClockVideo {
			return 0, abi.NotSupported
		}
		return 1000, abi.OK
	}
	fd.GetTotalEccErrorsFunc = func(kind abi.MemoryErrorType, scope abi.EccCounterType) (uint64, abi.Status) {
		if kind == abi.MemoryErrorUncorrected && scope == abi.EccVolatile {
			return 0, abi.NotSupported
		}
		return 9, abi.OK
	}
	info, err := composedDevice(t, fd).Describe()
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if info.Clocks == nil || info.Clocks.Video != 0 || info.Clocks.Graphics != 1000 {
		t.Errorf("Clocks = %+v", info.Clocks)
	}
	if !slices.Equal(info.Unsupported, []string{"Clocks.Video", "ECC.VolatileUncorrected"}) {
		t.Errorf("Unsupported = %v", info.Unsupported)
	}
	if info.ECC == nil || info.ECC.VolatileUncorrected != 0 || info.ECC.VolatileCorrected != 9 {
		t.Errorf("ECC = %+v", info.ECC)
	}
}

func TestDescribeNUMAUnknown(t *testing.T) {
	lib := composedLibrary(t, snapshotFake())
	lib.hostFS = host.New(host.WithRoot(t.TempDir()))
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	info, err := devs[0].Describe()
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if info.NUMANode != -1 {
		t.Errorf("NUMANode = %d, want -1", info.NUMANode)
	}
	if !slices.Contains(info.Unsupported, "NUMANode") {
		t.Errorf("Unsupported = %v, want NUMANode", info.Unsupported)
	}
}

func TestDescribeAfterClose(t *testing.T) {
	lib := composedLibrary(t, snapshotFake())
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := devs[0].Describe(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("Describe after Close = %v, want ErrNotInitialized", err)
	}
}
