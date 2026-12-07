/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package host

import (
	"fmt"
	"os"
	"path/filepath"
)

// HostCPUCount returns the number of possible host CPUs, read from
// <root>/devices/system/cpu/possible and expanded from the kernel range format
// (for example "0-15" yields 16). The product uses this count to size CPU
// affinity buffers: a mask needs (HostCPUCount()+63)/64 uint64 words. Read and
// parse failures return 0 and an error.
func (f FS) HostCPUCount() (int, error) {
	return f.countRangeList(filepath.Join(f.sysRoot(), "devices", "system", "cpu", "possible"))
}

// HostNUMACount returns the number of online host NUMA nodes, read from
// <root>/devices/system/node/online and expanded from the kernel range format
// (for example "0-1" yields 2). Read and parse failures return 0 and an error;
// callers that treat NUMA topology as optional may fall back to a single node.
func (f FS) HostNUMACount() (int, error) {
	return f.countRangeList(filepath.Join(f.sysRoot(), "devices", "system", "node", "online"))
}

// countRangeList reads a kernel range-list attribute and returns the number of
// IDs it expands to.
func (f FS) countRangeList(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("host: read %s: %w", path, err)
	}
	ids, err := parseRangeList(string(data))
	if err != nil {
		return 0, fmt.Errorf("host: parse %s: %w", path, err)
	}
	return len(ids), nil
}

// CPUCount reads the number of possible host CPUs from the default root
// "/sys". It is a convenience wrapper for New().HostCPUCount; see
// FS.HostCPUCount.
func CPUCount() (int, error) { return FS{}.HostCPUCount() }

// NUMACount reads the number of online host NUMA nodes from the default
// root "/sys". It is a convenience wrapper for New().HostNUMACount; see
// FS.HostNUMACount.
func NUMACount() (int, error) { return FS{}.HostNUMACount() }
