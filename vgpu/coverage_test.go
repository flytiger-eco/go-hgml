/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// instanceSymbols are the 25 hgmlVgpuInstance* symbols this package wraps.
var instanceSymbols = []string{
	"hgmlVgpuInstanceClearAccountingPids",
	"hgmlVgpuInstanceGetAccountingMode",
	"hgmlVgpuInstanceGetAccountingPids",
	"hgmlVgpuInstanceGetAccountingStats",
	"hgmlVgpuInstanceGetEccMode",
	"hgmlVgpuInstanceGetEncoderCapacity",
	"hgmlVgpuInstanceGetEncoderSessions",
	"hgmlVgpuInstanceGetEncoderStats",
	"hgmlVgpuInstanceGetFBCSessions",
	"hgmlVgpuInstanceGetFBCStats",
	"hgmlVgpuInstanceGetFbUsage",
	"hgmlVgpuInstanceGetFrameRateLimit",
	"hgmlVgpuInstanceGetGpuInstanceId",
	"hgmlVgpuInstanceGetGpuPciId",
	"hgmlVgpuInstanceGetLicenseInfo",
	"hgmlVgpuInstanceGetLicenseInfo_v2",
	"hgmlVgpuInstanceGetLicenseStatus",
	"hgmlVgpuInstanceGetMdevUUID",
	"hgmlVgpuInstanceGetMetadata",
	"hgmlVgpuInstanceGetPciInfo",
	"hgmlVgpuInstanceGetType",
	"hgmlVgpuInstanceGetUUID",
	"hgmlVgpuInstanceGetVmDriverVersion",
	"hgmlVgpuInstanceGetVmID",
	"hgmlVgpuInstanceSetEncoderCapacity",
}

// typeSymbols are the 14 hgmlVgpuType* symbols this package wraps.
var typeSymbols = []string{
	"hgmlVgpuTypeGetCapabilities",
	"hgmlVgpuTypeGetClass",
	"hgmlVgpuTypeGetDeviceID",
	"hgmlVgpuTypeGetFrameRateLimit",
	"hgmlVgpuTypeGetFramebufferSize",
	"hgmlVgpuTypeGetGpuInstanceProfileId",
	"hgmlVgpuTypeGetLicense",
	"hgmlVgpuTypeGetMaxInstances",
	"hgmlVgpuTypeGetMaxInstancesPerVm",
	"hgmlVgpuTypeGetName",
	"hgmlVgpuTypeGetNumDisplayHeads",
	"hgmlVgpuTypeGetRemainingCapacity",
	"hgmlVgpuTypeGetResolution",
	"hgmlVgpuTypeGetVgpuProfileId",
}

// TestSymbolCoverage guards the design coverage: all 39 domain symbols
// (25 instance + 14 type) are cited in the package godoc, so no symbol is
// silently dropped from the wrap.
func TestSymbolCoverage(t *testing.T) {
	if len(instanceSymbols) != 25 || len(typeSymbols) != 14 {
		t.Fatalf("coverage lists: instance=%d type=%d, want 25+14", len(instanceSymbols), len(typeSymbols))
	}
	src := packageSource(t)
	for _, sym := range append(append([]string{}, instanceSymbols...), typeSymbols...) {
		if !strings.Contains(src, sym) {
			t.Errorf("symbol %s not wrapped (no godoc citation)", sym)
		}
	}
}

// packageSource concatenates the non-test Go sources of this package.
func packageSource(t *testing.T) string {
	t.Helper()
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
	return sb.String()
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
