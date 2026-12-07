# Security Policy

## Supported versions

Security fixes are applied to the latest released version. Once formal releases are
published, please run a recent release; until then, build from the default branch.

| Version | Supported |
|---|---|
| latest release (or default branch before the first release) | ✅ |
| older releases | ❌ |

## Reporting a vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Instead, report them privately to the maintainers via
[GitHub security advisories](https://github.com/flytiger-eco/go-hgml/security/advisories/new)
("Report a vulnerability"). Include:

- A description of the issue and its impact.
- Steps to reproduce or a proof of concept.
- Affected versions and any known mitigations.

We will acknowledge your report promptly and work with you on a fix and coordinated
disclosure. Please give us a reasonable time to address the issue before public disclosure.

## Scope notes

go-hgml is a library: it loads `libhgml.so` (which depends on `libuki.so`) with `dlopen` at
run time and issues management queries against SAIL devices on the host. It does not open
network listeners or manage credentials itself. When evaluating reports, consider this
embedding model — for example, unsafe handling of library search paths or untrusted input
crossing the cgo boundary. Issues in the native T-Head libraries or in third-party
dependencies should be reported upstream where appropriate.
