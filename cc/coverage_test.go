/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package cc

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestSymbolCoverage guards the design coverage: all 9 ConfCompute symbols
// are cited in the package godoc, so no symbol is silently dropped.
func TestSymbolCoverage(t *testing.T) {
	symbols := []string{
		"hgmlDeviceGetConfComputeGpuAttestationReport",
		"hgmlDeviceGetConfComputeGpuCertificate",
		"hgmlDeviceGetConfComputeMemSizeInfo",
		"hgmlDeviceGetConfComputeProtectedMemoryUsage",
		"hgmlDeviceSetConfComputeUnprotectedMemSize",
		"hgmlSystemGetConfComputeCapabilities",
		"hgmlSystemGetConfComputeGpusReadyState",
		"hgmlSystemGetConfComputeState",
		"hgmlSystemSetConfComputeGpusReadyState",
	}
	if len(symbols) != 9 {
		t.Fatalf("coverage list has %d symbols, want 9", len(symbols))
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		sb.Write(b)
	}
	src := sb.String()
	for _, sym := range symbols {
		if !strings.Contains(src, sym) {
			t.Errorf("symbol %s not wrapped (no godoc citation)", sym)
		}
	}
}

// TestRealBackendWired guards that every backend field is wired to a raw
// function; a nil field would panic at run time on a PPU node.
func TestRealBackendWired(t *testing.T) {
	v := reflect.ValueOf(realBackend)
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.Kind() != reflect.Func || f.IsNil() {
			t.Errorf("realBackend.%s not wired", v.Type().Field(i).Name)
		}
	}
}
