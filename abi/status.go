/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import (
	"errors"
	"strconv"
)

// Status is the raw result code of an HGML call (C hgmlReturn_t). It is a
// plain unsigned code, NOT an error: the zero value OK means success and a
// Status never satisfies the error interface. Callers compare against OK and
// use Err to obtain an error only when they want one. This avoids the
// "success is a non-nil error" trap of error-typed return codes.
//
// The numeric values are fixed by the HGML ABI (see hgmlReturn_t in hgml.h).
type Status uint32

// Status codes (hgmlReturn_t). Names drop the C HGML_ERROR_ prefix; the two
// GPU-loss/not-found codes use the PPU "Device" vocabulary.
const (
	OK                      Status = 0
	Uninitialized           Status = 1
	InvalidArgument         Status = 2
	NotSupported            Status = 3
	NoPermission            Status = 4
	AlreadyInitialized      Status = 5
	NotFound                Status = 6
	InsufficientSize        Status = 7
	InsufficientPower       Status = 8
	DriverNotLoaded         Status = 9
	Timeout                 Status = 10
	IrqIssue                Status = 11
	LibraryNotFound         Status = 12
	FunctionNotFound        Status = 13
	CorruptedInforom        Status = 14
	DeviceLost              Status = 15
	ResetRequired           Status = 16
	OperatingSystem         Status = 17
	LibRmVersionMismatch    Status = 18
	InUse                   Status = 19
	Memory                  Status = 20
	NoData                  Status = 21
	VgpuEccNotSupported     Status = 22
	InsufficientResources   Status = 23
	FreqNotSupported        Status = 24
	ArgumentVersionMismatch Status = 25
	Deprecated              Status = 26
	NotReady                Status = 27
	DeviceNotFound          Status = 28
	Unknown                 Status = 999
)

// statusNames maps each known code to a stable, human-readable name.
var statusNames = map[Status]string{
	OK:                      "OK",
	Uninitialized:           "Uninitialized",
	InvalidArgument:         "Invalid argument",
	NotSupported:            "Not supported",
	NoPermission:            "No permission",
	AlreadyInitialized:      "Already initialized",
	NotFound:                "Not found",
	InsufficientSize:        "Insufficient size",
	InsufficientPower:       "Insufficient power",
	DriverNotLoaded:         "Driver not loaded",
	Timeout:                 "Timeout",
	IrqIssue:                "IRQ issue",
	LibraryNotFound:         "Library not found",
	FunctionNotFound:        "Function not found",
	CorruptedInforom:        "Corrupted inforom",
	DeviceLost:              "Device is lost",
	ResetRequired:           "Reset required",
	OperatingSystem:         "Operating system error",
	LibRmVersionMismatch:    "Library/RM version mismatch",
	InUse:                   "In use",
	Memory:                  "Out of memory",
	NoData:                  "No data",
	VgpuEccNotSupported:     "vGPU ECC not supported",
	InsufficientResources:   "Insufficient resources",
	FreqNotSupported:        "Frequency not supported",
	ArgumentVersionMismatch: "Argument version mismatch",
	Deprecated:              "Deprecated",
	NotReady:                "Not ready",
	DeviceNotFound:          "Device not found",
	Unknown:                 "Unknown error",
}

// String returns a human-readable name for the code. Unknown codes render as
// "Status(<n>)" so unexpected values remain diagnosable.
func (s Status) String() string {
	if name, ok := statusNames[s]; ok {
		return name
	}
	return "Status(" + strconv.FormatUint(uint64(s), 10) + ")"
}

// IsSuccess reports whether the code is OK.
func (s Status) IsSuccess() bool { return s == OK }

// Err returns nil iff the code is OK; otherwise it returns a *StatusError
// carrying the code. This is the bridge from the code-based raw layer to the
// error-based product layer.
func (s Status) Err() error {
	if s == OK {
		return nil
	}
	return &StatusError{Code: s}
}

// StatusError wraps a non-OK Status as an error. It is the only error type the
// raw layer produces; the product layer wraps it with operation/device context.
type StatusError struct {
	Code Status
}

// Error implements the error interface.
func (e *StatusError) Error() string { return e.Code.String() }

// Is reports whether target is a *StatusError with the same code, so errors.Is
// can match a sentinel StatusError by code.
func (e *StatusError) Is(target error) bool {
	t, ok := target.(*StatusError)
	return ok && t.Code == e.Code
}

// StatusOf extracts the Status from an error produced by the raw layer. It
// reports false for errors that do not carry a Status.
func StatusOf(err error) (Status, bool) {
	if err == nil {
		return OK, true
	}
	var se *StatusError
	if errors.As(err, &se) {
		return se.Code, true
	}
	return Unknown, false
}
