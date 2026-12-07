/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include <stdlib.h>
#include "binding.h"
*/
import "C"

import "unsafe"

// library is the concrete implementation of Interface. The dlopen handle is a
// process-wide C global; loading is serialized by the package-level loadMu so
// concurrent New/Init callers across instances are safe.
type library struct {
	path string
}

// Option configures a library instance created by New.
type Option func(*library)

// WithLibraryPath overrides the path passed to dlopen. It accepts a soname
// (resolved via the loader search path) or an absolute file path. Because the
// library is loaded once per process, the path used by the first successful
// Load wins; this option has no effect once the library is already loaded.
func WithLibraryPath(path string) Option {
	return func(l *library) {
		if path != "" {
			l.path = path
		}
	}
}

// New creates a library instance. It does not load libhgml.so or initialize the
// driver; call Init for that. New is cheap and safe to call without hardware.
func New(opts ...Option) Interface {
	l := &library{path: DefaultLibraryPath}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Init loads libhgml.so and initializes the HGML driver (hgmlInit_v2).
func (l *library) Init() Status {
	if ret := Load(l.path); ret != OK {
		return ret
	}
	return status(C.w_hgmlInit_v2())
}

// InitWithFlags initializes HGML with the given flags (hgmlInitWithFlags).
func (l *library) InitWithFlags(flags uint32) Status {
	if ret := Load(l.path); ret != OK {
		return ret
	}
	return status(C.w_hgmlInitWithFlags(C.uint(flags)))
}

// Shutdown releases the HGML driver (hgmlShutdown). The shared object remains
// loaded; use Unload to close it.
func (l *library) Shutdown() Status {
	return status(C.w_hgmlShutdown())
}

// ErrorString returns the library's own description of a status code
// (hgmlErrorString). Before the library is loaded it falls back to Status.String.
func (l *library) ErrorString(s Status) string {
	if !Loaded() {
		return s.String()
	}
	return C.GoString(C.w_hgmlErrorString(C.hgmlReturn_t(s)))
}

// SystemGetDriverVersion returns the loaded PPU driver version string.
func (l *library) SystemGetDriverVersion() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlSystemGetDriverVersion(buf, n)
	}, versionBufferSize)
}

// SystemGetHGMLVersion returns the HGML library version string.
func (l *library) SystemGetHGMLVersion() (string, Status) {
	return getString(func(buf *C.char, n C.uint) C.hgmlReturn_t {
		return C.w_hgmlSystemGetHGMLVersion(buf, n)
	}, versionBufferSize)
}

// SystemGetHggcDriverVersion returns the HGGC driver version as a packed
// integer (major*1000 + minor).
func (l *library) SystemGetHggcDriverVersion() (int, Status) {
	var v C.int
	ret := status(C.w_hgmlSystemGetHggcDriverVersion(&v))
	return int(v), ret
}

// DeviceGetCount returns the number of PPU devices visible to HGML
// (hgmlDeviceGetCount_v2).
func (l *library) DeviceGetCount() (int, Status) {
	var count C.uint
	ret := status(C.w_hgmlDeviceGetCount_v2(&count))
	return int(count), ret
}

// DeviceGetHandleByIndex returns a handle for the device at index
// (hgmlDeviceGetHandleByIndex_v2). It returns a nil Device on any non-OK status.
func (l *library) DeviceGetHandleByIndex(index int) (Device, Status) {
	var h C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetHandleByIndex_v2(C.uint(index), &h))
	if ret != OK {
		return nil, ret
	}
	return &device{handle: goDevice(h)}, ret
}

// DeviceGetHandleByUUID returns a handle for the device with the given UUID
// (hgmlDeviceGetHandleByUUID). Nil Device on any non-OK status.
func (l *library) DeviceGetHandleByUUID(uuid string) (Device, Status) {
	cstr := C.CString(uuid)
	defer C.free(unsafe.Pointer(cstr))
	var h C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetHandleByUUID(cstr, &h))
	if ret != OK {
		return nil, ret
	}
	return &device{handle: goDevice(h)}, ret
}

// DeviceGetHandleBySerial returns a handle for the device with the given serial
// (hgmlDeviceGetHandleBySerial). Nil Device on any non-OK status.
func (l *library) DeviceGetHandleBySerial(serial string) (Device, Status) {
	cstr := C.CString(serial)
	defer C.free(unsafe.Pointer(cstr))
	var h C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetHandleBySerial(cstr, &h))
	if ret != OK {
		return nil, ret
	}
	return &device{handle: goDevice(h)}, ret
}

// DeviceGetHandleByPciBusID returns a handle for the device at the PCI bus ID
// (hgmlDeviceGetHandleByPciBusId_v2). Nil Device on any non-OK status.
func (l *library) DeviceGetHandleByPciBusID(busID string) (Device, Status) {
	cstr := C.CString(busID)
	defer C.free(unsafe.Pointer(cstr))
	var h C.hgmlDevice_t
	ret := status(C.w_hgmlDeviceGetHandleByPciBusId_v2(cstr, &h))
	if ret != OK {
		return nil, ret
	}
	return &device{handle: goDevice(h)}, ret
}
