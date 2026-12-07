/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package host reads Linux sysfs attributes of PCI devices that HGML does not
// expose directly — the NUMA node and the local CPU list — decodes CPU affinity
// bitmasks, and reports the host CPU and NUMA node counts used to size affinity
// buffers. HGML has no NUMA-node query, so consumers combine hgml.PciInfo.BusID
// with the helpers here to place a PPU device in the host topology.
//
// Readers are methods on an immutable FS value whose root defaults to "/sys"
// and may be overridden with New(WithRoot(dir)), for example to point at a
// temporary fake sysfs tree in tests. Because the root is carried by the FS
// value rather than a mutable package global, independent FS values may be used
// concurrently and tests that exercise them may run in parallel. The
// package-level functions NumaNode, CPUList, CPUCount and NUMACount are
// convenience wrappers that read from the default root "/sys".
//
// PCI bus IDs are accepted both in the HGML 8-hex-digit domain form
// ("00000001:03:00.0") and in the 4-digit sysfs form ("0001:03:00.0"); they are
// lowercased and normalized to the sysfs form before use.
package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// DefaultRoot is the sysfs mount point used when an FS is created without
// WithRoot, and by the zero value of FS.
const DefaultRoot = "/sys"

// FS reads Linux sysfs attributes rooted at a configurable mount point. The
// zero value reads from DefaultRoot ("/sys"). An FS is immutable after
// construction and safe for concurrent use by multiple goroutines.
type FS struct {
	root string
}

// Option configures an FS at construction time.
type Option func(*FS)

// WithRoot sets the sysfs mount point that an FS reads from. An empty root
// selects DefaultRoot ("/sys").
func WithRoot(root string) Option {
	return func(f *FS) { f.root = root }
}

// New constructs an FS, applying opts in order. Without WithRoot the returned
// FS reads from DefaultRoot ("/sys").
func New(opts ...Option) FS {
	f := FS{root: DefaultRoot}
	for _, opt := range opts {
		opt(&f)
	}
	return f
}

// sysRoot returns the effective mount point, defaulting an empty root to
// DefaultRoot so that the zero value of FS is usable.
func (f FS) sysRoot() string {
	if f.root == "" {
		return DefaultRoot
	}
	return f.root
}

// busIDPattern matches a PCI bus ID with a 4- or 8-hex-digit domain,
// 2-digit bus and device, and a single-digit function.
var busIDPattern = regexp.MustCompile(`^([0-9a-f]{4}|[0-9a-f]{8}):([0-9a-f]{2}):([0-9a-f]{2})\.([0-9a-f])$`)

// NumaNode returns the NUMA node of the PCI device identified by pciBusID,
// read from <root>/bus/pci/devices/<bus>/numa_node. A kernel-reported value of
// -1 (no NUMA affinity) is returned as -1 with a nil error. Read and parse
// failures return -1 and an error; callers that treat NUMA placement as
// optional should fall back to -1 on any error.
func (f FS) NumaNode(pciBusID string) (int, error) {
	path, err := f.attributePath(pciBusID, "numa_node")
	if err != nil {
		return -1, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return -1, fmt.Errorf("host: read %s: %w", path, err)
	}
	node, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return -1, fmt.Errorf("host: parse %s: %w", path, err)
	}
	return node, nil
}

// CPUList returns the CPUs local to the PCI device identified by pciBusID,
// read from <root>/bus/pci/devices/<bus>/local_cpulist and expanded from the
// kernel range format (for example "0-3,8-11"). The attribute is optional: a
// missing file yields nil, nil. Other read failures and malformed content
// return an error.
func (f FS) CPUList(pciBusID string) ([]int, error) {
	path, err := f.attributePath(pciBusID, "local_cpulist")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("host: read %s: %w", path, err)
	}
	cpus, err := ParseCPUList(string(data))
	if err != nil {
		return nil, fmt.Errorf("host: %s: %w", path, err)
	}
	return cpus, nil
}

// NumaNode reads the NUMA node of a PCI device from the default root "/sys".
// It is a convenience wrapper for New().NumaNode; see FS.NumaNode.
func NumaNode(pciBusID string) (int, error) { return FS{}.NumaNode(pciBusID) }

// CPUList reads the local CPU list of a PCI device from the default root
// "/sys". It is a convenience wrapper for New().CPUList; see FS.CPUList.
func CPUList(pciBusID string) ([]int, error) { return FS{}.CPUList(pciBusID) }

// attributePath builds the sysfs path of a PCI device attribute after
// normalizing the bus ID.
func (f FS) attributePath(pciBusID, attribute string) (string, error) {
	bus, err := normalizeBusID(pciBusID)
	if err != nil {
		return "", err
	}
	return filepath.Join(f.sysRoot(), "bus", "pci", "devices", bus, attribute), nil
}

// normalizeBusID converts a PCI bus ID to the lowercase sysfs form
// "dddd:bb:dd.f" with a 4-digit domain. Both the HGML 8-digit domain form
// ("00000001:03:00.0") and the 4-digit form ("0001:03:00.0") are accepted;
// an 8-digit domain must fit in 16 bits (its upper half must be zero).
func normalizeBusID(busID string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(busID))
	m := busIDPattern.FindStringSubmatch(s)
	if m == nil {
		return "", fmt.Errorf("host: invalid PCI bus ID %q", busID)
	}
	domain := m[1]
	if len(domain) == 8 {
		if domain[:4] != "0000" {
			return "", fmt.Errorf("host: PCI domain in %q exceeds 16 bits", busID)
		}
		domain = domain[4:]
	}
	return domain + ":" + m[2] + ":" + m[3] + "." + m[4], nil
}
