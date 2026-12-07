/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"errors"
	"fmt"

	"github.com/flytiger-eco/go-hgml/abi"
)

// Status is the raw HGML result code (hgmlReturn_t), re-exported from abi so
// callers can inspect codes without importing abi directly. It is a plain
// code, not an error; OK (zero) means success.
type Status = abi.Status

// Sentinel errors for the failure codes callers most often gate on. They are
// code-only *abi.StatusError values; errors.Is matches any error produced by
// this package that carries the same code, regardless of operation context.
var (
	// ErrNotSupported matches abi.NotSupported: events are not supported by
	// the device or driver.
	ErrNotSupported = &abi.StatusError{Code: abi.NotSupported}
	// ErrSymbolMissing matches abi.FunctionNotFound: the underlying symbol is
	// absent from the loaded libhgml.so (or the library is not loaded).
	ErrSymbolMissing = &abi.StatusError{Code: abi.FunctionNotFound}
	// ErrNotInitialized matches abi.Uninitialized: the library has not been
	// initialized, or the set is used after it was freed.
	ErrNotInitialized = &abi.StatusError{Code: abi.Uninitialized}
	// ErrTimeout matches abi.Timeout: Wait elapsed without an event.
	ErrTimeout = &abi.StatusError{Code: abi.Timeout}
)

// wrap converts a raw Status into an error carrying the operation name,
// returning nil on OK. The *abi.StatusError stays reachable through
// errors.Is/errors.As and StatusOf.
func wrap(op string, ret abi.Status) error {
	if ret == abi.OK {
		return nil
	}
	return fmt.Errorf("events: %s: %w", op, ret.Err())
}

// StatusOf extracts the HGML Status carried by err. It returns (abi.OK, true)
// for a nil error, the code and true for an *abi.StatusError (including when
// wrapped), and (abi.Unknown, false) for errors that carry no status.
func StatusOf(err error) (Status, bool) {
	if err == nil {
		return abi.OK, true
	}
	var se *abi.StatusError
	if errors.As(err, &se) {
		return se.Code, true
	}
	return abi.Unknown, false
}
