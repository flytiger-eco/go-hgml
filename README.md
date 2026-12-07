# go-hgml

Go SDK for the **T-Head SAIL HGML** management library (`libhgml.so`) — the
management interface for SAIL accelerators. `go-hgml` is a standalone,
header-driven binding with a distinctive SAIL-domain API, idiomatic Go error
handling, and composed helpers for everyday device management.

The SDK is split into two clearly separated layers:

- **Product** (`pkg/hgml`) — the recommended entry point. Error-based
  (`(T, error)`, `nil` on success), SAIL-domain vocabulary, one entry point
  (`hgml.Open`), and composed APIs such as `Describe`, `Metrics`, MIG
  enumeration and topology aggregation.
- **Raw** (`abi/`) — a faithful, code-based 1:1 binding to the HGML ABI for
  power users. Calls return `(T, abi.Status)`; `Status` is a code, not an
  `error`.

Supporting packages: `host/` (Linux sysfs NUMA/CPU topology), `hgmtest/`
(test doubles), and capability-gated domain subpackages (`vgpu/`, `gpm/`,
`cc/`, `events/`).

## Features

- **One entry point.** `hgml.Open(...Option) (*Library, error)` loads and
  initializes the library; `lib.Devices()` and `lib.Device(hgml.Index(0))`
  resolve `*Device` handles.
- **Idiomatic errors.** The product returns `(T, error)` with `nil` on
  success. Failures are `*hgml.Error` values matchable with `errors.Is`
  against sentinels such as `hgml.ErrNotSupported`; `hgml.StatusOf` recovers
  the underlying HGML status code.
- **Header-driven fidelity.** The C declarations are vendored as a clean-room
  Apache-2.0 header (`abi/hgml.h`); struct layouts, constants and signatures
  are verified against the T-Head SAIL SDK and the real `libhgml.so` exports.
- **Runtime loading.** `libhgml.so` (and its dependency `libuki.so`) are loaded
  with `dlopen` at run time. Building and unit-testing require **neither** the
  native libraries **nor** SAIL hardware — only Go and a C toolchain.
- **Broad coverage.** All **331 documented symbols** (exported by
  `libhgml.so` *and* declared in the SDK header) are bound. Undocumented
  exports are tracked but deliberately excluded — see
  [Coverage](#coverage--deferred-apis).
- **SAIL identity.** First-class vocabulary for SAIL hardware: `Slice` /
  `ComputeSlice` (MIG instances), `Chassis`, `Brand`, `Architecture`,
  `HGGCCapability`, `ICNLink`, `C2C`, `Inforom`, and `Fabric`.
- **Composed helpers.** One-shot snapshots (`Describe`, `Metrics`), MIG
  enumeration (`AllSlices`, `MIGDevices`) and topology aggregation
  (`TopologyMatrix`, `NearestGroups`, `P2PMatrix`, `DevicesOnCPU`).
- **Graceful degradation.** Optional symbols and platform-specific features
  surface `ErrNotSupported` / `ErrSymbolMissing` instead of breaking
  enumeration or unrelated queries.
- **Hardware-free testing.** `hgmtest/` provides function-field test doubles of
  the raw `abi` interfaces, used by this repository's own tests (through an
  unexported seam) to exercise the product layer without a SAIL. It is not a
  public injection API: `hgml.Open` exposes no injection option, and the doubles
  implement the `abi` interfaces, not the product's consumer-facing interfaces.
  To test your own logic hardware-free, mock the exported `pkg/hgml` interfaces.

## Package layout

```text
github.com/flytiger-eco/go-hgml
├── pkg/hgml/        Product: error-based, SAIL vocabulary, composed APIs
├── abi/             Raw: code-based 1:1 ABI binding (Status, opaque handles)
├── host/            Linux sysfs NUMA node / CPU list utilities
├── hgmtest/         Function-field test doubles (fakes)
├── internal/query/  Shared queryCount retry/clamp helpers
└── vgpu/ gpm/ cc/ events/   Optional capability-gated domain subpackages
```

| Layer | Package | Style | Surface |
|---|---|---|---|
| Product | `pkg/hgml` | `(T, error)` | `Library`, `Device`, `Slice`, `ComputeSlice`, `Chassis`, composed APIs |
| Raw | `abi` | `(T, Status)` | 1:1 ABI bindings, opaque handles, ABI-versioned names |
| Host | `host` | `(T, error)` | NUMA node, CPU list from PCI sysfs |
| Test | `hgmtest` | — | Function-field fakes of the raw ABI interfaces |
| Domains | `vgpu` `gpm` `cc` `events` | `(T, error)` | Capability-gated optional features |

## Installation

```bash
go get github.com/flytiger-eco/go-hgml
```

Requirements:

- **Go 1.27+** and `CGO_ENABLED=1` (a C toolchain is needed for cgo).
- At **run time** on a SAIL node: `libhgml.so` and `libuki.so` on the loader
  search path (`LD_LIBRARY_PATH`, ldconfig cache, …), or an explicit path via
  `hgml.WithLibrary`.

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/flytiger-eco/go-hgml/pkg/hgml"
)

func main() {
	lib, err := hgml.Open() // or hgml.Open(hgml.WithLibrary("/path/libhgml.so"))
	if err != nil {
		log.Fatal(err)
	}
	defer lib.Close()

	devs, err := lib.Devices()
	if err != nil {
		log.Fatal(err)
	}
	for _, dev := range devs {
		name, err := dev.Name()
		if err != nil {
			log.Fatal(err)
		}
		mem, err := dev.Memory()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %d/%d bytes used\n", name, mem.Used, mem.Total)
	}
}
```

### Resolving a single device

`lib.Device` accepts a typed identifier — index, UUID, serial or PCI bus ID:

```go
dev, err := lib.Device(hgml.Index(0))
// dev, err := lib.Device(hgml.UUID("GPU-11d40300-0510-0714-0000-000000000000"))
// dev, err := lib.Device(hgml.PCI("0000:00:00.0"))
if err != nil {
	log.Fatal(err)
}
```

### Lifecycle

`Open`/`Close` are reference-counted and serialized process-wide: the first
`Open` loads and initializes the library, and the last `Close` shuts it down
and unloads it. `Close` is idempotent per instance, and using a handle after
the final `Close` returns `hgml.ErrNotInitialized` rather than making a
dangling C call. Initialization flags are available via
`hgml.Open(hgml.WithInitFlags(hgml.InitNoGPUs | hgml.InitNoAttach))`.

## Error model

The product layer returns `(T, error)`; **success is a `nil` error**. Failures
are `*hgml.Error` values carrying the operation, device and underlying code,
and they match sentinels with `errors.Is`:

```go
temp, err := dev.Temperature(hgml.TempSensorGPU)
switch {
case errors.Is(err, hgml.ErrNotSupported):
	// Sensor not available on this platform — skip it.
case err != nil:
	return err
default:
	fmt.Println("temperature:", temp)
}
```

Sentinels include `ErrNotSupported`, `ErrPermission`, `ErrNotFound`,
`ErrTimeout`, `ErrDeviceLost`, `ErrSymbolMissing`, `ErrLibraryNotFound`,
`ErrResetRequired` and `ErrNotInitialized`. To inspect the raw HGML status
behind an error, use `StatusOf`:

```go
if code, ok := hgml.StatusOf(err); ok {
	fmt.Println("HGML status:", code)
}
```

In the **raw** layer a call returns `(T, abi.Status)`. `Status` is a
`fmt.Stringer`, **not** an `error`; `Status.Err()` returns `nil` if and only if
the code is OK. This keeps "success" from ever being a non-nil error.

## Naming conventions

The product API uses SAIL hardware terms, with the accelerator card anchored as
`Device`:

- **SAIL vocabulary.** MIG instances are `Slice` / `ComputeSlice`; units are
  `Chassis`; identity uses `Brand` (`BrandZhenwu`), `Architecture`
  (`ArchZhenwu`), `HGGCCapability`, `ICNLink`, `C2C`, `Inforom` and
  `Fabric`.
- **Noun accessors** (no `Get` prefix): `UUID()`, `Name()`, `Serial()`,
  `Memory()`, `Usage()`, `Temperature()`, `PowerUsage()`, `Clock()`, `PCI()`,
  `ECCMode()`, `ComputeProcesses()`.
- **Verb mutators:** `SetPowerLimit()`, `SetPersistenceMode()`,
  `SetMIGMode()`, `CreateSlice()`. A few further mutators follow the same
  convention but are deferred (see [Coverage](#coverage--deferred-apis)).
- **Hidden ABI versions.** Go names carry no `_v2`/`V` suffixes; the binding
  selects the modern symbol internally. Go initialisms are used throughout
  (PCI, UUID, ID, CPU, NUMA, ECC, ICN, HGGC, MIG).
- **Traceable docs.** Raw ABI method doc comments cite the C symbol they bind;
  composed product helpers document their behavior rather than a single symbol.

## Composed APIs

Beyond single-query accessors, the product provides aggregated helpers:

| Scope | Method | Result |
|---|---|---|
| Device | `dev.Describe()` | `DeviceInfo` — one-shot identity/memory/usage/thermal/power/clocks/PCI/ECC/fabric/ICN snapshot |
| Device | `dev.Metrics()` | `Metrics` — lightweight usage/memory/power/temperature/clocks/PCIe sample for periodic scraping |
| Library | `lib.Describe()` | `SystemInfo` — driver/HGGC/HIC versions, device count, chassis summary |
| Device | `dev.AllSlices()` | Enumerate MIG slices across the full discrete profile set |
| Device / Library | `dev.MIGDevices()` / `lib.MIGDevices()` | MIG device handles ready for query |
| Topology | `hgml.TopologyMatrix(devs)` | N×N common-ancestor levels |
| Topology | `hgml.NearestGroups(devs, level)` | `[][]int` groups of indices at a closeness level |
| Topology | `hgml.P2PMatrix(devs, cap)` | N×N peer-to-peer capability matrix |
| Topology | `lib.DevicesOnCPU(cpu)` | Devices attached to a CPU/NUMA node |
| Interconnect | `dev.ICNSummary()` | Aggregated ICN link state (`dev.ICNLinks()` returns per-link handles) |

Optional fields in `Describe` degrade gracefully: unsupported queries yield
zero values plus a flag rather than failing the whole snapshot.

```go
info, err := dev.Describe()
if err != nil {
	return err
}
fmt.Printf("%s (%s): %d/%d bytes used\n",
	info.Name, info.UUID, info.Memory.Used, info.Memory.Total)

groups, err := hgml.NearestGroups(devs, hgml.TopologyNode)
if err != nil {
	return err
}
fmt.Println("NUMA-local device groups:", groups)
```

### ICN interconnect

```go
links, err := dev.ICNLinks()
if err != nil {
	return err
}
for _, l := range links {
	up, err := l.Up()
	if err != nil {
		return err
	}
	fmt.Printf("ICN link: up=%v\n", up)
}
```

## Raw ABI layer (power users)

Import `abi/` when you need the unfiltered, code-based ABI — for example to
reach symbols or versioned variants the product does not surface. The raw
layer keeps ABI-versioned names and opaque handles, and returns codes:

```go
import "github.com/flytiger-eco/go-hgml/abi"

// mem, status := rawDev.GetMemoryInfoV2()
// if err := status.Err(); err != nil { // status is a code, not an error
//     return err
// }
```

Most applications should use `pkg/hgml`; the raw layer is intended for
advanced tooling that needs exact ABI control.

## Host topology and test doubles

- **`host/`** reads the kernel's PCI sysfs to fill gaps HGML does not expose
  directly (NUMA node and CPU list for a device). The product also surfaces
  `dev.CPUAffinity()`, `dev.NUMAAffinity(scope)` and `dev.CPUs()` (decoded `[]int`),
  sizing buffers from the host and retrying on insufficient size.
- **`hgmtest/`** provides function-field fakes of the raw `abi` interfaces
  (`abi.Device` and friends) for this repository's internal tests. The seam that
  accepts a fake is unexported and `hgml.Open` has no injection option, so this
  is not a public injection API; the fakes do not implement the consumer-facing
  domain interfaces (those are implemented by `*hgml.Device`). Consumers should
  mock the exported `pkg/hgml` interfaces for hardware-free tests of their own
  logic.

## Coverage & deferred APIs

The binding targets the intersection of what the shipped library **exports**
and what the SDK header **declares**:

- **331 documented symbols** are bound (exported ∩ declared).
- **19 undocumented exports** are tracked but **excluded** — they have no
  authoritative public declaration, so binding them by guessed signatures would
  risk ABI mismatch. They are **deferred** and documented as unavailable until
  T-Head supplies authoritative declarations; the specific interfaces are not
  enumerated here.
- The clean-room header reproduces exactly export ∩ declared (the bound set).
  API-13-only symbols the current library does not export are intentionally not
  reproduced; a future library upgrade is a deliberate re-diff, not a silent break.

A fidelity guard asserts that every bound symbol is exported and declared,
that exported constants match the header, that constructors return `nil` on
error, and that version words are set correctly.

## Testing

Hardware-free unit tests run anywhere with a C toolchain:

```bash
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet ./...
CGO_ENABLED=1 go test ./...
```

The product layer is tested against `hgmtest/` raw-ABI fakes via an unexported
seam (consumers mock the exported product interfaces instead), and a committed golden
manifest (constant values and struct sizes/offsets) lets CI check ABI parity
without the native library or hardware. The binding is additionally verified
on real SAIL hardware with a read-only probe (`cmd/hgml-verify`) that exercises
the surface and emits JSON for manual cross-checking against `ppu-smi`.

## Platform notes

The SDK reports exactly what the loaded library returns. On some SAIL platforms
certain device-management features (fan speed, performance state, accounting,
some MIG profiles, fabric, …) return `ErrNotSupported`; this is expected and
surfaced faithfully. ICN link state, HGGC compute capability, system topology
and P2P status are exercised on real hardware.

## ABI fidelity & license

`abi/hgml.h` is an **independent clean-room reproduction** licensed under
Apache-2.0. ABI facts (constants, struct layouts, signatures) are verified
against the T-Head SAIL SDK and the real `libhgml.so` exports; no proprietary
header text is redistributed.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Please follow our
[Code of Conduct](CODE_OF_CONDUCT.md) and report security issues via
[SECURITY.md](SECURITY.md).

## Contact

- Questions, bugs and feature requests:
  [GitHub issues](https://github.com/flytiger-eco/go-hgml/issues).
- Security reports: use the private channel in [SECURITY.md](SECURITY.md).
- Maintainers and decision process: the `flytiger-eco` organization, see
  [GOVERNANCE.md](GOVERNANCE.md).

## License

Apache License 2.0 — see [LICENSE](LICENSE).
