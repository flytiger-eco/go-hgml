/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package main

import (
	"testing"

	"github.com/flytiger-eco/go-hgml/pkg/hgml"
)

func TestEnsureReadOnly(t *testing.T) {
	if err := ensureReadOnly(false); err != nil {
		t.Fatalf("read-only mode rejected: %v", err)
	}
	if err := ensureReadOnly(true); err == nil {
		t.Fatal("mutating mode was not refused")
	}
}

func TestCapture(t *testing.T) {
	ok := capture(func() (int, error) { return 7, nil })
	if ok.Value == nil || *ok.Value != 7 || ok.Error != nil {
		t.Fatalf("success capture = %+v, want value 7 and no error", ok)
	}

	for _, code := range []hgml.Status{hgml.NotSupported, hgml.FunctionNotFound} {
		got := capture(func() (int, error) {
			return 0, &hgml.Error{Op: "Temperature", Code: code}
		})
		if got.Value != nil || got.Error == nil {
			t.Fatalf("degraded capture = %+v, want error only", got)
		}
		if !got.Error.Degraded || got.Error.Code != int(code) {
			t.Fatalf("degraded classification = %+v, want code %d", got.Error, code)
		}
	}

	hard := capture(func() (int, error) {
		return 0, &hgml.Error{Op: "Memory", Code: hgml.DeviceLost}
	})
	if hard.Error == nil || hard.Error.Degraded {
		t.Fatalf("hard failure classified as degradable: %+v", hard.Error)
	}
}
