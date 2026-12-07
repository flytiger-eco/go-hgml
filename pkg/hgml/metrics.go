/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// Metrics is a lightweight monitoring sample of a device, produced by
// Device.Metrics for periodic scraping (exporters, dashboards, health loops).
// It covers only cheap, high-frequency counters; use Device.Describe for the
// full static description. Every field is best-effort: a NotSupported,
// FunctionNotFound or InvalidArgument result leaves the field at its zero value
// and records its name in Unsupported, while any other error fails the whole call. New fields
// may be added over time; consumers should tolerate zero values.
type Metrics struct {
	// Usage reports compute and memory utilization percentages
	// (hgmlDeviceGetUtilizationRates).
	Usage Usage
	// Memory is the framebuffer memory usage in bytes
	// (hgmlDeviceGetMemoryInfo_v2).
	Memory MemoryUsage
	// PowerUsage is the current power draw in milliwatts
	// (hgmlDeviceGetPowerUsage).
	PowerUsage uint `json:",omitempty"`
	// Temperature is the GPU sensor reading in degrees Celsius
	// (hgmlDeviceGetTemperature).
	Temperature uint `json:",omitempty"`
	// Clocks reports the current clock frequencies in MHz
	// (hgmlDeviceGetClockInfo per domain). Failed domains are listed in
	// Unsupported as Clocks.<Domain>.
	Clocks ClockSnapshot
	// PCIe reports the PCIe throughput in KB/s (hgmlDeviceGetPcieThroughput).
	// Failed directions are listed in Unsupported as PCIe.Tx and PCIe.Rx.
	PCIe PCIeThroughput
	// Unsupported names the fields whose queries reported NotSupported,
	// FunctionNotFound or InvalidArgument. It is empty when every query succeeded.
	Unsupported []string `json:",omitempty"`
}

// PCIeThroughput reports PCIe throughput in KB/s per direction
// (hgmlDeviceGetPcieThroughput). A direction is 0 when its query is
// unsupported; the composed APIs list failed directions in Unsupported.
type PCIeThroughput struct {
	// Tx is the transmit throughput in KB/s.
	Tx uint
	// Rx is the receive throughput in KB/s.
	Rx uint
}

// Metrics collects a lightweight monitoring sample of the device in one call,
// tuned for periodic scraping. All fields are best-effort: a NotSupported,
// FunctionNotFound or InvalidArgument result leaves the field at its zero value
// and records its name in Metrics.Unsupported; any other error (for example
// ErrDeviceLost) fails the whole call so scrapers can surface real failures.
func (d *Device) Metrics() (Metrics, error) {
	var m Metrics
	var o optionalFields
	m.Usage = optionalValue(&o, "Usage", d.Usage)
	m.Memory = optionalValue(&o, "Memory", d.Memory)
	m.PowerUsage = optionalValue(&o, "PowerUsage", d.PowerUsage)
	m.Temperature = optionalValue(&o, "Temperature", func() (uint, error) { return d.Temperature(TempSensorGPU) })
	if clocks := d.clockSnapshot(&o); clocks != nil {
		m.Clocks = *clocks
	}
	m.PCIe.Tx = optionalValue(&o, "PCIe.Tx", func() (uint, error) { return d.PCIeThroughput(PcieUtilTxBytes) })
	m.PCIe.Rx = optionalValue(&o, "PCIe.Rx", func() (uint, error) { return d.PCIeThroughput(PcieUtilRxBytes) })
	if o.err != nil {
		return Metrics{}, o.err
	}
	m.Unsupported = o.unsupported
	return m, nil
}
