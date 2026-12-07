/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package cc

import (
	"errors"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// TestRealBackendUnloaded exercises the realBackend wiring end to end through
// cgo without hardware: with libhgml.so unloaded every raw symbol resolves to
// FunctionNotFound.
func TestRealBackendUnloaded(t *testing.T) {
	abi.Unload()

	ok, err := Supported()
	if ok || err != nil {
		t.Errorf("Supported = (%v,%v), want (false,nil) with library unloaded", ok, err)
	}
	if _, err := Capabilities(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Capabilities err = %v, want ErrSymbolMissing", err)
	}
	if _, err := State(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("State err = %v, want ErrSymbolMissing", err)
	}
	if _, err := GPUsReady(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("GPUsReady err = %v, want ErrSymbolMissing", err)
	}
	if err := SetGPUsReady(true); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("SetGPUsReady err = %v, want ErrSymbolMissing", err)
	}
	if _, err := GPUCertificate(abi.DeviceHandle(1)); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("GPUCertificate err = %v, want ErrSymbolMissing", err)
	}
	if _, err := GPUAttestationReport(abi.DeviceHandle(1)); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("GPUAttestationReport err = %v, want ErrSymbolMissing", err)
	}
}
