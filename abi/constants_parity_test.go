/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

import "testing"

// TestGoConstantParity guards that every Go-exposed ABI constant equals the
// clean-room header macro / enum value (header parity). It needs no hardware.
func TestGoConstantParity(t *testing.T) {
	gov := map[string]int64{
		"OK":                       int64(OK),
		"Uninitialized":            int64(Uninitialized),
		"InvalidArgument":          int64(InvalidArgument),
		"NotSupported":             int64(NotSupported),
		"NoPermission":             int64(NoPermission),
		"AlreadyInitialized":       int64(AlreadyInitialized),
		"NotFound":                 int64(NotFound),
		"InsufficientSize":         int64(InsufficientSize),
		"InsufficientPower":        int64(InsufficientPower),
		"DriverNotLoaded":          int64(DriverNotLoaded),
		"Timeout":                  int64(Timeout),
		"IrqIssue":                 int64(IrqIssue),
		"LibraryNotFound":          int64(LibraryNotFound),
		"FunctionNotFound":         int64(FunctionNotFound),
		"CorruptedInforom":         int64(CorruptedInforom),
		"DeviceLost":               int64(DeviceLost),
		"ResetRequired":            int64(ResetRequired),
		"OperatingSystem":          int64(OperatingSystem),
		"LibRmVersionMismatch":     int64(LibRmVersionMismatch),
		"InUse":                    int64(InUse),
		"Memory":                   int64(Memory),
		"NoData":                   int64(NoData),
		"VgpuEccNotSupported":      int64(VgpuEccNotSupported),
		"InsufficientResources":    int64(InsufficientResources),
		"FreqNotSupported":         int64(FreqNotSupported),
		"ArgumentVersionMismatch":  int64(ArgumentVersionMismatch),
		"Deprecated":               int64(Deprecated),
		"NotReady":                 int64(NotReady),
		"DeviceNotFound":           int64(DeviceNotFound),
		"Unknown":                  int64(Unknown),
		"Slice1":                   int64(Slice1),
		"Slice2":                   int64(Slice2),
		"Slice3":                   int64(Slice3),
		"Slice4":                   int64(Slice4),
		"Slice7":                   int64(Slice7),
		"Slice8":                   int64(Slice8),
		"Slice6":                   int64(Slice6),
		"Slice1Rev1":               int64(Slice1Rev1),
		"Slice2Rev1":               int64(Slice2Rev1),
		"Slice1Rev2":               int64(Slice1Rev2),
		"Slice1GFX":                int64(Slice1GFX),
		"Slice2GFX":                int64(Slice2GFX),
		"Slice4GFX":                int64(Slice4GFX),
		"Slice1NoME":               int64(Slice1NoME),
		"Slice2NoME":               int64(Slice2NoME),
		"Slice1AllME":              int64(Slice1AllME),
		"Slice2AllME":              int64(Slice2AllME),
		"Slice2CE":                 int64(Slice2CE),
		"Slice4CE":                 int64(Slice4CE),
		"Slice8CE":                 int64(Slice8CE),
		"Slice16CE":                int64(Slice16CE),
		"Slice14CE":                int64(Slice14CE),
		"SliceProfileCount":        int64(SliceProfileCount),
		"ComputeSlice1":            int64(ComputeSlice1),
		"ComputeSlice2":            int64(ComputeSlice2),
		"ComputeSlice3":            int64(ComputeSlice3),
		"ComputeSlice4":            int64(ComputeSlice4),
		"ComputeSlice7":            int64(ComputeSlice7),
		"ComputeSlice8":            int64(ComputeSlice8),
		"ComputeSlice6":            int64(ComputeSlice6),
		"ComputeSlice1Rev1":        int64(ComputeSlice1Rev1),
		"ComputeSlice1CU":          int64(ComputeSlice1CU),
		"ComputeSlice2CU":          int64(ComputeSlice2CU),
		"ComputeSlice3CU":          int64(ComputeSlice3CU),
		"ComputeSlice1CE":          int64(ComputeSlice1CE),
		"ComputeSlice2CE":          int64(ComputeSlice2CE),
		"ComputeSlice3CE":          int64(ComputeSlice3CE),
		"ComputeSlice4CE":          int64(ComputeSlice4CE),
		"ComputeSlice5CE":          int64(ComputeSlice5CE),
		"ComputeSlice6CE":          int64(ComputeSlice6CE),
		"ComputeSlice7CE":          int64(ComputeSlice7CE),
		"ComputeSlice8CE":          int64(ComputeSlice8CE),
		"ComputeSlice9CE":          int64(ComputeSlice9CE),
		"ComputeSlice10CE":         int64(ComputeSlice10CE),
		"ComputeSlice11CE":         int64(ComputeSlice11CE),
		"ComputeSlice12CE":         int64(ComputeSlice12CE),
		"ComputeSlice13CE":         int64(ComputeSlice13CE),
		"ComputeSlice14CE":         int64(ComputeSlice14CE),
		"ComputeSlice15CE":         int64(ComputeSlice15CE),
		"ComputeSlice16CE":         int64(ComputeSlice16CE),
		"ComputeSliceProfileCount": int64(ComputeSliceProfileCount),
		"IcnLinkMaxLinks":          int64(IcnLinkMaxLinks),
		"DriverLinux":              int64(DriverLinux),
		"MigDisable":               int64(MigDisable),
		"MigEnable":                int64(MigEnable),
		"InitNoGPUs":               int64(InitNoGPUs),
		"InitNoAttach":             int64(InitNoAttach),
	}
	cv := headerConstantValues()
	for name, gv := range gov {
		if hv, ok := cv[name]; !ok {
			t.Errorf("constant %s: no header value", name)
		} else if gv != hv {
			t.Errorf("constant %s: Go = %d, header = %d", name, gv, hv)
		}
	}
	t.Logf("verified %d Go constants against header", len(gov))
}
