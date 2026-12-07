---
name: Bug report
about: Report a problem with go-hgml
title: ""
labels: bug
assignees: ""
---

<!-- For security vulnerabilities, do not open a public issue; see SECURITY.md instead. -->

**Describe the bug**
A clear and concise description of what the bug is.

**To reproduce**
Steps to reproduce the behavior, ideally with a minimal code sample.

**Expected behavior**
What you expected to happen.

**Actual behavior**
What happened instead, including the `Return` code or error message and any relevant logs.

**Environment**
- go-hgml version (or commit):
- Go version (`go version`):
- OS / architecture and C toolchain:
- If the issue occurs at run time on a SAIL node: device model, plus driver and HGML
  library versions (`SystemGetDriverVersion`, `SystemGetHGMLVersion`).

Building and unit-testing go-hgml requires neither SAIL hardware nor the native libraries;
hardware details are only needed for runtime issues on a device.

**Additional context**
Anything else that might help (mock setup, library path options, recent changes).
