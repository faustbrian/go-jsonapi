# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's docs.
2. Run `GOWORK=off go test ./...` or the affected package's narrower tests.
3. Preserve unrelated work and generated/corpus provenance.

## Changes

Keep commits focused and conventional. Update every affected changelog with
the behavior and migration impact. Public API changes require compatibility
evidence and documentation. Specification behavior requires a decision record,
fixture coverage, and interoperability evidence.

New direct dependencies and dependency updates must follow the
[dependency governance policy](AGENTS.md#dependencies-and-supply-chain). Package-local
update bots are forbidden; the root policy owns every module and action update.

Specification-backed changes must follow the
[specification governance contract](AGENTS.md#design), update
the affected stable entries in the
[specification decision register](docs/specification-decisions.md), and complete
the Specification Decisions section of the pull request template. An
unresolved interpretation or stale source pin is release-blocking; peer
behavior cannot silently select policy.

Mutation testing is optional and local, not a required PR status.
Confirmed behavioral or security defects still require a focused regression
and repair; retain reviewed narrow equivalent/invalid-mutant dispositions.

Do not add machine-specific paths, bypass flags, broad mutation exclusions, or
aggregate quality metrics that hide a failing package.

## Verification

Standalone `GOWORK=off go test ./...` runs deterministic tests, fuzz seeds and
saved corpus regressions without sibling checkouts. The optional checked-in
workspace contains only this repository and its intentional interoperability
module. Neither module declares required services, build tags or test tags.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race`, the
glippy lint configured in `.glippy.toml`, govulncheck and gosec. Tool versions
are pinned in `tools/go.mod`, so the Go toolchain is the only prerequisite.
Run one step with `scripts/check.sh test` (or `vet`, `lint`, `vuln`, `gosec`).
`API_BASE=<commit> scripts/check.sh api` fails on incompatible API changes
since that commit; CI runs it against the pull request's base.

`scripts/check.sh` also runs the `interoperability` module's tests against the
root at the same commit; that module is excluded from the API check, as
before. CI also runs a 2s fuzz smoke for each of the ten root fuzz targets.
Select one target for short active exploration:

```bash
GOWORK=off GOMAXPROCS=2 go test -run '^$' -fuzz '^FuzzUnmarshal$' -fuzztime=2s -parallel=1 -timeout=2m .
```

glippy accepts the existing findings recorded in each module's `.glippy-baseline.json`; new
findings fail. Fix a finding, or suppress it inline with
`//glippy:ignore <rule> <reason>`. Regenerate the baseline after fixing
findings with:

```bash
GOWORK=off go tool -modfile=tools/go.mod glippy lint --config=.glippy.toml --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

Protocol, codec ownership, callback and Atomic transaction changes retain their
affected conformance, concurrency, cancellation/rollback, compatibility and
direct-consumer checks. Use `make interoperability` for relevant maintained-peer
decisions; it tests the owned nested module without adding peer dependencies to
the public module. Existing fixtures and independent specification policy remain
authoritative. Report unavailable, skipped and failed boundaries honestly; see
[releasing](docs/releasing.md) for the release boundary.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
