# Governance

This document describes how the go-hgml project is run. It is intentionally lightweight:
go-hgml is a small library, and we prefer simple, transparent processes over formal
structures. It may evolve as the community grows.

## Roles

- **Contributors** — anyone who reports issues, reviews pull requests, improves
  documentation, or submits code. No formal membership is required; contributions are
  certified with the [Developer Certificate of Origin](https://developercertificate.org/)
  (see [CONTRIBUTING.md](CONTRIBUTING.md)).
- **Maintainers** — contributors with write access to the repository under the
  `flytiger-eco` organization. Maintainers review and merge pull requests, triage issues,
  cut releases, and handle security and conduct reports.

## Decision making

- Routine changes (bug fixes, tests, documentation) are decided in pull request review;
  approval from one maintainer other than the author is sufficient to merge.
- Changes to the public API, the vendored `hgml.h`, supported Go versions, or the project's
  direction are discussed in a GitHub issue first. Maintainers aim for consensus; if
  consensus cannot be reached, a simple majority of active maintainers decides.
- Technical discussion happens in public issues and pull requests. Security and conduct
  reports are handled privately as described in [SECURITY.md](SECURITY.md) and the
  [Code of Conduct](CODE_OF_CONDUCT.md).

## Becoming a maintainer

Contributors who have landed several quality contributions and show sustained interest in
the project may be invited to become maintainers. Any maintainer can nominate a
contributor; the existing maintainers decide by consensus. There is no fixed quota or
tenure requirement.

Maintainers who are inactive for an extended period may be moved to emeritus status by
consensus of the active maintainers. Emeritus maintainers are welcome back at any time.

## Releases

Maintainers publish releases from the default branch, following
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). Notable changes are recorded in
[CHANGELOG.md](CHANGELOG.md). Because go-hgml binds a native ABI, breaking changes to the
vendored header or to exported Go APIs require a major version bump once the project
reaches 1.0; before then, they must be called out prominently in the changelog.

## Enforcement

Maintainers are responsible for enforcing the [Code of Conduct](CODE_OF_CONDUCT.md) and
follow its enforcement guidelines. Reports about a maintainer are handled by the other
maintainers; conflicts of interest must be disclosed and recused.

## Changes to this document

Changes to this document are made by pull request and approved by the maintainers.
