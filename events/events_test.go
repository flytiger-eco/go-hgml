/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"context"
	"errors"
	"fmt"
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
	if !strings.Contains(err.Error(), "events: "+op+":") {
		t.Errorf("error %q missing operation prefix %q", err, "events: "+op+":")
	}
}

// TestEventTypeConstants guards the event bits against the clean-room header
// facts (hgmlEventType* and hgmlEventMigConfigChange).
func TestEventTypeConstants(t *testing.T) {
	tests := []struct {
		name string
		got  EventType
		want EventType
	}{
		{"EventNone", EventNone, 0x0},
		{"EventSingleBitECCError", EventSingleBitECCError, 0x1},
		{"EventDoubleBitECCError", EventDoubleBitECCError, 0x2},
		{"EventPState", EventPState, 0x4},
		{"EventXIDCriticalError", EventXIDCriticalError, 0x8},
		{"EventClock", EventClock, 0x10},
		{"EventPowerSourceChange", EventPowerSourceChange, 0x80},
		{"EventMIGConfigChange", EventMIGConfigChange, 0x100},
		{"EventAll", EventAll, 0x19F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %#x, want %#x", tt.name, tt.got, tt.want)
			}
		})
	}
	union := EventNone | EventSingleBitECCError | EventDoubleBitECCError |
		EventPState | EventXIDCriticalError | EventClock |
		EventPowerSourceChange | EventMIGConfigChange
	if EventAll != union {
		t.Errorf("EventAll = %#x, want union of named bits %#x", EventAll, union)
	}
}

// TestErrorMapping walks every function through the shared error contract.
func TestErrorMapping(t *testing.T) {
	calls := []struct {
		op   string
		call func(b backend, st abi.Status) error
	}{
		{"NewSet", func(b backend, st abi.Status) error {
			b.eventSetCreate = func() (abi.EventSetHandle, abi.Status) { return 0, st }
			_, err := newSet(b)
			return err
		}},
		{"Free", func(b backend, st abi.Status) error {
			b.eventSetFree = func(abi.EventSetHandle) abi.Status { return st }
			s := &Set{h: 1, b: b}
			return s.Free()
		}},
		{"Register", func(b backend, st abi.Status) error {
			b.deviceRegisterEvents = func(abi.DeviceHandle, uint64, abi.EventSetHandle) abi.Status { return st }
			s := &Set{h: 1, b: b}
			return s.Register(abi.DeviceHandle(1), EventAll)
		}},
		{"Wait", func(b backend, st abi.Status) error {
			b.eventSetWaitV2 = func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) { return abi.EventData{}, st }
			b.eventSetWait = func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) { return abi.EventData{}, st }
			s := &Set{h: 1, b: b}
			_, err := s.Wait(context.Background(), 0)
			return err
		}},
		{"SupportedEventTypes", func(b backend, st abi.Status) error {
			b.deviceGetSupportedEventTypes = func(abi.DeviceHandle) (uint64, abi.Status) { return 0, st }
			_, err := supportedEventTypes(b, abi.DeviceHandle(1))
			return err
		}},
	}
	if len(calls) != 5 {
		t.Fatalf("error table covers %d functions, want 5", len(calls))
	}
	statuses := []abi.Status{abi.OK, abi.NotSupported, abi.DeviceLost, abi.FunctionNotFound, abi.Uninitialized}
	for _, c := range calls {
		for _, st := range statuses {
			t.Run(fmt.Sprintf("%s/%s", c.op, st), func(t *testing.T) {
				checkWrap(t, c.op, st, c.call(backend{}, st))
			})
		}
	}
}

// TestSetLifecycle covers creation, registration argument passing, idempotent
// Free and use-after-free rejection.
func TestSetLifecycle(t *testing.T) {
	t.Run("create error yields nil", func(t *testing.T) {
		b := backend{eventSetCreate: func() (abi.EventSetHandle, abi.Status) { return 0, abi.Memory }}
		s, err := newSet(b)
		if s != nil {
			t.Errorf("newSet = %+v, want nil on error", s)
		}
		checkWrap(t, "NewSet", abi.Memory, err)
	})

	t.Run("register and free", func(t *testing.T) {
		var gotDev abi.DeviceHandle
		var gotTypes uint64
		freeCalls := 0
		b := backend{
			eventSetCreate: func() (abi.EventSetHandle, abi.Status) { return 7, abi.OK },
			deviceRegisterEvents: func(d abi.DeviceHandle, types uint64, h abi.EventSetHandle) abi.Status {
				if h != 7 {
					t.Errorf("Register handle = %d, want 7", h)
				}
				gotDev, gotTypes = d, types
				return abi.OK
			},
			eventSetFree: func(h abi.EventSetHandle) abi.Status {
				if h != 7 {
					t.Errorf("Free handle = %d, want 7", h)
				}
				freeCalls++
				return abi.OK
			},
			eventSetWaitV2: func(abi.EventSetHandle, uint) (abi.EventData, abi.Status) {
				t.Error("Wait called on freed set")
				return abi.EventData{}, abi.OK
			},
		}
		s, err := newSet(b)
		if err != nil {
			t.Fatal(err)
		}
		if s.Handle() != 7 {
			t.Errorf("Handle = %d, want 7", s.Handle())
		}
		mask := EventXIDCriticalError | EventDoubleBitECCError
		if err := s.Register(abi.DeviceHandle(3), mask); err != nil || gotDev != 3 || gotTypes != uint64(mask) {
			t.Errorf("Register = %v, device %d types %#x", err, gotDev, gotTypes)
		}
		if err := s.Free(); err != nil || freeCalls != 1 {
			t.Errorf("Free = %v, calls %d", err, freeCalls)
		}
		if err := s.Free(); err != nil || freeCalls != 1 {
			t.Errorf("second Free = %v, calls %d; want idempotent no-op", err, freeCalls)
		}
		checkWrap(t, "Register", abi.Uninitialized, s.Register(abi.DeviceHandle(3), EventAll))
		_, err = s.Wait(context.Background(), 0)
		checkWrap(t, "Wait", abi.Uninitialized, err)
	})

	t.Run("failed free keeps set live", func(t *testing.T) {
		b := backend{
			eventSetCreate:       func() (abi.EventSetHandle, abi.Status) { return 7, abi.OK },
			eventSetFree:         func(abi.EventSetHandle) abi.Status { return abi.DeviceLost },
			deviceRegisterEvents: func(abi.DeviceHandle, uint64, abi.EventSetHandle) abi.Status { return abi.OK },
		}
		s, err := newSet(b)
		if err != nil {
			t.Fatal(err)
		}
		checkWrap(t, "Free", abi.DeviceLost, s.Free())
		if err := s.Register(abi.DeviceHandle(3), EventAll); err != nil {
			t.Errorf("Register after failed Free = %v, want usable set", err)
		}
	})
}

// TestSupportedEventTypes checks value mapping and device argument passing.
func TestSupportedEventTypes(t *testing.T) {
	var gotDev abi.DeviceHandle
	b := backend{
		deviceGetSupportedEventTypes: func(d abi.DeviceHandle) (uint64, abi.Status) {
			gotDev = d
			return uint64(EventAll), abi.OK
		},
	}
	got, err := supportedEventTypes(b, abi.DeviceHandle(4))
	if err != nil || got != EventAll || gotDev != 4 {
		t.Errorf("SupportedEventTypes = (%#x,%v), device %d; want (EventAll,nil), device 4", got, err, gotDev)
	}
}

// TestStatusOf covers the non-status edges of the status extractor.
func TestStatusOf(t *testing.T) {
	if code, ok := StatusOf(nil); !ok || code != abi.OK {
		t.Errorf("StatusOf(nil) = (%v,%v), want (OK,true)", code, ok)
	}
	if code, ok := StatusOf(errors.New("plain")); ok || code != abi.Unknown {
		t.Errorf("StatusOf(plain) = (%v,%v), want (Unknown,false)", code, ok)
	}
	err := fmt.Errorf("outer: %w", wrap("Wait", abi.Timeout))
	if code, ok := StatusOf(err); !ok || code != abi.Timeout {
		t.Errorf("StatusOf(wrapped) = (%v,%v), want (Timeout,true)", code, ok)
	}
}
