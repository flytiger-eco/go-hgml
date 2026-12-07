/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"fmt"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

func TestWrapNilOnOK(t *testing.T) {
	if err := wrap("Memory", "index 0", OK); err != nil {
		t.Fatalf("wrap(OK) = %v, want nil", err)
	}
}

func TestWrapFields(t *testing.T) {
	err := wrap("Memory", "index 0", NotSupported)
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("wrap returned %T, want *Error", err)
	}
	if e.Op != "Memory" || e.Device != "index 0" || e.Code != NotSupported {
		t.Fatalf("unexpected fields: %+v", e)
	}
}

func TestErrorString(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{"op and device", &Error{Op: "Memory", Device: "index 0", Code: NotSupported}, "hgml: Memory on index 0: Not supported"},
		{"op only", &Error{Op: "Open", Code: LibraryNotFound}, "hgml: Open: Library not found"},
		{"sentinel code only", &Error{Code: DeviceLost}, "Device is lost"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Fatalf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestErrorIs(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		target error
		want   bool
	}{
		{"matches sentinel by code", wrap("Memory", "index 0", NotSupported), ErrNotSupported, true},
		{"different code", wrap("Memory", "index 0", NotSupported), ErrDeviceLost, false},
		{"matches abi.StatusError", wrap("X", "", Timeout), &abi.StatusError{Code: abi.Timeout}, true},
		{"wrapped error matches", fmt.Errorf("ctx: %w", wrap("X", "", DeviceLost)), ErrDeviceLost, true},
		{"unrelated error", errors.New("boom"), ErrNotSupported, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, tt.target); got != tt.want {
				t.Fatalf("errors.Is = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatusOf(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode Status
		wantOK   bool
	}{
		{"nil", nil, OK, true},
		{"product error", wrap("X", "", NotSupported), NotSupported, true},
		{"wrapped product error", fmt.Errorf("ctx: %w", wrap("X", "", Timeout)), Timeout, true},
		{"abi status error", &abi.StatusError{Code: abi.DeviceLost}, DeviceLost, true},
		{"plain error", errors.New("boom"), Unknown, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, ok := StatusOf(tt.err)
			if code != tt.wantCode || ok != tt.wantOK {
				t.Fatalf("StatusOf = (%v, %v), want (%v, %v)", code, ok, tt.wantCode, tt.wantOK)
			}
		})
	}
}

func TestSentinelCodes(t *testing.T) {
	tests := []struct {
		sentinel error
		want     Status
	}{
		{ErrNotInitialized, Uninitialized},
		{ErrNotSupported, NotSupported},
		{ErrPermission, NoPermission},
		{ErrNotFound, NotFound},
		{ErrTimeout, Timeout},
		{ErrDeviceLost, DeviceLost},
		{ErrDeviceNotFound, DeviceNotFound},
		{ErrSymbolMissing, FunctionNotFound},
		{ErrLibraryNotFound, LibraryNotFound},
		{ErrResetRequired, ResetRequired},
	}
	for _, tt := range tests {
		t.Run(tt.want.String(), func(t *testing.T) {
			if code, ok := StatusOf(tt.sentinel); !ok || code != tt.want {
				t.Fatalf("StatusOf(sentinel) = (%v, %v), want (%v, true)", code, ok, tt.want)
			}
		})
	}
}
