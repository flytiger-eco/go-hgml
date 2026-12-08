/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package gpm

import (
	"sync"

	"github.com/flytiger-eco/go-hgml/abi"
)

// GPM version words. Unlike the versioned HGML structs (sizeof|ver<<24), GPM
// uses plain version constants; the raw layer fills them into the request
// structs internally. They are exported for parity checks and documentation.
const (
	// MetricsGetVersion is HGML_GPM_METRICS_GET_VERSION, the plain version
	// word of hgmlGpmMetricsGet_t.
	MetricsGetVersion = 1
	// SupportVersion is HGML_GPM_SUPPORT_VERSION, the plain version word of
	// hgmlGpmSupport_t.
	SupportVersion = 2
)

// MaxMetrics is HGML_GPM_METRIC_MAX, the metric array capacity of the API-12
// hgmlGpmMetricsGet_t layout the shipped library expects.
const MaxMetrics = 250

// GPM metric IDs (hgmlGpmMetricId_t). Named constants cover the full enum,
// including decoder/JPEG/OFA utilization, per-ICN-link throughput and cache
// hit rates; pass them to Metrics.
const (
	// MetricGraphicsUtil is HGML_GPM_METRIC_GRAPHICS_UTIL.
	MetricGraphicsUtil = 1
	// MetricSMUtil is HGML_GPM_METRIC_SM_UTIL.
	MetricSMUtil = 2
	// MetricSMOccupancy is HGML_GPM_METRIC_SM_OCCUPANCY.
	MetricSMOccupancy = 3
	// MetricIntegerUtil is HGML_GPM_METRIC_INTEGER_UTIL.
	MetricIntegerUtil = 4
	// MetricAnyTensorUtil is HGML_GPM_METRIC_ANY_TENSOR_UTIL.
	MetricAnyTensorUtil = 5
	// MetricDFMATensorUtil is HGML_GPM_METRIC_DFMA_TENSOR_UTIL.
	MetricDFMATensorUtil = 6
	// MetricHMMATensorUtil is HGML_GPM_METRIC_HMMA_TENSOR_UTIL.
	MetricHMMATensorUtil = 7
	// MetricIMMATensorUtil is HGML_GPM_METRIC_IMMA_TENSOR_UTIL.
	MetricIMMATensorUtil = 9
	// MetricDRAMBWUtil is HGML_GPM_METRIC_DRAM_BW_UTIL.
	MetricDRAMBWUtil = 10
	// MetricFP64Util is HGML_GPM_METRIC_FP64_UTIL.
	MetricFP64Util = 11
	// MetricFP32Util is HGML_GPM_METRIC_FP32_UTIL.
	MetricFP32Util = 12
	// MetricFP16Util is HGML_GPM_METRIC_FP16_UTIL.
	MetricFP16Util = 13
	// MetricPCIeTXPerSec is HGML_GPM_METRIC_PCIE_TX_PER_SEC.
	MetricPCIeTXPerSec = 20
	// MetricPCIeRXPerSec is HGML_GPM_METRIC_PCIE_RX_PER_SEC.
	MetricPCIeRXPerSec = 21
)

// Sample is an opaque GPM sample buffer (C hgmlGpmSample_t) captured from a
// device. Create one with NewSample, capture with Capture or CaptureMIG, and
// release with Free. A Sample must not be used concurrently with Free;
// concurrent Captures on the same Sample serialize.
type Sample struct {
	mu    sync.Mutex
	h     abi.GpmSampleHandle
	b     backend
	freed bool
}

// NewSample allocates a GPM sample (hgmlGpmSampleAlloc). It returns a nil
// Sample on any error.
func NewSample() (*Sample, error) {
	return newSample(realBackend)
}

func newSample(b backend) (*Sample, error) {
	h, ret := b.gpmSampleAlloc()
	if ret != abi.OK {
		return nil, wrap("NewSample", ret)
	}
	return &Sample{h: h, b: b}, nil
}

// Handle returns the underlying opaque handle for use with the abi raw layer.
func (s *Sample) Handle() abi.GpmSampleHandle { return s.h }

// Free releases the sample (hgmlGpmSampleFree). It is idempotent: freeing an
// already-freed sample is a no-op. Capture and Metrics reject a freed sample
// with ErrNotInitialized.
func (s *Sample) Free() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed {
		return nil
	}
	if ret := s.b.gpmSampleFree(s.h); ret != abi.OK {
		return wrap("Free", ret)
	}
	s.freed = true
	return nil
}

// Capture captures a GPM sample for the whole device
// (hgmlGpmSampleGet).
func (s *Sample) Capture(d abi.DeviceHandle) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed {
		return wrap("Capture", abi.Uninitialized)
	}
	return wrap("Capture", s.b.gpmSampleGet(d, s.h))
}

// CaptureMIG captures a GPM sample for a MIG GPU instance on the device
// (hgmlGpmMigSampleGet).
func (s *Sample) CaptureMIG(d abi.DeviceHandle, gpuInstanceID uint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed {
		return wrap("CaptureMIG", abi.Uninitialized)
	}
	return wrap("CaptureMIG", s.b.gpmMigSampleGet(d, gpuInstanceID, s.h))
}

// snapshot returns the handle and backend of a live sample, or ok=false when
// the sample was freed.
func (s *Sample) snapshot() (h abi.GpmSampleHandle, b backend, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed {
		return 0, backend{}, false
	}
	return s.h, s.b, true
}

// Metric is one computed GPM metric. Err carries the per-metric status the
// library reports alongside the value: a Metrics call can succeed overall
// while individual metrics fail (for example unsupported metric IDs).
type Metric struct {
	// ID is the metric ID (hgmlGpmMetricId_t) that was requested.
	ID uint32
	// Value is the computed metric value.
	Value float64
	// Info describes the metric name and unit (library-owned strings).
	Info abi.GpmMetricInfo
	// Err is nil when the library reported OK for this metric.
	Err error
}

// Metrics computes GPM metrics between two captured samples
// (hgmlGpmMetricsGet). metricIDs lists the requested metric IDs
// (hgmlGpmMetricId_t); it must contain between 1 and MaxMetrics entries.
// sample1 is the earlier sample and sample2 the later one; rate metrics are
// computed over the interval between them. The returned slice has one Metric
// per requested ID, in request order, each carrying its own Err.
//
// Metric support varies by device and firmware; decoder/JPEG/OFA utilization,
// per-link ICN throughput and cache hit rates are especially firmware-dependent.
// A named constant does not imply support: callers must check each Metric.Err
// (for example ErrNotSupported) and treat NaN values as unavailable. GPM is a
// shared streaming resource: when another client has enabled streaming,
// Capture (hgmlGpmSampleGet) returns an error carrying abi.InUse; manual
// non-streaming sampling may yield NaN.
func Metrics(sample1, sample2 *Sample, metricIDs []uint32) ([]Metric, error) {
	if sample1 == nil || sample2 == nil {
		return nil, wrap("Metrics", abi.InvalidArgument)
	}
	if len(metricIDs) == 0 || len(metricIDs) > MaxMetrics {
		return nil, wrap("Metrics", abi.InvalidArgument)
	}
	h1, b, ok := sample1.snapshot()
	if !ok {
		return nil, wrap("Metrics", abi.Uninitialized)
	}
	h2, _, ok := sample2.snapshot()
	if !ok {
		return nil, wrap("Metrics", abi.Uninitialized)
	}
	req := abi.GpmMetricsGetRequest{
		Version:    MetricsGetVersion,
		NumMetrics: uint32(len(metricIDs)),
		Sample1:    h1,
		Sample2:    h2,
		Metrics:    make([]abi.GpmMetric, len(metricIDs)),
	}
	for i, id := range metricIDs {
		req.Metrics[i].MetricID = id
	}
	if ret := b.gpmMetricsGet(&req); ret != abi.OK {
		return nil, wrap("Metrics", ret)
	}
	out := make([]Metric, int(req.NumMetrics))
	for i := range out {
		m := req.Metrics[i]
		out[i] = Metric{ID: m.MetricID, Value: m.Value, Info: m.Info, Err: wrap("Metrics", m.Return)}
	}
	return out, nil
}

// StreamingEnabled reports whether GPM streaming is enabled on the device
// (hgmlGpmQueryIfStreamingEnabled).
func StreamingEnabled(d abi.DeviceHandle) (bool, error) {
	return streamingEnabled(realBackend, d)
}

func streamingEnabled(b backend, d abi.DeviceHandle) (bool, error) {
	enabled, ret := b.gpmQueryIfStreamingEnabled(d)
	return enabled != 0, wrap("StreamingEnabled", ret)
}

// SetStreamingEnabled enables or disables GPM streaming on the device
// (hgmlGpmSetStreamingEnabled).
func SetStreamingEnabled(d abi.DeviceHandle, enabled bool) error {
	return setStreamingEnabled(realBackend, d, enabled)
}

func setStreamingEnabled(b backend, d abi.DeviceHandle, enabled bool) error {
	var v uint
	if enabled {
		v = 1
	}
	return wrap("SetStreamingEnabled", b.gpmSetStreamingEnabled(d, v))
}
