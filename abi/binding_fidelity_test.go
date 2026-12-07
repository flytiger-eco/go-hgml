/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// boundSymbols parses the symbols the generated binding resolves.
func boundSymbols(t *testing.T) []string {
	t.Helper()
	binding, err := os.ReadFile("binding.c")
	if err != nil {
		t.Fatalf("read binding.c: %v", err)
	}
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`HGML_SYM\((\w+)\);`).FindAllStringSubmatch(string(binding), -1) {
		seen[m[1]] = true
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func headerDecls(t *testing.T) map[string]bool {
	t.Helper()
	header, err := os.ReadFile("hgml.h")
	if err != nil {
		t.Fatalf("read hgml.h: %v", err)
	}
	src := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(header), "")
	decls := map[string]bool{}
	// Accept any return type (hgmlReturn_t, const char*, void, ...) so an
	// undocumented declaration cannot escape the guard by using an
	// unexpected return type.
	for _, m := range regexp.MustCompile(`(?:^|\n)[ \t]*(?:[A-Za-z_][A-Za-z0-9_]*[\s*]+)*(hgml[A-Za-z0-9_]+)\s*\(`).FindAllStringSubmatch(src, -1) {
		decls[m[1]] = true
	}
	return decls
}

func exportSet(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("testdata/exports.txt")
	if err != nil {
		t.Fatalf("read exports.txt: %v", err)
	}
	set := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			set[l] = true
		}
	}
	return set
}

// TestBindingCoverage guards ABI fidelity: the binding resolves exactly the
// published allowlist (testdata/exports.txt = the bound, declared symbol set)
// intersected with the clean-room hgml.h declarations — no invented symbols,
// no undocumented exports, no declared-but-unexported phantoms. The full
// library dynsym (including undocumented exports) is intentionally not
// committed; the allowlist pins only the public, documented surface.
func TestBindingCoverage(t *testing.T) {
	bound := boundSymbols(t)
	decls := headerDecls(t)
	exports := exportSet(t)

	for _, s := range bound {
		if !exports[s] {
			t.Errorf("bound symbol %q is not a real libhgml.so export", s)
		}
		if !decls[s] {
			t.Errorf("bound symbol %q is not declared in hgml.h", s)
		}
	}
	// Exactly the export∩declared intersection is bound.
	want := 0
	for s := range exports {
		if decls[s] {
			want++
		}
	}
	if len(bound) != want {
		t.Errorf("bound %d symbols, want export∩declared = %d", len(bound), want)
	}
	for s := range exports {
		if decls[s] && !contains(bound, s) {
			t.Errorf("bindable symbol %q is exported and declared but not bound", s)
		}
	}
	t.Logf("verified %d bound symbols == exports(%d) ∩ declared(%d)", len(bound), len(exports), len(decls))
}

// TestBindingCount331 pins the documented coverage count.
func TestBindingCount331(t *testing.T) {
	if n := len(boundSymbols(t)); n != 331 {
		t.Fatalf("binding count = %d, want 331", n)
	}
}

// TestHeaderDeclsPublished guards that every clean-room header declaration is
// part of the published allowlist (testdata/exports.txt). This restores the
// exclusion guard without publishing undocumented names: adding a declaration
// for an exported-but-undocumented symbol (e.g. a reset entry point) to hgml.h
// fails here even though it is not bound, because it is absent from the
// allowlist. Together with TestBindingCoverage (bound == exports ∩ declared)
// this pins the declared set to the published, documented surface.
func TestHeaderDeclsPublished(t *testing.T) {
	decls := headerDecls(t)
	exports := exportSet(t)
	if len(decls) == 0 {
		t.Fatal("no header declarations parsed (guard would be vacuous)")
	}
	// Pin the allowlist to the declared/bound surface: it must not grow past
	// the 331 published symbols nor contain undeclared entries.
	if len(exports) != 331 {
		t.Errorf("published allowlist has %d entries, want 331", len(exports))
	}
	for s := range decls {
		if !exports[s] {
			t.Errorf("header declaration %q is not in the published allowlist (undocumented symbol declared)", s)
		}
	}
	for s := range exports {
		if !decls[s] {
			t.Errorf("published allowlist entry %q is not declared in hgml.h", s)
		}
	}
}

// TestBindingLoadResetsSymbolsOnFailure guards MF-1: the failure path and unload
// reset every resolved symbol pointer so no dangling pointer survives dlclose.
func TestBindingLoadResetsSymbolsOnFailure(t *testing.T) {
	binding, err := os.ReadFile("binding.c")
	if err != nil {
		t.Fatalf("read binding.c: %v", err)
	}
	src := string(binding)
	if !strings.Contains(src, "hgml_reset_syms") {
		t.Fatal("binding.c lacks hgml_reset_syms (MF-1 dangling-pointer guard)")
	}
	for _, m := range regexp.MustCompile(`HGML_SYM\((\w+)\);`).FindAllStringSubmatch(src, -1) {
		if !strings.Contains(src, "p_"+m[1]+" = NULL;") {
			t.Errorf("symbol pointer p_%s is not reset in hgml_reset_syms", m[1])
		}
	}
	// Both the failed-load path and unload must invoke the reset.
	if !strings.Contains(src, "hgml_reset_syms();\n\t\tdlclose") && !strings.Contains(src, "hgml_reset_syms();\n\t\tdlclose(hgml_lib)") {
		// tolerate formatting: ensure reset appears before dlclose in failure path
		if !regexp.MustCompile(`hgml_reset_syms\(\);\s*dlclose`).MatchString(src) {
			t.Error("failed-load path does not reset symbols before dlclose")
		}
	}
	if !regexp.MustCompile(`hgml_bind_unload[^}]*hgml_reset_syms`).MatchString(src) {
		t.Error("unload does not reset symbols")
	}
	if !strings.Contains(src, "RTLD_NOW | RTLD_LOCAL") {
		t.Error("dlopen must use RTLD_NOW | RTLD_LOCAL")
	}
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
