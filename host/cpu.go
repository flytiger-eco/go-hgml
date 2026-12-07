/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package host

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// ParseCPUList expands a Linux CPU list such as "0-3,8-11" into CPU IDs in
// ascending order. Single IDs ("5") and single-element ranges ("7-7") are
// allowed, and surrounding whitespace is ignored. Empty input yields nil.
// Malformed parts, negative IDs and reversed ranges return an error.
func ParseCPUList(list string) ([]int, error) {
	return parseRangeList(list)
}

// parseRangeList expands a kernel range list ("0-3,8-11") into IDs in ascending
// order. The format is shared by CPU lists (local_cpulist, cpu/possible) and
// NUMA node lists (node/online), so the error wording is deliberately neutral.
func parseRangeList(list string) ([]int, error) {
	list = strings.TrimSpace(list)
	if list == "" {
		return nil, nil
	}
	var ids []int
	for _, part := range strings.Split(list, ",") {
		part = strings.TrimSpace(part)
		start, end, ok := strings.Cut(part, "-")
		if !ok {
			start, end = part, part
		}
		lo, err := strconv.Atoi(strings.TrimSpace(start))
		if err != nil {
			return nil, fmt.Errorf("invalid range list part %q: %w", part, err)
		}
		hi, err := strconv.Atoi(strings.TrimSpace(end))
		if err != nil {
			return nil, fmt.Errorf("invalid range list part %q: %w", part, err)
		}
		if lo < 0 || hi < lo {
			return nil, fmt.Errorf("invalid range %q", part)
		}
		for id := lo; id <= hi; id++ {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// DecodeAffinityMask decodes a CPU affinity bitmask into CPU IDs in ascending
// order. Bit i of word w corresponds to CPU w*64+i, matching the word layout
// of hgml.Device.GetCPUAffinity. An empty mask yields nil.
func DecodeAffinityMask(mask []uint64) []int {
	var cpus []int
	for w, word := range mask {
		for word != 0 {
			bit := bits.TrailingZeros64(word)
			cpus = append(cpus, w*64+bit)
			word &= word - 1
		}
	}
	return cpus
}
