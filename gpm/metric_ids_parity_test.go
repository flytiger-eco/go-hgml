/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package gpm

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	gpmMetricEnumRE = regexp.MustCompile(`typedef\s+enum\s*\{([^}]*)\}\s*hgmlGpmMetricId_t\s*;`)
	cCommentRE      = regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*`)
	metricEntryRE   = regexp.MustCompile(`^(HGML_GPM_METRIC_[A-Z0-9_]+)\s*=\s*([0-9]+)$`)
	metricDocRE     = regexp.MustCompile(`\bis (HGML_GPM_METRIC_[A-Z0-9_]+)\.`)
)

// parseHeaderMetricIDs extracts the hgmlGpmMetricId_t enumerators from the
// clean-room header. It fails closed on unsupported enumerator syntax so a
// header change cannot silently escape the parity guard.
func parseHeaderMetricIDs(t *testing.T) map[string]uint64 {
	t.Helper()
	// Go tests run with the package directory as the working directory.
	src, err := os.ReadFile("../abi/hgml.h")
	if err != nil {
		t.Fatalf("read hgml.h: %v", err)
	}
	clean := cCommentRE.ReplaceAllString(string(src), " ")
	enum := gpmMetricEnumRE.FindStringSubmatch(clean)
	if enum == nil {
		t.Fatal("hgmlGpmMetricId_t enum not found in hgml.h")
	}
	ids := make(map[string]uint64)
	for _, entry := range strings.Split(enum[1], ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		m := metricEntryRE.FindStringSubmatch(entry)
		if m == nil {
			t.Fatalf("unsupported hgmlGpmMetricId_t enumerator %q", entry)
		}
		value, err := strconv.ParseUint(m[2], 10, 64)
		if err != nil {
			t.Fatalf("parse %s value %q: %v", m[1], m[2], err)
		}
		if _, duplicate := ids[m[1]]; duplicate {
			t.Fatalf("duplicate header enumerator %s", m[1])
		}
		ids[m[1]] = value
	}
	// HGML_GPM_METRIC_MAX is the array capacity sentinel, not a metric ID.
	if _, ok := ids["HGML_GPM_METRIC_MAX"]; !ok {
		t.Fatal("hgmlGpmMetricId_t lacks HGML_GPM_METRIC_MAX")
	}
	if uint64(MaxMetrics) != ids["HGML_GPM_METRIC_MAX"] {
		t.Fatalf("MaxMetrics = %d, header HGML_GPM_METRIC_MAX = %d", MaxMetrics, ids["HGML_GPM_METRIC_MAX"])
	}
	delete(ids, "HGML_GPM_METRIC_MAX")
	if len(ids) == 0 {
		t.Fatal("hgmlGpmMetricId_t contains no metric IDs")
	}
	return ids
}

type goMetricConstant struct {
	name  string
	value uint64
}

// exportedMetricConstants discovers every exported Metric* ID constant in the
// package source and keys it by the C macro cited in its doc comment. Parsing
// the source, rather than maintaining a second name/value list, makes added,
// removed or renamed constants visible to the guard.
func exportedMetricConstants(t *testing.T) map[string]goMetricConstant {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read gpm package directory: %v", err)
	}
	fset := token.NewFileSet()
	byMacro := make(map[string]goMetricConstant)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		if file.Name.Name != "gpm" {
			continue
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, ident := range valueSpec.Names {
					// MetricsGetVersion is a version word, not a metric ID;
					// TestVersionConstants guards it separately.
					if !ident.IsExported() || !strings.HasPrefix(ident.Name, "Metric") || ident.Name == "MetricsGetVersion" {
						continue
					}
					if i >= len(valueSpec.Values) {
						t.Errorf("%s: metric ID constant must have an explicit value", ident.Name)
						continue
					}
					lit, ok := valueSpec.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.INT {
						t.Errorf("%s: metric ID constant must be an integer literal", ident.Name)
						continue
					}
					value, err := strconv.ParseUint(lit.Value, 0, 64)
					if err != nil {
						t.Errorf("%s: parse value %q: %v", ident.Name, lit.Value, err)
						continue
					}
					doc := valueSpec.Doc
					if doc == nil && len(gen.Specs) == 1 && len(valueSpec.Names) == 1 {
						doc = gen.Doc
					}
					if doc == nil {
						t.Errorf("%s: missing doc comment citing its C macro", ident.Name)
						continue
					}
					matches := metricDocRE.FindAllStringSubmatch(doc.Text(), -1)
					if len(matches) != 1 {
						t.Errorf("%s: doc comment must cite exactly one C macro", ident.Name)
						continue
					}
					macro := matches[0][1]
					if previous, duplicate := byMacro[macro]; duplicate {
						t.Errorf("%s and %s both cite %s", previous.name, ident.Name, macro)
						continue
					}
					byMacro[macro] = goMetricConstant{name: ident.Name, value: value}
				}
			}
		}
	}
	if len(byMacro) == 0 {
		t.Fatal("no exported Metric* ID constants found")
	}
	return byMacro
}

// TestMetricIDHeaderParity guards that the exported Go metric ID constants are
// exactly the clean-room hgmlGpmMetricId_t metric set, with identical values.
// It needs no hardware or loaded library.
func TestMetricIDHeaderParity(t *testing.T) {
	header := parseHeaderMetricIDs(t)
	goConstants := exportedMetricConstants(t)
	for macro, headerValue := range header {
		goConstant, ok := goConstants[macro]
		if !ok {
			t.Errorf("header %s = %d: no exported Go Metric* constant", macro, headerValue)
			continue
		}
		if goConstant.value != headerValue {
			t.Errorf("%s (%s): Go = %d, header = %d", goConstant.name, macro, goConstant.value, headerValue)
		}
	}
	for macro, goConstant := range goConstants {
		if _, ok := header[macro]; !ok {
			t.Errorf("Go %s cites %s, which is absent from hgmlGpmMetricId_t", goConstant.name, macro)
		}
	}
	t.Logf("verified %d Go metric ID constants against %d header metric IDs", len(goConstants), len(header))
}
