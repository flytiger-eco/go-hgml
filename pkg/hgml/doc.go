/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Package hgml provides Go bindings for the T-Head SAIL HGML management library
// (libhgml.so), the management interface for PPU devices. It is a header-driven
// binding: struct layouts and function signatures match the shipped shared
// object, and symbols are resolved at run time with dlopen. Building and
// unit-testing the package require neither the native library nor PPU hardware;
// both are needed only when the binary runs on a PPU node.
//
// # Lifecycle
//
// Open loads libhgml.so and initializes HGML, returning a Library reference;
// Close releases it. HGML is loaded and initialized once per process: the first
// Open performs the load/init and each Open adds a reference; the final Close
// shuts HGML down and unloads the library. Close is idempotent per instance, and
// any handle used after the final Close returns ErrNotInitialized. WithLibrary
// overrides the dlopen path and WithInitFlags overrides the init flags; both
// apply only to the first Open in the process.
//
//	lib, err := hgml.Open()
//	if err != nil {
//	    log.Fatal(err) // classifiable with errors.Is, e.g. ErrLibraryNotFound
//	}
//	defer lib.Close()
//	devs, err := lib.Devices()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for i, dev := range devs {
//	    mem, err := dev.Memory()
//	    if err != nil {
//	        log.Fatal(err)
//	    }
//	    log.Printf("device %d: %d/%d bytes", i, mem.Used, mem.Total)
//	}
//
// # Handles
//
// Library covers lifecycle, system queries and enumeration: Device resolves a
// DeviceID (built with Index, UUID, Serial or PCI) to a Device; Devices enumerates
// all devices; Chassis and ChassisCount address chassis units. Device is the
// anchor handle for a whole card or a MIG device, with accessors grouped by domain
// (identity, memory, thermal, power, clocks, PCI, ICN links, topology, ECC,
// processes, MIG and fabric). Slice and ComputeSlice are MIG instance handles and
// ICNLink is a single interconnect-link handle; each is reached from its parent
// handle. Every accessor is a noun and every mutator a verb.
//
// # Errors
//
// Every call returns an error that is nil on success. Failures are *Error values
// carrying the operation, an optional device descriptor and the underlying Status
// code. Classify them with errors.Is against the package sentinels
// (ErrNotSupported, ErrDeviceLost, ErrPermission, ...), recover the full *Error
// with errors.As, or extract the raw code with StatusOf. Status itself is a plain
// code, not an error: OK (zero) means success.
//
// # Composed APIs
//
// Beyond the one-query-per-call accessors, the package offers one-shot snapshots
// and aggregations. Device.Describe (DeviceInfo) and Device.Metrics (Metrics)
// collect identity/resource and monitoring state in a single call; Library.Describe
// (SystemInfo) collects system-wide versions and counts. Optional fields degrade
// gracefully: a NotSupported or FunctionNotFound query leaves the field at its zero
// value and records its name in Unsupported, while any other error fails the whole
// call. Device.AllSlices and Device/Library.MIGDevices enumerate MIG instances
// across the full profile set; Device.ICNSummary aggregates ICN link state.
// TopologyMatrix, NearestGroups and P2PMatrix aggregate device topology, and
// Device.CommonAncestor, NearestDevices and P2PStatus expose the pairwise queries.
//
// # Consumer interfaces
//
// The device surface is segregated into narrow consumer interfaces (Identity,
// Memory, Thermal, Power, Clocks, PCIDomain, ICN, ECC, Processes, MIG, Fabric).
// *Device implements all of them; depend on the interface you need rather than
// *Device, and implement them by embedding *Device rather than reimplementing the
// set, since new methods may be added over time.
//
// # Testing without hardware
//
// The raw ABI is an interface (abi.Interface) with function-field test doubles in
// the hgmtest package. Tests inject a fake backend through the unexported
// newLibrary seam to exercise the whole product surface without libhgml.so or PPU
// hardware. See the hgmtest package for the doubles.
package hgml
