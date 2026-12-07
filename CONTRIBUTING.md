# Contributing to go-hgml

Thank you for your interest in contributing! This document explains how to set up a
development environment, the coding conventions we enforce, and how to submit changes.

By participating in this project you agree to abide by our
[Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to contribute

- Report bugs and propose features via [GitHub issues](https://github.com/flytiger-eco/go-hgml/issues).
- Improve documentation and examples.
- Submit code changes via pull requests.

For security issues, please follow [SECURITY.md](SECURITY.md) instead of opening a public issue.

## Development setup

Requirements:

- **Go 1.27+** (the module declares `go 1.27.0`).
- A C toolchain (`CGO_ENABLED=1` is required because `pkg/hgml` uses cgo).
- `golangci-lint` v2 for linting.

`pkg/hgml` is a header-driven binding: the C declarations of the management library are
vendored in the repository (`hgml.h`), while `libhgml.so` (which depends on `libuki.so`)
is loaded with `dlopen` at **runtime**. You do **not** need the native libraries — or SAIL
hardware — to build, vet, or test:

```bash
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet ./...
CGO_ENABLED=1 go test -race -count=1 ./...
```

Install and run the linter (it must be built with a Go toolchain at least as new as
`go.mod`; prebuilt releases can lag, so install from source):

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
golangci-lint run ./...
```

## Coding conventions

- **License header**: every source file starts with the Apache-2.0 header:

  ```text
  /*
   * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
   * SPDX-License-Identifier: Apache-2.0
   */
  ```

- **Language**: all comments, doc comments, and documentation are in English.
- **Doc comments**: every exported symbol has a doc comment beginning with its name; every
  package has a package comment.
- **Naming**: follow Go conventions — initialisms such as `ID`/`UUID` are capitalized
  consistently (`GetUUID`, `GetGpuInstanceID`); use CamelCase, not `ALL_CAPS` or
  underscores. HGML status codes follow the same rule (`OK`, `NotSupported`).
- **Formatting**: `gofmt` and `goimports` must be clean.
- **Lint**: `golangci-lint run ./...` should report zero issues.
- **Errors**: in `abi`, every call returns a `Status` code, which is not an `error` —
  check it against `OK` rather than translating it. In the product layer `pkg/hgml`,
  calls return plain errors; wrap with `%w` where callers may need to inspect the cause,
  and check returned errors.
- **Tests**: write table-driven unit tests with the standard `testing` package and run
  them with `-race`. Use the function-field test doubles in `hgmtest` instead of real
  hardware; unit tests must never require the native libraries or a SAIL device. Isolate
  hardware-dependent paths (real `dlopen`, device queries) behind small, mockable helpers
  where practical.

## Submitting changes

1. Fork the repository and create a topic branch from the default branch.
2. Make your change with tests and documentation updates.
3. Ensure `go build`, `go vet`, `go test -race`, and `golangci-lint run` all pass locally.
4. Sign off your commits to certify the [Developer Certificate of Origin](https://developercertificate.org/)
   (`git commit -s`). We use the DCO instead of a CLA.
5. Open a pull request describing the motivation, the change, and how you verified it.
   Link any related issue.

Please run the checks above locally before requesting review. If your change affects
runtime behavior on real devices, note in the pull request whether you were able to
verify it on a SAIL node; hardware access is not required to contribute.

## Reporting bugs

Open an issue with:

- What you expected vs. what happened.
- Steps to reproduce, including the go-hgml version (or commit) and your Go version.
- A minimal code sample or relevant logs. For runtime issues on a SAIL node, include the
  driver and HGML library versions (`SystemGetDriverVersion`, `SystemGetHGMLVersion`) and
  device details when relevant.

## License

This project is licensed under the [Apache License 2.0](LICENSE). By contributing, you agree
that your contributions are licensed under the same terms.
