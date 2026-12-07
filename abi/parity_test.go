//go:build linux && amd64

/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import (
	"encoding/json"
	"os"
	"testing"
)

// TestParityManifest asserts the current header's struct layouts and constant
// values match the committed golden manifest (x86_64-linux). It guards against
// accidental ABI drift in the clean-room header. Runs on linux/amd64 only.
func TestParityManifest(t *testing.T) {
	want := parityData{}
	data, err := os.ReadFile("testdata/parity_manifest.json")
	if err != nil {
		t.Fatalf("read parity manifest: %v", err)
	}
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatalf("parse parity manifest: %v", err)
	}
	got := computeParity()
	for name, ws := range want.Structs {
		gs, ok := got.Structs[name]
		if !ok {
			t.Errorf("struct %s in manifest but not computed", name)
			continue
		}
		if gs.Size != ws.Size {
			t.Errorf("struct %s sizeof = %d, manifest %d", name, gs.Size, ws.Size)
		}
		for f, wo := range ws.Fields {
			if got, ok := gs.Fields[f]; !ok {
				t.Errorf("struct %s field %s in manifest but not computed", name, f)
			} else if got != wo {
				t.Errorf("struct %s field %s offsetof = %d, manifest %d", name, f, got, wo)
			}
		}
	}
	for name, wv := range want.Constants {
		if gv, ok := got.Constants[name]; !ok {
			t.Errorf("constant %s in manifest but not computed", name)
		} else if gv != wv {
			t.Errorf("constant %s = %d, manifest %d", name, gv, wv)
		}
	}
	t.Logf("parity verified: %d structs, %d constants", len(got.Structs), len(got.Constants))
}

// TestGenerateParityManifest regenerates the golden manifest when
// HGML_GEN_MANIFEST=1. It is a maintenance tool, not a normal test.
func TestGenerateParityManifest(t *testing.T) {
	if os.Getenv("HGML_GEN_MANIFEST") == "" {
		t.Skip("set HGML_GEN_MANIFEST=1 to regenerate the golden manifest")
	}
	d := computeParity()
	d.Meta = map[string]string{
		"license":    "Apache-2.0",
		"provenance": "Independent clean-room reproduction; ABI facts (constant values, struct sizeof/offsetof) verified against the T-Head SAIL SDK (API 13) and the real libhgml.so exports. Derived facts only; no proprietary text.",
		"platform":   "x86_64-linux (LP64)",
		"note":       "hgmlGpmMetricsGet_t uses the API-12 library layout (HGML_GPM_METRIC_MAX=250); API 13 declares 2052, a deliberate re-diff for a future library upgrade.",
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("testdata/parity_manifest.json", append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote manifest: %d structs, %d constants", len(d.Structs), len(d.Constants))
}
