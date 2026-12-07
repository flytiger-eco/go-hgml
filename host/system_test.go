/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package host

import (
	"errors"
	"io/fs"
	"testing"
)

func TestHostCPUCount(t *testing.T) {
	tests := []struct {
		name    string
		rel     string // attribute path to create; empty means none
		content string
		want    int
		wantErr bool
	}{
		{name: "range", rel: "devices/system/cpu/possible", content: "0-15\n", want: 16},
		{name: "single", rel: "devices/system/cpu/possible", content: "0\n", want: 1},
		{name: "holes count listed ids", rel: "devices/system/cpu/possible", content: "0-1,4-5\n", want: 4},
		{name: "large", rel: "devices/system/cpu/possible", content: "0-127\n", want: 128},
		{name: "empty yields zero", rel: "devices/system/cpu/possible", content: "\n", want: 0},
		{name: "missing file", want: 0, wantErr: true},
		{name: "malformed", rel: "devices/system/cpu/possible", content: "abc\n", want: 0, wantErr: true},
		{name: "reversed range", rel: "devices/system/cpu/possible", content: "3-1\n", want: 0, wantErr: true},
		{name: "wrong attribute is not read", rel: "devices/system/cpu/online", content: "0-15\n", want: 0, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if tt.rel != "" {
				writeFile(t, root, tt.rel, tt.content)
			}
			got, err := New(WithRoot(root)).HostCPUCount()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("HostCPUCount() = %d, want error", got)
				}
				if got != 0 {
					t.Errorf("HostCPUCount() = %d on error, want 0", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("HostCPUCount(): %v", err)
			}
			if got != tt.want {
				t.Errorf("HostCPUCount() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestHostNUMACount(t *testing.T) {
	tests := []struct {
		name    string
		rel     string
		content string
		want    int
		wantErr bool
	}{
		{name: "two nodes", rel: "devices/system/node/online", content: "0-1\n", want: 2},
		{name: "single node", rel: "devices/system/node/online", content: "0\n", want: 1},
		{name: "eight nodes", rel: "devices/system/node/online", content: "0-7\n", want: 8},
		{name: "missing file", want: 0, wantErr: true},
		{name: "malformed", rel: "devices/system/node/online", content: "x-y\n", want: 0, wantErr: true},
		{name: "wrong attribute is not read", rel: "devices/system/node/possible", content: "0-1\n", want: 0, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if tt.rel != "" {
				writeFile(t, root, tt.rel, tt.content)
			}
			got, err := New(WithRoot(root)).HostNUMACount()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("HostNUMACount() = %d, want error", got)
				}
				if got != 0 {
					t.Errorf("HostNUMACount() = %d on error, want 0", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("HostNUMACount(): %v", err)
			}
			if got != tt.want {
				t.Errorf("HostNUMACount() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestHostCountsMissingFileWrapNotExist(t *testing.T) {
	f := New(WithRoot(t.TempDir()))
	if _, err := f.HostCPUCount(); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("HostCPUCount err = %v, want wrapped fs.ErrNotExist", err)
	}
	if _, err := f.HostNUMACount(); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("HostNUMACount err = %v, want wrapped fs.ErrNotExist", err)
	}
}

// TestHostCountsUseDistinctPaths confirms the two helpers read different
// attributes: only cpu/possible is present, so the CPU count succeeds while the
// NUMA count fails.
func TestHostCountsUseDistinctPaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "devices/system/cpu/possible", "0-7\n")
	f := New(WithRoot(root))
	if n, err := f.HostCPUCount(); err != nil || n != 8 {
		t.Fatalf("HostCPUCount = %d, %v; want 8, nil", n, err)
	}
	if _, err := f.HostNUMACount(); err == nil {
		t.Error("HostNUMACount with no node/online = nil error, want error")
	}
}

// TestPackageLevelHostCountsContract exercises the default-root convenience
// wrappers. They read the real "/sys", so the outcome is platform-dependent
// (present on Linux, absent elsewhere); assert only the documented contract that
// a failed read reports 0, and a successful read reports a non-negative count.
func TestPackageLevelHostCountsContract(t *testing.T) {
	n, err := CPUCount()
	if err != nil && n != 0 {
		t.Errorf("CPUCount() = %d with error %v; want 0 on error", n, err)
	}
	if err == nil && n < 0 {
		t.Errorf("CPUCount() = %d, want >= 0", n)
	}
	m, err := NUMACount()
	if err != nil && m != 0 {
		t.Errorf("NUMACount() = %d with error %v; want 0 on error", m, err)
	}
	if err == nil && m < 0 {
		t.Errorf("NUMACount() = %d, want >= 0", m)
	}
}
