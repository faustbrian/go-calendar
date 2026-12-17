# Changelog

All notable changes follow Keep a Changelog. The project uses semantic
versioning.

## Unreleased

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, with PostgreSQL as a service container. The
  repository no longer depends on go-library-tools; `.golib.yaml`,
  `modules.json`, `packages.json`, the Makefiles, the cspell setup, the API
  text baselines and the `.verification` evidence are removed.

## 2.0.2 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## 2.0.1 - 2026-10-13

### Fixed

- Restore the documented Sunday fallback for an invalid Date's Weekday,
  preserving valid-date weekday queries and invalid-date admission checks.
  ([250efeabaf](https://github.com/faustbrian/go-calendar/commit/250efeabafd294e09d0651d2cd720addfa6edec4))
- Preserve prior observed/source-date metadata when Observe copies holidays
  under every observance policy, including NoObservance. Reprocessing original
  weekend entries can still append duplicate observations.

### Changed

- Clarify civil/week boundaries, observance copying, timezone sampling, mutable
  decoder ownership and caller-supplied provenance without runtime changes.
  ([b163c009d1](https://github.com/faustbrian/go-calendar/commit/b163c009d16f5fe99aed21a3ec168a4baf4c1ef3))

- Make cross-platform civil/timezone and PostgreSQL release qualification explicit
  while retaining ordinary-event scope.
  ([9c094d0fbc](https://github.com/faustbrian/go-calendar/commit/9c094d0fbcba0dc6a2ccbd64ae59d97642357b3c))
- Use patched Go 1.27.2 verification and bounded published-tool checks while
  retaining the Go 1.27.0 public module minimum.
  ([4e929f5aee](https://github.com/faustbrian/go-calendar/commit/4e929f5aeec2fafe2611d2dd918c3282a4448ed5))
- Adopt pinned source-documentation and supply-chain tooling, including aligned
  manual qualification.
  ([b818fd1fab](https://github.com/faustbrian/go-calendar/commit/b818fd1fab38838ad844f342b72de2c7aa19a47d),
  [a50cfbc48d](https://github.com/faustbrian/go-calendar/commit/a50cfbc48d99e561b78b828724889bc0e17e3be1),
  [ce06d238df](https://github.com/faustbrian/go-calendar/commit/ce06d238dfa86a8fc7282f209b11774f61abee21))
- Standardize the shared repository development policy.
  ([b75b609f7c](https://github.com/faustbrian/go-calendar/commit/b75b609f7c4ed57523707754f8d1911e01bca642))
- Monitor documentation dependency updates.
  ([0bf02b80ca](https://github.com/faustbrian/go-calendar/commit/0bf02b80ca73f3af15f23d8118ff2b470976e54c))

### Security

- Update the development-only smol-toml parser to its patched version.
  ([e45c2bc6a6](https://github.com/faustbrian/go-calendar/commit/e45c2bc6a6b168f91e7d49cca4792d5dd5176402))
- Harden pinned documentation workflows and disable persisted checkout credentials
  in release qualification jobs.
  ([26de31c2eb](https://github.com/faustbrian/go-calendar/commit/26de31c2eba8cce57317b5236e24b67cd0776233),
  [c6f930b7ce](https://github.com/faustbrian/go-calendar/commit/c6f930b7cec256023cf520e938dd28cd22d7380f))

### Documentation

- Clarify the published v2 security scope and improve package adoption navigation.
  ([175ad27068](https://github.com/faustbrian/go-calendar/commit/175ad27068a8006ff6e8b5706da595a86da28cd3),
  [fca5fcf0c1](https://github.com/faustbrian/go-calendar/commit/fca5fcf0c1248586a554b7b08781424f1ac94def))

## 2.0.0 - 2026-10-01

### Changed

- Update the PostgreSQL adapter's pgx dependency to v5.11.0. Native text
  decoding now rejects impossible dates rather than normalizing them;
  calendar date, NULL, and infinity interfaces remain unchanged.

- Use the `github.com/faustbrian/go-calendar/v2` module and import paths on
  main with Go 1.27.0. All canonical adapters and supported compatibility
  packages remain in the same root module; update imports together because
  v1 and v2 civil-date types are distinct.
- Bound generic date JSON at 64 bytes before decoding while retaining
  legitimate whitespace and escaped date strings within that envelope.
  Reject invalid text lengths before conversion and leave receivers unchanged
  on rejection.
- Omit caller-controlled date and period components and decoder-rejected
  characters from default error strings. Error classification remains
  available through `errors.Is` and `errors.As`; explicit decoder-cause
  inspection may reveal input-derived diagnostics.
- Omit unsupported caller type descriptions from configuration and PostgreSQL
  errors without changing rejection, NULL, infinity, or receiver ownership.
- Bound supplied weekend entries at seven before calendar allocation;
  duplicates remain valid within the bound. Reject oversized strings before
  UTF-8 or timezone-name scans, preserving existing classifications.

### Fixed

- Reject oversized PostgreSQL `[]byte` date values before string conversion,
  bounding allocation for invalid driver input without changing accepted date
  and infinity values or their error identities.

### Changed

- Require Go 1.27.0 and record its stable five-allocation wire encode budget;
  the four-allocation decode budget remains unchanged.

## 1.1.0 - 2026-09-09

### Changed

- Add canonical `adapters/clock`, `adapters/config`, `adapters/postgres`,
  `adapters/temporal`, `adapters/validation`, and `adapters/wire` entry points.
  The previously released package paths remain supported deprecated
  compatibility paths with unchanged public contracts.

- Adopt the `go-library-tools` v1.4.0 schema-v2 cohesion contract and local
  `make cohesion` gate without changing calendar API or runtime behavior.
- Pin reusable CI to the immutable v1.4.0 W14-enforcement workflow and enforce
  cohesion metadata in the repository's required CI contract.

- Adopt the versioned shared `golib` repository contract for local and hosted
  verification while retaining package-owned API, provenance, and mutation
  evidence.

### Documentation

- Publish the module's family, capabilities, ownership, lifecycle, supported
  environments, package selection, and delivery status, and link the README to
  the immutable v1.4.0 ecosystem index and family guidance.

- Remove completed implementation plans from the release tree and retain
  package-owned documentation as the maintained reference.

## 1.0.0 - 2026-08-25

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-calendar` identity while preserving its documented API and behavior.
- Replaced host Ruby documentation validation with a self-contained Go link
  checker that uses the module's declared toolchain.

### Added

- Immutable bounded `Date` and typed calendar periods.
- Explicit clamp, reject, and overflow arithmetic policies.
- DST gap/fold detection and bounded IANA loading.
- Immutable revisioned business calendars and observance policies.
- SQL and native pgx PostgreSQL date codecs with distinct infinity support.
- Clock, temporal, config, validation, wire, and test adapters.
- Exhaustive Gregorian, 19-case mutation, fuzz, race, integration, and
  benchmark gates.
- Blocking allocation budgets for core, business, timezone, wire, and pgx hot
  paths.
- Historical second-offset and date-line timezone vectors plus broad standard
  library differential coverage.
- Shared codec and generated-corpus concurrency proofs, plus an explicit
  business compatibility report.
- Hostile-input fuzzing for every typed calendar parser.
- All-year quarter, semester, and policy-permitted arithmetic inverse proofs.
- Refreshed PostgreSQL 14-18 image pins and actionable integration startup
  diagnostics.
- Portable fuzz and provenance gates without undeclared runner tools.
