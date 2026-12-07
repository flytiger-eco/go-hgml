/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"context"
	"sync"
	"time"

	"github.com/flytiger-eco/go-hgml/abi"
)

// EventType is a bitmask of device event types (the hgmlEventType* facts of
// the clean-room header). Combine types with bitwise OR for Register;
// SupportedEventTypes reports the mask a device supports. Event bits not
// named here may be passed raw.
type EventType uint64

// Event type bits (hgmlEventType* and hgmlEventMigConfigChange). Values mirror
// the clean-room header; EventAll is their union (hgmlEventTypeAll).
const (
	// EventNone is hgmlEventTypeNone: no events.
	EventNone EventType = 0x0
	// EventSingleBitECCError is hgmlEventTypeSingleBitEccError: a corrected
	// single-bit ECC error.
	EventSingleBitECCError EventType = 0x1
	// EventDoubleBitECCError is hgmlEventTypeDoubleBitEccError: an
	// uncorrected double-bit ECC error.
	EventDoubleBitECCError EventType = 0x2
	// EventPState is hgmlEventTypePState: a performance-state change.
	EventPState EventType = 0x4
	// EventXIDCriticalError is hgmlEventTypeXidCriticalError: a critical
	// driver error (XID).
	EventXIDCriticalError EventType = 0x8
	// EventClock is hgmlEventTypeClock: a clock-frequency change.
	EventClock EventType = 0x10
	// EventPowerSourceChange is hgmlEventTypePowerSourceChange: a power
	// source change.
	EventPowerSourceChange EventType = 0x80
	// EventMIGConfigChange is hgmlEventMigConfigChange: a MIG configuration
	// change.
	EventMIGConfigChange EventType = 0x100
	// EventAll is hgmlEventTypeAll, the union of all named event types.
	EventAll = EventNone | EventSingleBitECCError | EventDoubleBitECCError |
		EventPState | EventXIDCriticalError | EventClock |
		EventPowerSourceChange | EventMIGConfigChange
)

// waitSlice caps one underlying C wait. The C wait is not interruptible, so
// Wait polls in slices of at most this length and observes ctx between polls.
const waitSlice = 50 * time.Millisecond

// Set is an event set (C hgmlEventSet_t) collecting device events. Create one
// with NewSet, register devices with Register, wait for events with Wait and
// release with Free. The underlying library must be loaded and initialized.
// Methods are safe for concurrent use; Free may run concurrently with Wait,
// which observes the freed state between poll slices and then returns
// ErrNotInitialized.
type Set struct {
	mu    sync.Mutex
	h     abi.EventSetHandle
	b     backend
	freed bool
}

// NewSet creates an event set (hgmlEventSetCreate). It returns a nil Set on
// any error.
func NewSet() (*Set, error) {
	return newSet(realBackend)
}

func newSet(b backend) (*Set, error) {
	h, ret := b.eventSetCreate()
	if ret != abi.OK {
		return nil, wrap("NewSet", ret)
	}
	return &Set{h: h, b: b}, nil
}

// Handle returns the underlying opaque handle for use with the abi raw layer.
func (s *Set) Handle() abi.EventSetHandle { return s.h }

// Free releases the event set (hgmlEventSetFree). It is idempotent: freeing
// an already-freed set is a no-op. A failed Free leaves the set usable.
// Register and Wait reject a freed set with ErrNotInitialized.
func (s *Set) Free() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed {
		return nil
	}
	if ret := s.b.eventSetFree(s.h); ret != abi.OK {
		return wrap("Free", ret)
	}
	s.freed = true
	return nil
}

// Register registers event types of a device into the set
// (hgmlDeviceRegisterEvents). types is a bitmask of EventType values; events
// of those types are delivered to Wait.
func (s *Set) Register(d abi.DeviceHandle, types EventType) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.freed {
		return wrap("Register", abi.Uninitialized)
	}
	return wrap("Register", s.b.deviceRegisterEvents(d, uint64(types), s.h))
}

// Wait waits for the next event on the set (hgmlEventSetWait_v2, falling back
// to hgmlEventSetWait when the library does not export v2).
//
// The underlying C wait is not interruptible, so Wait polls in slices of at
// most 50ms and observes ctx between polls: cancellation is honored within
// one poll slice. timeout bounds the total wait; when it elapses Wait returns
// an error matching ErrTimeout. A zero timeout performs a single immediate
// poll; a negative timeout returns an InvalidArgument status error. When ctx
// is done, Wait returns ctx.Err() (context.Canceled or
// context.DeadlineExceeded). Poll slices are rounded up to whole milliseconds.
func (s *Set) Wait(ctx context.Context, timeout time.Duration) (abi.EventData, error) {
	if timeout < 0 {
		return abi.EventData{}, wrap("Wait", abi.InvalidArgument)
	}
	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	slice := timeout
	for {
		if err := ctx.Err(); err != nil {
			return abi.EventData{}, err
		}
		if slice > waitSlice {
			slice = waitSlice
		}
		// Round up so a sub-millisecond remainder still polls; a zero
		// timeout yields a single immediate (0ms) poll.
		ms := uint((slice + time.Millisecond - 1) / time.Millisecond)
		s.mu.Lock()
		if s.freed {
			s.mu.Unlock()
			return abi.EventData{}, wrap("Wait", abi.Uninitialized)
		}
		data, ret := s.b.eventSetWaitV2(s.h, ms)
		if ret == abi.FunctionNotFound {
			data, ret = s.b.eventSetWait(s.h, ms)
		}
		s.mu.Unlock()
		switch {
		case ret == abi.OK:
			return data, nil
		case ret != abi.Timeout:
			return abi.EventData{}, wrap("Wait", ret)
		case timeout == 0:
			return abi.EventData{}, wrap("Wait", abi.Timeout)
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return abi.EventData{}, wrap("Wait", abi.Timeout)
		}
		slice = remaining
	}
}

// SupportedEventTypes returns the event types the device supports
// (hgmlDeviceGetSupportedEventTypes) as an EventType bitmask.
func SupportedEventTypes(d abi.DeviceHandle) (EventType, error) {
	return supportedEventTypes(realBackend, d)
}

func supportedEventTypes(b backend, d abi.DeviceHandle) (EventType, error) {
	types, ret := b.deviceGetSupportedEventTypes(d)
	return EventType(types), wrap("SupportedEventTypes", ret)
}
