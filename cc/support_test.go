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

// TestSupported gates the capability probe.
func TestSupported(t *testing.T) {
	tests := []struct {
		name    string
		ret     abi.Status
		want    bool
		wantErr abi.Status
	}{
		{"available", abi.OK, true, abi.OK},
		{"symbol missing", abi.FunctionNotFound, false, abi.OK},
		{"platform not supported", abi.NotSupported, false, abi.OK},
		{"not initialized", abi.Uninitialized, false, abi.Uninitialized},
		{"device lost", abi.DeviceLost, false, abi.DeviceLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := backend{
				systemGetConfComputeCapabilities: func() (abi.ConfComputeSystemCaps, abi.Status) {
					return abi.ConfComputeSystemCaps{}, tt.ret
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
