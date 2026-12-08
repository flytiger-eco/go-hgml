/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package events provides an idiomatic, error-based API for the device event
// domain of the T-Head SAIL HGML library: event set lifecycle
// (hgmlEventSetCreate / hgmlEventSetFree), event registration
// (hgmlDeviceRegisterEvents), waiting (hgmlEventSetWait_v2 with fallback to
// hgmlEventSetWait) and the per-device supported-event-types query
// (hgmlDeviceGetSupportedEventTypes). It wraps the raw bindings of
// github.com/flytiger-eco/go-hgml/abi.
//
// # Capability gating
//
// Supported probes the domain by creating and immediately freeing an event
// set, so callers can detect driver support before registering events; an
// absent symbol (abi.FunctionNotFound, including the case where libhgml.so is
// not loaded) or an explicit NotSupported reports (false, nil).
//
// A NotSupported status reports a firmware or driver capability limit, not an
// SDK gap. Firmware may report NotSupported for some unrelated counters (for
// example GetIcnLinkUtilizationCounter); that does not imply the event API is
// unsupported. Judge event support with Supported and SupportedEventTypes on
// their own.
//
// # Usage
//
// The library must be loaded and initialized (abi.Load + abi.Init, or the
// hgml product Library) before calls succeed:
//
//	set, err := events.NewSet()
//	if err != nil { ... }
//	defer set.Free()
//	set.Register(dev, events.EventXIDCriticalError|events.EventDoubleBitECCError)
//	data, err := set.Wait(ctx, 5*time.Second)
//
// For a one-shot XID poll without managing a set, use LastXID:
//
//	code, ok, err := events.LastXID(ctx, dev, 5*time.Second)
//
// # Context-aware waiting
//
// Wait accepts a context.Context. The underlying C wait is not interruptible,
// so Wait polls in slices of at most 50ms and observes ctx between polls:
// cancellation is honored within one poll interval. When the timeout elapses
// Wait returns an error matching ErrTimeout; when ctx is done it returns
// ctx.Err() (context.Canceled or context.DeadlineExceeded). A zero timeout
// performs a single immediate poll.
//
// # Event types
//
// EventType constants mirror the clean-room header hgmlEventType* values;
// EventAll is their union (hgmlEventTypeAll). SupportedEventTypes reports the
// bitmask a device supports; unnamed bits may be passed raw.
//
// # Deferred symbols
//
// One event-type converter symbol is exported by libhgml.so but has no
// authoritative declaration (undocumented export); it is deliberately not
// wrapped until T-Head supplies a declaration.
//
// # Error model
//
// Errors wrap *abi.StatusError with the operation name; use errors.Is with
// the package sentinels and StatusOf to recover the raw code.
//
// Building and unit-testing this package requires neither libhgml nor PPU
// hardware.
package events
