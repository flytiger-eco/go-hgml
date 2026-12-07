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

// TestSupported gates the capability probe: missing symbols and explicit
// NotSupported mean unsupported without error; other failures surface.
func TestSupported(t *testing.T) {
	tests := []struct {
		name    string
		ret     abi.Status
		want    bool
		wantErr abi.Status
	}{
		{"available", abi.OK, true, abi.OK},
		{"symbol missing", abi.FunctionNotFound, false, abi.OK},
		{"driver not supported", abi.NotSupported, false, abi.OK},
		{"not initialized", abi.Uninitialized, false, abi.Uninitialized},
		{"device lost", abi.DeviceLost, false, abi.DeviceLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := backend{
				getVgpuVersion: func() (abi.VgpuVersion, abi.VgpuVersion, abi.Status) {
					return abi.VgpuVersion{}, abi.VgpuVersion{}, tt.ret
				},
			}
			got, err := supported(b)
			if got != tt.want {
				t.Errorf("supported = %v, want %v", got, tt.want)
			}
			if tt.wantErr == abi.OK {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
			} else if !errors.Is(err, &abi.StatusError{Code: tt.wantErr}) {
				t.Errorf("err = %v, want code %v", err, tt.wantErr)
			}
		})
	}
}
