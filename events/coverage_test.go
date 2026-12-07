/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// packageSource concatenates every non-test source file of the package.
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

// TestSymbolCoverage guards the design coverage: all 6 bound event symbols
// are cited in the package godoc, so no symbol is silently dropped.
func TestSymbolCoverage(t *testing.T) {
	symbols := []string{
		"hgmlDeviceGetSupportedEventTypes",
		"hgmlDeviceRegisterEvents",
		"hgmlEventSetCreate",
		"hgmlEventSetFree",
		"hgmlEventSetWait",
		"hgmlEventSetWait_v2",
	}
	if len(symbols) != 6 {
		t.Fatalf("coverage list has %d symbols, want 6", len(symbols))
	}
	src := packageSource(t)
	for _, sym := range symbols {
		if !strings.Contains(src, sym) {
			t.Errorf("symbol %s not wrapped (no godoc citation)", sym)
		}
	}
}

// TestDeferredDocumented guards that the undocumented converter export stays
// documented as deferred rather than silently wrapped with a guessed
// signature (without naming the capability publicly).
func TestDeferredDocumented(t *testing.T) {
	if !strings.Contains(packageSource(t), "undocumented export") {
		t.Error("deferred undocumented export not documented as deferred")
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
