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

// TestSupported gates the per-device capability probe.
func TestSupported(t *testing.T) {
	tests := []struct {
		name      string
		supported uint32
		ret       abi.Status
		want      bool
		wantErr   abi.Status
	}{
		{"supported device", 1, abi.OK, true, abi.OK},
		{"unsupported device", 0, abi.OK, false, abi.OK},
		{"symbol missing", 0, abi.FunctionNotFound, false, abi.OK},
		{"driver not supported", 0, abi.NotSupported, false, abi.OK},
		{"not initialized", 0, abi.Uninitialized, false, abi.Uninitialized},
		{"device lost", 0, abi.DeviceLost, false, abi.DeviceLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := backend{
				gpmQueryDeviceSupport: func(abi.DeviceHandle) (abi.GpmSupport, abi.Status) {
					return abi.GpmSupport{Version: SupportVersion, IsSupportedDevice: tt.supported}, tt.ret
				},
			}
			got, err := supported(b, abi.DeviceHandle(1))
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
