/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/host"
)

// fakeSysfs builds a temporary sysfs tree with the given cpu/possible and
// node/online range lists, for host-sized affinity tests.
func fakeSysfs(t *testing.T, cpuPossible, nodeOnline string) host.FS {
	t.Helper()
	root := t.TempDir()
	cpuDir := filepath.Join(root, "devices", "system", "cpu")
	nodeDir := filepath.Join(root, "devices", "system", "node")
	if err := os.MkdirAll(cpuDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(nodeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cpuDir, "possible"), []byte(cpuPossible), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nodeDir, "online"), []byte(nodeOnline), 0o644); err != nil {
		t.Fatal(err)
	}
	return host.New(host.WithRoot(root))
}

func TestPCIInfoAndLink(t *testing.T) {
	fd := &fakeDevice{
		pciInfoFn: func() (abi.PciInfo, abi.Status) {
			return abi.PciInfo{BusID: "00000001:03:00.0", Domain: 1, GlobalPpuID: 9}, abi.OK
		},
		pcieGenFn:        func() (uint, abi.Status) { return 4, abi.OK },
		pcieWidthFn:      func() (uint, abi.Status) { return 16, abi.OK },
		pcieThroughputFn: func(abi.PcieUtilCounter) (uint, abi.Status) { return 1024, abi.OK },
	}
	d := newTestDevice(fd)
	p, err := d.PCI()
	if err != nil || p.BusID != "00000001:03:00.0" || p.GlobalPpuID != 9 {
		t.Fatalf("PCI = (%+v, %v)", p, err)
	}
	link, err := d.PCIeLink()
	if err != nil || link.Generation != 4 || link.Width != 16 {
		t.Fatalf("PCIeLink = (%+v, %v)", link, err)
	}
	if v, err := d.PCIeThroughput(PcieUtilTxBytes); err != nil || v != 1024 {
		t.Fatalf("PCIeThroughput = (%d, %v)", v, err)
	}
}

func TestCPUAffinityHostSized(t *testing.T) {
	var gotSize uint
	fd := &fakeDevice{cpuAffinityFn: func(n uint) ([]uint64, abi.Status) {
		gotSize = n
		return []uint64{0b1010}, abi.OK // CPUs 1 and 3
	}}
	d := newTestDevice(fd)
	d.hostFS = fakeSysfs(t, "0-7", "0-1") // 8 CPUs -> 1 word

	mask, err := d.CPUAffinity()
	if err != nil || gotSize != 1 {
		t.Fatalf("CPUAffinity = (%v, %v), size=%d, want size 1", mask, err, gotSize)
	}
	cpus, err := d.CPUs()
	if err != nil || !reflect.DeepEqual(cpus, []int{1, 3}) {
		t.Fatalf("CPUs = (%v, %v), want [1 3]", cpus, err)
	}
}

func TestCPUAffinityInsufficientSizeRetry(t *testing.T) {
	var sizes []uint
	fd := &fakeDevice{cpuAffinityFn: func(n uint) ([]uint64, abi.Status) {
		sizes = append(sizes, n)
		if n < 2 {
			return nil, abi.InsufficientSize
		}
		return []uint64{0xFF}, abi.OK
	}}
	d := newTestDevice(fd)
	d.hostFS = fakeSysfs(t, "0-7", "0-1") // start at 1 word

	mask, err := d.CPUAffinity()
	if err != nil {
		t.Fatalf("CPUAffinity after retry = %v", err)
	}
	if !reflect.DeepEqual(sizes, []uint{1, 2}) {
		t.Fatalf("sizes = %v, want [1 2] (double on InsufficientSize)", sizes)
	}
	if len(mask) != 1 || mask[0] != 0xFF {
		t.Fatalf("mask = %v, want [255]", mask)
	}
}

func TestCPUAffinityHostUnavailableFallback(t *testing.T) {
	var gotSize uint
	fd := &fakeDevice{cpuAffinityFn: func(n uint) ([]uint64, abi.Status) {
		gotSize = n
		return []uint64{0x1}, abi.OK
	}}
	d := newTestDevice(fd)
	d.hostFS = host.New(host.WithRoot(t.TempDir())) // no cpu/possible -> sizing fails

	if _, err := d.CPUAffinity(); err != nil {
		t.Fatalf("CPUAffinity with unavailable host = %v", err)
	}
	if gotSize != defaultAffinityWords {
		t.Fatalf("fallback size = %d, want %d", gotSize, defaultAffinityWords)
	}
}

func TestNUMAAffinity(t *testing.T) {
	var gotSize uint
	fd := &fakeDevice{memoryAffinityFn: func(n uint, _ abi.AffinityScope) ([]uint64, abi.Status) {
		gotSize = n
		return []uint64{0b11}, abi.OK
	}}
	d := newTestDevice(fd)
	d.hostFS = fakeSysfs(t, "0-7", "0-1") // 2 nodes -> 1 word

	mask, err := d.NUMAAffinity(AffinityScopeNode)
	if err != nil || gotSize != 1 || len(mask) != 1 || mask[0] != 0b11 {
		t.Fatalf("NUMAAffinity = (%v, %v), size=%d", mask, err, gotSize)
	}
}

func TestAffinityWords(t *testing.T) {
	tests := []struct {
		count int
		want  uint
	}{
		{0, 1},
		{-3, 1},
		{1, 1},
		{64, 1},
		{65, 2},
		{128, 2},
		{1024, 16},
	}
	for _, tt := range tests {
		if got := affinityWords(tt.count); got != tt.want {
			t.Errorf("affinityWords(%d) = %d, want %d", tt.count, got, tt.want)
		}
	}
}

func TestRawSymbolAccessorsWithoutLibrary(t *testing.T) {
	// SetCPUAffinity/ClearCPUAffinity/BusType call raw symbols directly. With no
	// library loaded the resolved symbol pointer is nil, so the wrapper returns
	// FunctionNotFound. This is deterministic and hardware-free.
	d := newTestDevice(&fakeDevice{handle: 0x1234})
	tests := []struct {
		name string
		call func() error
	}{
		{"SetCPUAffinity", func() error { return d.SetCPUAffinity() }},
		{"ClearCPUAffinity", func() error { return d.ClearCPUAffinity() }},
		{"BusType", func() error { _, err := d.BusType(); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrSymbolMissing) {
				t.Fatalf("%s error = %v, want ErrSymbolMissing", tt.name, err)
			}
		})
	}
}

func TestPCIErrorPropagation(t *testing.T) {
	ns := abi.NotSupported
	fd := &fakeDevice{
		pciInfoFn:          func() (abi.PciInfo, abi.Status) { return abi.PciInfo{}, ns },
		pcieGenFn:          func() (uint, abi.Status) { return 0, ns },
		pcieWidthFn:        func() (uint, abi.Status) { return 0, ns },
		pcieThroughputFn:   func(abi.PcieUtilCounter) (uint, abi.Status) { return 0, ns },
		cpuAffinityFn:      func(uint) ([]uint64, abi.Status) { return nil, ns },
		cpuAffinityScopeFn: func(uint, abi.AffinityScope) ([]uint64, abi.Status) { return nil, ns },
		memoryAffinityFn:   func(uint, abi.AffinityScope) ([]uint64, abi.Status) { return nil, ns },
	}
	d := newTestDevice(fd)
	tests := []struct {
		name string
		call func() error
	}{
		{"PCI", func() error { _, err := d.PCI(); return err }},
		{"PCIeLink", func() error { _, err := d.PCIeLink(); return err }},
		{"PCIeThroughput", func() error { _, err := d.PCIeThroughput(PcieUtilRxBytes); return err }},
		{"CPUAffinity", func() error { _, err := d.CPUAffinity(); return err }},
		{"CPUAffinityWithinScope", func() error { _, err := d.CPUAffinityWithinScope(AffinityScopeNode); return err }},
		{"NUMAAffinity", func() error { _, err := d.NUMAAffinity(AffinityScopeNode); return err }},
		{"CPUs", func() error { _, err := d.CPUs(); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrNotSupported) {
				t.Fatalf("%s error = %v, want ErrNotSupported", tt.name, err)
			}
		})
	}
}
