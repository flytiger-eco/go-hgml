/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package query

import "testing"

// code is a tiny stand-in result code so the helper is tested without cgo.
type code int

const (
	ok code = iota
	insufficient
	failed
)

func TestCountSuccess(t *testing.T) {
	got, ret := Count(
		func() (int, code) { return 3, ok },
		func(buf []int) (int, code) {
			for i := range buf {
				buf[i] = i * 2
			}
			return len(buf), ok
		}, ok, insufficient)
	if ret != ok || len(got) != 3 || got[2] != 4 {
		t.Fatalf("got %v ret %v", got, ret)
	}
}

func TestCountZero(t *testing.T) {
	got, ret := Count(
		func() (int, code) { return 0, ok },
		func(_ []int) (int, code) { t.Fatal("fill must not run for zero count"); return 0, ok },
		ok, insufficient)
	if ret != ok || len(got) != 0 {
		t.Fatalf("got %v ret %v", got, ret)
	}
}

func TestCountSizeError(t *testing.T) {
	got, ret := Count(
		func() (int, code) { return 0, failed },
		func(_ []int) (int, code) { t.Fatal("fill must not run on size error"); return 0, ok },
		ok, insufficient)
	if ret != failed || got != nil {
		t.Fatalf("got %v ret %v", got, ret)
	}
}

func TestCountRetryOnGrowth(t *testing.T) {
	calls := 0
	got, ret := Count(
		func() (int, code) { return 2, ok },
		func(buf []int) (int, code) {
			calls++
			if calls == 1 {
				// Population grew past the buffer: report a larger count.
				return 5, insufficient
			}
			for i := range buf {
				buf[i] = i
			}
			return len(buf), ok
		}, ok, insufficient)
	if ret != ok || len(got) != 5 || calls != 2 {
		t.Fatalf("got %v ret %v calls %d", got, ret, calls)
	}
}

func TestCountClampPartial(t *testing.T) {
	// Fill reports fewer elements than the buffer: partial success, clamped.
	got, ret := Count(
		func() (int, code) { return 4, ok },
		func(_ []int) (int, code) { return 2, insufficient },
		ok, insufficient)
	if ret != insufficient || len(got) != 2 {
		t.Fatalf("got %v ret %v", got, ret)
	}
}

func TestCountClampOverfill(t *testing.T) {
	// A fill that over-reports without growing must never exceed capacity.
	got, ret := Count(
		func() (int, code) { return 2, ok },
		func(_ []int) (int, code) { return 9, ok },
		ok, insufficient)
	if ret != ok || len(got) != 2 {
		t.Fatalf("got %v ret %v", got, ret)
	}
}

// TestFillSeedsCapacity pins the HGML in/out count convention: the fill step
// must present the buffer capacity as the INPUT count and return the OUTPUT
// count the library reports.
func TestFillSeedsCapacity(t *testing.T) {
	var seen uint
	got, ret := Fill(3, func(inout *uint) code {
		seen = *inout
		*inout = 2 // library reports fewer entries written
		return ok
	})
	if seen != 3 {
		t.Fatalf("input count = %d, want the buffer capacity 3", seen)
	}
	if got != 2 || ret != ok {
		t.Fatalf("Fill = (%d, %v), want (2, ok)", got, ret)
	}
}

// libraryFill models the cgo fill adapter over a fake HGML library with a
// fixed process population: the library refuses to write unless the input
// count is at least the population, reporting insufficient with the required
// count instead — exactly how hgmlDeviceGetComputeRunningProcesses_v3 behaves
// on real hardware.
func libraryFill(buf []int, population int) (int, code) {
	return Fill(len(buf), func(inout *uint) code {
		if int(*inout) < population {
			*inout = uint(population)
			return insufficient
		}
		for i := 0; i < population; i++ {
			buf[i] = 100 + i
		}
		*inout = uint(population)
		return ok
	})
}

// TestCountFillInsufficientThenSuccess is the regression for the real-hardware
// "Insufficient size" failure on every device: the size probe reports the
// population via insufficient, then the fill must succeed because the adapter
// presents the buffer capacity as the input count. With a zero input count the
// fake library (like the real one) never writes and the query fails.
func TestCountFillInsufficientThenSuccess(t *testing.T) {
	got, ret := Count(
		func() (int, code) { return 1, insufficient },
		func(buf []int) (int, code) { return libraryFill(buf, 1) },
		ok, insufficient)
	if ret != ok || len(got) != 1 || got[0] != 100 {
		t.Fatalf("Count = (%v, %v), want ([100], ok)", got, ret)
	}
}

// TestCountFillRetryOnGrowth checks the full protocol when the population
// grows between the size probe and the fill: insufficient with a larger count
// triggers one retry whose fill again presents the new buffer capacity.
func TestCountFillRetryOnGrowth(t *testing.T) {
	calls := 0
	got, ret := Count(
		func() (int, code) { return 1, insufficient },
		func(buf []int) (int, code) {
			calls++
			// The population grew to 3 after the probe reported 1.
			return libraryFill(buf, 3)
		},
		ok, insufficient)
	if ret != ok || len(got) != 3 || got[2] != 102 || calls != 2 {
		t.Fatalf("Count = (%v, %v) calls %d, want ([100 101 102], ok), 2 calls", got, ret, calls)
	}
}

// TestCountFillShrinkClamps checks that a population shrunk between probe and
// fill is clamped to the reported written count.
func TestCountFillShrinkClamps(t *testing.T) {
	got, ret := Count(
		func() (int, code) { return 4, insufficient },
		func(buf []int) (int, code) { return libraryFill(buf, 2) },
		ok, insufficient)
	if ret != ok || len(got) != 2 || got[1] != 101 {
		t.Fatalf("Count = (%v, %v), want ([100 101], ok)", got, ret)
	}
}
