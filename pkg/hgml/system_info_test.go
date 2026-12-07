/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// systemFake returns a library double with deterministic system values:
// driver 1.2.3, HGML 13.0, HGGC driver 13000, one HIC firmware entry, two
// devices and one chassis.
func systemFake() *hgmtest.Library {
	fl := hgmtest.NewLibrary()
	fl.SystemGetDriverVersionFunc = func() (string, abi.Status) { return "1.2.3", abi.OK }
	fl.SystemGetHGMLVersionFunc = func() (string, abi.Status) { return "13.0", abi.OK }
	fl.SystemGetHggcDriverVersionV2Func = func() (int, abi.Status) { return 13000, abi.OK }
	fl.SystemGetHicVersionFunc = func() ([]abi.HwbcEntry, abi.Status) {
		return []abi.HwbcEntry{{HwbcID: 1, FirmwareVersion: "2.0"}}, abi.OK
	}
	fl.DeviceGetCountFunc = func() (int, abi.Status) { return 2, abi.OK }
	fl.ChassisGetCountFunc = func() (uint, abi.Status) { return 1, abi.OK }
	return fl
}

func TestLibraryDescribeSuccess(t *testing.T) {
	lib := newLibrary(systemFake())
	t.Cleanup(func() { _ = lib.Close() })
	info, err := lib.Describe()
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if info.DriverVersion != "1.2.3" || info.Version != "13.0" {
		t.Errorf("versions = (%q, %q)", info.DriverVersion, info.Version)
	}
	if info.HGGCDriverVersion != 13000 {
		t.Errorf("HGGCDriverVersion = %d", info.HGGCDriverVersion)
	}
	if !slices.Equal(info.HICFirmware, []HwbcEntry{{HwbcID: 1, FirmwareVersion: "2.0"}}) {
		t.Errorf("HICFirmware = %+v", info.HICFirmware)
	}
	if info.DeviceCount != 2 || info.ChassisCount != 1 {
		t.Errorf("counts = (%d, %d)", info.DeviceCount, info.ChassisCount)
	}
	if info.SDKVersion != "" {
		t.Errorf("SDKVersion = %q, want empty (deferred)", info.SDKVersion)
	}
	if !slices.Equal(info.Unsupported, []string{"SDKVersion"}) {
		t.Errorf("Unsupported = %v, want [SDKVersion]", info.Unsupported)
	}
}

func TestLibraryDescribeOptionalDegrades(t *testing.T) {
	cases := []struct {
		field string
		wire  func(*hgmtest.Library, abi.Status)
		check func(*testing.T, SystemInfo)
	}{
		{"HGGCDriverVersion",
			func(fl *hgmtest.Library, s abi.Status) {
				fl.SystemGetHggcDriverVersionV2Func = func() (int, abi.Status) { return 0, s }
			},
			func(t *testing.T, i SystemInfo) {
				if i.HGGCDriverVersion != 0 {
					t.Errorf("HGGCDriverVersion = %d", i.HGGCDriverVersion)
				}
			}},
		{"HICFirmware",
			func(fl *hgmtest.Library, s abi.Status) {
				fl.SystemGetHicVersionFunc = func() ([]abi.HwbcEntry, abi.Status) { return nil, s }
			},
			func(t *testing.T, i SystemInfo) {
				if i.HICFirmware != nil {
					t.Errorf("HICFirmware = %+v", i.HICFirmware)
				}
			}},
		{"ChassisCount",
			func(fl *hgmtest.Library, s abi.Status) {
				fl.ChassisGetCountFunc = func() (uint, abi.Status) { return 0, s }
			},
			func(t *testing.T, i SystemInfo) {
				if i.ChassisCount != 0 {
					t.Errorf("ChassisCount = %d", i.ChassisCount)
				}
			}},
	}
	for _, tc := range cases {
		for _, code := range []abi.Status{abi.NotSupported, abi.FunctionNotFound, abi.InvalidArgument} {
			t.Run(tc.field+"/"+code.String(), func(t *testing.T) {
				fl := systemFake()
				tc.wire(fl, code)
				lib := newLibrary(fl)
				t.Cleanup(func() { _ = lib.Close() })
				info, err := lib.Describe()
				if err != nil {
					t.Fatalf("Describe: %v", err)
				}
				if !slices.Contains(info.Unsupported, tc.field) {
					t.Errorf("Unsupported %v missing %s", info.Unsupported, tc.field)
				}
				tc.check(t, info)
				if info.DriverVersion != "1.2.3" || info.DeviceCount != 2 {
					t.Errorf("required fields lost: %+v", info)
				}
			})
		}
	}
}

func TestLibraryDescribeRequiredError(t *testing.T) {
	cases := []struct {
		name string
		wire func(*hgmtest.Library)
	}{
		{"DriverVersion", func(fl *hgmtest.Library) {
			fl.SystemGetDriverVersionFunc = func() (string, abi.Status) { return "", abi.DeviceLost }
		}},
		{"Version", func(fl *hgmtest.Library) {
			fl.SystemGetHGMLVersionFunc = func() (string, abi.Status) { return "", abi.DeviceLost }
		}},
		{"DeviceCount", func(fl *hgmtest.Library) {
			fl.DeviceGetCountFunc = func() (int, abi.Status) { return 0, abi.DeviceLost }
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fl := systemFake()
			tc.wire(fl)
			lib := newLibrary(fl)
			t.Cleanup(func() { _ = lib.Close() })
			info, err := lib.Describe()
			if !errors.Is(err, ErrDeviceLost) {
				t.Fatalf("Describe error = %v, want ErrDeviceLost", err)
			}
			if !reflect.DeepEqual(info, SystemInfo{}) {
				t.Errorf("info = %+v, want zero", info)
			}
		})
	}
}

// TestLibraryDescribeRequiredInvalidArgument pins that InvalidArgument on a
// required field still fails the whole call: only optional fields degrade.
func TestLibraryDescribeRequiredInvalidArgument(t *testing.T) {
	cases := []struct {
		name string
		wire func(*hgmtest.Library)
	}{
		{"DriverVersion", func(fl *hgmtest.Library) {
			fl.SystemGetDriverVersionFunc = func() (string, abi.Status) { return "", abi.InvalidArgument }
		}},
		{"Version", func(fl *hgmtest.Library) {
			fl.SystemGetHGMLVersionFunc = func() (string, abi.Status) { return "", abi.InvalidArgument }
		}},
		{"DeviceCount", func(fl *hgmtest.Library) {
			fl.DeviceGetCountFunc = func() (int, abi.Status) { return 0, abi.InvalidArgument }
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fl := systemFake()
			tc.wire(fl)
			lib := newLibrary(fl)
			t.Cleanup(func() { _ = lib.Close() })
			info, err := lib.Describe()
			if !errors.Is(err, &Error{Code: InvalidArgument}) {
				t.Fatalf("Describe error = %v, want InvalidArgument", err)
			}
			if !reflect.DeepEqual(info, SystemInfo{}) {
				t.Errorf("info = %+v, want zero", info)
			}
		})
	}
}

func TestLibraryDescribeHardOptionalError(t *testing.T) {
	fl := systemFake()
	fl.SystemGetHicVersionFunc = func() ([]abi.HwbcEntry, abi.Status) { return nil, abi.NoPermission }
	lib := newLibrary(fl)
	t.Cleanup(func() { _ = lib.Close() })
	if _, err := lib.Describe(); !errors.Is(err, ErrPermission) {
		t.Fatalf("Describe error = %v, want ErrPermission", err)
	}
}

func TestLibraryDescribeAfterClose(t *testing.T) {
	lib := newLibrary(systemFake())
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.Describe(); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("Describe after Close = %v, want ErrNotInitialized", err)
	}
}
