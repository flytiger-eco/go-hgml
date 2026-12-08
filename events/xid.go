/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"context"
	"errors"
	"time"

	"github.com/flytiger-eco/go-hgml/abi"
)

// LastXID polls the device for one XID critical error and returns its raw
// driver error code. It is a thin, stateless convenience over NewSet,
// Register and Wait: it creates a private event set, registers
// EventXIDCriticalError for d, waits up to timeout for a single event, and
// frees the set before returning.
//
// On an XID event it returns (code, true, nil), where code is the raw driver
// XID error code (abi.EventData.EventData). The code is uninterpreted: health
// scoring and watch logic belong to the consumer (for example an exporter),
// not to this SDK. A clean timeout returns (0, false, nil) — no XID occurred
// in the window, which is not an error. When ctx is done it returns ctx.Err();
// any other failure returns the wrapped error of the underlying operation
// (inspect it with errors.Is and StatusOf).
//
// timeout follows Set.Wait: zero performs a single immediate poll and a
// negative timeout returns an InvalidArgument status error. The set is always
// freed; a Free failure is deliberately not reported so it cannot mask an
// observed XID code or a clean timeout. Use NewSet, Register and Wait directly
// for full control of the set lifecycle.
//
// LastXID keeps no state between calls and is safe for concurrent use.
func LastXID(ctx context.Context, d abi.DeviceHandle, timeout time.Duration) (code uint64, ok bool, err error) {
	return lastXID(ctx, realBackend, d, timeout)
}

func lastXID(ctx context.Context, b backend, d abi.DeviceHandle, timeout time.Duration) (uint64, bool, error) {
	s, err := newSet(b)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = s.Free() }()
	if err := s.Register(d, EventXIDCriticalError); err != nil {
		return 0, false, err
	}
	data, err := s.Wait(ctx, timeout)
	if err != nil {
		if errors.Is(err, ErrTimeout) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return data.EventData, true, nil
}
