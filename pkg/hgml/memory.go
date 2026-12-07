/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// Memory returns framebuffer memory usage in bytes, including driver-reserved
// bytes (hgmlDeviceGetMemoryInfo_v2).
func (d *Device) Memory() (MemoryUsage, error) {
	if err := d.check(); err != nil {
		return MemoryUsage{}, err
	}
	v, ret := d.raw.GetMemoryInfoV2()
	return v, wrap("Memory", d.label, ret)
}

// BAR1Memory returns BAR1 (CPU-visible device memory) usage in bytes
// (hgmlDeviceGetBAR1MemoryInfo).
func (d *Device) BAR1Memory() (BAR1MemoryInfo, error) {
	if err := d.check(); err != nil {
		return BAR1MemoryInfo{}, err
	}
	v, ret := d.raw.GetBAR1MemoryInfo()
	return v, wrap("BAR1Memory", d.label, ret)
}

// Usage returns compute and memory utilization percentages
// (hgmlDeviceGetUtilizationRates). The raw GPU field is surfaced as Compute.
func (d *Device) Usage() (Usage, error) {
	if err := d.check(); err != nil {
		return Usage{}, err
	}
	v, ret := d.raw.GetUtilizationRates()
	return Usage{Compute: v.GPU, Memory: v.Memory}, wrap("Usage", d.label, ret)
}

// EncoderUsage returns the encoder utilization percentage and its sampling
// period in microseconds (hgmlDeviceGetEncoderUtilization).
func (d *Device) EncoderUsage() (utilization, samplingPeriodUs uint, err error) {
	if err := d.check(); err != nil {
		return 0, 0, err
	}
	utilization, samplingPeriodUs, ret := d.raw.GetEncoderUtilization()
	return utilization, samplingPeriodUs, wrap("EncoderUsage", d.label, ret)
}

// DecoderUsage returns the decoder utilization percentage and its sampling
// period in microseconds (hgmlDeviceGetDecoderUtilization).
func (d *Device) DecoderUsage() (utilization, samplingPeriodUs uint, err error) {
	if err := d.check(); err != nil {
		return 0, 0, err
	}
	utilization, samplingPeriodUs, ret := d.raw.GetDecoderUtilization()
	return utilization, samplingPeriodUs, wrap("DecoderUsage", d.label, ret)
}
