//go:build linux

/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// stubSource is a minimal fake libhgml.so. It exports the five core symbols the
// binding requires to load, the non-v2 hgmlDeviceGetHandleByIndex used by the raw
// DeviceGetHandleByIndex helper, and hgmlDeviceGetFieldValues, which preserves
// the caller-supplied scopeId, fills ullVal with scopeId+1, and reports field 138
// as NotSupported so per-sample status can be exercised. Including the clean-room
// hgml.h guarantees the struct layout matches the binding exactly.
const stubSource = `
#include "hgml.h"
hgmlReturn_t hgmlInit_v2(void) { return HGML_SUCCESS; }
hgmlReturn_t hgmlShutdown(void) { return HGML_SUCCESS; }
hgmlReturn_t hgmlDeviceGetCount_v2(unsigned int *c) { *c = 1; return HGML_SUCCESS; }
hgmlReturn_t hgmlDeviceGetHandleByIndex_v2(unsigned int i, hgmlDevice_t *d) {
	(void)i; *d = (hgmlDevice_t)1; return HGML_SUCCESS;
}
hgmlReturn_t hgmlDeviceGetHandleByIndex(unsigned int i, hgmlDevice_t *d) {
	(void)i; *d = (hgmlDevice_t)1; return HGML_SUCCESS;
}
const char *hgmlErrorString(hgmlReturn_t r) { (void)r; return "stub"; }
hgmlReturn_t hgmlDeviceGetFieldValues(hgmlDevice_t d, int n, hgmlFieldValue_t *v) {
	(void)d;
	if (n <= 0) return HGML_ERROR_INVALID_ARGUMENT;
	for (int i = 0; i < n; i++) {
		v[i].valueType = HGML_VALUE_TYPE_UNSIGNED_LONG_LONG;
		v[i].value.ullVal = (unsigned long long)v[i].scopeId + 1;
		v[i].hgmlReturn = (v[i].fieldId == 138) ? HGML_ERROR_NOT_SUPPORTED : HGML_SUCCESS;
	}
	return HGML_SUCCESS;
}
`

// loadStub compiles stubSource into a shared object and loads it process-wide.
// It skips when no C compiler is available and guarantees Unload on cleanup so
// the rest of the abi suite still runs with the library unloaded.
func loadStub(t *testing.T) {
	t.Helper()
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("no C compiler available for fake-library test")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "stub.c")
	so := filepath.Join(dir, "libhgmlstub.so")
	if err := os.WriteFile(src, []byte(stubSource), 0o600); err != nil {
		t.Fatal(err)
	}
	// The test runs in the abi package directory, so hgml.h is in ".".
	out, err := exec.Command(cc, "-shared", "-fPIC", "-o", so, src, "-I", ".").CombinedOutput()
	if err != nil {
		// A compiler is present, so a compilation failure is a real defect
		// (broken fixture or header/signature drift), not an environment skip:
		// failing here keeps the behavioral guards from silently disappearing.
		t.Fatalf("compile fake library: %v\n%s", err, out)
	}
	// Load is first-path-wins process-wide: if a library were already loaded the
	// stub would be silently ignored. Require a clean slate so the fake, not real
	// hardware, is exercised.
	if Loaded() {
		t.Fatal("library already loaded before fake-library test")
	}
	if ret := Load(so); ret != OK {
		t.Fatalf("Load stub: %v", ret)
	}
	t.Cleanup(Unload)
}

// TestFieldValuesForScopeFakeLib guards the uint32 scope width at the C boundary
// and the behavioral contract of the raw scoped query: the scope must survive
// the Go->C narrowing unchanged, including math.MaxUint32, and each sample must
// carry its own Return.
func TestFieldValuesForScopeFakeLib(t *testing.T) {
	loadStub(t)
	h, ret := DeviceGetHandleByIndex(0)
	if ret != OK {
		t.Fatalf("handle: %v", ret)
	}
	for _, scope := range []uint32{0, 7, 31, math.MaxUint32} {
		fvs, st := DeviceGetFieldValuesForScope(h, []int{508}, scope)
		if st != OK {
			t.Fatalf("scope %d: overall %v", scope, st)
		}
		if len(fvs) != 1 {
			t.Fatalf("scope %d: len %d", scope, len(fvs))
		}
		if fvs[0].ScopeID != scope {
			t.Errorf("scope %d round-tripped as %d (C-boundary truncation)", scope, fvs[0].ScopeID)
		}
		if want := uint64(scope) + 1; fvs[0].Value.UllVal != want {
			t.Errorf("scope %d: ullVal %d, want %d", scope, fvs[0].Value.UllVal, want)
		}
	}
}

func TestFieldValuesPerSampleReturnFakeLib(t *testing.T) {
	loadStub(t)
	h, ret := DeviceGetHandleByIndex(0)
	if ret != OK {
		t.Fatalf("handle: %v", ret)
	}
	fvs, st := DeviceGetFieldValuesForScope(h, []int{508, 138}, 2)
	if st != OK {
		t.Fatalf("overall %v, want OK even with an unsupported sample", st)
	}
	if fvs[0].Return != OK {
		t.Errorf("sample 508 Return %v, want OK", fvs[0].Return)
	}
	if fvs[1].Return != NotSupported {
		t.Errorf("sample 138 Return %v, want NotSupported", fvs[1].Return)
	}
	if fvs[0].ScopeID != 2 || fvs[1].ScopeID != 2 {
		t.Errorf("scope not propagated to every sample: %d %d", fvs[0].ScopeID, fvs[1].ScopeID)
	}
}

func TestFieldValuesEmptyFakeLib(t *testing.T) {
	loadStub(t)
	h, ret := DeviceGetHandleByIndex(0)
	if ret != OK {
		t.Fatalf("handle: %v", ret)
	}
	// The Go convenience short-circuits before the C call (which would reject a
	// zero count with InvalidArgument).
	if fvs, st := DeviceGetFieldValuesForScope(h, nil, 0); fvs != nil || st != OK {
		t.Errorf("empty ForScope = (%v, %v), want (nil, OK)", fvs, st)
	}
	if fvs, st := DeviceGetFieldValues(h, nil); fvs != nil || st != OK {
		t.Errorf("empty FieldValues = (%v, %v), want (nil, OK)", fvs, st)
	}
	// Scope 0 is the default for the non-scoped variant.
	if fvs, st := DeviceGetFieldValues(h, []int{508}); st != OK || fvs[0].ScopeID != 0 {
		t.Errorf("scope0 = (%v, %d), want (OK, 0)", st, fvs[0].ScopeID)
	}
}
