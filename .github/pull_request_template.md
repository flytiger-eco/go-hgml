## Summary

What does this pull request change, and why?

## Related issues

Link any related issue (e.g. `Fixes #123`).

## Verification

How did you verify the change? Check what you ran locally:

- [ ] `CGO_ENABLED=1 go build ./...`
- [ ] `CGO_ENABLED=1 go vet ./...`
- [ ] `CGO_ENABLED=1 go test -race -count=1 ./...`
- [ ] `golangci-lint run ./...` (v2)

If the change affects runtime behavior on real devices, note whether you verified it on a
SAIL node; hardware access is not required to contribute.

## Checklist

- [ ] Commits are signed off (`git commit -s`, [DCO](https://developercertificate.org/)).
- [ ] New source files carry the Apache-2.0 license header.
- [ ] Comments and documentation are in English; exported symbols have doc comments.
- [ ] New logic has table-driven tests using `hgmtest`; no hardware or native
      libraries are needed to run them.
- [ ] Documentation and `CHANGELOG.md` updated where relevant.
