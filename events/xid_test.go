/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/flytiger-eco/go-hgml/abi"
)

// xidSpy records the lifecycle calls one lastXID run makes through the fake
// backend, so tests can assert the set is freed on every path.
type xidSpy struct {
	freeCalls int
	regCalls  int
	regDev    abi.DeviceHandle
	regTypes  uint64
	waitCalls int
}

// xidBackend builds a fake backend for lastXID: create yields handle 7,
// register returns reg, waitV2 delegates to wait (a nil wait polls Timeout)
// and free returns free. Every call is recorded in spy and handles are
// checked, mirroring the closure style of the other events tests.
func xidBackend(t *testing.T, spy *xidSpy, reg, free abi.Status, wait func(abi.EventSetHandle, uint) (abi.EventData, abi.Status)) backend {
	t.Helper()
	return backend{
		eventSetCreate: func() (abi.EventSetHandle, abi.Status) { return 7, abi.OK },
		deviceRegisterEvents: func(d abi.DeviceHandle, types uint64, h abi.EventSetHandle) abi.Status {
			if h != 7 {
				t.Errorf("Register handle = %d, want 7", h)
			}
			spy.regCalls++
			spy.regDev, spy.regTypes = d, types
			return reg
		},
		eventSetWaitV2: func(h abi.EventSetHandle, ms uint) (abi.EventData, abi.Status) {
			if h != 7 {
				t.Errorf("Wait handle = %d, want 7", h)
			}
			spy.waitCalls++
			if wait == nil {
				return abi.EventData{}, abi.Timeout
			}
			return wait(h, ms)
		},
		eventSetFree: func(h abi.EventSetHandle) abi.Status {
			if h != 7 {
				t.Errorf("Free handle = %d, want 7", h)
			}
			spy.freeCalls++
			return free
		},
	}
}

// TestLastXID covers the thin XID polling helper against a fake backend:
// result mapping, the clean-timeout contract, context cancellation, error
// propagation and set cleanup on every path (no libhgml, no hardware).
func TestLastXID(t *testing.T) {
	xid := abi.EventData{Device: 3, EventType: uint64(EventXIDCriticalError), EventData: 42, GpuInstanceID: 1, ComputeInstanceID: 2}

	t.Run("xid event returns raw code", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return xid, abi.OK
		})
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if err != nil || !ok || code != 42 {
			t.Errorf("lastXID = (%d,%v,%v), want (42,true,nil)", code, ok, err)
		}
		if spy.regCalls != 1 || spy.regDev != 3 || spy.regTypes != uint64(EventXIDCriticalError) {
			t.Errorf("Register calls %d device %d types %#x; want one call, device 3, XID only", spy.regCalls, spy.regDev, spy.regTypes)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("timeout is not an error", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.OK, nil)
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if err != nil || ok || code != 0 {
			t.Errorf("lastXID = (%d,%v,%v), want (0,false,nil)", code, ok, err)
		}
		if spy.waitCalls != 1 {
			t.Errorf("wait calls = %d, want single immediate poll", spy.waitCalls)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("event on later poll", func(t *testing.T) {
		var spy xidSpy
		calls := 0
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			calls++
			if calls == 1 {
				return abi.EventData{}, abi.Timeout
			}
			return xid, abi.OK
		})
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), time.Second)
		if err != nil || !ok || code != 42 || calls != 2 {
			t.Errorf("lastXID = (%d,%v,%v), calls %d; want event on second poll", code, ok, err, calls)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("legacy wait fallback delivers xid", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{}, abi.FunctionNotFound
		})
		b.eventSetWait = func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) { return xid, abi.OK }
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if err != nil || !ok || code != 42 {
			t.Errorf("lastXID = (%d,%v,%v), want (42,true,nil) via legacy fallback", code, ok, err)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("context already canceled", func(t *testing.T) {
		var spy xidSpy
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			t.Error("Wait polled despite canceled context")
			return abi.EventData{}, abi.OK
		})
		_, ok, err := lastXID(ctx, b, abi.DeviceHandle(3), time.Second)
		if ok || !errors.Is(err, context.Canceled) {
			t.Errorf("lastXID = (ok=%v,%v), want (false,context.Canceled)", ok, err)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("context canceled between polls", func(t *testing.T) {
		var spy xidSpy
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			cancel()
			return abi.EventData{}, abi.Timeout
		})
		_, ok, err := lastXID(ctx, b, abi.DeviceHandle(3), time.Second)
		if ok || !errors.Is(err, context.Canceled) {
			t.Errorf("lastXID = (ok=%v,%v), want (false,context.Canceled)", ok, err)
		}
		if spy.waitCalls != 1 {
			t.Errorf("wait calls = %d, want cancellation honored after one poll", spy.waitCalls)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("context deadline during wait", func(t *testing.T) {
		var spy xidSpy
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()
		b := xidBackend(t, &spy, abi.OK, abi.OK, nil)
		_, ok, err := lastXID(ctx, b, abi.DeviceHandle(3), time.Hour)
		if ok || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("lastXID = (ok=%v,%v), want (false,context.DeadlineExceeded)", ok, err)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("register failure", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.DeviceLost, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			t.Error("Wait polled despite failed Register")
			return abi.EventData{}, abi.OK
		})
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if ok || code != 0 {
			t.Errorf("lastXID = (%d,%v), want (0,false) on Register failure", code, ok)
		}
		checkWrap(t, "Register", abi.DeviceLost, err)
		if spy.waitCalls != 0 {
			t.Errorf("wait calls = %d, want 0 after Register failure", spy.waitCalls)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("wait failure", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{}, abi.DeviceLost
		})
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if ok || code != 0 {
			t.Errorf("lastXID = (%d,%v), want (0,false) on Wait failure", code, ok)
		}
		checkWrap(t, "Wait", abi.DeviceLost, err)
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("create failure frees nothing", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.OK, nil)
		b.eventSetCreate = func() (abi.EventSetHandle, abi.Status) { return 0, abi.Memory }
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if ok || code != 0 {
			t.Errorf("lastXID = (%d,%v), want (0,false) on NewSet failure", code, ok)
		}
		checkWrap(t, "NewSet", abi.Memory, err)
		if spy.regCalls != 0 || spy.waitCalls != 0 || spy.freeCalls != 0 {
			t.Errorf("lifecycle after failed create: reg %d wait %d free %d; want all 0", spy.regCalls, spy.waitCalls, spy.freeCalls)
		}
	})

	t.Run("negative timeout", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.OK, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			t.Error("Wait polled despite negative timeout")
			return abi.EventData{}, abi.OK
		})
		_, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), -time.Second)
		if ok {
			t.Errorf("lastXID ok = true, want false on negative timeout")
		}
		checkWrap(t, "Wait", abi.InvalidArgument, err)
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("free failure does not mask observed xid", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.DeviceLost, func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return xid, abi.OK
		})
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if err != nil || !ok || code != 42 {
			t.Errorf("lastXID = (%d,%v,%v), want observed XID despite Free failure", code, ok, err)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})

	t.Run("free failure keeps timeout clean", func(t *testing.T) {
		var spy xidSpy
		b := xidBackend(t, &spy, abi.OK, abi.DeviceLost, nil)
		code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
		if err != nil || ok || code != 0 {
			t.Errorf("lastXID = (%d,%v,%v), want clean timeout despite Free failure", code, ok, err)
		}
		if spy.freeCalls != 1 {
			t.Errorf("free calls = %d, want 1", spy.freeCalls)
		}
	})
}

// TestLastXIDConcurrent proves the helper is stateless: concurrent calls each
// own their set and share no mutable state. Run with -race to verify.
func TestLastXIDConcurrent(t *testing.T) {
	var freeCalls atomic.Int64
	b := backend{
		eventSetCreate: func() (abi.EventSetHandle, abi.Status) { return 7, abi.OK },
		deviceRegisterEvents: func(abi.DeviceHandle, uint64, abi.EventSetHandle) abi.Status {
			return abi.OK
		},
		eventSetWaitV2: func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
			return abi.EventData{EventType: uint64(EventXIDCriticalError), EventData: 42}, abi.OK
		},
		eventSetFree: func(abi.EventSetHandle) abi.Status {
			freeCalls.Add(1)
			return abi.OK
		},
	}
	const goroutines, polls = 8, 4
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range polls {
				code, ok, err := lastXID(context.Background(), b, abi.DeviceHandle(3), 0)
				if err != nil || !ok || code != 42 {
					t.Errorf("concurrent lastXID = (%d,%v,%v), want (42,true,nil)", code, ok, err)
				}
			}
		}()
	}
	wg.Wait()
	if got := freeCalls.Load(); got != goroutines*polls {
		t.Errorf("free calls = %d, want %d", got, goroutines*polls)
	}
}
