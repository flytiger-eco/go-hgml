/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flytiger-eco/go-hgml/abi"
)

// waitSet builds a live set wired to the given wait functions.
func waitSet(v2, v1 func(abi.EventSetHandle, uint) (abi.EventData, abi.Status)) *Set {
	return &Set{h: 1, b: backend{eventSetWaitV2: v2, eventSetWait: v1}}
}

// TestWait covers polling, timeout slicing, the v2→v1 fallback and context
// cancellation, all against fakes (no libhgml, no hardware).
func TestWait(t *testing.T) {
	data := abi.EventData{Device: 9, EventType: uint64(EventXIDCriticalError), EventData: 42, GpuInstanceID: 3, ComputeInstanceID: 7}

	t.Run("event on first poll", func(t *testing.T) {
		s := waitSet(func(h abi.EventSetHandle, _ uint) (abi.EventData, abi.Status) {
			if h != 1 {
				t.Errorf("Wait handle = %d, want 1", h)
			}
			return data, abi.OK
		}, nil)
		got, err := s.Wait(context.Background(), 0)
		if err != nil || got != data {
			t.Errorf("Wait = (%+v,%v), want (%+v,nil)", got, err, data)
		}
	})

	t.Run("zero timeout polls once", func(t *testing.T) {
		calls := 0
		s := waitSet(func(_ abi.EventSetHandle, ms uint) (abi.EventData, abi.Status) {
			calls++
			if ms != 0 {
				t.Errorf("zero-timeout slice = %dms, want 0", ms)
			}
			return abi.EventData{}, abi.Timeout
		}, nil)
		_, err := s.Wait(context.Background(), 0)
		if !errors.Is(err, ErrTimeout) {
			t.Errorf("Wait err = %v, want ErrTimeout", err)
		}
		if calls != 1 {
			t.Errorf("calls = %d, want single immediate poll", calls)
		}
	})

	t.Run("v2 missing falls back to v1", func(t *testing.T) {
		v2Calls, v1Calls := 0, 0
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			v2Calls++
			return abi.EventData{}, abi.FunctionNotFound
		}, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			v1Calls++
			return data, abi.OK
		})
		got, err := s.Wait(context.Background(), 0)
		if err != nil || got != data || v2Calls != 1 || v1Calls != 1 {
			t.Errorf("Wait = (%+v,%v), v2 calls %d, v1 calls %d", got, err, v2Calls, v1Calls)
		}
	})

	t.Run("fallback timeout is ErrTimeout", func(t *testing.T) {
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{}, abi.FunctionNotFound
		}, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{}, abi.Timeout
		})
		_, err := s.Wait(context.Background(), 0)
		if !errors.Is(err, ErrTimeout) || errors.Is(err, ErrSymbolMissing) {
			t.Errorf("Wait err = %v, want ErrTimeout via legacy fallback", err)
		}
	})

	t.Run("event on later poll", func(t *testing.T) {
		calls := 0
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			calls++
			if calls == 1 {
				return abi.EventData{}, abi.Timeout
			}
			return data, abi.OK
		}, nil)
		got, err := s.Wait(context.Background(), time.Second)
		if err != nil || got != data || calls != 2 {
			t.Errorf("Wait = (%+v,%v), calls %d; want event on second poll", got, err, calls)
		}
	})

	t.Run("slices capped at 50ms", func(t *testing.T) {
		var slices []uint
		s := waitSet(func(_ abi.EventSetHandle, ms uint) (abi.EventData, abi.Status) {
			slices = append(slices, ms)
			time.Sleep(time.Duration(ms) * time.Millisecond)
			return abi.EventData{}, abi.Timeout
		}, nil)
		start := time.Now()
		_, err := s.Wait(context.Background(), 120*time.Millisecond)
		elapsed := time.Since(start)
		if !errors.Is(err, ErrTimeout) {
			t.Errorf("Wait err = %v, want ErrTimeout", err)
		}
		if elapsed < 120*time.Millisecond {
			t.Errorf("Wait returned after %v, want >= 120ms", elapsed)
		}
		if len(slices) < 2 || slices[0] != 50 {
			t.Fatalf("slices = %v, want >= 2 polls starting with 50ms", slices)
		}
		for _, ms := range slices {
			if ms == 0 || ms > 50 {
				t.Errorf("slice = %dms, want 1..50", ms)
			}
		}
	})

	t.Run("sub-ms timeout rounds up", func(t *testing.T) {
		var slices []uint
		s := waitSet(func(_ abi.EventSetHandle, ms uint) (abi.EventData, abi.Status) {
			slices = append(slices, ms)
			return abi.EventData{}, abi.Timeout
		}, nil)
		_, err := s.Wait(context.Background(), 1500*time.Microsecond)
		if !errors.Is(err, ErrTimeout) {
			t.Errorf("Wait err = %v, want ErrTimeout", err)
		}
		if len(slices) == 0 || slices[0] != 2 {
			t.Errorf("slices = %v, want first slice rounded up to 2ms", slices)
		}
	})

	t.Run("context already canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			t.Error("Wait polled despite canceled context")
			return abi.EventData{}, abi.OK
		}, nil)
		_, err := s.Wait(ctx, time.Second)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Wait err = %v, want context.Canceled", err)
		}
	})

	t.Run("context canceled between polls", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		calls := 0
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			calls++
			cancel()
			return abi.EventData{}, abi.Timeout
		}, nil)
		_, err := s.Wait(ctx, time.Second)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Wait err = %v, want context.Canceled", err)
		}
		if calls != 1 {
			t.Errorf("calls = %d, want cancellation honored after one poll", calls)
		}
	})

	t.Run("context deadline during wait", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{}, abi.Timeout
		}, nil)
		_, err := s.Wait(ctx, time.Hour)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Wait err = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("negative timeout", func(t *testing.T) {
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			t.Error("Wait polled despite negative timeout")
			return abi.EventData{}, abi.OK
		}, nil)
		_, err := s.Wait(context.Background(), -time.Second)
		checkWrap(t, "Wait", abi.InvalidArgument, err)
	})

	t.Run("raw error propagates", func(t *testing.T) {
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{}, abi.DeviceLost
		}, nil)
		_, err := s.Wait(context.Background(), 0)
		checkWrap(t, "Wait", abi.DeviceLost, err)
	})

	t.Run("freed set rejected without polling", func(t *testing.T) {
		s := waitSet(func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			t.Error("Wait polled a freed set")
			return abi.EventData{}, abi.OK
		}, nil)
		s.freed = true
		_, err := s.Wait(context.Background(), time.Second)
		checkWrap(t, "Wait", abi.Uninitialized, err)
	})
}
