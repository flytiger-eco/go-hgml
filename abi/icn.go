/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// IcnLinkMaxLinks is the maximum number of ICN links per device
// (HGML_ICNLINK_MAX_LINKS from hgml.h).
const IcnLinkMaxLinks = C.HGML_ICNLINK_MAX_LINKS

// IcnLinkCapability identifies an ICN link capability to query.
type IcnLinkCapability int32

// IcnLinkCapability values.
const (
	IcnCapP2PSupported  IcnLinkCapability = 0
	IcnCapSysmemAccess  IcnLinkCapability = 1
	IcnCapP2PAtomics    IcnLinkCapability = 2
	IcnCapSysmemAtomics IcnLinkCapability = 3
	IcnCapSliBridge     IcnLinkCapability = 4
	IcnCapValid         IcnLinkCapability = 5
)

// IcnLinkErrorCounter identifies an ICN link error counter.
type IcnLinkErrorCounter int32

// IcnLinkErrorCounter values.
const (
	IcnErrorDLReplay   IcnLinkErrorCounter = 0
	IcnErrorDLRecovery IcnLinkErrorCounter = 1
	IcnErrorDLCrcFlit  IcnLinkErrorCounter = 2
	IcnErrorDLCrcData  IcnLinkErrorCounter = 3
	IcnErrorDLEccData  IcnLinkErrorCounter = 4
)

// IcnLinkDeviceType identifies the device at the remote end of an ICN link.
type IcnLinkDeviceType int32

// IcnLinkDeviceType values.
const (
	IcnDevicePPU     IcnLinkDeviceType = 0x00
	IcnDeviceIBMNPU  IcnLinkDeviceType = 0x01
	IcnDeviceSwitch  IcnLinkDeviceType = 0x02
	IcnDeviceUnknown IcnLinkDeviceType = 0xFF
)

// String returns the ICN link device-type name.
func (t IcnLinkDeviceType) String() string {
	switch t {
	case IcnDevicePPU:
		return "PPU"
	case IcnDeviceIBMNPU:
		return "IBMNPU"
	case IcnDeviceSwitch:
		return "Switch"
	default:
		return "Unknown"
	}
}

// IcnLinkUtilizationCountUnits selects the unit of an ICN utilization counter.
type IcnLinkUtilizationCountUnits int32

// IcnLinkUtilizationCountUnits values.
const (
	IcnUnitCycles  IcnLinkUtilizationCountUnits = 0
	IcnUnitPackets IcnLinkUtilizationCountUnits = 1
	IcnUnitBytes   IcnLinkUtilizationCountUnits = 2
)

// IcnLinkUtilizationCountPktTypes is a bitmask of ICN packet types to count.
type IcnLinkUtilizationCountPktTypes int32

// IcnLinkUtilizationCountPktTypes values.
const (
	IcnPktNop        IcnLinkUtilizationCountPktTypes = 0x1
	IcnPktRead       IcnLinkUtilizationCountPktTypes = 0x2
	IcnPktWrite      IcnLinkUtilizationCountPktTypes = 0x4
	IcnPktRatom      IcnLinkUtilizationCountPktTypes = 0x8
	IcnPktNratom     IcnLinkUtilizationCountPktTypes = 0x10
	IcnPktFlush      IcnLinkUtilizationCountPktTypes = 0x20
	IcnPktRespData   IcnLinkUtilizationCountPktTypes = 0x40
	IcnPktRespNoData IcnLinkUtilizationCountPktTypes = 0x80
	IcnPktAll        IcnLinkUtilizationCountPktTypes = 0xFF
)

// IcnLinkUtilizationControl configures an ICN utilization counter.
type IcnLinkUtilizationControl struct {
	Units     IcnLinkUtilizationCountUnits
	PktFilter IcnLinkUtilizationCountPktTypes
}

// GetIcnLinkState reports whether the given ICN link is active.
func (d *device) GetIcnLinkState(link uint) (EnableState, Status) {
	var v C.hgmlEnableState_t
	ret := status(C.w_hgmlDeviceGetIcnLinkState(cDevice(d.handle), C.uint(link), &v))
	return EnableState(v), ret
}

// GetIcnLinkVersion returns the ICN link version for the given link.
func (d *device) GetIcnLinkVersion(link uint) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetIcnLinkVersion(cDevice(d.handle), C.uint(link), &v))
	return uint(v), ret
}

// GetIcnLinkCapability reports whether a capability is supported on a link.
func (d *device) GetIcnLinkCapability(link uint, capability IcnLinkCapability) (bool, Status) {
	var v C.uint
	ret := status(C.w_hgmlDeviceGetIcnLinkCapability(cDevice(d.handle), C.uint(link), C.hgmlIcnLinkCapability_t(capability), &v))
	return v != 0, ret
}

// GetIcnLinkErrorCounter returns the value of an ICN link error counter.
func (d *device) GetIcnLinkErrorCounter(link uint, counter IcnLinkErrorCounter) (uint64, Status) {
	var v C.ulonglong
	ret := status(C.w_hgmlDeviceGetIcnLinkErrorCounter(cDevice(d.handle), C.uint(link), C.hgmlIcnLinkErrorCounter_t(counter), &v))
	return uint64(v), ret
}

// ResetIcnLinkErrorCounters resets all error counters on a link.
func (d *device) ResetIcnLinkErrorCounters(link uint) Status {
	return status(C.w_hgmlDeviceResetIcnLinkErrorCounters(cDevice(d.handle), C.uint(link)))
}

// GetIcnLinkUtilizationCounter returns the RX and TX utilization counters.
func (d *device) GetIcnLinkUtilizationCounter(link, counter uint) (rx, tx uint64, ret Status) {
	var r, t C.ulonglong
	ret = status(C.w_hgmlDeviceGetIcnLinkUtilizationCounter(cDevice(d.handle), C.uint(link), C.uint(counter), &r, &t))
	return uint64(r), uint64(t), ret
}

// GetIcnLinkUtilizationControl returns the configuration of a utilization counter.
func (d *device) GetIcnLinkUtilizationControl(link, counter uint) (IcnLinkUtilizationControl, Status) {
	var c C.hgmlIcnLinkUtilizationControl_t
	ret := status(C.w_hgmlDeviceGetIcnLinkUtilizationControl(cDevice(d.handle), C.uint(link), C.uint(counter), &c))
	return IcnLinkUtilizationControl{
		Units:     IcnLinkUtilizationCountUnits(c.units),
		PktFilter: IcnLinkUtilizationCountPktTypes(c.pktfilter),
	}, ret
}

// SetIcnLinkUtilizationControl configures a utilization counter, optionally
// resetting it first.
func (d *device) SetIcnLinkUtilizationControl(link, counter uint, control IcnLinkUtilizationControl, reset bool) Status {
	c := C.hgmlIcnLinkUtilizationControl_t{
		units:     C.hgmlIcnLinkUtilizationCountUnits_t(control.Units),
		pktfilter: C.hgmlIcnLinkUtilizationCountPktTypes_t(control.PktFilter),
	}
	var r C.uint
	if reset {
		r = 1
	}
	return status(C.w_hgmlDeviceSetIcnLinkUtilizationControl(cDevice(d.handle), C.uint(link), C.uint(counter), &c, r))
}

// FreezeIcnLinkUtilizationCounter freezes or unfreezes a utilization counter.
func (d *device) FreezeIcnLinkUtilizationCounter(link, counter uint, freeze EnableState) Status {
	return status(C.w_hgmlDeviceFreezeIcnLinkUtilizationCounter(cDevice(d.handle), C.uint(link), C.uint(counter), C.hgmlEnableState_t(freeze)))
}

// ResetIcnLinkUtilizationCounter resets a utilization counter.
func (d *device) ResetIcnLinkUtilizationCounter(link, counter uint) Status {
	return status(C.w_hgmlDeviceResetIcnLinkUtilizationCounter(cDevice(d.handle), C.uint(link), C.uint(counter)))
}

// GetIcnLinkRemotePciInfo returns the PCI info of the device at the remote end
// of an ICN link.
func (d *device) GetIcnLinkRemotePciInfo(link uint) (PciInfo, Status) {
	var p C.hgmlPciInfo_t
	ret := status(C.w_hgmlDeviceGetIcnLinkRemotePciInfo_v2(cDevice(d.handle), C.uint(link), &p))
	return PciInfo{
		BusIDLegacy:   C.GoString(&p.busIdLegacy[0]),
		Domain:        uint32(p.domain),
		Bus:           uint32(p.bus),
		Device:        uint32(p.device),
		DeviceID:      uint32(p.pciDeviceId),
		SubSystemID:   uint32(p.pciSubSystemId),
		BusID:         C.GoString(&p.busId[0]),
		GlobalPpuID:   uint32(C.hgml_bind_pci_global_ppu_id(&p)),
		SnicProtoType: uint32(C.hgml_bind_pci_snic_proto_type(&p)),
	}, ret
}

// GetIcnLinkRemoteDeviceType returns the type of device at the remote end of a link.
func (d *device) GetIcnLinkRemoteDeviceType(link uint) (IcnLinkDeviceType, Status) {
	var v C.hgmlIntIcnLinkDeviceType_t
	ret := status(C.w_hgmlDeviceGetIcnLinkRemoteDeviceType(cDevice(d.handle), C.uint(link), &v))
	return IcnLinkDeviceType(v), ret
}

// SetIcnLinkDeviceLowPowerThreshold sets the ICN link low-power threshold.
func (d *device) SetIcnLinkDeviceLowPowerThreshold(threshold uint) Status {
	info := C.hgmlIcnLinkPowerThres_t{lowPwrThreshold: C.uint(threshold)}
	return status(C.w_hgmlDeviceSetIcnLinkDeviceLowPowerThreshold(cDevice(d.handle), &info))
}

// ICNLink returns the link object for a link index. It is a pure constructor
// (no library call); the link's methods query the device on demand. Valid link
// indices are 0..IcnLinkMaxLinks-1; callers enumerate by probing link state.
func (d *device) ICNLink(link uint) ICNLink {
	return &icnLink{dev: d, link: link}
}

// icnLink binds a device and a link index, delegating to the device's per-link
// raw queries. It implements ICNLink.
type icnLink struct {
	dev  *device
	link uint
}

// Up reports whether the link is active (hgmlDeviceGetIcnLinkState).
func (l *icnLink) Up() (EnableState, Status) { return l.dev.GetIcnLinkState(l.link) }

// Version returns the link version (hgmlDeviceGetIcnLinkVersion).
func (l *icnLink) Version() (uint, Status) { return l.dev.GetIcnLinkVersion(l.link) }

// Supports reports a link capability (hgmlDeviceGetIcnLinkCapability).
func (l *icnLink) Supports(capability IcnLinkCapability) (bool, Status) {
	return l.dev.GetIcnLinkCapability(l.link, capability)
}

// ErrorCount returns an error counter (hgmlDeviceGetIcnLinkErrorCounter).
func (l *icnLink) ErrorCount(counter IcnLinkErrorCounter) (uint64, Status) {
	return l.dev.GetIcnLinkErrorCounter(l.link, counter)
}

// ResetErrors resets all error counters on the link
// (hgmlDeviceResetIcnLinkErrorCounters).
func (l *icnLink) ResetErrors() Status { return l.dev.ResetIcnLinkErrorCounters(l.link) }

// RemotePCI returns the remote end's PCI info (hgmlDeviceGetIcnLinkRemotePciInfo_v2).
func (l *icnLink) RemotePCI() (PciInfo, Status) { return l.dev.GetIcnLinkRemotePciInfo(l.link) }

// RemoteType returns the remote end's device type
// (hgmlDeviceGetIcnLinkRemoteDeviceType).
func (l *icnLink) RemoteType() (IcnLinkDeviceType, Status) {
	return l.dev.GetIcnLinkRemoteDeviceType(l.link)
}

// Utilization returns the RX/TX utilization counters
// (hgmlDeviceGetIcnLinkUtilizationCounter).
func (l *icnLink) Utilization(counter uint) (rx, tx uint64, ret Status) {
	return l.dev.GetIcnLinkUtilizationCounter(l.link, counter)
}

// UtilizationControl returns a utilization counter's configuration
// (hgmlDeviceGetIcnLinkUtilizationControl).
func (l *icnLink) UtilizationControl(counter uint) (IcnLinkUtilizationControl, Status) {
	return l.dev.GetIcnLinkUtilizationControl(l.link, counter)
}

// SetUtilizationControl configures a utilization counter
// (hgmlDeviceSetIcnLinkUtilizationControl).
func (l *icnLink) SetUtilizationControl(counter uint, control IcnLinkUtilizationControl, reset bool) Status {
	return l.dev.SetIcnLinkUtilizationControl(l.link, counter, control, reset)
}

// SetLowPowerThreshold sets the link low-power threshold
// (hgmlDeviceSetIcnLinkDeviceLowPowerThreshold).
func (l *icnLink) SetLowPowerThreshold(threshold uint) Status {
	return l.dev.SetIcnLinkDeviceLowPowerThreshold(threshold)
}
