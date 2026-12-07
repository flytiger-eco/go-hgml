/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/host"
)

// newTestDevice builds a Device bound to a live isolated session, for accessor
// tests that do not need the library enumeration path.
func newTestDevice(fd *fakeDevice) *Device {
	s := &session{refs: 1, gen: 1}
	return &Device{handle: handle{sess: s, gen: 1}, raw: fd, label: "index 0", hostFS: host.New()}
}

func TestIdentitySuccess(t *testing.T) {
	fd := &fakeDevice{
		indexFn:         func() (int, abi.Status) { return 3, abi.OK },
		uuidFn:          func() (string, abi.Status) { return "GPU-abc", abi.OK },
		nameFn:          func() (string, abi.Status) { return "PPU-9000", abi.OK },
		serialFn:        func() (string, abi.Status) { return "SN42", abi.OK },
		brandFn:         func() (abi.Brand, abi.Status) { return abi.BrandZhenwu, abi.OK },
		architectureFn:  func() (abi.DeviceArchitecture, abi.Status) { return abi.ArchZhenwu, abi.OK },
		coreCountFn:     func() (uint, abi.Status) { return 128, abi.OK },
		hggcCapFn:       func() (int, int, abi.Status) { return 9, 1, abi.OK },
		c2cFn:           func() (bool, abi.Status) { return true, abi.OK },
		multiGpuBoardFn: func() (bool, abi.Status) { return true, abi.OK },
	}
	d := newTestDevice(fd)
	if v, err := d.Index(); err != nil || v != 3 {
		t.Fatalf("Index = (%d, %v)", v, err)
	}
	if v, err := d.UUID(); err != nil || v != "GPU-abc" {
		t.Fatalf("UUID = (%q, %v)", v, err)
	}
	if v, err := d.Name(); err != nil || v != "PPU-9000" {
		t.Fatalf("Name = (%q, %v)", v, err)
	}
	if v, err := d.Brand(); err != nil || v != BrandZhenwu {
		t.Fatalf("Brand = (%v, %v)", v, err)
	}
	if v, err := d.Architecture(); err != nil || v != ArchZhenwu {
		t.Fatalf("Architecture = (%v, %v)", v, err)
	}
	if v, err := d.CoreCount(); err != nil || v != 128 {
		t.Fatalf("CoreCount = (%d, %v)", v, err)
	}
	cc, err := d.HGGCCapability()
	if err != nil || cc.Major != 9 || cc.Minor != 1 {
		t.Fatalf("HGGCCapability = (%+v, %v)", cc, err)
	}
	if v, err := d.C2CEnabled(); err != nil || !v {
		t.Fatalf("C2CEnabled = (%v, %v)", v, err)
	}
}

func TestIdentityErrorPropagation(t *testing.T) {
	ns := abi.NotSupported
	fd := &fakeDevice{
		indexFn:           func() (int, abi.Status) { return 0, ns },
		uuidFn:            func() (string, abi.Status) { return "", ns },
		nameFn:            func() (string, abi.Status) { return "", ns },
		serialFn:          func() (string, abi.Status) { return "", ns },
		minorNumberFn:     func() (uint, abi.Status) { return 0, ns },
		boardIDFn:         func() (uint, abi.Status) { return 0, ns },
		boardPartNumberFn: func() (string, abi.Status) { return "", ns },
		moduleIDFn:        func() (uint, abi.Status) { return 0, ns },
		brandFn:           func() (abi.Brand, abi.Status) { return 0, ns },
		architectureFn:    func() (abi.DeviceArchitecture, abi.Status) { return 0, ns },
		attributesFn:      func() (abi.DeviceAttributes, abi.Status) { return abi.DeviceAttributes{}, ns },
		coreCountFn:       func() (uint, abi.Status) { return 0, ns },
		memoryBusWidthFn:  func() (uint, abi.Status) { return 0, ns },
		vbiosVersionFn:    func() (string, abi.Status) { return "", ns },
		inforomVersionFn:  func(abi.InforomObject) (string, abi.Status) { return "", ns },
		inforomImageFn:    func() (string, abi.Status) { return "", ns },
		multiGpuBoardFn:   func() (bool, abi.Status) { return false, ns },
		irqNumFn:          func() (uint, abi.Status) { return 0, ns },
		displayModeFn:     func() (abi.EnableState, abi.Status) { return 0, ns },
		displayActiveFn:   func() (abi.EnableState, abi.Status) { return 0, ns },
		persistenceModeFn: func() (abi.EnableState, abi.Status) { return 0, ns },
		setPersistenceFn:  func(abi.EnableState) abi.Status { return ns },
		computeModeFn:     func() (abi.ComputeMode, abi.Status) { return 0, ns },
		setComputeModeFn:  func(abi.ComputeMode) abi.Status { return ns },
		driverModelFn:     func() (abi.DriverModel, abi.DriverModel, abi.Status) { return 0, 0, ns },
		gomFn:             func() (abi.GpuOperationMode, abi.GpuOperationMode, abi.Status) { return 0, 0, ns },
		bridgeChipFn:      func() (abi.BridgeChipHierarchy, abi.Status) { return abi.BridgeChipHierarchy{}, ns },
		pgpuMetadataFn:    func() (string, abi.Status) { return "", ns },
		c2cFn:             func() (bool, abi.Status) { return false, ns },
		hggcCapFn:         func() (int, int, abi.Status) { return 0, 0, ns },
	}
	d := newTestDevice(fd)
	tests := []struct {
		name string
		call func() error
	}{
		{"Index", func() error { _, err := d.Index(); return err }},
		{"UUID", func() error { _, err := d.UUID(); return err }},
		{"Name", func() error { _, err := d.Name(); return err }},
		{"Serial", func() error { _, err := d.Serial(); return err }},
		{"MinorNumber", func() error { _, err := d.MinorNumber(); return err }},
		{"BoardID", func() error { _, err := d.BoardID(); return err }},
		{"BoardPartNumber", func() error { _, err := d.BoardPartNumber(); return err }},
		{"ModuleID", func() error { _, err := d.ModuleID(); return err }},
		{"Brand", func() error { _, err := d.Brand(); return err }},
		{"Architecture", func() error { _, err := d.Architecture(); return err }},
		{"Attributes", func() error { _, err := d.Attributes(); return err }},
		{"CoreCount", func() error { _, err := d.CoreCount(); return err }},
		{"MemoryBusWidth", func() error { _, err := d.MemoryBusWidth(); return err }},
		{"VbiosVersion", func() error { _, err := d.VbiosVersion(); return err }},
		{"InforomVersion", func() error { _, err := d.InforomVersion(InforomOem); return err }},
		{"InforomImageVersion", func() error { _, err := d.InforomImageVersion(); return err }},
		{"MultiDeviceBoard", func() error { _, err := d.MultiDeviceBoard(); return err }},
		{"IrqNum", func() error { _, err := d.IrqNum(); return err }},
		{"DisplayMode", func() error { _, err := d.DisplayMode(); return err }},
		{"DisplayActive", func() error { _, err := d.DisplayActive(); return err }},
		{"PersistenceMode", func() error { _, err := d.PersistenceMode(); return err }},
		{"SetPersistenceMode", func() error { return d.SetPersistenceMode(FeatureEnabled) }},
		{"ComputeMode", func() error { _, err := d.ComputeMode(); return err }},
		{"SetComputeMode", func() error { return d.SetComputeMode(ComputeModeDefault) }},
		{"DriverModel", func() error { _, _, err := d.DriverModel(); return err }},
		{"GpuOperationMode", func() error { _, _, err := d.GpuOperationMode(); return err }},
		{"BridgeChipInfo", func() error { _, err := d.BridgeChipInfo(); return err }},
		{"PgpuMetadata", func() error { _, err := d.PgpuMetadata(); return err }},
		{"C2CEnabled", func() error { _, err := d.C2CEnabled(); return err }},
		{"HGGCCapability", func() error { _, err := d.HGGCCapability(); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, ErrNotSupported) {
				t.Fatalf("%s error = %v, want ErrNotSupported", tt.name, err)
			}
		})
	}
}

func TestMemorySuccess(t *testing.T) {
	fd := &fakeDevice{
		memoryV2Fn: func() (abi.MemoryInfoV2, abi.Status) {
			return abi.MemoryInfoV2{Total: 100, Reserved: 5, Free: 60, Used: 35}, abi.OK
		},
		bar1Fn: func() (abi.BAR1MemoryInfo, abi.Status) {
			return abi.BAR1MemoryInfo{Total: 10, Free: 7, Used: 3}, abi.OK
		},
		utilizationFn: func() (abi.Utilization, abi.Status) { return abi.Utilization{GPU: 40, Memory: 25}, abi.OK },
		encoderUtilFn: func() (uint, uint, abi.Status) { return 11, 1000, abi.OK },
		decoderUtilFn: func() (uint, uint, abi.Status) { return 22, 2000, abi.OK },
	}
	d := newTestDevice(fd)
	m, err := d.Memory()
	if err != nil || m.Total != 100 || m.Reserved != 5 || m.Used != 35 {
		t.Fatalf("Memory = (%+v, %v)", m, err)
	}
	if b, err := d.BAR1Memory(); err != nil || b.Used != 3 {
		t.Fatalf("BAR1Memory = (%+v, %v)", b, err)
	}
	u, err := d.Usage()
	if err != nil || u.Compute != 40 || u.Memory != 25 {
		t.Fatalf("Usage = (%+v, %v), want Compute=40 (GPU->Compute)", u, err)
	}
	if util, period, err := d.EncoderUsage(); err != nil || util != 11 || period != 1000 {
		t.Fatalf("EncoderUsage = (%d, %d, %v)", util, period, err)
	}
	if util, period, err := d.DecoderUsage(); err != nil || util != 22 || period != 2000 {
		t.Fatalf("DecoderUsage = (%d, %d, %v)", util, period, err)
	}
}

func TestThermalPowerClocksSuccess(t *testing.T) {
	fd := &fakeDevice{
		temperatureFn:   func(abi.TemperatureSensors) (uint, abi.Status) { return 55, abi.OK },
		tempThresholdFn: func(abi.TemperatureThreshold) (uint, abi.Status) { return 90, abi.OK },
		fanSpeedFn:      func() (uint, abi.Status) { return 30, abi.OK },
		numFansFn:       func() (uint, abi.Status) { return 2, abi.OK },
		perfStateFn:     func() (abi.PState, abi.Status) { return abi.PState0, abi.OK },
		powerUsageFn:    func() (uint, abi.Status) { return 70000, abi.OK },
		powerLimitFn:    func() (uint, abi.Status) { return 400000, abi.OK },
		energyFn:        func() (uint64, abi.Status) { return 123456, abi.OK },
		setPowerLimitFn: func(uint) abi.Status { return abi.OK },
		clockInfoFn:     func(abi.ClockType) (uint, abi.Status) { return 1500, abi.OK },
		maxClockFn:      func(abi.ClockType) (uint, abi.Status) { return 2000, abi.OK },
		supportedMemFn:  func() ([]uint, abi.Status) { return []uint{1000, 1200}, abi.OK },
		clockEventFn:    func() (uint64, abi.Status) { return 0x4, abi.OK },
	}
	d := newTestDevice(fd)
	if v, err := d.Temperature(TempSensorGPU); err != nil || v != 55 {
		t.Fatalf("Temperature = (%d, %v)", v, err)
	}
	if v, err := d.TemperatureLimit(TempLimitShutdown); err != nil || v != 90 {
		t.Fatalf("TemperatureLimit = (%d, %v)", v, err)
	}
	if v, err := d.FanSpeed(); err != nil || v != 30 {
		t.Fatalf("FanSpeed = (%d, %v)", v, err)
	}
	if v, err := d.PerformanceState(); err != nil || v != PerfState0 {
		t.Fatalf("PerformanceState = (%v, %v)", v, err)
	}
	if v, err := d.PowerUsage(); err != nil || v != 70000 {
		t.Fatalf("PowerUsage = (%d, %v)", v, err)
	}
	if v, err := d.EnergyConsumption(); err != nil || v != 123456 {
		t.Fatalf("EnergyConsumption = (%d, %v)", v, err)
	}
	if err := d.SetPowerLimit(350000); err != nil {
		t.Fatalf("SetPowerLimit = %v", err)
	}
	if v, err := d.Clock(ClockGraphics); err != nil || v != 1500 {
		t.Fatalf("Clock = (%d, %v)", v, err)
	}
	if v, err := d.MaxClock(ClockSM); err != nil || v != 2000 {
		t.Fatalf("MaxClock = (%d, %v)", v, err)
	}
	if v, err := d.SupportedMemoryClocks(); err != nil || len(v) != 2 {
		t.Fatalf("SupportedMemoryClocks = (%v, %v)", v, err)
	}
	if v, err := d.ClockEventReasons(); err != nil || v != 0x4 {
		t.Fatalf("ClockEventReasons = (%d, %v)", v, err)
	}
}

func TestFabricDeprecated(t *testing.T) {
	fd := &fakeDevice{
		fabricFn: func() (abi.GpuFabricInfo, abi.Status) {
			return abi.GpuFabricInfo{CliqueID: 7, State: abi.FabricStateCompleted}, abi.OK
		},
	}
	d := newTestDevice(fd)
	f, err := d.Fabric()
	if err != nil || f.CliqueID != 7 || f.State != FabricStateCompleted {
		t.Fatalf("Fabric = (%+v, %v)", f, err)
	}
}
