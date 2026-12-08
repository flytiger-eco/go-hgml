# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

Initial open-source release of go-hgml: a redesigned Go SDK for the T-Head SAIL HGML
management library (`libhgml.so`). The module has no tagged release yet, so this
restructure is a clean, breaking break from the earlier pre-release layout: the former
two-package split (a low-level binding plus a separate high-level helper package) is
consolidated into a raw/product split before the first tag.

### Added

- **Raw/product split.** `abi/` is a faithful, code-based 1:1 binding to the HGML ABI
  (`(T, Status)`, opaque handles, ABI-versioned names) for power users. `pkg/hgml` is
  the error-based product layer with SAIL-domain vocabulary and a single entry point,
  `hgml.Open(...Option) (*Library, error)`.
- **Idiomatic error model.** The product returns `(T, error)` with `nil` on success.
  Failures are `*hgml.Error` values matchable via `errors.Is` against sentinels
  (`ErrNotSupported`, `ErrPermission`, `ErrNotFound`, `ErrTimeout`, `ErrDeviceLost`,
  `ErrSymbolMissing`, `ErrLibraryNotFound`, `ErrResetRequired`, `ErrNotInitialized`);
  `hgml.StatusOf` recovers the underlying status code. In the raw layer `Status` is a
  code (`fmt.Stringer`), not an `error`, and `Status.Err()` is `nil` iff OK.
- **SAIL-domain naming.** The card is `Device`; MIG instances are `Slice`/`ComputeSlice`;
  units are `Chassis`; identity uses `Brand`/`BrandZhenwu`,
  `Architecture`/`ArchZhenwu`, `HGGCCapability`, `ICNLink`, `C2C`, `Inforom` and
  `Fabric`. Noun accessors (`Memory`, `Usage`, `Temperature`, `PowerUsage`, `Clock`,
  `PCI`, `ECCMode`, `ComputeProcesses`) and verb mutators (`SetPowerLimit`,
  `SetPersistenceMode`, `SetMIGMode`, `CreateSlice`); ABI version suffixes are hidden.
- **Broad coverage.** All 331 documented symbols (exported by `libhgml.so` and declared
  in the SDK header) are bound. The 19 undocumented exports are tracked but excluded
  and documented as deferred until authoritative T-Head declarations are available
  (specific interfaces not enumerated).
- **Composed APIs.** Device snapshots `dev.Describe()`/`dev.Metrics()`, a system-wide
  `Describe()` (`SystemInfo`), MIG enumeration (`dev.AllSlices()`, `dev.MIGDevices()`,
  `lib.MIGDevices()`), and topology aggregation (`TopologyMatrix`, `NearestGroups`,
  `P2PMatrix`, `lib.DevicesOnCPU`), plus ICN link enumeration (`dev.ICNLinks()`)
  and aggregation (`dev.ICNSummary()`).
- **Field-value telemetry and ICN counters.** `dev.FieldValues()` and
  `dev.FieldValuesForScope()` expose bulk HGML field-value samples with each
  sample's own status preserved; `dev.ICNCounters()` sums the scope-aware
  per-link ICN packet, byte and error counters into device-wide totals (raw
  counts, no unit scaling), bounded by the present links. The `gpm` package
  exports the full GPM metric ID enum (cache hit rates, decoder/JPEG/OFA
  utilization and per-link ICN throughput) guarded by a header-parity test, and
  `events.LastXID()` is a thin, stateless one-shot XID critical-error poll. The
  raw `abi.Device` seam gains `GetFieldValues`/`GetFieldValuesForScope`; external
  implementers of that interface must add them (source-breaking, pre-first-tag).
- **Supporting packages.** `host/` (Linux sysfs NUMA/CPU topology), `hgmtest/`
  (function-field test doubles), and capability-gated domain subpackages `vgpu/`,
  `gpm/`, `cc/`, `events/`.
- **Lifecycle safety.** Reference-counted, serialized `Open`/`Close`; per-instance
  idempotent `Close`; handles carry a generation token so use after the final `Close`
  returns `ErrNotInitialized` instead of a dangling C call.
- Community documentation: contributing guide, code of conduct, security policy,
  governance, and issue/pull request templates.

### Changed (breaking)

- Single entry point `hgml.Open` replaces the former `New` + `Init` flow; device
  resolution uses a typed identifier (`hgml.Index`/`UUID`/`Serial`/`PCI`).
- Result codes no longer implement `error`: the product returns plain `error` values
  (`nil` on success) and the raw layer returns `abi.Status` codes.
- Runtime loading uses `dlopen` with `RTLD_LOCAL|RTLD_NOW`; building and unit-testing
  require neither the native libraries nor SAIL hardware.

### Removed

- The former separate high-level helper package, merged into `pkg/hgml`: its
  device/info/topology helpers are now product methods and composed APIs, and its sysfs
  utilities moved to `host/`.
- The former function-field mock package, replaced by `hgmtest/`.
- The standalone design document (`docs/design.md`).

### Fixed

- ABI provenance wording is unified across `abi/` sources, the parity generator
  and the golden manifest: verification is described against the T-Head SAIL SDK
  and the real `libhgml.so` exports.

- Use-after-`dlclose`: all resolved symbol pointers are reset on failed load/unload, so
  no dangling pointer survives an unload.
- Constructors return a `nil` handle on any non-OK status (including the MIG
  constructors), preventing use of partially-initialized handles.
- Constant and version-word parity with the SDK header (e.g. ICN max links 32, MIG
  profile count `0x55`, slice-profile values), asserted by a fidelity guard.
- Driver-model enum aligned with the SDK reference: `HGML_DRIVER_LINUX` (`0xff`)
  replaces the Windows-only `WDDM`/`WDM` artifacts (`DriverLinux` constant).
- ABI parity manifest now covers every bound struct/union layout (66 structs),
  including thermal settings, dynamic P-state info, the field-value union and the
  vGPU scheduler parameter unions; `hgmlValue_t` gains the authoritative `usVal`
  member (sizeof unchanged) and the unused `hgmlOverclockingMode_t` declaration is
  removed.
- Corrected C type-name doc citations and removed stale references to the deleted
  `pkg/hgml/mock` and `pkg/hgmlib` packages (lint config, contributing guide,
  issue/PR templates).

### Security / licensing

- `abi/hgml.h` is an independent clean-room Apache-2.0 reproduction. ABI facts are
  verified against the T-Head SAIL SDK and the real `libhgml.so` exports; no proprietary
  header text is redistributed. A committed golden manifest (constants and struct
  sizes/offsets) lets hardware-free CI check ABI parity.

[Unreleased]: https://github.com/flytiger-eco/go-hgml/commits/HEAD
