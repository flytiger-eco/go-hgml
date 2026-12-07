/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// writeFile creates <root>/<rel> with the given content, making parent
// directories as needed. It is the hardware-free fake sysfs tree builder.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(p), err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
}

// writeAttr creates <root>/bus/pci/devices/<dev>/<attr> with the given content.
func writeAttr(t *testing.T, root, dev, attr, content string) {
	t.Helper()
	writeFile(t, root, filepath.Join("bus", "pci", "devices", dev, attr), content)
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFSRootOption(t *testing.T) {
	tests := []struct {
		name string
		fs   FS
		want string
	}{
		{name: "zero value defaults to /sys", fs: FS{}, want: DefaultRoot},
		{name: "New defaults to /sys", fs: New(), want: DefaultRoot},
		{name: "WithRoot overrides", fs: New(WithRoot("/tmp/fake-sys")), want: "/tmp/fake-sys"},
		{name: "empty WithRoot selects default", fs: New(WithRoot("")), want: DefaultRoot},
		{name: "last option wins", fs: New(WithRoot("/a"), WithRoot("/b")), want: "/b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fs.sysRoot(); got != tt.want {
				t.Errorf("sysRoot() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultRootValue(t *testing.T) {
	if DefaultRoot != "/sys" {
		t.Errorf("DefaultRoot = %q, want \"/sys\"", DefaultRoot)
	}
}

func TestNumaNode(t *testing.T) {
	tests := []struct {
		name    string
		busID   string
		dev     string // sysfs device directory to create; empty means none
		content string
		want    int
		wantErr bool
	}{
		{
			name:    "8-digit domain",
			busID:   "00000001:03:00.0",
			dev:     "0001:03:00.0",
			content: "1\n",
			want:    1,
		},
		{
			name:    "4-digit domain",
			busID:   "0001:03:00.0",
			dev:     "0001:03:00.0",
			content: "0\n",
			want:    0,
		},
		{
			name:    "uppercase 8-digit domain",
			busID:   "00000001:03:00.0",
			dev:     "0001:03:00.0",
			content: "2",
			want:    2,
		},
		{
			name:    "uppercase legacy form",
			busID:   "0001:03:00.0",
			dev:     "0001:03:00.0",
			content: "3\n",
			want:    3,
		},
		{
			name:    "unknown node reported as -1",
			busID:   "00000000:00:00.0",
			dev:     "0000:00:00.0",
			content: "-1\n",
			want:    -1,
		},
		{
			name:    "missing device file",
			busID:   "0000:05:00.0",
			want:    -1,
			wantErr: true,
		},
		{
			name:    "invalid bus ID",
			busID:   "not-a-bus-id",
			want:    -1,
			wantErr: true,
		},
		{
			name:    "domain wider than 16 bits",
			busID:   "00010001:03:00.0",
			want:    -1,
			wantErr: true,
		},
		{
			name:    "unparseable content",
			busID:   "0000:03:00.0",
			dev:     "0000:03:00.0",
			content: "abc\n",
			want:    -1,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			f := New(WithRoot(root))
			if tt.dev != "" {
				writeAttr(t, root, tt.dev, "numa_node", tt.content)
			}
			got, err := f.NumaNode(tt.busID)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NumaNode(%q) = %d, want error", tt.busID, got)
				}
				if got != -1 {
					t.Errorf("NumaNode(%q) = %d on error, want -1", tt.busID, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NumaNode(%q): %v", tt.busID, err)
			}
			if got != tt.want {
				t.Errorf("NumaNode(%q) = %d, want %d", tt.busID, got, tt.want)
			}
		})
	}
}

func TestNumaNodeMissingFileWrapsNotExist(t *testing.T) {
	f := New(WithRoot(t.TempDir()))
	_, err := f.NumaNode("0000:03:00.0")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want wrapped fs.ErrNotExist", err)
	}
}

func TestCPUList(t *testing.T) {
	tests := []struct {
		name    string
		busID   string
		dev     string // sysfs device directory to create; empty means none
		content string
		want    []int
		wantErr bool
	}{
		{
			name:    "ranges",
			busID:   "00000001:03:00.0",
			dev:     "0001:03:00.0",
			content: "0-3,8-11\n",
			want:    []int{0, 1, 2, 3, 8, 9, 10, 11},
		},
		{
			name:    "single cpu",
			busID:   "0001:03:00.0",
			dev:     "0001:03:00.0",
			content: "5\n",
			want:    []int{5},
		},
		{
			name:    "empty content",
			busID:   "0001:03:00.0",
			dev:     "0001:03:00.0",
			content: "\n",
			want:    nil,
		},
		{
			name:  "missing file is graceful",
			busID: "0001:03:00.0",
			want:  nil,
		},
		{
			name:    "reversed range",
			busID:   "0001:03:00.0",
			dev:     "0001:03:00.0",
			content: "3-1\n",
			wantErr: true,
		},
		{
			name:    "non-numeric range",
			busID:   "0001:03:00.0",
			dev:     "0001:03:00.0",
			content: "a-b\n",
			wantErr: true,
		},
		{
			name:    "invalid bus ID",
			busID:   "zzzz",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			f := New(WithRoot(root))
			if tt.dev != "" {
				writeAttr(t, root, tt.dev, "local_cpulist", tt.content)
			}
			got, err := f.CPUList(tt.busID)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("CPUList(%q) = %v, want error", tt.busID, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("CPUList(%q): %v", tt.busID, err)
			}
			if !equalInts(got, tt.want) {
				t.Errorf("CPUList(%q) = %v, want %v", tt.busID, got, tt.want)
			}
		})
	}
}

// TestFSParallelIndependentRoots exercises many independent FS values, each
// with its own temporary root, concurrently. It guards the N4 requirement that
// the package carry no mutable global root: run with -race to detect sharing.
func TestFSParallelIndependentRoots(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("worker-%d", i), func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			f := New(WithRoot(root))
			const dev = "0001:03:00.0"
			writeAttr(t, root, dev, "numa_node", fmt.Sprintf("%d\n", i))
			writeAttr(t, root, dev, "local_cpulist", fmt.Sprintf("0-%d\n", i))
			writeFile(t, root, "devices/system/cpu/possible", fmt.Sprintf("0-%d\n", i))
			writeFile(t, root, "devices/system/node/online", fmt.Sprintf("0-%d\n", i))

			node, err := f.NumaNode("00000001:03:00.0")
			if err != nil || node != i {
				t.Fatalf("NumaNode = %d, %v; want %d, nil", node, err, i)
			}
			cpus, err := f.CPUList("00000001:03:00.0")
			if err != nil {
				t.Fatalf("CPUList: %v", err)
			}
			want := make([]int, i+1)
			for j := range want {
				want[j] = j
			}
			if !equalInts(cpus, want) {
				t.Errorf("CPUList = %v, want %v", cpus, want)
			}
			if n, err := f.HostCPUCount(); err != nil || n != i+1 {
				t.Errorf("HostCPUCount = %d, %v; want %d, nil", n, err, i+1)
			}
			if n, err := f.HostNUMACount(); err != nil || n != i+1 {
				t.Errorf("HostNUMACount = %d, %v; want %d, nil", n, err, i+1)
			}
		})
	}
}

// TestPackageLevelWrappersInvalidBusID checks that the default-root convenience
// functions are wired to the same validation as the FS methods. An invalid bus
// ID fails before any filesystem access, so the assertion is platform-independent.
func TestPackageLevelWrappersInvalidBusID(t *testing.T) {
	if _, err := NumaNode("not-a-bus-id"); err == nil {
		t.Error("NumaNode(invalid) = nil error, want error")
	}
	if _, err := CPUList("not-a-bus-id"); err == nil {
		t.Error("CPUList(invalid) = nil error, want error")
	}
}

func TestNormalizeBusID(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "00000001:03:00.0", want: "0001:03:00.0"},
		{in: "0001:03:00.0", want: "0001:03:00.0"},
		{in: "0000ABCD:03:00.0", want: "abcd:03:00.0"},
		{in: "  00000001:03:00.0  ", want: "0001:03:00.0"},
		{in: "0000:00:00.0", want: "0000:00:00.0"},
		{in: "00010001:03:00.0", wantErr: true}, // domain exceeds 16 bits
		{in: "0001:3:00.0", wantErr: true},      // bus must be 2 digits
		{in: "0001:03:00.10", wantErr: true},    // function must be 1 digit
		{in: "0001:03:00", wantErr: true},       // missing function
		{in: "gggg:03:00.0", wantErr: true},     // non-hex domain
		{in: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := normalizeBusID(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeBusID(%q) = %q, want error", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeBusID(%q): %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("normalizeBusID(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestCPUListReadErrorNonNotExist covers the read-failure branch that is not a
// missing file: local_cpulist exists but is a directory, so reading it fails
// with an error other than fs.ErrNotExist and must be surfaced (not swallowed).
func TestCPUListReadErrorNonNotExist(t *testing.T) {
	root := t.TempDir()
	const dev = "0001:03:00.0"
	dir := filepath.Join(root, "bus", "pci", "devices", dev, "local_cpulist")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	got, err := New(WithRoot(root)).CPUList("00000001:03:00.0")
	if err == nil {
		t.Fatalf("CPUList with directory attribute = %v, want error", got)
	}
	if errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want a non-NotExist read error", err)
	}
}
