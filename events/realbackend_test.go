/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"context"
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
	if s, err := NewSet(); s != nil || !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("NewSet = (%v,%v), want (nil,ErrSymbolMissing)", s, err)
	}
	if _, err := SupportedEventTypes(abi.DeviceHandle(1)); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("SupportedEventTypes err = %v, want ErrSymbolMissing", err)
	}
	s := &Set{h: 1, b: realBackend}
	if err := s.Register(abi.DeviceHandle(1), EventAll); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Register err = %v, want ErrSymbolMissing", err)
	}
	if _, err := s.Wait(context.Background(), 0); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Wait err = %v, want ErrSymbolMissing", err)
	}
	if err := s.Free(); !errors.Is(err, ErrSymbolMissing) {
		t.Errorf("Free err = %v, want ErrSymbolMissing", err)
	}
}
