# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's docs.
2. Run `go test ./...` or the affected package's narrower tests.
3. Inspect direct consumers when changing a public or composition contract.
4. Preserve unrelated work and generated/corpus provenance.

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
the affected stable decision entries, and complete the Specification Decisions
section of the pull request template. An unresolved interpretation or stale
source pin is release-blocking; peer behavior cannot silently select policy.

Mutation testing is optional and local, not a required PR status.
Confirmed behavioral and security defects still require a focused regression
and repair; equivalent/invalid mutants retain reviewed narrow dispositions.

Do not add package-local workflows, permanent replacements, machine-specific
paths, bypass flags, broad mutation exclusions, or aggregate quality metrics
that hide a failing package.

## Verification

Standalone `go test ./...` runs deterministic tests, fuzz seeds and saved corpus
regressions. It needs no sibling checkout or ecosystem goal ledger. Tagged live
PostgreSQL tests are separate from this untagged Go route.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race`, the
glippy lint configured in `.glippy.toml`, govulncheck and gosec. Tests and vet
use the `integration` tag. Tool versions are pinned in `tools/go.mod`, so the
Go toolchain is the only prerequisite. Run one step with
`scripts/check.sh test` (or `vet`, `lint`, `vuln`, `gosec`).
`API_BASE=<commit> scripts/check.sh api` fails on incompatible API changes
since that commit; CI runs it against the pull request's base. CI provides
PostgreSQL, checks the holiday-dataset provenance contract and runs a short
fuzz smoke for each of the eleven fuzz targets. Public API, timezone,
persistence and adapter changes retain their affected compatibility,
integration, corpus and direct-consumer checks.

Short active exploration selects one target:

```bash
GOMAXPROCS=2 go test -run '^$' -fuzz '^FuzzParseDate$' -fuzztime=2s -parallel=1 -timeout=2m .
```

For PostgreSQL changes, use a disposable database and run both the canonical
and retained adapters. Never use a shared or production database:

```bash
POSTGRES_URL='postgres://postgres:postgres@127.0.0.1:5432/calendar?sslmode=disable' \
go test -tags=integration -run '^TestPostgreSQLDateRoundTrip$' -count=1 -timeout=5m ./adapters/postgres ./postgres
```

Before a release, run CI by hand with `release_dry_run` to add the timezone
tests on Linux, macOS and Windows and the PostgreSQL round trips on
PostgreSQL 14 to 18. Report unavailable, skipped and failed boundaries
honestly; a local pass is not hosted-CI or public-release qualification.

glippy accepts the existing findings recorded in `.glippy-baseline.json`; new
findings fail. Fix a finding, or suppress it inline with
`//glippy:ignore <rule> <reason>`. Regenerate the baseline after fixing
findings with:

```bash
GOWORK=off go tool -modfile=tools/go.mod glippy lint --config=.glippy.toml --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
