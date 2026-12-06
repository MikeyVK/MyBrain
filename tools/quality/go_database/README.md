<!-- pgmcp:v1 id=generic_doc pv=1.0.0 pf=WfqMtGpITDXzqFVQ sf=HGdpMOxjoeOCQZLf -->

# Scoped Go database test adapter proposal

**Status:** Proposal for independent admission review

**Version:** 1.1

**Last Updated:** 2026-12-05

## Purpose

Specify a separately reviewed native test role for bounded Go database integration tests.

## Scope In

One worktree-local Go composition module, exact target directories, verified offline inputs and synthetic local PostgreSQL or SQLite tests.

## Scope Out

Contract-adapter changes, installation, trust activation, production databases, release qualification and general network isolation.

## Summary

This source is a proposal, not an admitted binding or evidence that a storage test executed.

## Closed deployment configuration

The local-only `config.json` has exactly these keys: `workspace`, `module`, `module_name`, `go`, `go_sha256`, `go_mod_sha256`, `go_sum_sha256`, `cache`, `cache_manifest`, `cache_manifest_sha256`, `test_targets`, `requires` and `local_dependency`, with an optional `additional_dependency` for exactly one separately reviewed local module. Paths are absolute, canonical, worktree-local and checked for reparse points and linked files. `test_targets` maps literal module-relative package directories to one exact synthetic service each. A request selects exactly one configured target. PostgreSQL configuration names the loopback host, port, synthetic database and user; SQLite has no PostgreSQL settings. `requires` contains the exact required module versions. No configuration, credential or host path belongs in Git.

The intended Policy composition is `src/policy/app` with separate `authority` and `endpoint` integration test targets. The target directories and admission probes now exist but are not yet admitted for test dispatch. The Go policy kernel remains in its dependency-free module. An optional local dependency requires an exact module name, worktree-local directory, manifest path and manifest SHA-256. The original configuration admits one exact single-line local `replace`. The proposed extension admits a second explicitly pinned local module and its matching exact `replace`; no third module or overlapping roots are accepted. The referenced source tree is inventoried and checked before and after the test. Final paths, Go module bytes, target list and both manifests must be independently reviewed before activation; NAS receives its own corresponding worktree configuration.

## Pinned offline inputs

Go 1.27.4 is checked by binary digest and version. The dependency sum is pinned to SHA-256 `66278bfb5a39ec46971cea7f5631a9b11131081b1be27fe9123e9c777083f8ba`; the module declaration must name `github.com/jackc/pgx/v5 v5.13.0` and `modernc.org/sqlite v1.64.0`. The entire cache is represented by a version-1 JSON manifest containing a `files` mapping of relative paths to SHA-256 digests; its own digest is pinned. Missing, added, linked, altered or noncanonical entries are rejected. The module and cache are checked again after a test. Keep a reviewed local copy of the verified cache in each worktree; the shared source stays unchanged.

The fixed test command uses `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOENV=off`, `GOWORK=off`, `CGO_ENABLED=0` and worktree scratch for writable caches. These settings prevent Go module downloads; they are not an OS network sandbox for arbitrary test code. Review selected test sources and actual process isolation separately.

## Synthetic database boundary

For PostgreSQL, the runtime supplies `MYBRAIN_TEST_PG_DSN` only through the host environment. The proposed adapter accepts a loopback address, a synthetic database name beginning `mybrain_test_`, simple synthetic credentials and only the stated TLS option. For SQLite, `MYBRAIN_TEST_SQLITE_DIR` points to the individual invocation scratch. Actual database services, directories and ports remain per-worktree and outside tracked files. The adapter redacts the complete supplied DSN and password in native output; test code must not log secrets or fragments. A successful Go tool envelope alone is not test evidence: the selected package must contain an actually passed named leaf test and a completed package pass. Skip-only and build/dependency failures remain unavailable. A failed result requires a named test failure with assertion evidence and a package failure. Original events are classified before redaction.

## Proposed guarded composition module

The existing `go_module` scaffold supplies its provenance header. The proposed `bootstrap` capability admits only its exact dependency-free initial rendering for the same target, SHA-256 `687c00cce9c2333e0df4dcfdfbd68d2a13dc38c084a03a90f13b72f924997555`; it cannot accept the final module. After that scaffold, switch the local `go_module_preflight` profile from this temporary bootstrap check to the separate `module` check and apply the final content with `safe_edit_file` under enforce. Restore the original profile after this narrowly scoped operation. Both checks are bound only after independent review; this sequence does not change the existing kernel adapter or its source. The separate proposed `module` content capability accepts only the exact target `src/policy/app/go.mod` and the complete UTF-8 bytes below (LF line endings, including the final newline), SHA-256 `be86c854671d48d6d2a0f4cd4370f2469a5b416affecd152c3d48f484a7aea05`. Its `../go` replacement resolves to the existing policy kernel. The Go sum lock is separately checked against the pinned digest above by the test adapter; scaffold review alone does not assert a lock or any product test. The template and new content capability must be reviewed before local deployment. The existing kernel module check remains unchanged.

```go
// pgmcp:v1 id=go_module pv=1.0.0 pf=zuo6Uf8WmuaA4fv6 sf=HGdpMOxjoeOCQZLf

module github.com/mikeyvk/mybrain/policy/app

go 1.27.4

require (
	github.com/mikeyvk/mybrain/policy/go v0.0.0
	github.com/jackc/pgx/v5 v5.13.0
	modernc.org/sqlite v1.64.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/mikeyvk/mybrain/policy/go => ../go
```

The proposed local deployment maps `authority` to PostgreSQL at loopback port `55428`, database `mybrain_test_policy`, user `mybrain_policy_test`; `endpoint` maps exclusively to SQLite in its invocation scratch. No credential is stored in this source or the proposed local configuration. The exact local configuration and source inventories are retained under the ignored issue scratch for review. The kernel inventory SHA-256 is `3d002a1683c16da0187f18bd127ba22ec415c1a5c5fea17c0d010d592d19c240`; the offline source-cache inventory SHA-256 is `86f80054af01824d8217edd79168dc1b85da6627d05af48b2736fe64dd4f7dce`. Before native execution, copy the verified cache into the designated separate local cache and validate that inventory again. The two concrete target directories contain admission probes only: PostgreSQL checks rollback of a synthetic temporary table, and SQLite checks a committed value after closing and reopening a scratch database. These are not policy behavior, history or restart evidence for the application. Review these exact files and the local binding before test admission; implement and validate C3 policy behavior separately.

The `go_module` bootstrap and final rewrite were independently approved on revision `153a7147a6a3ab53796d4c36938a638440b38730`. Each was executed with its exact temporary native content check under enforce, `written: true`, `validation_status: passed`; the resulting hashes match the bootstrap and final hashes above. The original preflight profile and trust list were restored and read back. The pinned `go.sum` was copied from the verified offline input. Both admission-probe source files were scaffolded with the existing Go syntax gate and passed native `mybrain_go_format`. These authoring results do not authorize test dispatch.

## Proposed additional public contract dependency

The exact screened REG-01 handoff is obtainable from the public repository at commit `aa252a5fb74b2c455e323fe5c3f99a17646e812c`. A clean detached checkout was fetched into worktree-local scratch; its actual native Go tests passed, including startup and historical exact-reference tests. This proves source availability and those public contracts, not their integration into policy.

The proposed adapter version 1.1 permits at most one additional local dependency. It requires its exact module name, `v0.0.0` requirement, one matching bounded local replace, separate source directory and independently pinned manifest. Both local source inventories, the module, lock and cache are checked before and after each dispatch and execution error. Current single-dependency deployments remain supported. The added binding, its authoring check and exact module below are **not admitted**. Review is required before activating them or writing the changed module. The local checkout must be created from the exact public commit for a fresh environment; the checkout itself is not copied into a product branch.

The exact proposed module bytes below use LF and a final newline, SHA-256 `c974d16de308feb575e6ef61d004bd91ba4790247f0a2c8c18b388884076e530`. The additional source inventory contains ten files, manifest SHA-256 `3c074e48f40596ab890f1a5dd4126f9debf3b21ec4d67fce0b5285202b87181e`; the proposed local configuration SHA-256 is `b961270592de2911d8f005ada6ccfe8b2ba09e2fd8196afe9b304e7c8ed1ae7f`. The existing pinned sum lock remains unchanged.

```go
// pgmcp:v1 id=go_module pv=1.0.0 pf=zuo6Uf8WmuaA4fv6 sf=HGdpMOxjoeOCQZLf

module github.com/mikeyvk/mybrain/policy/app

go 1.27.4

require (
	github.com/mikeyvk/mybrain/contracts/go v0.0.0
	github.com/mikeyvk/mybrain/policy/go v0.0.0
	github.com/jackc/pgx/v5 v5.13.0
	modernc.org/sqlite v1.64.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace github.com/mikeyvk/mybrain/policy/go => ../go

replace github.com/mikeyvk/mybrain/contracts/go => ../../../tmp/issue28-public-checkout/src/contracts/go
```

## Fresh checkout of the pinned contract source

The composition's second local replacement expects the public contract checkout at `tmp/issue28-public-checkout`. From a fresh MyBrain checkout, create that directory only when it is absent and fetch the exact public commit:

```powershell
New-Item -ItemType Directory -Path tmp/issue28-public-checkout | Out-Null
git -C tmp/issue28-public-checkout init
git -C tmp/issue28-public-checkout fetch --no-tags --depth=1 https://github.com/MikeyVK/MyBrain.git aa252a5fb74b2c455e323fe5c3f99a17646e812c
git -C tmp/issue28-public-checkout checkout --detach FETCH_HEAD
git -C tmp/issue28-public-checkout rev-parse HEAD
```

Require the last output to be `aa252a5fb74b2c455e323fe5c3f99a17646e812c` and a clean checkout before use. This fetch was performed and the native startup and exact-reference contract tests passed from that fresh checkout. The checkout is ignored scratch, not a second tracked copy. The composition also needs the separately provisioned pinned Go executable and offline database-module cache; fetching REG-01 alone is not a complete application setup.

## Admission and observed preflight

The proposed source and manifest are not installed as a trusted adapter. The local Go module lock was read and its sum hash matched the pin. A read-only cache inventory found 8,145 regular files; its local manifest identity is evidence for that observed source cache, not authorization to use a future copy. Direct synthetic preflight exercised the installed test/v1 request and response models, event classification, exact module requirements and replace, target boundary and cache/lock rejection. These were direct source-level probes, not native PGMCP admission or database behavior tests.

Before use, independently review exact source, module and lock bytes, copied-cache manifest and configured targets. Then separately admit the adapter in the named worktree and demonstrate native positive, outside-scope, missing/mismatched-lock, no-tests and offline results. Qualify actual PostgreSQL and SQLite behavior with synthetic data. Missing required evidence blocks the relevant cycle.

## Related Documents

- [Issue 28 Design](<../../../docs/development/issue28/design.md>)
- [Issue 28 Planning](<../../../docs/development/issue28/planning.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Codex (@imp implementer) | Describe the isolated test adapter and outstanding admission evidence. |
| 1.1 | 2026-12-05 | Codex (@imp implementer) | Propose the bounded public contract dependency and record the independently approved authoring evidence. |
