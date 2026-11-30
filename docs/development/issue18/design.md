<!-- pgmcp:v1 id=design pv=1.0.0 pf=Uk1D2XWpiag1c6nn sf=WI5iXHBKVOU91bYE -->

# REG epic design - authority, certified history and retained bytes

**Status:** Design draft for independent review

**Version:** 1.0

**Last Updated:** 2026-11-30

## Purpose

Define the shared REG boundaries and evidence architecture inherited from reviewed MyBrain v1, without replacing child contracts.

## Scope In

Cross-child authority, registry, retention, protected reads and shared integration evidence.

## Scope Out

New product or policy decisions, child implementation, canonical codec selection, production operation and migration of prior-service history.

## Prerequisites

- Independent Planning GO on d09d5e5d3d6b07a25452addf45b0f97c3168acf2.
- Reviewed #17 design b2c32849686542aa46de7409fa6ffe9b19214e6b and planning 4e58c8570f00ba64c97050e9a16da09ecb080954.
- A later independently approved actual #24 contract and fixture revision is required for downstream integration; it is not identified or presumed approved here.

## Problem Statement

Observations, reference identities, certified publications, retained bytes, policy decisions and device placement describe different facts. Collapsing these boundaries can create false confirmation, backdated history or unauthorized disclosure.

## Functional Requirements

- Keep one confirming registry on the owner-hosted NAS and exclusive MyBrain management per deliberately connected sync root, without imposing a maximum root or share count.
- Maintain stable sources, distinct reference and exact content revisions, direct membership, selected heads and protected authorized read/replay.
- Separate retention and placement from publication; distinguish pending, unavailable, conflict and uncertified time from confirmation.
- Keep policy decisions and content meaning outside the registry and storage core; retain exact references rather than deciding meaning.

## Nonfunctional Requirements

- Protect current authority at each bounded intake and release; preserve owner decisions and previously handed-off evidence.
- Demonstrate real database and representative filesystem durability, recovery and time evidence; portable fixtures alone cannot certify those boundaries.
- Queries are read-only, do not schedule or advance coverage, and return stable certified bases or explicit uncertainty.
- Start clean without prior-service import or dual writer; maintain distinct branch-local workflow state during later contract reuse.

## Options

### 1. Reviewed single authority with separate immutable custody

PostgreSQL publication authority plus protected retained payloads and separated working locations.

**Pros:**

- Supports atomic registered facts and exact large retained bytes without equating working placement with custody.

**Cons:**

- Requires cross-resource recovery, target qualification and independently verified backup.

### 2. All bytes in database or filesystem-only authority

Alternatives compared in the pinned design; neither replaces the approved split.

**Pros:**

- A database-only path simplifies one integrity boundary; filesystem-only history can reduce database byte storage.

**Cons:**

- Large database payloads incur space and recovery costs; filesystem-only history lacks atomic registry and certified receipt authority.

## Decision

Carry forward the reviewed v1 split and closed versioned ports. #24 owns the concrete envelope and codec and must supply an actual approved fixture revision; this epic does not predetermine its active Design outcome.

## Production Design

### Ownership and seams

| Owner | Boundary and integration |
| --- | --- |
| REG-01 [#24](https://github.com/MikeyVK/MyBrain/issues/24) | Versioned envelopes, canonical intent, startup contracts and portable fixtures. Consumers bind to the later approved exact revision; no placeholder is proof of compatibility. |
| REG-04 [#25](https://github.com/MikeyVK/MyBrain/issues/25) | Principal/session/device scope, incarnation and revocation generations, guarded intake/release and narrow source-free custody receipt. Actual consumers own their integration. |
| REG-02 [#26](https://github.com/MikeyVK/MyBrain/issues/26) | Stable source/link and selection publication, certified ledger and time, command and immutable query ports, receipt replay. It integrates #24 and #25 and can use a prepared descriptor before #27. |
| REG-03 [#27](https://github.com/MikeyVK/MyBrain/issues/27) | Exact byte custody, no-replace promotion, capacity and authorized directory placement; it integrates #24, #25 and #26. |

POL owns decision/admission and first-byte permission; REG does not infer permission from authentication. WEB, WIN, Android and OPS consume authorized ports and own their own actual adapter/integration evidence. OPS-02 owns export, backup and restore; OPS-03 owns release-wide qualification.

### Information and publication

A source ID is not a content hash. A locator-only reference can receive an authorized positive direct folder link without a payload or placement receipt; first authorized content can later bind to the existing source. Observations alone and omissions from partial scans never confirm membership or detach it. A confirmed move records both sides atomically, without changing the containing folder's own revision. Competing versions and prior selections remain recoverable.

The registry transaction records its source/link/head, operation result and outbox under one publication order. A separate durable certified ledger binds the actual verified database commit time to that publication and advances only contiguous coverage. Until certification, the result and outbox remain pending. An exact replay with current authorization returns the original certified result; changed immutable intent is rejected. A query at a certified cutoff returns its basis and stable cursor; a later or uncertain interval returns HistoryPending or TimeUncertain without a result set or cursor. The independent publisher's AdvanceCoverage command can advance idle coverage; reads never invoke it.

### Custody, scope and failure

Protected retained objects and mutable working paths have distinct roles. Promotion and database publication can fail independently; preserve the previous selected state and reconcile incomplete custody/publication without claiming a receipt. A successful empty-directory structural receipt follows actual authorized directory materialization. Filesystem and PostgreSQL behavior must be qualified on the representative target.

Every source-bearing read, prefetch, worker unit, receipt and export passes current scope, incarnation and release-generation checks. The reviewed release gate limits each protected handoff to at most 64 KiB with the specified five-second write/expiry limit; revocation prevents subsequent units, while already handed-off bytes cannot be recalled. Denied or interrupted reads must not leak protected names or create new effects. The source-free custody-control receipt is separately scoped and is not a general replay bypass.

## Test Design

Use #24's later approved pinned fixtures for closed envelopes, identity, incompatible intent, origin and startup accept/reject cases. Each consumer tests its own integration against that version. The neutral synthetic input 5 and two versioned definitions must travel as exact referenced records; a separate fixture consumer produces the differing outcomes and storage does not interpret them. OPS-02 later proves persistence through export/restore.

REG-04 proves the real gate using typed synthetic producers and revocation between units. REG-02 proves publication, replay, certified time, clock uncertainty and read purity with real PostgreSQL and the actual gate. REG-03 proves short writes, no-replace promotion, full disk, interruption and empty-directory receipt on a representative filesystem. OPS-03 tests the combined actual routes and bypass denial; mocks and health checks cannot replace physical or release evidence. Version and link every result to tested builds and environments; preserve phase-specific independent QA.

## Transition and Cleanup

Clean installation and deliberate root enrollment are the approved v1 boundary. Do not import old provider history or run dual sync engines. Retention recovery belongs to REG-03; owner-authorized backup, restore, export and destruction belong to OPS-02. Prior systems are separate, not silently migrated. A later dedicated contract-reuse proof must preserve each branch's own PGMCP state and demonstrate the approved #24 artifact actually reaches a consumer.

## Risks

### A crash between filesystem and registry or ledger durability can falsely imply custody or time coverage.

Exercise real recovery boundaries and retain pending or uncertain status until the authoritative evidence is durable.

### A consumer can bypass or reuse stale authorization after prefetch.

Integrate the real per-unit guard in each consumer and test revocation at the actual release boundary.

### Contract reuse can corrupt branch-local workflow state.

Run a separate authorized reuse proof against the eventual approved #24 revision and verify both branches' workflow states.

## Planning Consequences

The dependency order is #24 → #25 → #26 → #27 as integration prerequisites, with #26 descriptor fixtures avoiding a circular dependency on #27. The exact #24 artifact and representative NAS filesystem remain unresolved. Stop affected integration for an unapproved fixture, unsupported durability, uncertain authority or a conflict with the reviewed strategy; do not create a replacement contract here.

## Related Documents

- [Approved Research](<research.md>)
- [Reviewed epic Planning](<planning.md>)
- [Pinned v1 design](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md>)
- [Pinned v1 transfer contract](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/transfer-contract.md>)
- [Pinned v1 planning](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#epic-reg--nas-register-authority-and-retained-storage>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-11-30 | Codex (@co epic-designer) | Define inherited REG cross-child boundaries and evidence. |
