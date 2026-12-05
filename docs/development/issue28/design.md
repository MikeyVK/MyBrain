<!-- pgmcp:v1 id=design pv=1.0.0 pf=Uk1D2XWpiag1c6nn sf=WI5iXHBKVOU91bYE -->

# POL-01 — scoped policy and offline reconciliation

**Status:** Design proposal for independent review

**Version:** 1.0

**Last Updated:** 2026-12-05

## Purpose

Define the policy decision and durable reconciliation boundaries for issue #28.

## Scope In

Typed evaluator, scope and offering metadata, administration, versioned decisions, durable drafts and device installation acknowledgments.

## Scope Out

Physical file opens, content transfer admission, storage registration, scheduler implementation, OS integration and user interface.

## Problem Statement

Disconnected management endpoints can submit incompatible changes; previews, owner decisions and installed device policy must remain distinguishable without losing either edit.

## Functional Requirements

- Evaluate bounded offerings and show rule provenance, scope, coverage, freshness, count and size.
- Preserve drafts, one active administrator, epochs, independent conflict evidence and per-device installation status across restart.
- Enforce confirmed preview, expected base and current epoch on policy decisions.

## Nonfunctional Requirements

- Pure preview has no write, queue, dispatch or content access capability.
- Retain existing REG-01 contracts and immutable validated bootstrap.
- Use typed technical inputs and public interfaces with durable transactional state.

## Options

### 1. Shared pure kernel and transactional authority

Use a common Go evaluator with separate query and command ports, PostgreSQL NAS authority and SQLite local endpoint records.

**Pros:**

- Same typed rules and vectors at both drivers
- Separate durable facts and narrow ports

**Cons:**

- Requires explicit reconciliation and target qualification

### 2. Last writer wins or endpoint-only policy

Accept most recent arrival or treat each endpoint as its own authority.

**Cons:**

- Can erase an offline owner draft
- Cannot distinguish a server decision from device installation

## Decision

Use the shared pure evaluator and separate transactional command authority and device installation state. Preserve the Research strategy for existing REG-01 contracts and new v1 records.

## Rationale

A deterministic typed evaluation is reusable on NAS and endpoint; explicit durable identities and compare-and-swap preserve owner intent under disconnection.

## Production Design

### Components and boundaries

| Component | Responsibility and ports | Boundary |
| --- | --- | --- |
| `policy/model` | Immutable v1 rule, selector, offering, preview, decision, epoch and evidence types; schema/evaluator version. | Technical attributes only; no file content or domain classifier. |
| `policy/evaluate` | Pure `Evaluate(snapshot, offering) -> Preview` with an injected read-only snapshot and bounded metadata. | No repository writer, dispatcher, content reader or clock with hidden side effects. |
| `policy/authority` | Owner-authenticated `Confirm`, `Takeover` and reconciliation commands through a transaction port. | NAS is the single publisher; command outcome is queried separately. |
| `policy/inventory` | Read-only bounded pages and seal: root IDs, selectors, coverage, freshness, member count and bytes. | No raw path or body access; an incomplete seal is not a complete offering. |
| `policy/store` | PostgreSQL transaction adapter for NAS records; local SQLite transaction adapter for endpoint drafts, outbox, installed revision and acknowledgments. | A driver supplies a narrow store interface; startup bootstrap is not policy storage. |
| `policy/endpoint` | Two independently instantiated typed drivers use common kernel and public request types, local durable state and explicit synchronization port. | They model endpoints A and B; actual Windows/Android OS integration is outside this issue. |

Names describe responsibility and intended Go package seams, subject to existing module composition; they do not imply that these packages already exist. PostgreSQL 18 is the NAS authority and per-user endpoint SQLite uses a durable journal as required by [v1 design](../issue17/design.md#chosen-stack-and-alternatives) and [endpoint contract](../issue17/endpoint-policy.md#endpoint-records-and-messages). #24's existing Go startup and reference contracts are consumed, not reimplemented. The locally reviewed pin is documented in [Research](research.md#what-the-consumer-actually-read); a screened, reproducible dependency available to a fresh checkout is an implementation and integration prerequisite, not proven by this design.

## Test Design

Use public typed seams and synthetic fixtures, not private helper calls. Shared evaluator vectors exercise NAS and both typed endpoint drivers against identical versioned inputs. An index-only preview's injected ports expose metadata alone; assert no write, dispatch, scheduling or content-read interface exists at the preview boundary. This does not prove OS-level file opens; WIN-01 owns that physical observation.

Run the paired endpoint scenario with real PostgreSQL and separate durable SQLite stores: save an offline draft, restart endpoint A, take over on B, confirm an overlapping rule, reconnect A, and inspect both drafts/revisions and lack of dispatch and false acknowledgment. Exercise duplicate and changed-intent operation IDs, stale CAS and epoch, crash before and after each transactional boundary, pending versus installed state, and independent versus overlapping effects/budgets. Verify whole-offering count and size across pages, incomplete coverage, group contradictions and exception provenance. Use the actual #24 package startup and exact-reference reader with the reviewed fixtures; do not substitute a local clone of its decoder. Qualify durability against real target storage; an in-memory adapter can supplement deterministic unit tests but cannot establish restart durability.

For content independence, pass the same synthetic byte 5 to the existing #24 neutral consumer with definition revisions minimum 4 and minimum 6: true then false; retrieve the earlier result on its original reference without reinterpreting it. This exercises the dependency, not policy semantics or physical ingress. The earlier Research and independent QA already measured it; future implementation evidence must bind its own revision and actual dependency.

## Contracts

### Typed public contracts

The following are logical v1 contracts, not method bodies or a claim that wire schemas already exist.

| Contract | Input and output | Invariant |
| --- | --- | --- |
| Preview query | Owner context; target device/group; normalized enrolled-root selector; base revision and observed administrator epoch; offering pages and sealed coverage; action, destination, network allowance and cumulative ledger snapshot. Returns permit/hold/require-owner, origins, scope, count/bytes, freshness, coverage, independent effects and a fingerprint. | Fingerprint covers canonical versioned request, selected effects, rule/ledger basis, epoch and offering seal. Uncertain coverage, limits or overlap hold affected work. |
| Decision command | Owner confirmation, unique operation ID, fingerprint and selected effects, expected parent revision, current epoch, and explicit pause/frozen-round/restart choice. | Authenticate and atomically compare fingerprint, base, epoch and resource/ledger basis before recording a new immutable revision. Changed basis returns re-evaluation without dispatch. Same operation ID and identical intent returns its existing result; changed intent fails. |
| Takeover | Explicit owner confirmation, target endpoint, operation ID and observed current epoch. | Atomically CAS and increment epoch, appoint one active administrator, retain drafts and operation identities; old-epoch submissions require reconciliation. |
| Install and acknowledgment | A device receives a confirmed revision scoped to it, validates and transactionally records installation; separate authenticated acknowledgment carries device, installed revision and operation identity. | Confirmation is `confirmed-pending`; only matching device acknowledgment after durable install establishes `effective-on-device`. Duplicate identical acknowledgment is idempotent; stale or mismatched acknowledgment cannot establish installation. |
| Draft and reconciliation | Draft contains endpoint, original base/epoch, operation ID, changed selectors and effects, frozen round and pause/start choice. Reconciliation returns current revision, retained draft, conflicts and allowable independent effects. | Persist draft before submission; reject stale/conflicting submission without overwriting either record. A new owner confirmation is necessary after changed effects or basis. |

Explicit device exceptions override inherited group rules with visible origin. Contradictory applicable groups without an exception require owner resolution; no order-dependent winner is invented. A reusable grant is scoped to action and selector, remains inspectable, pausable and revocable, and persists across retries until completion or revocation; it is not widened by a later member or changed effect.

## Flow

1. Two enrolled synthetic endpoints A and B share one root's bounded metadata. A preview at the current base and epoch returns only metadata and a canonical fingerprint. No activation or work item follows the query.
2. A saves a draft locally, disconnects, and restarts. B explicitly takes over using the observed epoch and confirms an overlapping rule against a fresh preview. NAS commits the new revision; each device remains pending until its own durable install acknowledgment.
3. A reconnects and submits its retained draft against its former base and epoch. The NAS returns a stale/conflict result, preserves both the accepted revision and A's draft and operation identity, and dispatches no affected operation. The owner sees both alternatives and confirms a fresh preview to resolve them.
4. A separate operation may proceed only if its effects, read/write sets, targets and shared count/byte budget are demonstrably disjoint. Unknown overlap, incomplete coverage or budget uncertainty holds affected operations.

## State and Failures

NAS transaction records immutable rule revisions and parent, current revision, active administrator and epoch, confirmation/fingerprint, operation identity, conflict evidence, offering seal and ledger reservations. Endpoint transaction records draft/base/epoch, frozen member set and pause/start choice, pending outbox, last installed revision and acknowledgment. Atomic commit either records the complete transition or leaves prior effective state intact. Store version mismatch, malformed payload, invalid transition, failed CAS, replay with changed intent or authorization failure returns a structured failure without mutating bootstrap or the previous effective revision. Restart reloads committed records; recovery must not infer installation from a server confirmation. Unknown schema versions fail closed. Logs and status expose opaque identifiers, revision/epoch, coverage and bounded reasons without secrets or unapproved names.

## Preservation

No legacy import is in scope. Accepted revisions, earlier valid drafts, conflicting alternatives, operation IDs and original bases remain independently inspectable. A failed transition does not rewrite validated bootstrap. Frozen round membership does not grow with later arrivals. History cleanup and physical transfer are separate authorities.

## Validation

### Pure preview and origin

**Method:** Use public query with bounded metadata and a recording narrow interface

**Expected Result:** Correct origin, coverage, count/size and no command, dispatch or content access.

### Offline conflict and restart

**Method:** Two endpoint drivers, real durable stores, takeover, overlapping submission and restart

**Expected Result:** Both alternatives survive; stale request cannot change effective revision or create an acknowledgment.

### Fresh checkout dependency

**Method:** Acquire reviewed #24 release or screened pinned bytes in a fresh checkout and run its public consumer

**Expected Result:** Exact provenance and usable imports established before implementation integration is claimed.

## Risks

### A fresh checkout cannot yet obtain the reviewed \#24 package from this local pin alone.

Make a reviewed screened release or equivalent reproducible dependency available before integration; verify exact identity and public calls.

### An incomplete offering or uncertain shared budget can masquerade as independent work.

Hold the affected operation until coverage and disjointness are proven.

## Planning Consequences

Planning must allocate dependency availability, concrete transaction schemas and public-seam tests, real-store restart evidence, native documentation checks and independent phase review. Physical OS and ingress evidence remains with the owning issues.

## Sources

- [Research and approved strategy](<research.md>)
- [Endpoint contracts](<../issue17/endpoint-policy.md#decision-evaluation-and-offline-management>)
- [POL-01 acceptance](<../issue17/planning.md#pol-01--evaluate-scoped-policy-and-reconcile-offline-administration>)
- [Content independence](<../../architecture/decisions/0001-digital-brain-foundational-principles.md#p40-content-independent-core-behavior>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Codex (@imp designer) | Define scoped policy evaluation and durable offline reconciliation boundaries. |
