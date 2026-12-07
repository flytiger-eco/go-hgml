/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRawSymbolCoverage guards completeness: every symbol the C binding resolves
// must have a Go callsite (C.w_<sym>) in the raw layer, so no bound symbol is
// left dead-loaded. This keeps the abi raw surface 1:1 with the 331 bindings.
func TestRawSymbolCoverage(t *testing.T) {
	bound := boundSymbols(t)
	goSrc := strings.Builder{}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		goSrc.Write(b)
	}
	src := goSrc.String()
	missing := []string{}
	for _, s := range bound {
		if !strings.Contains(src, "C.w_"+s) {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		t.Errorf("%d bound symbols have no Go callsite: %v", len(missing), missing)
	}
	t.Logf("all %d bound symbols have a Go raw callsite", len(bound))
}

// TestVersionWordConventions guards the two version-word conventions: versioned
// structs use sizeof|ver<<24 (HGML_STRUCT_VERSION), while GPM uses plain version
// constants. The callsites in the raw layer set these accordingly.
func TestVersionWordConventions(t *testing.T) {
	vw := versionWordValues()
	// sizeof|ver<<24 convention.
	for name, v := range vw {
		if strings.HasPrefix(name, "GPM_") {
			continue
		}
		if v.sizeofWord == 0 {
			t.Errorf("%s: sizeof word not computed", name)
		}
		if v.macro != v.sizeofWord {
			t.Errorf("%s: macro=%d, sizeof|ver<<24=%d", name, v.macro, v.sizeofWord)
		}
	}
	// GPM plain constants (small integers, not sizeof words).
	if vw["GPM_METRICS_GET"].macro != 1 {
		t.Errorf("GPM_METRICS_GET version = %d, want plain 1", vw["GPM_METRICS_GET"].macro)
	}
	if vw["GPM_SUPPORT"].macro != 2 {
		t.Errorf("GPM_SUPPORT version = %d, want plain 2", vw["GPM_SUPPORT"].macro)
	}
}
