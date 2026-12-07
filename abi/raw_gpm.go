/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

// GpmMetricInfo describes a GPM metric's name and unit (library-owned strings).
type GpmMetricInfo struct {
	ShortName string
	LongName  string
	Unit      string
}

// GpmMetric is one GPM metric result (hgmlGpmMetric_t).
type GpmMetric struct {
	MetricID uint32
	Return   Status
	Value    float64
	Info     GpmMetricInfo
}

// GpmMetricsGetRequest is the GPM metrics query (hgmlGpmMetricsGet_t). GPM uses a plain
// version constant (HGML_GPM_METRICS_GET_VERSION), not sizeof|ver<<24.
type GpmMetricsGetRequest struct {
	Version    uint32
	NumMetrics uint32
	Sample1    GpmSampleHandle
	Sample2    GpmSampleHandle
	Metrics    []GpmMetric
}

// GpmSupport reports GPM device support (hgmlGpmSupport_t). Plain version
// constant HGML_GPM_SUPPORT_VERSION.
type GpmSupport struct {
	Version           uint32
	IsSupportedDevice uint32
}

// GpmMetricsGet computes GPM metrics from two samples (hgmlGpmMetricsGet). The
// caller fills NumMetrics, Sample1/2 and Metrics[i].MetricID; the library fills
// each metric's Value/Return/Info. The version word is the plain GPM constant.
func GpmMetricsGet(m *GpmMetricsGetRequest) Status {
	var c C.hgmlGpmMetricsGet_t
	c.version = C.uint(C.HGML_GPM_METRICS_GET_VERSION)
	c.numMetrics = C.uint(m.NumMetrics)
	c.sample1 = cGpmSample(m.Sample1)
	c.sample2 = cGpmSample(m.Sample2)
	n := int(m.NumMetrics)
	if n > C.HGML_GPM_METRIC_MAX {
		n = C.HGML_GPM_METRIC_MAX
	}
	for i := 0; i < n && i < len(m.Metrics); i++ {
		c.metrics[i].metricId = C.uint(m.Metrics[i].MetricID)
	}
	ret := status(C.w_hgmlGpmMetricsGet(&c))
	m.NumMetrics = uint32(c.numMetrics)
	if int(m.NumMetrics) > n {
		m.NumMetrics = uint32(n)
	}
	if len(m.Metrics) < int(m.NumMetrics) {
		m.Metrics = append(m.Metrics, make([]GpmMetric, int(m.NumMetrics)-len(m.Metrics))...)
	}
	for i := 0; i < int(m.NumMetrics); i++ {
		m.Metrics[i].MetricID = uint32(c.metrics[i].metricId)
		m.Metrics[i].Return = status(c.metrics[i].hgmlReturn)
		m.Metrics[i].Value = float64(c.metrics[i].value)
		m.Metrics[i].Info = GpmMetricInfo{
			ShortName: C.GoString(c.metrics[i].metricInfo.shortName),
			LongName:  C.GoString(c.metrics[i].metricInfo.longName),
			Unit:      C.GoString(c.metrics[i].metricInfo.unit),
		}
	}
	return ret
}

// GpmSampleAlloc allocates a GPM sample (hgmlGpmSampleAlloc). Nil handle on
// non-OK (MF-6).
func GpmSampleAlloc() (GpmSampleHandle, Status) {
	var h C.hgmlGpmSample_t
	ret := status(C.w_hgmlGpmSampleAlloc(&h))
	if ret != OK {
		return 0, ret
	}
	return goGpmSample(h), ret
}

// GpmSampleFree frees a GPM sample (hgmlGpmSampleFree).
func GpmSampleFree(h GpmSampleHandle) Status {
	return status(C.w_hgmlGpmSampleFree(cGpmSample(h)))
}

// GpmSampleGet captures a GPM sample for a device (hgmlGpmSampleGet).
func GpmSampleGet(d DeviceHandle, h GpmSampleHandle) Status {
	return status(C.w_hgmlGpmSampleGet(cDevice(d), cGpmSample(h)))
}

// GpmMigSampleGet captures a GPM sample for a MIG device (hgmlGpmMigSampleGet).
func GpmMigSampleGet(d DeviceHandle, gpuInstanceID uint, h GpmSampleHandle) Status {
	return status(C.w_hgmlGpmMigSampleGet(cDevice(d), C.uint(gpuInstanceID), cGpmSample(h)))
}

// GpmQueryDeviceSupport reports GPM support (hgmlGpmQueryDeviceSupport). The
// version word is the plain GPM constant.
func GpmQueryDeviceSupport(d DeviceHandle) (GpmSupport, Status) {
	var c C.hgmlGpmSupport_t
	c.version = C.uint(C.HGML_GPM_SUPPORT_VERSION)
	ret := status(C.w_hgmlGpmQueryDeviceSupport(cDevice(d), &c))
	return GpmSupport{Version: uint32(c.version), IsSupportedDevice: uint32(c.isSupportedDevice)}, ret
}

// GpmQueryIfStreamingEnabled reports GPM streaming state
// (hgmlGpmQueryIfStreamingEnabled).
func GpmQueryIfStreamingEnabled(d DeviceHandle) (uint, Status) {
	var v C.uint
	ret := status(C.w_hgmlGpmQueryIfStreamingEnabled(cDevice(d), &v))
	return uint(v), ret
}

// GpmSetStreamingEnabled enables/disables GPM streaming
// (hgmlGpmSetStreamingEnabled).
func GpmSetStreamingEnabled(d DeviceHandle, enabled uint) Status {
	return status(C.w_hgmlGpmSetStreamingEnabled(cDevice(d), C.uint(enabled)))
}
