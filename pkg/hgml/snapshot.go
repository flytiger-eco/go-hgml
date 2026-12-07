/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// DeviceInfo is a one-shot snapshot of a device's identity, resources and
// dynamic state, produced by Device.Describe. The required fields (Index, UUID,
// Name, Memory, PCI) always carry valid values on success. Optional fields
// degrade gracefully: when the underlying query reports NotSupported,
// FunctionNotFound or InvalidArgument the field keeps its zero value (or the
// documented unknown sentinel) and its name is appended to Unsupported, so one
// missing capability never hides the rest of the description. Any other query error fails the
// whole call. New fields may be added over time; consumers should tolerate
// zero values.
type DeviceInfo struct {
	// Index is the device enumeration index.
	Index int
	// UUID is the device UUID.
	UUID string
	// Name is the device product name.
	Name string
	// Memory is the framebuffer memory usage in bytes.
	Memory MemoryUsage
	// PCI is the PCI location and identity of the device.
	PCI PCIInfo

	// Serial is the device serial number; empty when unsupported.
	Serial string `json:",omitempty"`
	// Brand is the device brand family; BrandUnknown when unsupported.
	Brand Brand `json:",omitempty"`
	// Architecture is the device architecture; ArchUnknown when unsupported.
	Architecture Architecture `json:",omitempty"`
	// ComputeCapability is the HGGC compute capability; nil when unsupported.
	ComputeCapability *ComputeCapability `json:",omitempty"`
	// CoreCount is the number of compute cores; 0 when unsupported.
	CoreCount uint `json:",omitempty"`
	// MemoryBusWidth is the memory bus width in bits; 0 when unsupported.
	MemoryBusWidth uint `json:",omitempty"`

	// Usage reports compute and memory utilization; nil when unsupported.
	Usage *Usage `json:",omitempty"`
	// Temperature is the GPU sensor reading in degrees Celsius; 0 when
	// unsupported.
	Temperature uint `json:",omitempty"`
	// FanSpeed is the fan speed as a percentage; 0 when unsupported.
	FanSpeed uint `json:",omitempty"`
	// PowerUsage is the current power draw in milliwatts; 0 when unsupported.
	PowerUsage uint `json:",omitempty"`
	// PowerLimit is the configured power limit in milliwatts; 0 when
	// unsupported.
	PowerLimit uint `json:",omitempty"`
	// Clocks reports the current clock frequencies; nil when no clock domain
	// could be read. Individually failed domains are listed in Unsupported as
	// Clocks.Graphics, Clocks.SM, Clocks.Memory and Clocks.Video.
	Clocks *ClockSnapshot `json:",omitempty"`
	// PCIeLink is the current PCIe link state; nil when unsupported.
	PCIeLink *PCIeLinkInfo `json:",omitempty"`
	// ECC reports the ECC mode and error counters; nil when the ECC mode
	// query is unsupported. Individually failed counters are listed in
	// Unsupported as ECC.<Counter>.
	ECC *ECCSnapshot `json:",omitempty"`
	// Fabric is the multi-node interconnect state; nil when unsupported.
	Fabric *FabricInfo `json:",omitempty"`
	// ICNLinks describes the present ICN links; empty on devices without ICN
	// links. Per-link detail fields are best-effort (see ICNLinkInfo).
	ICNLinks []ICNLinkInfo `json:",omitempty"`

	// NUMANode is the sysfs NUMA node of the device; -1 when unknown.
	NUMANode int
	// CPUs lists the IDs of the CPUs local to the device; nil when
	// unsupported.
	CPUs []int `json:",omitempty"`

	// Unsupported names the optional fields whose queries reported
	// NotSupported, FunctionNotFound or InvalidArgument (NUMANode also covers
	// sysfs read failures). It is empty when every query succeeded.
	Unsupported []string `json:",omitempty"`
}

// ClockSnapshot reports the current clock frequencies of a device in MHz
// (hgmlDeviceGetClockInfo per domain). A domain is 0 when its query is
// unsupported; the composed APIs list failed domains in Unsupported.
type ClockSnapshot struct {
	// Graphics is the graphics clock frequency in MHz.
	Graphics uint
	// SM is the streaming-multiprocessor clock frequency in MHz.
	SM uint
	// Memory is the memory clock frequency in MHz.
	Memory uint
	// Video is the video clock frequency in MHz.
	Video uint
}

// ECCSnapshot reports the ECC mode and total error counters of a device. The
// mode fields are always valid when the snapshot is present; a counter is 0
// when its query is unsupported and the composed APIs list it in Unsupported.
type ECCSnapshot struct {
	// Mode is the current ECC mode (hgmlDeviceGetEccMode).
	Mode EnableState
	// PendingMode is the ECC mode after the next reset.
	PendingMode EnableState
	// VolatileCorrected counts corrected errors since the last counter reset
	// (hgmlDeviceGetTotalEccErrors).
	VolatileCorrected uint64
	// VolatileUncorrected counts uncorrected errors since the last counter
	// reset.
	VolatileUncorrected uint64
	// AggregateCorrected counts corrected errors over the device lifetime.
	AggregateCorrected uint64
	// AggregateUncorrected counts uncorrected errors over the device lifetime.
	AggregateUncorrected uint64
}

// Describe collects a DeviceInfo snapshot of the device in one call. The
// identity queries (Index, UUID, Name, Memory, PCI) are required: any failure
// aborts with the wrapped *Error. All other fields are optional: a
// NotSupported, FunctionNotFound or InvalidArgument result leaves the field at
// its zero value (or documented unknown sentinel) and records its name in
// DeviceInfo.Unsupported; any other error fails the whole call. Use Metrics
// instead for a lightweight sample tuned for periodic scraping.
func (d *Device) Describe() (DeviceInfo, error) {
	var info DeviceInfo
	var err error
	if info.Index, err = d.Index(); err != nil {
		return DeviceInfo{}, err
	}
	if info.UUID, err = d.UUID(); err != nil {
		return DeviceInfo{}, err
	}
	if info.Name, err = d.Name(); err != nil {
		return DeviceInfo{}, err
	}
	if info.Memory, err = d.Memory(); err != nil {
		return DeviceInfo{}, err
	}
	if info.PCI, err = d.PCI(); err != nil {
		return DeviceInfo{}, err
	}

	var o optionalFields
	info.Serial = optionalValue(&o, "Serial", d.Serial)
	info.Brand = optionalValue(&o, "Brand", d.Brand)
	info.Architecture = ArchUnknown
	if v, err := d.Architecture(); err == nil {
		info.Architecture = v
	} else {
		o.note("Architecture", err)
	}
	info.ComputeCapability = optionalPtr(&o, "ComputeCapability", d.HGGCCapability)
	info.CoreCount = optionalValue(&o, "CoreCount", d.CoreCount)
	info.MemoryBusWidth = optionalValue(&o, "MemoryBusWidth", d.MemoryBusWidth)
	info.Usage = optionalPtr(&o, "Usage", d.Usage)
	info.Temperature = optionalValue(&o, "Temperature", func() (uint, error) { return d.Temperature(TempSensorGPU) })
	info.FanSpeed = optionalValue(&o, "FanSpeed", d.FanSpeed)
	info.PowerUsage = optionalValue(&o, "PowerUsage", d.PowerUsage)
	info.PowerLimit = optionalValue(&o, "PowerLimit", d.PowerLimit)
	info.Clocks = d.clockSnapshot(&o)
	info.PCIeLink = optionalPtr(&o, "PCIeLink", d.PCIeLink)
	info.ECC = d.eccSnapshot(&o)
	info.Fabric = optionalPtr(&o, "Fabric", d.Fabric)
	info.ICNLinks = optionalValue(&o, "ICNLinks", d.icnLinkInfos)
	info.CPUs = optionalValue(&o, "CPUs", d.CPUs)
	info.NUMANode = -1
	if node, err := d.hostFS.NumaNode(info.PCI.BusID); err == nil {
		info.NUMANode = node
	} else {
		o.unsupported = append(o.unsupported, "NUMANode")
	}
	if o.err != nil {
		return DeviceInfo{}, o.err
	}
	info.Unsupported = o.unsupported
	return info, nil
}

// clockSnapshot reads the four current clock domains best-effort, recording
// failed domains as Clocks.<Domain>. It returns nil when no domain could be
// read.
func (d *Device) clockSnapshot(o *optionalFields) *ClockSnapshot {
	var s ClockSnapshot
	domains := []struct {
		name   string
		dst    *uint
		domain ClockDomain
	}{
		{"Graphics", &s.Graphics, ClockGraphics},
		{"SM", &s.SM, ClockSM},
		{"Memory", &s.Memory, ClockMem},
		{"Video", &s.Video, ClockVideo},
	}
	read := 0
	for _, q := range domains {
		v, err := d.Clock(q.domain)
		if err != nil {
			o.note("Clocks."+q.name, err)
			continue
		}
		*q.dst = v
		read++
	}
	if read == 0 {
		return nil
	}
	return &s
}

// eccSnapshot reads the ECC mode and total error counters. The mode query
// gates the group: when it is unsupported the whole snapshot is omitted;
// individual counters then degrade independently as ECC.<Counter>.
func (d *Device) eccSnapshot(o *optionalFields) *ECCSnapshot {
	mode, pending, err := d.ECCMode()
	if err != nil {
		o.note("ECC", err)
		return nil
	}
	s := &ECCSnapshot{Mode: mode, PendingMode: pending}
	s.VolatileCorrected = optionalValue(o, "ECC.VolatileCorrected", func() (uint64, error) { return d.ECCErrors(ECCErrorCorrected, ECCVolatile) })
	s.VolatileUncorrected = optionalValue(o, "ECC.VolatileUncorrected", func() (uint64, error) { return d.ECCErrors(ECCErrorUncorrected, ECCVolatile) })
	s.AggregateCorrected = optionalValue(o, "ECC.AggregateCorrected", func() (uint64, error) { return d.ECCErrors(ECCErrorCorrected, ECCAggregate) })
	s.AggregateUncorrected = optionalValue(o, "ECC.AggregateUncorrected", func() (uint64, error) { return d.ECCErrors(ECCErrorUncorrected, ECCAggregate) })
	return s
}

// optionalFields accumulates the outcomes of best-effort queries in composed
// APIs: capability absences are recorded per field, and the first harder
// failure is retained so the caller can fail the whole call.
type optionalFields struct {
	unsupported []string
	err         error
}

// note records the outcome of one optional query: nil is a success, a
// degradable error marks the field unsupported, and any other error is kept
// as the first hard failure.
func (o *optionalFields) note(field string, err error) {
	switch {
	case err == nil:
	case degradable(err):
		o.unsupported = append(o.unsupported, field)
	case o.err == nil:
		o.err = err
	}
}

// degradable reports whether err signals a missing or invalid capability
// (NotSupported, FunctionNotFound or InvalidArgument), which composed APIs
// tolerate for optional fields. Real hardware reports InvalidArgument for
// optional queries it does not implement (for example hgmlSystemGetHicVersion),
// so it must degrade like NotSupported instead of failing the whole snapshot.
func degradable(err error) bool {
	code, ok := StatusOf(err)
	return ok && (code == NotSupported || code == FunctionNotFound || code == InvalidArgument)
}

// absentCapability reports whether err signals an absent item (NotSupported
// or InvalidArgument), which enumeration helpers skip.
func absentCapability(err error) bool {
	code, ok := StatusOf(err)
	return ok && (code == NotSupported || code == InvalidArgument)
}

// optionalValue runs an optional query, records its outcome and returns the
// value, or the zero value when the query failed.
func optionalValue[T any](o *optionalFields, field string, query func() (T, error)) T {
	v, err := query()
	o.note(field, err)
	if err != nil {
		var zero T
		return zero
	}
	return v
}

// optionalPtr runs an optional query, records its outcome and returns a
// pointer to the value, or nil when the query failed.
func optionalPtr[T any](o *optionalFields, field string, query func() (T, error)) *T {
	v, err := query()
	o.note(field, err)
	if err != nil {
		return nil
	}
	return &v
}
