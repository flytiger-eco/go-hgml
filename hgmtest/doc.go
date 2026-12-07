/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package hgmtest provides function-field test doubles for the raw ABI
// interfaces of github.com/flytiger-eco/go-hgml/abi, so the product layer and
// its consumers can be unit-tested without PPU hardware, cgo or libhgml.
//
// The doubles implement the abi interfaces only; they do not implement the
// product layer's consumer-facing interfaces, and pkg/hgml exposes no public
// injection option (the seam accepting a fake is unexported and used by this
// repository's own tests). Consumers wanting hardware-free tests of their own
// logic should mock the exported pkg/hgml interfaces instead.
//
// Each double mirrors one abi interface: Library (abi.Interface), Device
// (abi.Device), Slice (abi.Slice), ComputeSlice (abi.ComputeSlice), Chassis
// (abi.Chassis) and ICNLink (abi.ICNLink). Every method Foo is backed by an
// exported FooFunc field with the same signature, and calling Foo simply
// calls FooFunc. A test wires exactly the calls it expects:
//
//	lib := hgmtest.NewLibrary()
//	dev := hgmtest.NewDevice()
//	lib.DeviceGetCountFunc = func() (int, abi.Status) { return 1, abi.OK }
//	lib.DeviceGetHandleByIndexFunc = func(int) (abi.Device, abi.Status) { return dev, abi.OK }
//	dev.GetPowerUsageFunc = func() (uint, abi.Status) { return 42000, abi.OK }
//
// A method whose Func field is nil panics with
// "hgmtest: <Type>.<Method>Func not set", so unexpected calls fail loudly
// instead of silently returning zero values. The zero value of every double
// is usable in this strict mode; the NewXxx constructors preset a small,
// documented set of harmless defaults (see each constructor).
//
// The doubles record nothing themselves; wrap a Func closure to count calls
// or capture arguments. They perform no synchronization: set Func fields
// before sharing a double between goroutines, and make a Func safe for
// concurrent use if the code under test calls it concurrently.
package hgmtest
