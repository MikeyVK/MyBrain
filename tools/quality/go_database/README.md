<!-- pgmcp:v1 id=generic_doc pv=1.0.0 pf=WfqMtGpITDXzqFVQ sf=HGdpMOxjoeOCQZLf -->

# Scoped Go database test adapter proposal

**Status:** Proposal for independent admission review

**Version:** 1.0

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

The local-only `config.json` has exactly these keys: `workspace`, `module`, `module_name`, `go`, `go_sha256`, `go_mod_sha256`, `go_sum_sha256`, `cache`, `cache_manifest`, `cache_manifest_sha256`, `test_targets`, `database` and `local_dependency`. Paths are absolute, canonical, worktree-local and checked for reparse points and linked files. `test_targets` is a nonempty list of literal module-relative package directories; explicit requests must be a subset of those exact targets. The database value is `postgres`, `sqlite` or `both`. No configuration, credential or host path belongs in Git.

The intended Policy composition is `src/policy/app` with separate `authority` and `endpoint` integration test targets. They are proposed, not yet existing or admitted. The Go policy kernel remains in its dependency-free module. An optional local dependency requires an exact module name, worktree-local directory, manifest path and manifest SHA-256. At most one exact single-line local `replace` is admitted, matching that directory. The referenced source tree is inventoried and checked before and after the test. Final paths, Go module bytes, target list and both manifests must be independently reviewed before activation; NAS receives its own corresponding worktree configuration.

## Pinned offline inputs

Go 1.27.4 is checked by binary digest and version. The dependency sum is pinned to SHA-256 `66278bfb5a39ec46971cea7f5631a9b11131081b1be27fe9123e9c777083f8ba`; the module declaration must name `github.com/jackc/pgx/v5 v5.13.0` and `modernc.org/sqlite v1.64.0`. The entire cache is represented by a version-1 JSON manifest containing a `files` mapping of relative paths to SHA-256 digests; its own digest is pinned. Missing, added, linked, altered or noncanonical entries are rejected. The module and cache are checked again after a test. Keep a reviewed local copy of the verified cache in each worktree; the shared source stays unchanged.

The fixed test command uses `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `GOENV=off`, `GOWORK=off`, `CGO_ENABLED=0` and worktree scratch for writable caches. These settings prevent Go module downloads; they are not an OS network sandbox for arbitrary test code. Review selected test sources and actual process isolation separately.

## Synthetic database boundary

For PostgreSQL, the runtime supplies `MYBRAIN_TEST_PG_DSN` only through the host environment. The proposed adapter accepts a loopback address, a synthetic database name beginning `mybrain_test_`, simple synthetic credentials and only the stated TLS option. For SQLite, `MYBRAIN_TEST_SQLITE_DIR` points to the individual invocation scratch. Actual database services, directories and ports remain per-worktree and outside tracked files. The adapter redacts the complete supplied DSN and password in native output; test code must not log secrets or fragments. A successful Go tool envelope alone is not test evidence: every selected package must contain a running test and a completed package pass.

## Admission and observed preflight

The proposed source and manifest are not installed as a trusted adapter. The local Go module lock was read and its sum hash matched the pin. A read-only cache inventory found 8,145 regular files; its local manifest identity is evidence for that observed source cache, not authorization to use a future copy. Direct synthetic preflight accepted a small cache inventory and refused an outside-module target, a missing `go.sum` and an incorrect lock before invoking Go. These were direct source-level probes, not native PGMCP admission or database behavior tests.

Before use, independently review exact source, module and lock bytes, copied-cache manifest and configured targets. Then separately admit the adapter in the named worktree and demonstrate native positive, outside-scope, missing/mismatched-lock, no-tests and offline results. Qualify actual PostgreSQL and SQLite behavior with synthetic data. Missing required evidence blocks the relevant cycle.

## Related Documents

- [Issue 28 Design](<../../../docs/development/issue28/design.md>)
- [Issue 28 Planning](<../../../docs/development/issue28/planning.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Codex (@imp implementer) | Describe the isolated test adapter and outstanding admission evidence. |
