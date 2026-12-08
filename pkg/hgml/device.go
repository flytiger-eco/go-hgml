/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/host"
)

// handle binds a product handle to a session and generation token. Every handle
// method checks the session before touching the raw handle, so use after the
// final Close returns ErrNotInitialized.
type handle struct {
	sess *session
	gen  uint64
}

// check reports ErrNotInitialized if the session is no longer live or the
// generation is stale.
func (h handle) check() error {
	_, err := h.sess.acquire(h.gen)
	return err
}

// Device is a handle to a single PPU device (whole card or MIG device). Obtain
// one from Library.Device, Library.Devices or the MIG/chassis accessors. Its
// methods are grouped by domain and implement the segregated consumer interfaces
// Identity, Memory, Thermal, Power, Clocks, PCIDomain, ICN, ECC, Processes, MIG,
// Fabric and Telemetry; depend on the narrow interface you need rather than
// *Device.
//
// Every accessor is a noun (Index, Memory, Temperature, ...) and every mutator a
// verb (SetPowerLimit, SetPersistenceMode, ...). All return an error that is nil
// on success and classifiable with errors.Is / StatusOf. A Device is safe for
// concurrent use.
type Device struct {
	handle
	raw    abi.Device
	label  string
	hostFS host.FS
}

// device wraps a raw device handle sharing this Device's session and host
// filesystem, used for MIG/parent device navigation.
func (d *Device) device(raw abi.Device, label string) *Device {
	return &Device{handle: d.handle, raw: raw, label: label, hostFS: d.hostFS}
}

// Index returns the device enumeration index (hgmlDeviceGetIndex).
func (d *Device) Index() (int, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetIndex()
	return v, wrap("Index", d.label, ret)
}

// UUID returns the device UUID (hgmlDeviceGetUUID).
func (d *Device) UUID() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetUUID()
	return v, wrap("UUID", d.label, ret)
}

// Name returns the device product name (hgmlDeviceGetName).
func (d *Device) Name() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetName()
	return v, wrap("Name", d.label, ret)
}

// Serial returns the device serial number (hgmlDeviceGetSerial).
func (d *Device) Serial() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetSerial()
	return v, wrap("Serial", d.label, ret)
}

// MinorNumber returns the device node minor number (hgmlDeviceGetMinorNumber).
func (d *Device) MinorNumber() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetMinorNumber()
	return v, wrap("MinorNumber", d.label, ret)
}

// BoardID returns a unique board identifier (hgmlDeviceGetBoardId).
func (d *Device) BoardID() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetBoardID()
	return v, wrap("BoardID", d.label, ret)
}

// BoardPartNumber returns the board part number (hgmlDeviceGetBoardPartNumber).
func (d *Device) BoardPartNumber() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetBoardPartNumber()
	return v, wrap("BoardPartNumber", d.label, ret)
}

// ModuleID returns the module identifier on a multi-device board
// (hgmlDeviceGetModuleId).
func (d *Device) ModuleID() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetModuleID()
	return v, wrap("ModuleID", d.label, ret)
}

// Brand returns the device brand family (hgmlDeviceGetBrand).
func (d *Device) Brand() (Brand, error) {
	if err := d.check(); err != nil {
		return BrandUnknown, err
	}
	v, ret := d.raw.GetBrand()
	return v, wrap("Brand", d.label, ret)
}

// Architecture returns the device architecture family (hgmlDeviceGetArchitecture).
func (d *Device) Architecture() (Architecture, error) {
	if err := d.check(); err != nil {
		return ArchUnknown, err
	}
	v, ret := d.raw.GetArchitecture()
	return v, wrap("Architecture", d.label, ret)
}

// Attributes returns the resource slices of the (MIG) device
// (hgmlDeviceGetAttributes_v2).
func (d *Device) Attributes() (DeviceAttributes, error) {
	if err := d.check(); err != nil {
		return DeviceAttributes{}, err
	}
	v, ret := d.raw.GetAttributes()
	return v, wrap("Attributes", d.label, ret)
}

// CoreCount returns the number of device cores (hgmlDeviceGetNumGpuCores).
func (d *Device) CoreCount() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetNumGpuCores()
	return v, wrap("CoreCount", d.label, ret)
}

// MemoryBusWidth returns the memory bus width in bits (hgmlDeviceGetMemoryBusWidth).
func (d *Device) MemoryBusWidth() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetMemoryBusWidth()
	return v, wrap("MemoryBusWidth", d.label, ret)
}

// VbiosVersion returns the video BIOS version string (hgmlDeviceGetVbiosVersion).
func (d *Device) VbiosVersion() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetVbiosVersion()
	return v, wrap("VbiosVersion", d.label, ret)
}

// InforomVersion returns the version of the given inforom object
// (hgmlDeviceGetInforomVersion).
func (d *Device) InforomVersion(object InforomObject) (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetInforomVersion(object)
	return v, wrap("InforomVersion", d.label, ret)
}

// InforomImageVersion returns the inforom image version string
// (hgmlDeviceGetInforomImageVersion).
func (d *Device) InforomImageVersion() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetInforomImageVersion()
	return v, wrap("InforomImageVersion", d.label, ret)
}

// MultiDeviceBoard reports whether the device is on a multi-device board
// (hgmlDeviceGetMultiGpuBoard).
func (d *Device) MultiDeviceBoard() (bool, error) {
	if err := d.check(); err != nil {
		return false, err
	}
	v, ret := d.raw.GetMultiGpuBoard()
	return v, wrap("MultiDeviceBoard", d.label, ret)
}

// IrqNum returns the interrupt number used by the device (hgmlDeviceGetIrqNum).
func (d *Device) IrqNum() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetIrqNum()
	return v, wrap("IrqNum", d.label, ret)
}

// DisplayMode reports whether display output is enabled (hgmlDeviceGetDisplayMode).
func (d *Device) DisplayMode() (EnableState, error) {
	if err := d.check(); err != nil {
		return FeatureDisabled, err
	}
	v, ret := d.raw.GetDisplayMode()
	return v, wrap("DisplayMode", d.label, ret)
}

// DisplayActive reports whether display output is active (hgmlDeviceGetDisplayActive).
func (d *Device) DisplayActive() (EnableState, error) {
	if err := d.check(); err != nil {
		return FeatureDisabled, err
	}
	v, ret := d.raw.GetDisplayActive()
	return v, wrap("DisplayActive", d.label, ret)
}

// PersistenceMode reports whether persistence mode is enabled
// (hgmlDeviceGetPersistenceMode).
func (d *Device) PersistenceMode() (EnableState, error) {
	if err := d.check(); err != nil {
		return FeatureDisabled, err
	}
	v, ret := d.raw.GetPersistenceMode()
	return v, wrap("PersistenceMode", d.label, ret)
}

// SetPersistenceMode enables or disables persistence mode
// (hgmlDeviceSetPersistenceMode).
func (d *Device) SetPersistenceMode(mode EnableState) error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("SetPersistenceMode", d.label, d.raw.SetPersistenceMode(mode))
}

// ComputeMode returns the device compute mode (hgmlDeviceGetComputeMode).
func (d *Device) ComputeMode() (ComputeMode, error) {
	if err := d.check(); err != nil {
		return ComputeModeDefault, err
	}
	v, ret := d.raw.GetComputeMode()
	return v, wrap("ComputeMode", d.label, ret)
}

// SetComputeMode sets the device compute mode (hgmlDeviceSetComputeMode).
func (d *Device) SetComputeMode(mode ComputeMode) error {
	if err := d.check(); err != nil {
		return err
	}
	return wrap("SetComputeMode", d.label, d.raw.SetComputeMode(mode))
}

// DriverModel returns the current and pending driver model
// (hgmlDeviceGetDriverModel). The PPU driver reports DriverLinux.
func (d *Device) DriverModel() (current, pending DriverModel, err error) {
	if err := d.check(); err != nil {
		return DriverLinux, DriverLinux, err
	}
	current, pending, ret := d.raw.GetDriverModel()
	return current, pending, wrap("DriverModel", d.label, ret)
}

// GpuOperationMode returns the current and pending device operation mode
// (hgmlDeviceGetGpuOperationMode).
func (d *Device) GpuOperationMode() (current, pending GpuOperationMode, err error) {
	if err := d.check(); err != nil {
		return GomAllOn, GomAllOn, err
	}
	current, pending, ret := d.raw.GetGpuOperationMode()
	return current, pending, wrap("GpuOperationMode", d.label, ret)
}

// BridgeChipInfo returns the bridge chip hierarchy between device and host
// (hgmlDeviceGetBridgeChipInfo).
func (d *Device) BridgeChipInfo() (BridgeChipHierarchy, error) {
	if err := d.check(); err != nil {
		return BridgeChipHierarchy{}, err
	}
	v, ret := d.raw.GetBridgeChipInfo()
	return v, wrap("BridgeChipInfo", d.label, ret)
}

// PgpuMetadata returns the physical-device metadata string
// (hgmlDeviceGetPgpuMetadataString).
func (d *Device) PgpuMetadata() (string, error) {
	if err := d.check(); err != nil {
		return "", err
	}
	v, ret := d.raw.GetPgpuMetadataString()
	return v, wrap("PgpuMetadata", d.label, ret)
}

// C2CEnabled reports whether chip-to-chip (C2C) mode is enabled
// (hgmlDeviceGetC2cModeInfoV).
func (d *Device) C2CEnabled() (bool, error) {
	if err := d.check(); err != nil {
		return false, err
	}
	v, ret := d.raw.GetC2cModeInfo()
	return v, wrap("C2CEnabled", d.label, ret)
}

// HGGCCapability returns the HGGC compute capability
// (hgmlDeviceGetHggcComputeCapability).
func (d *Device) HGGCCapability() (ComputeCapability, error) {
	if err := d.check(); err != nil {
		return ComputeCapability{}, err
	}
	major, minor, ret := d.raw.GetHggcComputeCapability()
	return ComputeCapability{Major: major, Minor: minor}, wrap("HGGCCapability", d.label, ret)
}
