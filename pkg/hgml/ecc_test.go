/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

func TestECCSuccess(t *testing.T) {
	fd := &fakeDevice{
		eccModeFn: func() (abi.EnableState, abi.EnableState, abi.Status) {
			return abi.FeatureEnabled, abi.FeatureDisabled, abi.OK
		},
		setEccModeFn: func(abi.EnableState) abi.Status { return abi.OK },
		totalEccFn: func(abi.MemoryErrorType, abi.EccCounterType) (uint64, abi.Status) {
			return 42, abi.OK
		},
		detailedEccFn: func(abi.MemoryErrorType, abi.EccCounterType) (abi.EccErrorCounts, abi.Status) {
			return abi.EccErrorCounts{L1Cache: 1, DeviceMemory: 2}, abi.OK
		},
	}
	d := newTestDevice(fd)
	cur, pend, err := d.ECCMode()
	if err != nil || cur != FeatureEnabled || pend != FeatureDisabled {
		t.Fatalf("ECCMode = (%v, %v, %v)", cur, pend, err)
	}
	if err := d.SetECCMode(FeatureEnabled); err != nil {
		t.Fatalf("SetECCMode = %v", err)
	}
	if v, err := d.ECCErrors(ECCErrorCorrected, ECCVolatile); err != nil || v != 42 {
		t.Fatalf("ECCErrors = (%d, %v)", v, err)
	}
	c, err := d.ECCErrorsByLocation(ECCErrorUncorrected, ECCAggregate)
	if err != nil || c.L1Cache != 1 || c.DeviceMemory != 2 {
		t.Fatalf("ECCErrorsByLocation = (%+v, %v)", c, err)
	}
}

func TestDefaultECCModeRawSymbol(t *testing.T) {
	d := newTestDevice(&fakeDevice{handle: 0x1})
	if _, err := d.DefaultECCMode(); !errors.Is(err, ErrSymbolMissing) {
		t.Fatalf("DefaultECCMode without library = %v, want ErrSymbolMissing", err)
	}
}

func TestProcessInfoConversion(t *testing.T) {
	fd := &fakeDevice{
		computeProcsFn: func() ([]abi.ProcessInfo, abi.Status) {
			return []abi.ProcessInfo{{PID: 100, UsedGpuMemory: 2048, GpuInstanceID: 3, ComputeInstanceID: 5}}, abi.OK
		},
		graphicsProcsFn: func() ([]abi.ProcessInfo, abi.Status) {
			return []abi.ProcessInfo{{PID: 200, UsedGpuMemory: 1024}}, abi.OK
		},
		mpsProcsFn: func() ([]abi.ProcessInfo, abi.Status) {
			return []abi.ProcessInfo{{PID: 300}}, abi.OK
		},
	}
	d := newTestDevice(fd)
	procs, err := d.ComputeProcesses()
	if err != nil || len(procs) != 1 {
		t.Fatalf("ComputeProcesses = (%v, %v)", procs, err)
	}
	p := procs[0]
	if p.PID != 100 || p.DeviceMemory != 2048 || p.SliceID != 3 || p.ComputeSliceID != 5 {
		t.Fatalf("ProcessInfo = %+v, want DeviceMemory=2048 SliceID=3 ComputeSliceID=5", p)
	}
	if g, err := d.GraphicsProcesses(); err != nil || len(g) != 1 || g[0].DeviceMemory != 1024 {
		t.Fatalf("GraphicsProcesses = (%v, %v)", g, err)
	}
	if m, err := d.MPSProcesses(); err != nil || len(m) != 1 || m[0].PID != 300 {
		t.Fatalf("MPSProcesses = (%v, %v)", m, err)
	}
}

func TestAccounting(t *testing.T) {
	fd := &fakeDevice{
		accountingModeFn: func() (abi.EnableState, abi.Status) { return abi.FeatureEnabled, abi.OK },
		setAccountingFn:  func(abi.EnableState) abi.Status { return abi.OK },
		accountingPidsFn: func() ([]uint, abi.Status) { return []uint{1, 2}, abi.OK },
		accountingStatsFn: func(uint) (abi.AccountingStats, abi.Status) {
			return abi.AccountingStats{GPUUtilization: 50, MaxMemoryUsage: 999}, abi.OK
		},
	}
	d := newTestDevice(fd)
	if m, err := d.AccountingMode(); err != nil || m != FeatureEnabled {
		t.Fatalf("AccountingMode = (%v, %v)", m, err)
	}
	if err := d.SetAccountingMode(FeatureEnabled); err != nil {
		t.Fatalf("SetAccountingMode = %v", err)
	}
	if p, err := d.AccountingPids(); err != nil || len(p) != 2 {
		t.Fatalf("AccountingPids = (%v, %v)", p, err)
	}
	if s, err := d.AccountingStats(1); err != nil || s.MaxMemoryUsage != 999 {
		t.Fatalf("AccountingStats = (%+v, %v)", s, err)
	}
}

func TestECCProcessErrorPropagation(t *testing.T) {
	ns := abi.NotSupported
	fd := &fakeDevice{
		eccModeFn:    func() (abi.EnableState, abi.EnableState, abi.Status) { return 0, 0, ns },
		setEccModeFn: func(abi.EnableState) abi.Status { return ns },
		totalEccFn:   func(abi.MemoryErrorType, abi.EccCounterType) (uint64, abi.Status) { return 0, ns },
		detailedEccFn: func(abi.MemoryErrorType, abi.EccCounterType) (abi.EccErrorCounts, abi.Status) {
			return abi.EccErrorCounts{}, ns
		},
		computeProcsFn:    func() ([]abi.ProcessInfo, abi.Status) { return nil, ns },
		graphicsProcsFn:   func() ([]abi.ProcessInfo, abi.Status) { return nil, ns },
		mpsProcsFn:        func() ([]abi.ProcessInfo, abi.Status) { return nil, ns },
		accountingModeFn:  func() (abi.EnableState, abi.Status) { return 0, ns },
		setAccountingFn:   func(abi.EnableState) abi.Status { return ns },
		accountingPidsFn:  func() ([]uint, abi.Status) { return nil, ns },
		accountingStatsFn: func(uint) (abi.AccountingStats, abi.Status) { return abi.AccountingStats{}, ns },
	}
	d := newTestDevice(fd)
	tests := []struct {
		name string
		call func() error
	}{
		{"ECCMode", func() error { _, _, err := d.ECCMode(); return err }},
		{"SetECCMode", func() error { return d.SetECCMode(FeatureEnabled) }},
		{"ECCErrors", func() error { _, err := d.ECCErrors(ECCErrorCorrected, ECCVolatile); return err }},
		{"ECCErrorsByLocation", func() error { _, err := d.ECCErrorsByLocation(ECCErrorCorrected, ECCVolatile); return err }},
		{"ComputeProcesses", func() error { _, err := d.ComputeProcesses(); return err }},
		{"GraphicsProcesses", func() error { _, err := d.GraphicsProcesses(); return err }},
		{"MPSProcesses", func() error { _, err := d.MPSProcesses(); return err }},
		{"AccountingMode", func() error { _, err := d.AccountingMode(); return err }},
		{"SetAccountingMode", func() error { return d.SetAccountingMode(FeatureEnabled) }},
		{"AccountingPids", func() error { _, err := d.AccountingPids(); return err }},
		{"AccountingStats", func() error { _, err := d.AccountingStats(1); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrNotSupported) {
				t.Fatalf("%s error = %v, want ErrNotSupported", tt.name, err)
			}
		})
	}
}
