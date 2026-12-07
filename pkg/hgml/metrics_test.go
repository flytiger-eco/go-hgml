/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

func TestMetricsSuccess(t *testing.T) {
	m, err := composedDevice(t, snapshotFake()).Metrics()
	if err != nil {
		t.Fatalf("Metrics: %v", err)
	}
	if m.Usage != (Usage{Compute: 40, Memory: 25}) {
		t.Errorf("Usage = %+v", m.Usage)
	}
	if m.Memory != (MemoryUsage{Total: 64 << 30, Reserved: 1 << 30, Free: 56 << 30, Used: 7 << 30}) {
		t.Errorf("Memory = %+v", m.Memory)
	}
	if m.PowerUsage != 42000 || m.Temperature != 42 {
		t.Errorf("power/temp = (%d, %d)", m.PowerUsage, m.Temperature)
	}
	if m.Clocks != (ClockSnapshot{Graphics: 1500, SM: 1500, Memory: 800, Video: 900}) {
		t.Errorf("Clocks = %+v", m.Clocks)
	}
	if m.PCIe != (PCIeThroughput{Tx: 100, Rx: 200}) {
		t.Errorf("PCIe = %+v", m.PCIe)
	}
	if len(m.Unsupported) != 0 {
		t.Errorf("Unsupported = %v, want none", m.Unsupported)
	}
}

func TestMetricsOptionalDegrades(t *testing.T) {
	cases := []struct {
		field string
		wire  func(*hgmtest.Device, abi.Status)
		check func(*testing.T, Metrics)
	}{
		{"Usage",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetUtilizationRatesFunc = func() (abi.Utilization, abi.Status) { return abi.Utilization{}, s }
			},
			func(t *testing.T, m Metrics) {
				if m.Usage != (Usage{}) {
					t.Errorf("Usage = %+v", m.Usage)
				}
			}},
		{"Memory",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetMemoryInfoV2Func = func() (abi.MemoryInfoV2, abi.Status) { return abi.MemoryInfoV2{}, s }
			},
			func(t *testing.T, m Metrics) {
				if m.Memory != (MemoryUsage{}) {
					t.Errorf("Memory = %+v", m.Memory)
				}
			}},
		{"PowerUsage",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetPowerUsageFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, m Metrics) {
				if m.PowerUsage != 0 {
					t.Errorf("PowerUsage = %d", m.PowerUsage)
				}
			}},
		{"Temperature",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetTemperatureFunc = func(abi.TemperatureSensors) (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, m Metrics) {
				if m.Temperature != 0 {
					t.Errorf("Temperature = %d", m.Temperature)
				}
			}},
		{"Clocks.Graphics",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetClockInfoFunc = func(abi.ClockType) (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, m Metrics) {
				if m.Clocks != (ClockSnapshot{}) {
					t.Errorf("Clocks = %+v", m.Clocks)
				}
			}},
		{"PCIe.Tx",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetPcieThroughputFunc = func(c abi.PcieUtilCounter) (uint, abi.Status) {
					if c == abi.PcieUtilTxBytes {
						return 0, s
					}
					return 200, abi.OK
				}
			},
			func(t *testing.T, m Metrics) {
				if m.PCIe != (PCIeThroughput{Tx: 0, Rx: 200}) {
					t.Errorf("PCIe = %+v", m.PCIe)
				}
			}},
		{"PCIe.Rx",
			func(fd *hgmtest.Device, s abi.Status) {
				fd.GetPcieThroughputFunc = func(c abi.PcieUtilCounter) (uint, abi.Status) {
					if c == abi.PcieUtilRxBytes {
						return 0, s
					}
					return 100, abi.OK
				}
			},
			func(t *testing.T, m Metrics) {
				if m.PCIe != (PCIeThroughput{Tx: 100, Rx: 0}) {
					t.Errorf("PCIe = %+v", m.PCIe)
				}
			}},
	}
	for _, tc := range cases {
		for _, code := range []abi.Status{abi.NotSupported, abi.FunctionNotFound, abi.InvalidArgument} {
			t.Run(tc.field+"/"+code.String(), func(t *testing.T) {
				fd := snapshotFake()
				tc.wire(fd, code)
				m, err := composedDevice(t, fd).Metrics()
				if err != nil {
					t.Fatalf("Metrics: %v", err)
				}
				if !slices.Contains(m.Unsupported, tc.field) {
					t.Errorf("Unsupported %v missing %s", m.Unsupported, tc.field)
				}
				tc.check(t, m)
			})
		}
	}
}

func TestMetricsHardError(t *testing.T) {
	fd := snapshotFake()
	fd.GetMemoryInfoV2Func = func() (abi.MemoryInfoV2, abi.Status) { return abi.MemoryInfoV2{}, abi.DeviceLost }
	m, err := composedDevice(t, fd).Metrics()
	if !errors.Is(err, ErrDeviceLost) {
		t.Fatalf("Metrics error = %v, want ErrDeviceLost", err)
	}
	if !reflect.DeepEqual(m, Metrics{}) {
		t.Errorf("m = %+v, want zero", m)
	}
}

func TestMetricsAfterClose(t *testing.T) {
	lib := composedLibrary(t, snapshotFake())
	devs, err := lib.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := devs[0].Metrics(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("Metrics after Close = %v, want ErrNotInitialized", err)
	}
}

// TestComposedConcurrent exercises Describe and Metrics from parallel
// goroutines against stateless fakes; run with -race to verify race-cleanliness.
func TestComposedConcurrent(t *testing.T) {
	d := composedDevice(t, snapshotFake())
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if _, err := d.Describe(); err != nil {
					t.Errorf("Describe: %v", err)
				}
				if _, err := d.Metrics(); err != nil {
					t.Errorf("Metrics: %v", err)
				}
			}
		}()
	}
	wg.Wait()
}
