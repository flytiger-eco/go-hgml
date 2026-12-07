/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package gpm

import (
	"errors"
	"strings"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// checkWrap asserts the shared error contract: nil on OK; otherwise an error
// that matches the code via errors.Is, round-trips through StatusOf and names
// the operation.
func checkWrap(t *testing.T, op string, st abi.Status, err error) {
	t.Helper()
	if st == abi.OK {
		if err != nil {
			t.Fatalf("OK: err = %v, want nil", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("%s: err = nil, want error", st)
	}
	if !errors.Is(err, &abi.StatusError{Code: st}) {
		t.Errorf("%s: errors.Is(%v, code %d) = false", st, err, st)
	}
	if code, ok := StatusOf(err); !ok || code != st {
		t.Errorf("StatusOf(%v) = (%v,%v), want (%v,true)", err, code, ok, st)
	}
	if !strings.Contains(err.Error(), "gpm: "+op+":") {
		t.Errorf("error %q missing operation prefix %q", err, "gpm: "+op+":")
	}
}

// TestVersionConstants guards the plain GPM version words and the API-12
// metric capacity against the clean-room header facts.
func TestVersionConstants(t *testing.T) {
	if MetricsGetVersion != 1 {
		t.Errorf("MetricsGetVersion = %d, want 1", MetricsGetVersion)
	}
	if SupportVersion != 2 {
		t.Errorf("SupportVersion = %d, want 2", SupportVersion)
	}
	if MaxMetrics != 250 {
		t.Errorf("MaxMetrics = %d, want 250", MaxMetrics)
	}
}

// TestSampleLifecycle covers allocation, capture argument passing, idempotent
// Free and use-after-free rejection.
func TestSampleLifecycle(t *testing.T) {
	t.Run("alloc error yields nil", func(t *testing.T) {
		b := backend{gpmSampleAlloc: func() (abi.GpmSampleHandle, abi.Status) { return 0, abi.Memory }}
		s, err := newSample(b)
		if s != nil {
			t.Errorf("newSample = %+v, want nil on error", s)
		}
		checkWrap(t, "NewSample", abi.Memory, err)
	})

	t.Run("capture and free", func(t *testing.T) {
		var gotDev abi.DeviceHandle
		var gotMIGDev abi.DeviceHandle
		var gotInstance uint
		freeCalls := 0
		b := backend{
			gpmSampleAlloc: func() (abi.GpmSampleHandle, abi.Status) { return 7, abi.OK },
			gpmSampleGet: func(d abi.DeviceHandle, h abi.GpmSampleHandle) abi.Status {
				if h != 7 {
					t.Errorf("Capture handle = %d, want 7", h)
				}
				gotDev = d
				return abi.OK
			},
			gpmMigSampleGet: func(d abi.DeviceHandle, id uint, h abi.GpmSampleHandle) abi.Status {
				if h != 7 {
					t.Errorf("CaptureMIG handle = %d, want 7", h)
				}
				gotMIGDev, gotInstance = d, id
				return abi.OK
			},
			gpmSampleFree: func(h abi.GpmSampleHandle) abi.Status {
				if h != 7 {
					t.Errorf("Free handle = %d, want 7", h)
				}
				freeCalls++
				return abi.OK
			},
		}
		s, err := newSample(b)
		if err != nil {
			t.Fatal(err)
		}
		if s.Handle() != 7 {
			t.Errorf("Handle = %d, want 7", s.Handle())
		}
		if err := s.Capture(abi.DeviceHandle(3)); err != nil || gotDev != 3 {
			t.Errorf("Capture = %v, device %d", err, gotDev)
		}
		if err := s.CaptureMIG(abi.DeviceHandle(4), 9); err != nil || gotMIGDev != 4 || gotInstance != 9 {
			t.Errorf("CaptureMIG = %v, device %d instance %d", err, gotMIGDev, gotInstance)
		}
		if err := s.Free(); err != nil || freeCalls != 1 {
			t.Errorf("Free = %v, calls %d", err, freeCalls)
		}
		if err := s.Free(); err != nil || freeCalls != 1 {
			t.Errorf("second Free = %v, calls %d; want idempotent no-op", err, freeCalls)
		}
		checkWrap(t, "Capture", abi.Uninitialized, s.Capture(abi.DeviceHandle(3)))
		checkWrap(t, "CaptureMIG", abi.Uninitialized, s.CaptureMIG(abi.DeviceHandle(4), 9))
	})

	t.Run("failed free keeps sample live", func(t *testing.T) {
		b := backend{
			gpmSampleAlloc: func() (abi.GpmSampleHandle, abi.Status) { return 7, abi.OK },
			gpmSampleFree:  func(abi.GpmSampleHandle) abi.Status { return abi.DeviceLost },
			gpmSampleGet:   func(abi.DeviceHandle, abi.GpmSampleHandle) abi.Status { return abi.OK },
		}
		s, err := newSample(b)
		if err != nil {
			t.Fatal(err)
		}
		checkWrap(t, "Free", abi.DeviceLost, s.Free())
		if err := s.Capture(abi.DeviceHandle(3)); err != nil {
			t.Errorf("Capture after failed Free = %v, want usable sample", err)
		}
	})

	t.Run("capture error mapping", func(t *testing.T) {
		for _, st := range []abi.Status{abi.NotSupported, abi.DeviceLost, abi.FunctionNotFound} {
			b := backend{
				gpmSampleAlloc:  func() (abi.GpmSampleHandle, abi.Status) { return 7, abi.OK },
				gpmSampleGet:    func(abi.DeviceHandle, abi.GpmSampleHandle) abi.Status { return st },
				gpmMigSampleGet: func(abi.DeviceHandle, uint, abi.GpmSampleHandle) abi.Status { return st },
			}
			s, err := newSample(b)
			if err != nil {
				t.Fatal(err)
			}
			checkWrap(t, "Capture", st, s.Capture(abi.DeviceHandle(3)))
			checkWrap(t, "CaptureMIG", st, s.CaptureMIG(abi.DeviceHandle(3), 0))
		}
	})
}

// TestMetrics covers request construction, value and per-metric error
// mapping, and input validation.
func TestMetrics(t *testing.T) {
	t.Run("success and per-metric errors", func(t *testing.T) {
		var gotReq abi.GpmMetricsGetRequest
		b := backend{
			gpmSampleAlloc: func() (abi.GpmSampleHandle, abi.Status) { return 0, abi.OK },
			gpmMetricsGet: func(req *abi.GpmMetricsGetRequest) abi.Status {
				gotReq = *req
				req.Metrics[0] = abi.GpmMetric{
					MetricID: req.Metrics[0].MetricID, Return: abi.OK, Value: 42.5,
					Info: abi.GpmMetricInfo{ShortName: "sm_util", LongName: "SM Utilization", Unit: "%"},
				}
				req.Metrics[1] = abi.GpmMetric{
					MetricID: req.Metrics[1].MetricID, Return: abi.NotSupported,
				}
				return abi.OK
			},
		}
		s1 := &Sample{h: 1, b: b}
		s2 := &Sample{h: 2, b: b}
		metrics, err := Metrics(s1, s2, []uint32{MetricSMUtil, MetricFP16Util})
		if err != nil {
			t.Fatal(err)
		}
		if gotReq.Version != MetricsGetVersion || gotReq.NumMetrics != 2 ||
			gotReq.Sample1 != 1 || gotReq.Sample2 != 2 ||
			gotReq.Metrics[0].MetricID != MetricSMUtil || gotReq.Metrics[1].MetricID != MetricFP16Util {
			t.Errorf("request = %+v, want version/counts/handles/IDs propagated", gotReq)
		}
		if len(metrics) != 2 {
			t.Fatalf("metrics len = %d, want 2", len(metrics))
		}
		if metrics[0].ID != MetricSMUtil || metrics[0].Value != 42.5 || metrics[0].Err != nil ||
			metrics[0].Info.ShortName != "sm_util" || metrics[0].Info.Unit != "%" {
			t.Errorf("metric[0] = %+v", metrics[0])
		}
		if metrics[1].ID != MetricFP16Util || !errors.Is(metrics[1].Err, ErrNotSupported) {
			t.Errorf("metric[1] = %+v, want per-metric NotSupported", metrics[1])
		}
	})

	t.Run("raw error mapping", func(t *testing.T) {
		b := backend{
			gpmMetricsGet: func(*abi.GpmMetricsGetRequest) abi.Status { return abi.DeviceLost },
		}
		s1 := &Sample{h: 1, b: b}
		s2 := &Sample{h: 2, b: b}
		metrics, err := Metrics(s1, s2, []uint32{MetricSMUtil})
		if metrics != nil {
			t.Errorf("metrics = %+v, want nil on error", metrics)
		}
		checkWrap(t, "Metrics", abi.DeviceLost, err)
	})

	t.Run("validation", func(t *testing.T) {
		b := backend{
			gpmMetricsGet: func(*abi.GpmMetricsGetRequest) abi.Status {
				t.Error("gpmMetricsGet called despite invalid input")
				return abi.OK
			},
		}
		live := &Sample{h: 1, b: b}
		freed := &Sample{h: 2, b: b, freed: true}
		tooMany := make([]uint32, MaxMetrics+1)
		tests := []struct {
			name   string
			s1, s2 *Sample
			ids    []uint32
			want   abi.Status
		}{
			{"nil sample1", nil, live, []uint32{1}, abi.InvalidArgument},
			{"nil sample2", live, nil, []uint32{1}, abi.InvalidArgument},
			{"empty ids", live, live, nil, abi.InvalidArgument},
			{"too many ids", live, live, tooMany, abi.InvalidArgument},
			{"freed sample1", freed, live, []uint32{1}, abi.Uninitialized},
			{"freed sample2", live, freed, []uint32{1}, abi.Uninitialized},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := Metrics(tt.s1, tt.s2, tt.ids)
				checkWrap(t, "Metrics", tt.want, err)
			})
		}
	})
}

// TestStreaming covers the bool<->uint conversion and error mapping.
func TestStreaming(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		var got uint
		b := backend{
			gpmSetStreamingEnabled: func(_ abi.DeviceHandle, v uint) abi.Status {
				got = v
				return abi.OK
			},
			gpmQueryIfStreamingEnabled: func(abi.DeviceHandle) (uint, abi.Status) {
				if enabled {
					return 1, abi.OK
				}
				return 0, abi.OK
			},
		}
		if err := setStreamingEnabled(b, abi.DeviceHandle(3), enabled); err != nil {
			t.Errorf("SetStreamingEnabled(%v) = %v", enabled, err)
		}
		want := uint(0)
		if enabled {
			want = 1
		}
		if got != want {
			t.Errorf("SetStreamingEnabled(%v) passed %d, want %d", enabled, got, want)
		}
		gotEnabled, err := streamingEnabled(b, abi.DeviceHandle(3))
		if err != nil || gotEnabled != enabled {
			t.Errorf("StreamingEnabled = (%v,%v), want %v", gotEnabled, err, enabled)
		}
	}
	for _, st := range []abi.Status{abi.NotSupported, abi.FunctionNotFound, abi.DeviceLost} {
		b := backend{
			gpmSetStreamingEnabled:     func(abi.DeviceHandle, uint) abi.Status { return st },
			gpmQueryIfStreamingEnabled: func(abi.DeviceHandle) (uint, abi.Status) { return 0, st },
		}
		checkWrap(t, "SetStreamingEnabled", st, setStreamingEnabled(b, abi.DeviceHandle(3), true))
		_, err := streamingEnabled(b, abi.DeviceHandle(3))
		checkWrap(t, "StreamingEnabled", st, err)
	}
}
