/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#cgo LDFLAGS: -ldl
#include <stdlib.h>
#include "binding.h"
*/
import "C"

import (
	"sync"
	"unsafe"
)

// DefaultLibraryPath is the soname resolved through the dynamic loader's search
// path (LD_LIBRARY_PATH, ldconfig cache, etc.).
const DefaultLibraryPath = "libhgml.so"

// loadMu serializes loading of the process-wide libhgml.so handle. The dlopen
// handle and resolved symbols are C process globals, so loading must be
// serialized across all callers, not per instance.
var loadMu sync.Mutex

// Load resolves libhgml.so via dlopen(RTLD_NOW|RTLD_LOCAL). The handle is
// process-wide and loaded once: the first successful path wins and later calls
// reuse it. It returns OK on success (including when already loaded) and
// LibraryNotFound if dlopen fails. RTLD_LOCAL avoids polluting the global
// symbol namespace. On a failed load every resolved symbol pointer is reset
// (MF-1) so no dangling pointer survives.
func Load(path string) Status {
	loadMu.Lock()
	defer loadMu.Unlock()
	if C.hgml_bind_loaded() != 0 {
		return OK
	}
	if path == "" {
		path = DefaultLibraryPath
	}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	if C.hgml_bind_load(cpath) == 0 {
		return LibraryNotFound
	}
	return OK
}

// Unload closes the process-wide library handle and resets every resolved
// symbol pointer (MF-1). It is a no-op when not loaded.
func Unload() {
	loadMu.Lock()
	defer loadMu.Unlock()
	C.hgml_bind_unload()
}

// Loaded reports whether libhgml.so is currently loaded.
func Loaded() bool {
	loadMu.Lock()
	defer loadMu.Unlock()
	return C.hgml_bind_loaded() != 0
}

// DlError returns the last dynamic-loader error string (dlerror).
func DlError() string {
	loadMu.Lock()
	defer loadMu.Unlock()
	return C.GoString(C.hgml_bind_dlerror())
}

// status converts a C hgmlReturn_t to a Status.
func status(r C.hgmlReturn_t) Status { return Status(uint32(r)) }

// Pointer-handle conversions. The uintptr carries the raw C pointer bits; the
// address-of reinterpretation keeps the conversion free of uintptr->Pointer
// misuse (the value is a stable C pointer, not a Go pointer).
func cDevice(h DeviceHandle) C.hgmlDevice_t { return *(*C.hgmlDevice_t)(unsafe.Pointer(&h)) }
func goDevice(h C.hgmlDevice_t) DeviceHandle {
	return DeviceHandle(uintptr(unsafe.Pointer(h)))
}
func cSlice(h SliceHandle) C.hgmlGpuInstance_t { return *(*C.hgmlGpuInstance_t)(unsafe.Pointer(&h)) }
func goSlice(h C.hgmlGpuInstance_t) SliceHandle {
	return SliceHandle(uintptr(unsafe.Pointer(h)))
}
func cComputeSlice(h ComputeSliceHandle) C.hgmlComputeInstance_t {
	return *(*C.hgmlComputeInstance_t)(unsafe.Pointer(&h))
}
func goComputeSlice(h C.hgmlComputeInstance_t) ComputeSliceHandle {
	return ComputeSliceHandle(uintptr(unsafe.Pointer(h)))
}
func cChassis(h ChassisHandle) C.hgmlUnit_t { return *(*C.hgmlUnit_t)(unsafe.Pointer(&h)) }
func goChassis(h C.hgmlUnit_t) ChassisHandle {
	return ChassisHandle(uintptr(unsafe.Pointer(h)))
}

// getString runs a (char*, len) string query into a heap buffer.
func getString(fn func(*C.char, C.uint) C.hgmlReturn_t, size int) (string, Status) {
	buf := make([]C.char, size)
	ret := status(fn(&buf[0], C.uint(size)))
	return C.GoString(&buf[0]), ret
}

// Buffer sizes guaranteed by the HGML ABI for string outputs.
const (
	versionBufferSize = 80
	uuidBufferSize    = 96
	nameBufferSize    = 96
	serialBufferSize  = 64
)

func cGpmSample(h GpmSampleHandle) C.hgmlGpmSample_t {
	return *(*C.hgmlGpmSample_t)(unsafe.Pointer(&h))
}
func goGpmSample(h C.hgmlGpmSample_t) GpmSampleHandle {
	return GpmSampleHandle(uintptr(unsafe.Pointer(h)))
}
func cEventSet(h EventSetHandle) C.hgmlEventSet_t { return *(*C.hgmlEventSet_t)(unsafe.Pointer(&h)) }
func goEventSet(h C.hgmlEventSet_t) EventSetHandle {
	return EventSetHandle(uintptr(unsafe.Pointer(h)))
}
