<!-- pgmcp:v1 id=generic_doc pv=1.0.0 pf=WfqMtGpITDXzqFVQ sf=HGdpMOxjoeOCQZLf -->

# Policy composition and consumer guide

**Status:** Validated implementation; documentation review pending
**Version:** 1.1
**Last Updated:** 2026-12-06

## Purpose

Help an application integrator use and reproduce the validated POL-01 policy composition.

## Scope In

Validated policy decisions, offline records, two-endpoint installation and synthetic database tests.

## Scope Out

Production service deployment, platform authentication providers, file opens, content ingestion and transport release.

## Prerequisites

- Use a dedicated worktree and its own named PGMCP connection. Credentials are host environment values; never commit them.
- The application module requires Go 1.27.4, its verified offline dependency cache and the pinned public REG-01 checkout. See the database setup and its current admission evidence.

## Summary

The policy packages implement a bounded read-only preview, PostgreSQL authority and two SQLite endpoint drivers. Confirmation, installation and acknowledgment are separate operations; this is a library composition, not a deployed end-user service.

## Interfaces and authority

| Consumer operation | Current entry point and boundary |
| --- | --- |
| Preview | `authority.PreviewHandler` serves `POST /sync/v1/policy/preview`; its trusted identity function supplies the actor. It reads a consistent snapshot and does not create an operation or install a rule. |
| Decision | `Authority.Confirm` is a Go API. It validates authenticated actor, active administrator, expected revision and epoch, owner confirmation, offering seal and preview fingerprint transactionally. No HTTP decision handler is supplied here. |
| Administration and history | `Authority.Takeover`, `Snapshot`, `Decision`, `Conflict` and `Rule` expose takeover and historical/current records. A successful decision remains attributable to its recorded basis. |
| Endpoint installation | `Authority.Compose` binds unique devices and their own `*sql.DB` and bootstrap. Call `Product.Install` for the target actor, then `Product.Acknowledge`; the latter reads the bound durable receipt. Confirmation alone is not installation. |
| Offline records | An endpoint driver persists entries and outbox in SQLite. Preserve local drafts and conflicting records; a locally confirmed `all` choice cannot become effective on another device before authoritative confirmation and installation. |

## Calling preview and confirmation

Construct `authority.PublicPreviewRequest` with `Root`, `Action`, `TargetEndpoint`, `Seal`, `RoundChoice` and `ProposedRule`; supply `GrantID` when using a grant. The handler rejects unknown JSON fields, trailing input and malformed requests. Bind the identity function and authority authenticator to a trusted caller identity; the tests use synthetic identity and do not supply a production identity provider.

For a complete eligible frozen offering, use the returned `base_revision`, `admin_epoch` and `fingerprint` to construct `ConfirmRequest` with the same seal, effects, destination, round choice and proposed rule, a unique operation ID, new revision and explicit owner confirmation. Re-preview after a stale basis, epoch, effect or budget change. A truly identical retry keeps its original operation ID and intent; reusing that ID for different intent fails. The executable example is `TestPublicPreviewProvidesConfirmBasis` in the linked product tests.

`hold` is a decision, not an activation. Incomplete or unsealed in-scope observations may return permitted count, bytes, completeness, freshness and observation time with `hold`; a foreign root returns `hold` without those metadata. A `require-owner` result needs an explicit owner decision. Preview does not authorize dispatch or read content.

## Grants, conflicts and errors

| Condition | Consumer action |
| --- | --- |
| Changed or unsealed membership, incomplete coverage, unknown budget or conflicting group rules | Hold or request owner action as returned; obtain fresh complete evidence and preview again. Frozen membership is bound to the seal. |
| Shared allowance | Treat count and bytes as cumulative for the applicable action, scope, flow and epoch across grants and endpoints. Retrying the same operation must not double charge. Pause or revoke the grant explicitly when needed. |
| `ErrUnauthorized` | Reauthenticate the actual owner and endpoint; a former administrator cannot make a new confirmation after takeover even with current revision and epoch. |
| `ErrStale` or `ErrReevaluate` | Preserve both local and remote intents; reload current revision and epoch, refresh the preview, and resolve or reconfirm. |
| `ErrOperationReused` or `ErrInvalid` | Do not reinterpret a different request as a retry; retain evidence and correct the input. |
| Unsupported schema, wrong destination or missing receipt | Fail closed; keep the existing effective installation and investigate compatibility or the intended endpoint. |

## Resume an existing paired endpoint

The Go package `github.com/mikeyvk/mybrain/policy/app/endpoint` provides `DecodeBootstrap(raw []byte) (ValidatedBootstrap, *contracts.Failure)`, `ValidatedBootstrap.View() contracts.AgentBoot`, `ValidatedBootstrap.Digest() [32]byte`, and `ResumeValidated(ctx, db, bootstrap) (*Driver, error)`. The contracts import path is `github.com/mikeyvk/mybrain/contracts/go`. The reviewed producer source is commit `b7c44985eb79b01386171fde42845e82a36678f1`.

Decode the original AgentBoot bytes once and stop on a decoding failure. The validated value holds a decoded view and a SHA-256 digest of the same copied bytes; later mutation of the caller's byte slice does not change it. Pass this value and a safely opened existing per-user SQLite `*sql.DB` to `ResumeValidated`. It checks the paired bootstrap, the v1 table layout and the original bootstrap digest in one transaction, then uses the device identity stored in the existing endpoint metadata. Do not derive a device identity from a credential reference, command-line argument or environment value.

Missing or incomplete state, an unpaired bootstrap, an incompatible schema or a different digest fails closed without creating tables, metadata or a pairing. This API resumes local endpoint records; it does not provide an installation verifier or perform onboarding. Existing `Open` and `OpenManaged` entrypoints retain their previous raw-byte behavior. See the [typed resume validation report](<../../docs/development/issue28/typed-resume/validation.md>) and the public endpoint tests for the real SQLite reopen and negative cases.

## Fresh worktree and synthetic reproduction

1. Obtain the public REG-01 source at commit `aa252a5fb74b2c455e323fe5c3f99a17646e812c` in the worktree-local checkout expected by `src/policy/app/go.mod`; verify its exact HEAD and clean status. The linked setup provides the fetch commands.
2. Provision Go 1.27.4 and a separately verified offline cache for `pgx/v5 v5.13.0` and `modernc.org/sqlite v1.64.0`. Verify `go.sum` SHA-256 `66278bfb5a39ec46971cea7f5631a9b11131081b1be27fe9123e9c777083f8ba`, the exact source and cache inventories, and the module replacement paths. Fetching the public source alone is insufficient.
3. Use a separately reviewed, worktree-bound native database adapter and isolated synthetic PostgreSQL service and SQLite scratch. Supply the PostgreSQL DSN only in the PostgreSQL host environment; the SQLite run receives no PostgreSQL value. The setup document describes the finite binding, admission and offline controls.
4. Run `run_tests(scope=configured)` for the dependency-free preview. With the reviewed database test binding, run `run_tests(scope=targets, targets=[src/policy/app/authority], tests=[mybrain_policy_db_tests], timeout_seconds=1800)` and separately the same request with target `src/policy/app/endpoint`. Require actual named test passes, package pass and exit 0; a skip, missing input, build failure or tool envelope alone is not a pass. Restore normal test/trust configuration and package bytes after any temporary binding and stop the private test service.

The Validation report records the executed invocations, outcomes and original evidence digests. Native admission is specific to the reviewed worktree and inputs; this guide does not activate a binding in another checkout.

## Boundaries and reviewed surfaces

This implementation uses injected `*sql.DB` connections and authenticators; deployers must provide and qualify their own real authentication, service wiring, secret handling and database operations. Windows and Android OS enforcement, real file-open behavior, body ingestion, transport release and user interface integration remain outside the tests. Do not treat synthetic endpoint identities or a preview as proof of those systems.

The parent endpoint policy is the broader design contract, not evidence that every listed HTTP endpoint is implemented. The database-adapter README is a historical proposal and admission record; its early proposed-state passages describe their time, while the later admission and Validation evidence record the tested scope. Agent instructions, templates, architecture decisions and deployment runbooks were reviewed as boundaries and remain unchanged.

## Related Documents

- [Validation report](<../../docs/development/issue28/validation.md>)
- [Accepted planning](<../../docs/development/issue28/planning.md>)
- [Parent endpoint policy](<../../docs/development/issue17/endpoint-policy.md>)
- [Database adapter setup](<../../tools/quality/go_database/README.md>)
- [Public preview and confirmation example](<app/authority/public_preview_test.go>)
- [Product composition](<app/authority/product.go>)
- [Endpoint driver](<app/endpoint/endpoint.go>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | Codex (@imp documenter) | Document the bounded policy composition and reproducible test prerequisites. |
| 1.1 | 2026-12-06 | Codex (@imp documenter) | Document typed bootstrap and safe paired endpoint resume. |
