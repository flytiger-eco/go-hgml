/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package query provides the shared size/fill/retry/clamp logic for HGML
// "(count, array)" enumeration queries. It is independent of cgo and of any
// particular result-code type so both the code-based abi layer and the
// error-based product layer can reuse it.
package query

// Count implements the size/fill/retry/clamp logic of an HGML "(count, array)"
// query over abstract result codes. size returns the required element count;
// fill writes into a caller-allocated buffer and returns the number of elements
// the library reports. success and insufficientSize are the code values that
// mean "OK" and "buffer too small" for the caller's code type.
//
// HGML signals a grown population by returning insufficientSize with a larger
// count. Because the population (e.g. running processes) can change between the
// size query and the fill, Count retries once with the larger buffer and then
// clamps the returned length to the buffer capacity, so a concurrent growth can
// never produce an out-of-range slice. A partial fill (insufficientSize with a
// written count <= capacity) is returned as-is for the caller to treat as
// success-with-clamp.
func Count[T any, S comparable](size func() (int, S), fill func(buf []T) (int, S), success, insufficientSize S) ([]T, S) {
	n, ret := size()
	if ret != success && ret != insufficientSize {
		return nil, ret
	}
	if n == 0 {
		return nil, ret
	}
	buf := make([]T, n)
	written, ret := fill(buf)
	if ret == insufficientSize && written > len(buf) {
		buf = make([]T, written)
		written, ret = fill(buf)
	}
	if written > len(buf) {
		written = len(buf)
	}
	return buf[:written], ret
}

// Fill runs the fill step of an HGML "(count, array)" query against a raw
// library function that uses an in/out count word. HGML requires the INPUT
// count to equal the buffer capacity; a zero input count makes the library
// report insufficientSize without writing anything, even when the buffer is
// large enough. Fill owns the count word and seeds it with capacity so callers
// cannot forget this, invokes raw, and returns the count the library reports
// (the OUTPUT count) together with its result code.
//
// It is the pure-Go counterpart of the cgo fill adapter: the adapter converts
// the word to/from the C unsigned type, while the capacity-seeding invariant
// lives here and is exercised by hardware-free tests.
func Fill[S any](capacity int, raw func(inout *uint) S) (int, S) {
	c := uint(capacity)
	ret := raw(&c)
	return int(c), ret
}
