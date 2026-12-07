/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package gpm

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

	ok, err := Supported(abi.DeviceHandle(1))
	if ok || err != nil {
		t.Errorf("Supported = (%v,%v), want (false,nil) with library unloaded", ok, err)
	}
	if s, err := NewSample(); s != nil || !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("NewSample = (%v,%v), want (nil,ErrSymbolMissing)", s, err)
	}
	if _, err := StreamingEnabled(abi.DeviceHandle(1)); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("StreamingEnabled err = %v, want ErrSymbolMissing", err)
	}
	if err := SetStreamingEnabled(abi.DeviceHandle(1), true); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("SetStreamingEnabled err = %v, want ErrSymbolMissing", err)
	}
}
