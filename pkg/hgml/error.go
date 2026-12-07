/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"

	"github.com/flytiger-eco/go-hgml/abi"
)

// Status is the result code of an HGML call (C hgmlReturn_t). It is a plain
// code, not an error: OK (zero) means success. The product layer converts
// non-OK codes into *Error values; Status is re-exported so callers can inspect
// codes with StatusOf and compare against the constants below.
type Status = abi.Status

// Status codes (hgmlReturn_t). The names drop the C HGML_ERROR_ prefix.
const (
	// OK means the call succeeded (HGML_SUCCESS).
	OK = abi.OK
	// Uninitialized means the library was not initialized (HGML_ERROR_UNINITIALIZED).
	Uninitialized = abi.Uninitialized
	// InvalidArgument means a supplied argument is invalid (HGML_ERROR_INVALID_ARGUMENT).
	InvalidArgument = abi.InvalidArgument
	// NotSupported means the operation is not supported (HGML_ERROR_NOT_SUPPORTED).
	NotSupported = abi.NotSupported
	// NoPermission means the caller lacks permission (HGML_ERROR_NO_PERMISSION).
	NoPermission = abi.NoPermission
	// AlreadyInitialized means the library is already initialized (HGML_ERROR_ALREADY_INITIALIZED).
	AlreadyInitialized = abi.AlreadyInitialized
	// NotFound means the requested item was not found (HGML_ERROR_NOT_FOUND).
	NotFound = abi.NotFound
	// InsufficientSize means a supplied buffer is too small (HGML_ERROR_INSUFFICIENT_SIZE).
	InsufficientSize = abi.InsufficientSize
	// InsufficientPower means the power supply is insufficient (HGML_ERROR_INSUFFICIENT_POWER).
	InsufficientPower = abi.InsufficientPower
	// DriverNotLoaded means the driver is not loaded (HGML_ERROR_DRIVER_NOT_LOADED).
	DriverNotLoaded = abi.DriverNotLoaded
	// Timeout means the call timed out (HGML_ERROR_TIMEOUT).
	Timeout = abi.Timeout
	// IrqIssue means an IRQ problem occurred (HGML_ERROR_IRQ_ISSUE).
	IrqIssue = abi.IrqIssue
	// LibraryNotFound means libhgml.so could not be loaded (HGML_ERROR_LIBRARY_NOT_FOUND).
	LibraryNotFound = abi.LibraryNotFound
	// FunctionNotFound means a symbol is absent from the library (HGML_ERROR_FUNCTION_NOT_FOUND).
	FunctionNotFound = abi.FunctionNotFound
	// CorruptedInforom means the inforom is corrupted (HGML_ERROR_CORRUPTED_INFOROM).
	CorruptedInforom = abi.CorruptedInforom
	// DeviceLost means the device has been lost (HGML_ERROR_GPU_IS_LOST).
	DeviceLost = abi.DeviceLost
	// ResetRequired means a reset is required (HGML_ERROR_RESET_REQUIRED).
	ResetRequired = abi.ResetRequired
	// OperatingSystem means an operating-system error occurred (HGML_ERROR_OPERATING_SYSTEM).
	OperatingSystem = abi.OperatingSystem
	// LibRmVersionMismatch means a library/RM version mismatch (HGML_ERROR_LIB_RM_VERSION_MISMATCH).
	LibRmVersionMismatch = abi.LibRmVersionMismatch
	// InUse means the item is in use (HGML_ERROR_IN_USE).
	InUse = abi.InUse
	// OutOfMemory means an out-of-memory condition (HGML_ERROR_MEMORY). It is
	// named OutOfMemory because Memory is the memory-domain consumer interface.
	OutOfMemory = abi.Memory
	// NoData means no data is available (HGML_ERROR_NO_DATA).
	NoData = abi.NoData
	// VgpuEccNotSupported means vGPU ECC is not supported (HGML_ERROR_VGPU_ECC_NOT_SUPPORTED).
	VgpuEccNotSupported = abi.VgpuEccNotSupported
	// InsufficientResources means resources are insufficient (HGML_ERROR_INSUFFICIENT_RESOURCES).
	InsufficientResources = abi.InsufficientResources
	// FreqNotSupported means the frequency is not supported (HGML_ERROR_FREQ_NOT_SUPPORTED).
	FreqNotSupported = abi.FreqNotSupported
	// ArgumentVersionMismatch means an argument version mismatch (HGML_ERROR_ARGUMENT_VERSION_MISMATCH).
	ArgumentVersionMismatch = abi.ArgumentVersionMismatch
	// Deprecated means the call is deprecated (HGML_ERROR_DEPRECATED).
	Deprecated = abi.Deprecated
	// NotReady means the item is not ready (HGML_ERROR_NOT_READY).
	NotReady = abi.NotReady
	// DeviceNotFound means the device was not found (HGML_ERROR_DEVICE_NOT_FOUND).
	DeviceNotFound = abi.DeviceNotFound
	// Unknown means an unknown error occurred (HGML_ERROR_UNKNOWN).
	Unknown = abi.Unknown
)

// Error is the error type returned by every product-layer call. It carries the
// operation name, an optional device descriptor and the underlying Status code.
// Use errors.Is with the package sentinels (ErrNotSupported, ErrDeviceLost, ...)
// to classify failures, errors.As to recover the full *Error, and StatusOf to
// extract the raw code.
type Error struct {
	// Op is the product operation that failed, for example "Memory" or "Open".
	// It is empty on the package sentinel errors.
	Op string
	// Device identifies the device the operation targeted, for example
	// "index 0" or "UUID GPU-...". It is empty for library-wide operations.
	Device string
	// Code is the underlying HGML status code.
	Code Status
}

// Error returns a human-readable message combining the operation, the device
// descriptor (when present) and the status code name.
func (e *Error) Error() string {
	msg := e.Code.String()
	switch {
	case e.Op == "":
		return msg
	case e.Device != "":
		return "hgml: " + e.Op + " on " + e.Device + ": " + msg
	default:
		return "hgml: " + e.Op + ": " + msg
	}
}

// Is reports whether target carries the same Status code as e. This makes
// errors.Is match the package sentinels (which are code-only *Error values) and
// abi.StatusError values by code, regardless of operation or device context.
func (e *Error) Is(target error) bool {
	var t *Error
	if errors.As(target, &t) {
		return t.Code == e.Code
	}
	var se *abi.StatusError
	if errors.As(target, &se) {
		return se.Code == e.Code
	}
	return false
}

// Sentinel errors for the most common failure codes. They are code-only *Error
// values intended for use with errors.Is; they carry no operation or device.
var (
	// ErrNotInitialized matches Uninitialized: the library is not initialized,
	// or a handle/Library is used after the final Close.
	ErrNotInitialized = &Error{Code: Uninitialized}
	// ErrNotSupported matches NotSupported.
	ErrNotSupported = &Error{Code: NotSupported}
	// ErrPermission matches NoPermission.
	ErrPermission = &Error{Code: NoPermission}
	// ErrNotFound matches NotFound.
	ErrNotFound = &Error{Code: NotFound}
	// ErrTimeout matches Timeout.
	ErrTimeout = &Error{Code: Timeout}
	// ErrDeviceLost matches DeviceLost.
	ErrDeviceLost = &Error{Code: DeviceLost}
	// ErrDeviceNotFound matches DeviceNotFound.
	ErrDeviceNotFound = &Error{Code: DeviceNotFound}
	// ErrSymbolMissing matches FunctionNotFound: a symbol is absent from the
	// loaded library.
	ErrSymbolMissing = &Error{Code: FunctionNotFound}
	// ErrLibraryNotFound matches LibraryNotFound: libhgml.so could not be loaded.
	ErrLibraryNotFound = &Error{Code: LibraryNotFound}
	// ErrResetRequired matches ResetRequired.
	ErrResetRequired = &Error{Code: ResetRequired}
)

// wrap converts a raw Status into a product error, returning nil on OK. op is
// the operation name and device an optional device descriptor.
func wrap(op, device string, ret Status) error {
	if ret == OK {
		return nil
	}
	return &Error{Op: op, Device: device, Code: ret}
}

// StatusOf extracts the HGML Status carried by err. It returns (OK, true) for a
// nil error, the code and true for an *Error or abi.StatusError (including when
// wrapped), and (Unknown, false) for errors that carry no status.
func StatusOf(err error) (Status, bool) {
	if err == nil {
		return OK, true
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code, true
	}
	var se *abi.StatusError
	if errors.As(err, &se) {
		return se.Code, true
	}
	return Unknown, false
}
