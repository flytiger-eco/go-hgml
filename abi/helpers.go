/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

import "github.com/flytiger-eco/go-hgml/internal/query"

// queryArray adapts a cgo "(count, array)" query pair to the bounds-safe
// query.Count logic. sizeFn queries the count with a nil array; fillFn fills a
// caller-allocated array and expects the in/out count word to hold the buffer
// capacity on input. The capacity-seeding invariant lives in query.Fill (pure
// Go, hardware-free tested); this adapter only converts the word to/from the C
// unsigned type. See query.Count for the retry/clamp guarantees.
func queryArray[T any](sizeFn func(*C.uint) C.hgmlReturn_t, fillFn func(*T, *C.uint) C.hgmlReturn_t) ([]T, Status) {
	return query.Count(
		func() (int, Status) {
			var c C.uint
			ret := status(sizeFn(&c))
			return int(c), ret
		},
		func(buf []T) (int, Status) {
			return query.Fill(len(buf), func(inout *uint) Status {
				c := C.uint(*inout)
				ret := status(fillFn(&buf[0], &c))
				*inout = uint(c)
				return ret
			})
		},
		OK, InsufficientSize,
	)
}

// devicesFromHandles wraps raw device handles into Device values.
func devicesFromHandles(handles []C.hgmlDevice_t) []Device {
	out := make([]Device, 0, len(handles))
	for _, h := range handles {
		out = append(out, &device{handle: goDevice(h)})
	}
	return out
}

// uintSlice converts a C.uint slice to a Go uint slice.
func uintSlice(in []C.uint) []uint {
	out := make([]uint, len(in))
	for i, v := range in {
		out[i] = uint(v)
	}
	return out
}

// ulongSlice converts a C.ulong slice to a Go uint64 slice.
func ulongSlice(in []C.ulong) []uint64 {
	out := make([]uint64, len(in))
	for i, v := range in {
		out[i] = uint64(v)
	}
	return out
}
