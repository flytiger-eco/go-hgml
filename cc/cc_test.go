/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package cc

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// checkWrap asserts the shared error contract: nil on OK; otherwise an error
// that matches the code via errors.Is, round-trips through StatusOf and names
// the operation.
func checkWrap(t *testing.T, op string, st abi.Status, err error) {
	t.Helper()
	if st == abi.OK {
		if err != nil {
			t.Fatalf("OK: err = %v, want nil", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("%s: err = nil, want error", st)
	}
	if !errors.Is(err, &abi.StatusError{Code: st}) {
		t.Errorf("%s: errors.Is(%v, code %d) = false", st, err, st)
	}
	if code, ok := StatusOf(err); !ok || code != st {
		t.Errorf("StatusOf(%v) = (%v,%v), want (%v,true)", err, code, ok, st)
	}
	if !strings.Contains(err.Error(), "cc: "+op+":") {
		t.Errorf("error %q missing operation prefix %q", err, "cc: "+op+":")
	}
}

// TestErrorMapping walks every function through the shared error contract.
func TestErrorMapping(t *testing.T) {
	calls := []struct {
		op   string
		call func(b backend, st abi.Status) error
	}{
		{"Capabilities", func(b backend, st abi.Status) error {
			b.systemGetConfComputeCapabilities = func() (abi.ConfComputeSystemCaps, abi.Status) { return abi.ConfComputeSystemCaps{}, st }
			_, err := capabilities(b)
			return err
		}},
		{"State", func(b backend, st abi.Status) error {
			b.systemGetConfComputeState = func() (abi.ConfComputeSystemState, abi.Status) { return abi.ConfComputeSystemState{}, st }
			_, err := state(b)
			return err
		}},
		{"GPUsReady", func(b backend, st abi.Status) error {
			b.systemGetConfComputeGpusReadyState = func() (uint, abi.Status) { return 0, st }
			_, err := gpusReady(b)
			return err
		}},
		{"SetGPUsReady", func(b backend, st abi.Status) error {
			b.systemSetConfComputeGpusReadyState = func(uint) abi.Status { return st }
			return setGPUsReady(b, true)
		}},
		{"MemSizeInfo", func(b backend, st abi.Status) error {
			b.deviceGetConfComputeMemSizeInfo = func(abi.DeviceHandle) (abi.ConfComputeMemSizeInfo, abi.Status) {
				return abi.ConfComputeMemSizeInfo{}, st
			}
			_, err := memSizeInfo(b, abi.DeviceHandle(1))
			return err
		}},
		{"ProtectedMemoryUsage", func(b backend, st abi.Status) error {
			b.deviceGetConfComputeProtectedMemoryUsage = func(abi.DeviceHandle) (abi.MemoryInfo, abi.Status) { return abi.MemoryInfo{}, st }
			_, err := protectedMemoryUsage(b, abi.DeviceHandle(1))
			return err
		}},
		{"SetUnprotectedMemSize", func(b backend, st abi.Status) error {
			b.deviceSetConfComputeUnprotectedMemSize = func(abi.DeviceHandle, uint64) abi.Status { return st }
			return setUnprotectedMemSize(b, abi.DeviceHandle(1), 1024)
		}},
		{"GPUCertificate", func(b backend, st abi.Status) error {
			b.deviceGetConfComputeGpuCertificate = func(abi.DeviceHandle) (abi.ConfComputeGpuCertificate, abi.Status) {
				return abi.ConfComputeGpuCertificate{}, st
			}
			_, err := gpuCertificate(b, abi.DeviceHandle(1))
			return err
		}},
		{"GPUAttestationReport", func(b backend, st abi.Status) error {
			b.deviceGetConfComputeGpuAttestationReport = func(abi.DeviceHandle) (abi.ConfComputeGpuAttestationReport, abi.Status) {
				return abi.ConfComputeGpuAttestationReport{}, st
			}
			_, err := gpuAttestationReport(b, abi.DeviceHandle(1))
			return err
		}},
	}
	if len(calls) != 9 {
		t.Fatalf("error table covers %d functions, want 9", len(calls))
	}
	statuses := []abi.Status{abi.OK, abi.NotSupported, abi.DeviceLost, abi.FunctionNotFound, abi.Uninitialized}
	for _, c := range calls {
		for _, st := range statuses {
			t.Run(fmt.Sprintf("%s/%s", c.op, st), func(t *testing.T) {
				checkWrap(t, c.op, st, c.call(backend{}, st))
			})
		}
	}
}

// TestValues checks success-path value mapping, bool<->uint conversion and
// device/size argument passing.
func TestValues(t *testing.T) {
	caps := abi.ConfComputeSystemCaps{CPUCaps: 1, GPUsCaps: 3}
	stateVal := abi.ConfComputeSystemState{Environment: 1, CCFeature: 2, DevToolsMode: 0}
	mem := abi.ConfComputeMemSizeInfo{ProtectedMemSizeKib: 1024, UnprotectedMemSizeKib: 2048}
	usage := abi.MemoryInfo{Total: 4096, Free: 1024, Used: 3072}
	cert := abi.ConfComputeGpuCertificate{CertChainSize: 2, CertChain: []byte{0xAA, 0xBB}}
	report := abi.ConfComputeGpuAttestationReport{AttestationReportSize: 1, AttestationReport: []byte{0xCC}, Nonce: []byte{0x01}}
	var gotReady uint
	var gotDev abi.DeviceHandle
	var gotSize uint64
	b := backend{
		systemGetConfComputeCapabilities:   func() (abi.ConfComputeSystemCaps, abi.Status) { return caps, abi.OK },
		systemGetConfComputeState:          func() (abi.ConfComputeSystemState, abi.Status) { return stateVal, abi.OK },
		systemGetConfComputeGpusReadyState: func() (uint, abi.Status) { return 1, abi.OK },
		systemSetConfComputeGpusReadyState: func(v uint) abi.Status { gotReady = v; return abi.OK },
		deviceGetConfComputeMemSizeInfo: func(d abi.DeviceHandle) (abi.ConfComputeMemSizeInfo, abi.Status) {
			gotDev = d
			return mem, abi.OK
		},
		deviceGetConfComputeProtectedMemoryUsage: func(abi.DeviceHandle) (abi.MemoryInfo, abi.Status) { return usage, abi.OK },
		deviceSetConfComputeUnprotectedMemSize: func(d abi.DeviceHandle, size uint64) abi.Status {
			gotDev, gotSize = d, size
			return abi.OK
		},
		deviceGetConfComputeGpuCertificate: func(abi.DeviceHandle) (abi.ConfComputeGpuCertificate, abi.Status) { return cert, abi.OK },
		deviceGetConfComputeGpuAttestationReport: func(abi.DeviceHandle) (abi.ConfComputeGpuAttestationReport, abi.Status) {
			return report, abi.OK
		},
	}
	if got, err := capabilities(b); err != nil || got != caps {
		t.Errorf("Capabilities = (%+v,%v)", got, err)
	}
	if got, err := state(b); err != nil || got != stateVal {
		t.Errorf("State = (%+v,%v)", got, err)
	}
	if got, err := gpusReady(b); err != nil || !got {
		t.Errorf("GPUsReady = (%v,%v)", got, err)
	}
	if err := setGPUsReady(b, true); err != nil || gotReady != 1 {
		t.Errorf("SetGPUsReady(true) = %v, passed %d", err, gotReady)
	}
	if err := setGPUsReady(b, false); err != nil || gotReady != 0 {
		t.Errorf("SetGPUsReady(false) = %v, passed %d", err, gotReady)
	}
	if got, err := memSizeInfo(b, abi.DeviceHandle(5)); err != nil || got != mem || gotDev != 5 {
		t.Errorf("MemSizeInfo = (%+v,%v), device %d", got, err, gotDev)
	}
	if got, err := protectedMemoryUsage(b, abi.DeviceHandle(5)); err != nil || got != usage {
		t.Errorf("ProtectedMemoryUsage = (%+v,%v)", got, err)
	}
	if err := setUnprotectedMemSize(b, abi.DeviceHandle(6), 8192); err != nil || gotDev != 6 || gotSize != 8192 {
		t.Errorf("SetUnprotectedMemSize = %v, device %d size %d", err, gotDev, gotSize)
	}
	if got, err := gpuCertificate(b, abi.DeviceHandle(5)); err != nil || !reflect.DeepEqual(got, cert) {
		t.Errorf("GPUCertificate = (%+v,%v)", got, err)
	}
	if got, err := gpuAttestationReport(b, abi.DeviceHandle(5)); err != nil || !reflect.DeepEqual(got, report) {
		t.Errorf("GPUAttestationReport = (%+v,%v)", got, err)
	}
}
