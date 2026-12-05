<!-- pgmcp:v1 id=planning pv=1.0.0 pf=OSfLTQ1qMuWvM9fi sf=WI5iXHBKVOU91bYE -->

# POL-01 — implementation planning

**Status:** Planning proposal for independent review

**Version:** 1.0

**Last Updated:** 2026-12-05

## Purpose

Sequence the approved scoped policy and reconciliation design into reviewable cycles.

## Scope In

Typed preview, policy authority, durable offline state and two-endpoint reconciliation.

## Scope Out

Physical OS file opens, transport admission, source registration, platform integration and UI.

## Summary

Start with one public permit and a counterexample, then add bounded scope, transactional authority, durable offline choices and two-endpoint recovery.

## Dependencies

- Approved Design and Research; local clean REG-01 handoff commit aa252a5fb74b2c455e323fe5c3f99a17646e812c. No public #24 publication or alternate-branch transfer until owner decision.
- Local object availability does not establish a fresh checkout distribution; reviewed dependency acquisition is required before integration can be claimed.
- Real PostgreSQL and separate endpoint SQLite stores are required for transaction and restart evidence; provision only within the assigned authority.
- Use the proven native Go route only where its actual binding is admitted; otherwise stop and report unavailable instead of treating harness startup as passing tests.

## Implementation and test seams

The approved Design names logical Go seams, not existing packages. Implement in the application policy module using `policy/model`, `policy/evaluate`, `policy/inventory`, `policy/authority`, `policy/store` and `policy/endpoint`; locate public facade and Go `*_test.go` files alongside those components in the admitted application module. C_1 touches the preview facade, model/evaluator and a narrow public test; C_2 extends evaluator, inventory and public vector tests; C_3 owns authority, PostgreSQL transaction adapter and public authority/history tests; C_4 owns endpoint, SQLite adapter and restart tests; C_5 composes both drivers and both durable adapters for the end-to-end public scenario. Avoid copying or changing REG-01 contracts or workflow state from the other issue.

Each behavioral slice begins with a meaningful failing public test and records its failing and passing outcome, then refactors and reruns the affected test. Use the actual admitted native Go test route and explicit changed-file gates; a missing binding is a stop, not a pass. Existing REG-01 Go fixtures and contracts are reused when available, rather than replaced by a lookalike decoder. The previously measured TypeScript consumption is evidence of that run only; it is not evidence that the Go dependency or a fresh checkout is ready. Full configured tests and branch-wide repository checks belong to Validation. An independent verdict is required at the Planning phase exit and the final implementation-cycle exit; no additional intermediate cycle is marked QA-required here.

## Risks

### The \#24 local object is not yet a reproducible dependency for a fresh checkout.

Retain the exact pin locally and resolve a reviewed release or equivalent acquisition before claiming integration.

### The application native test route or real storage target is not admitted for a planned proof.

Stop the affected cycle and report the missing binding or target; do not substitute a mock or infer readiness.

## Work Units

### C\_1 — Public scoped preview

**Goal:** Prove one bounded public metadata decision and a negative counterexample before broad policy features.

**Cycle Number:** 1

**Owner:** Imp

#### Scope In

Public preview facade, typed 12-byte sealed offering and one rule; no command or persistent policy store.

#### Scope Out

No implementation outside this cycle; no physical file-open, platform integration or pre-body transfer proof.

#### Deliverables

##### D\_1.1

Public preview and boundary: Expose the versioned public preview using a read-only metadata port; one complete enrolled-root offering produces permit and origin for an applicable rule. An incomplete or out-of-scope offering holds without any content read, write, queue or dispatch.

**Owner:** Imp

##### D\_1.2

Public counterexample evidence: A meaningful failing public-seam test first demonstrates the permitted 12-byte synthetic offer and the incomplete or out-of-scope counterexample; implement, refactor and rerun. Record the narrow Go test invocation and observed result.

**Owner:** Imp

#### Exit Criteria

Public positive and negative outcomes pass under the same implementation revision with no side effects; required native test route executes or the cycle is blocked.

#### Dependencies

- Approved Design and locally available reviewed REG-01 dependency.

#### Obligations

- Preserve approved REG-01 contracts, immutable bootstrap and query/command separation.
- Keep tests on public seams; do not treat unavailable checks, empty selection or a mock store as physical evidence.

#### Verification

##### Cycle behavior and regression

**Method:** RED, GREEN, REFACTOR through narrow public Go seam and approved native test route; retain invocation, revision and observed result.

**Expected Result:** Public positive and negative outcomes pass under the same implementation revision with no side effects; required native test route executes or the cycle is blocked.

#### Stop Conditions

- Stop on failed acceptance, unavailable required test binding, missing dependency, unresolved authority or inconsistent design.

### C\_2 — Whole offering and rule provenance

**Goal:** Extend the same public preview to bounded rule and offering decisions.

**Cycle Number:** 2

**Owner:** Imp

#### Scope In

Typed rule inheritance, explicit device exception, groups, whole offering and scoped grants; no shared confirmation or physical transfer.

#### Scope Out

No implementation outside this cycle; no physical file-open, platform integration or pre-body transfer proof.

#### Deliverables

##### D\_2.1

Scope and offering evaluation: Evaluate group and device provenance, conflicting group hold, sticky scoped grants, count and size across all sealed pages, freshness, coverage and shared cumulative budget. New or growing unknown offerings hold; unrelated work proceeds only when read/write/effect sets, targets and budget are demonstrably disjoint.

**Owner:** Imp

##### D\_2.2

Preview invariant tests: Use public typed vectors to test exception precedence, group conflict, threshold and cumulative budget boundaries, incomplete coverage, unchanged input and no command or dispatch. Follow RED, GREEN and REFACTOR.

**Owner:** Imp

#### Exit Criteria

Narrow public vector tests demonstrate whole-offering and provenance behavior; uncertain overlap or budget cannot produce permission.

#### Dependencies

- C_1

#### Obligations

- Preserve approved REG-01 contracts, immutable bootstrap and query/command separation.
- Keep tests on public seams; do not treat unavailable checks, empty selection or a mock store as physical evidence.

#### Verification

##### Cycle behavior and regression

**Method:** RED, GREEN, REFACTOR through narrow public Go seam and approved native test route; retain invocation, revision and observed result.

**Expected Result:** Narrow public vector tests demonstrate whole-offering and provenance behavior; uncertain overlap or budget cannot produce permission.

#### Stop Conditions

- Stop on failed acceptance, unavailable required test binding, missing dependency, unresolved authority or inconsistent design.

### C\_3 — Shared decision authority and history

**Goal:** Make confirmed policy revisions and administrator transitions transactionally distinct from preview.

**Cycle Number:** 3

**Owner:** Imp

#### Scope In

NAS authority, CAS, epoch, authenticated administrator, replay identity and historical query; no device installation claim.

#### Scope Out

No implementation outside this cycle; no physical file-open, platform integration or pre-body transfer proof.

#### Deliverables

##### D\_3.1

Authority and durable decision records: Implement authenticated active-endpoint check, expected base and epoch CAS, preview fingerprint and effect revalidation within one transaction. Explicit takeover changes epoch, preserves operation identity and both conflict alternatives. Distinguish confirmed-pending from device installation.

**Owner:** Imp

##### D\_3.2

Authority and P40 tests: Exercise stale base and epoch, former administrator A with current B basis, exact retry versus changed intent, owner authorization and failed atomic transition. Through the public preview use identical sealed 12-byte input with R1 permit and R2 require-owner, confirm D1 separately and retrieve D1 on its original R1 basis after R2 becomes current.

**Owner:** Imp

#### Exit Criteria

Public RED to GREEN evidence and real transactional CAS/history tests pass; preview writes nothing and failed transitions leave the prior effective revision and bootstrap unchanged.

#### Dependencies

- C_2
- Available PostgreSQL transactional test boundary.

#### Obligations

- Preserve approved REG-01 contracts, immutable bootstrap and query/command separation.
- Keep tests on public seams; do not treat unavailable checks, empty selection or a mock store as physical evidence.

#### Verification

##### Cycle behavior and regression

**Method:** RED, GREEN, REFACTOR through narrow public Go seam and approved native test route; retain invocation, revision and observed result.

**Expected Result:** Public RED to GREEN evidence and real transactional CAS/history tests pass; preview writes nothing and failed transitions leave the prior effective revision and bootstrap unchanged.

#### Stop Conditions

- Stop on failed acceptance, unavailable required test binding, missing dependency, unresolved authority or inconsistent design.

### C\_4 — Private and offline endpoint state

**Goal:** Preserve local private rules, drafts and confirmed offline choices across restart without expanding scope.

**Cycle Number:** 4

**Owner:** Imp

#### Scope In

Local SQLite records, disclosure, origin-device execution reach and reconciliation inputs; no OS provider or file-open claim.

#### Scope Out

No implementation outside this cycle; no physical file-open, platform integration or pre-body transfer proof.

#### Deliverables

##### D\_4.1

Durable local rule and draft handling: Persist and recover private local rules, unconfirmed drafts, locally confirmed choices, original base and epoch, operation IDs and frozen round/pause/start choice. Shareable device-only descriptions may synchronize without expanding execution scope; private records never enter shared outbox.

**Owner:** Imp

##### D\_4.2

Restart and conflict tests: Use two typed endpoint drivers and real SQLite stores to restart and inspect private and shared records, preserve both alternatives, keep drafts unconfirmed, distinguish identical retry and reject overlapping or uncertain changes. No fabricated remote confirmation.

**Owner:** Imp

#### Exit Criteria

Real-store restart and negative disclosure tests pass; both conflicting choices remain inspectable and no ambiguous action is dispatched.

#### Dependencies

- C_3
- Two separately protected endpoint SQLite stores.

#### Obligations

- Preserve approved REG-01 contracts, immutable bootstrap and query/command separation.
- Keep tests on public seams; do not treat unavailable checks, empty selection or a mock store as physical evidence.

#### Verification

##### Cycle behavior and regression

**Method:** RED, GREEN, REFACTOR through narrow public Go seam and approved native test route; retain invocation, revision and observed result.

**Expected Result:** Real-store restart and negative disclosure tests pass; both conflicting choices remain inspectable and no ambiguous action is dispatched.

#### Stop Conditions

- Stop on failed acceptance, unavailable required test binding, missing dependency, unresolved authority or inconsistent design.

### C\_5 — Two-endpoint reconciliation and installation

**Goal:** Demonstrate the complete cross-endpoint contract on durable stores.

**Cycle Number:** 5

**Owner:** Imp

#### Scope In

PostgreSQL authority, two typed endpoint drivers and separate SQLite stores; no real OS integration or content ingress.

#### Scope Out

No implementation outside this cycle; no physical file-open, platform integration or pre-body transfer proof.

#### Deliverables

##### D\_5.1

Reconciliation and installation boundaries: Integrate explicit takeover, stale draft reconciliation, separate confirmed-pending and per-device durable install acknowledgment, scoped independent operations and historical records. Preserve epoch, revision, frozen round and previous bootstrap on invalid transitions.

**Owner:** Imp

##### D\_5.2

End-to-end durable evidence: Start A and B on one enrolled synthetic root and 12-byte offer; A saves draft offline and restarts, B takes over and confirms conflict, A reconnects. Verify old and current alternatives, rejected stale request, no dispatch or spurious acknowledgment; acknowledge only after B or A installs. Repeat invalid version and partial failure. Exercise actual REG-01 public startup and exact-reference reader using reviewed handoff.

**Owner:** Imp

#### Exit Criteria

Public two-endpoint and real PostgreSQL/SQLite restart tests establish the stated positive and negative results. Independent QA is required for the final implementation-cycle exit.

#### Dependencies

- C_3
- C_4
- Reviewed local REG-01 handoff and qualified real database test environment.

#### Obligations

- Preserve approved REG-01 contracts, immutable bootstrap and query/command separation.
- Keep tests on public seams; do not treat unavailable checks, empty selection or a mock store as physical evidence.

#### Verification

##### Cycle behavior and regression

**Method:** RED, GREEN, REFACTOR through narrow public Go seam and approved native test route; retain invocation, revision and observed result.

**Expected Result:** Public two-endpoint and real PostgreSQL/SQLite restart tests establish the stated positive and negative results. Independent QA is required for the final implementation-cycle exit.

#### Stop Conditions

- Stop on failed acceptance, unavailable required test binding, missing dependency, unresolved authority or inconsistent design.

## Phase Deliverables

### Validation

#### D\_1

Run the approved repository_review branch profile and the workflow-required configured-scope test request once after final implementation changes; distinguish unavailable or empty checks from passing. Record real PostgreSQL and SQLite restart evidence and exact revision.

**Owner:** Imp

### Documentation

#### D\_1

Document public contract, synthetic reproduction, dependency provenance, failure states and the remaining physical OS and transfer qualification boundaries; validate affected Markdown links.

**Owner:** Imp

## Related Documents

- [Approved Design](<design.md>)
- [Research and Approved Strategy](<research.md>)
- [Issue 17 policy contract](<../issue17/endpoint-policy.md#decision-evaluation-and-offline-management>)
- [Repository quality policy](<../../../README.md#quality-policy>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Codex (@imp planner) | Plan scoped preview, durable authority and two-endpoint policy reconciliation. |
