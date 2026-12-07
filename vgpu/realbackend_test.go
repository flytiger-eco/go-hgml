/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package vgpu

import (
	"errors"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// TestRealBackendUnloaded exercises the realBackend wiring end to end through
// cgo without hardware: with libhgml.so unloaded every raw symbol resolves to
// FunctionNotFound, so the capability gate reports unsupported and methods
// return ErrSymbolMissing.
func TestRealBackendUnloaded(t *testing.T) {
	abi.Unload()

	ok, err := Supported()
	if ok || err != nil {
		t.Errorf("Supported = (%v,%v), want (false,nil) with library unloaded", ok, err)
	}
	if _, err := NewInstance(1).UUID(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Instance.UUID err = %v, want ErrSymbolMissing", err)
	}
	if _, err := NewType(1).Name(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Type.Name err = %v, want ErrSymbolMissing", err)
	}
	if err := NewInstance(1).ClearAccountingPIDs(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Instance.ClearAccountingPIDs err = %v, want ErrSymbolMissing", err)
	}
}
