/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package events

import (
	"errors"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// TestSupported gates the capability probe (create + immediate free).
func TestSupported(t *testing.T) {
	tests := []struct {
		name    string
		create  abi.Status
		free    abi.Status
		want    bool
		wantErr abi.Status
	}{
		{"available", abi.OK, abi.OK, true, abi.OK},
		{"symbol missing", abi.FunctionNotFound, abi.OK, false, abi.OK},
		{"platform not supported", abi.NotSupported, abi.OK, false, abi.OK},
		{"not initialized", abi.Uninitialized, abi.OK, false, abi.Uninitialized},
		{"device lost", abi.DeviceLost, abi.OK, false, abi.DeviceLost},
		{"probe free fails", abi.OK, abi.DeviceLost, false, abi.DeviceLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			freeCalls := 0
			b := backend{
				eventSetCreate: func() (abi.EventSetHandle, abi.Status) { return 9, tt.create },
				eventSetFree: func(h abi.EventSetHandle) abi.Status {
					if h != 9 {
						t.Errorf("probe free handle = %d, want 9", h)
					}
					freeCalls++
					return tt.free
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
			wantFree := 0
			if tt.create == abi.OK {
				wantFree = 1
			}
			if freeCalls != wantFree {
				t.Errorf("free calls = %d, want %d", freeCalls, wantFree)
			}
		})
	}
}
