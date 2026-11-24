<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# Storage, registration and synchronization: research starting point

**Status:** Draft — research dialogue starting point

**Version:** 0.3

**Last Updated:** 2026-11-24

## Purpose and Scope

Start the [issue 17](https://github.com/MikeyVK/MyBrain/issues/17) research dialogue, not complete Research or approve an architecture. The first release covers generic storage, synchronization and optional registration from Windows to a self-hosted NAS, with an integrated Windows wizard before content transfer. Interpretation, semantic classification, LLMs, deterministic processing and scheduling are outside this release. Future interpretation may occur at any time, including during registration, as a separate responsibility. Product code, technology selection and development issues are outside this document.

## Problem Statement

Storage and synchronization proposals address different responsibilities. Their hand-off, guarantees, authorization and recovery need reconciliation before an architecture can be reviewed.

## Goals

- Distinguish owner decisions, proposals and observed evidence.
- Identify boundaries, unresolved choices and evidence needed for design.

## Background

[Issue 6 design](../issue6/design.md) is a complete design candidate with independent review requested, not a technology selection for issue 17. [Issue 9 policy and probe contract](../issue9/synchronization-policy-and-probe-contract.md) records owner behavioral decisions and separate test oracles; partial measurements do not establish integrated acceptance.

## Findings

| Boundary | Owner direction and limits |
| --- | --- |
| Admitted original | [P03](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p03-preserve-the-admitted-original) requires preservation as received without silent loss, subject to explicit destruction. Under [P34](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p34-universal-registrability-without-prior-understanding), preserving a reference alone does not establish target preservation, integrity or availability. Historical-byte guarantees need evidence for each custody choice. |
| Intake and recognition | [P18](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p18-explicit-intake-behavior-and-observable-completeness) separates observation, receipt and complete storage; completeness is relative to authorized scope. [P22](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p22-explicit-contracts-justify-recognition) requires versioned recognition evidence: identity, unchanged content and completed capture differ. Exactly-once delivery is not guaranteed. |
| Registration | P34 requires generic registrability without understanding or a predetermined source class, not blanket authorization. A supplied semantic classification is content, not registration metadata; distinguish technical observations, supplied claims and semantic judgments. [P38](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p38-lifecycle-metadata-stays-with-the-source-registration) keeps lifecycle metadata and staging on the same registration. Observation alone does not authorize registration. |
| Content independence | [P40](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p40-content-independent-core-behavior) requires versioned definitions to govern meaning and policy, with earlier outcomes attributable to the version used; storage and transport preserve versions and references. |
| Owner control | The issue requires a hold before first content transfer, explicit connected scope, integrated wizard and separate sync/registration choices. Issue 9 records bounded reusable rules, device and group scope, offline reconciliation and count-and-size bulk safeguards. A visible candidate or synchronization alone is not MyBrain admission. |

### Owner decision: registration and synchronization

The [issue 17 owner decision](https://github.com/MikeyVK/MyBrain/issues/17#issuecomment-7123912123) establishes these behavioral boundaries:

- When offline, locally queue the requested registration. Show **Registered** only after the MyBrain register confirms the durable reference; local queuing or submission alone does not confirm registration. The content may permanently remain on the device.
- Synchronization is independent per destination and version. A local-only policy is distinct from synchronization queued for a destination.
- The [subsequent owner decision](https://github.com/MikeyVK/MyBrain/issues/17#issuecomment-7124190366) sets one register as the confirmation authority in v1. Multiple synchronization devices and offline queuing are supported. Distributed-register work is out of scope now; it remains a future possibility without compatibility promises.
- After a confirmation is lost following submission, automatically recover the existing confirmation or safely resume the same authorized request when it cannot duplicate a source. If the service is temporarily unreachable, remain pending and recheck. Ask the owner only when source identity is ambiguous; show **Registered** only on register confirmation.

### Synthetic dialogue example, not an observed execution

A new file notes.txt containing synthetic bytes “hello” appears in an explicitly connected Windows folder. Before content transfer, the wizard must show the file, destination and applicable policy, and hold it pending an authorized action. The owner may choose synchronization only: once placement is verified, the location view can show the NAS copy and observation freshness; no registration follows merely from that copy. Or the owner may also authorize registration: a receipt must distinguish requested, pending and confirmed work, and link the source and admitted version to retrievable exact bytes when that custody guarantee applies. An observed candidate does not prove authorization or completed registration.

If the file changes to “hello again”, distinguish a new observation and pending transfer from verified placement and, if authorized, a subsequent source version. What establishes continuity and supplies historic bytes remains open. If registration succeeds but its acknowledgement is lost after submission, automatically recover the existing confirmation or safely resume the same authorized request when it cannot duplicate a source. While the register is temporarily unreachable, remain pending and recheck; show Registered only on register confirmation. Ask the owner only if source identity is ambiguous. The identity and completion evidence that prevent duplicate sources remain design questions, not proven behavior.

A small synthetic structured record containing the number 5 can be registered without knowing its meaning. Under definition v1 “at least 4” an external contract consumer would match; under v2 “at least 6” it would not. Storage must retain both definitions and the reference to v1 for an earlier result; applying meaning is outside this release. This is a P40 oracle, not implemented behavior.

### Evidence and impact

Issue 6 proposes retained originals, historical reads and idempotent operation results, but is not proof of an implemented service or a selection here. Issue 9 reports separately measured stock Windows hold and activation components; full integrated W01/W02 and recovery evidence remain open. Consult its [probe contract](../issue9/synchronization-policy-and-probe-contract.md) and [research](../issue9/research.md) for limits and observations.

The eventual architecture affects the Windows owner workflow and policy, NAS custody, registrar and retrieval consumers, versioned contracts, offline and bulk reconciliation, and sovereignty of required components. Application code, configuration, tests and helpers are prospective. Existing documentation and agent/template or enforcement boundaries need assessment if a design proposes changes; this draft changes none of those interfaces.

## Open Questions

- What proves a pre-transfer hold across supported entry paths and verified NAS placement?
- How do retained content and reference-only custody differ in availability, integrity and historical-byte retrieval when the target changes or disappears?
- What identity, receipt and completion evidence can support automatic recovery or safe resumption without a duplicate source, including across devices and offline queues? How is ambiguous source identity recognized?
- How do offline edits, policy revisions, device/group scope, conflicts and bulk offerings reconcile without silent permission or false completion?
- What compatibility and migration strategy fits synchronization, registration, retrieval and custody, including consumer impact and recovery costs?
- How will required components and dependencies satisfy open-source and owner-sovereignty requirements on Windows and NAS hosts?

## Approved Strategy

Not yet approved for issue 17. Before Research exit, the owner must decide per affected compatibility, migration and breakage-sensitive boundary. Options include preserving a supported contract, a temporary bridge or a clean break; compare consumer impact, cost and risk against evidence. No option is selected here.

## Expected Results

A later reviewed architecture can explain authorization, verified placement, registration and exact retrieval, identify ownership and versioned contracts, and demonstrate the synthetic failure and P40 cases with explicit limits. This draft does not establish those results.

## Risks

| Risk | Investigation |
| --- | --- |
| Conflating an observed file, verified copy and admitted original can overstate preservation or completion. | Separate each claim and require evidence at each boundary. |
| A reference can lose its target and retries can duplicate sources when identity evidence is weak. | Compare custody and recognition strategies; expose uncertainty and recovery limits. |

## Related Documents

- [Foundational principles](../../architecture/decisions/0001-digital-brain-foundational-principles.md)
- [Issue 6 design candidate](../issue6/design.md)
- [Issue 9 policy and probe contract](../issue9/synchronization-policy-and-probe-contract.md)
- [Issue 9 research](../issue9/research.md)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 0.1 | 2026-11-23 | Codex (@imp researcher) | Establish the issue 17 research dialogue and open boundaries. |
| 0.2 | 2026-11-24 | Codex (@imp researcher) | Record the owner decision on offline registration and independent synchronization; retain lost-acknowledgement automation as an open question. |
| 0.3 | 2026-11-24 | Codex (@imp researcher) | Record the owner decision on one v1 register and automatic recovery of lost confirmations; retain duplicate-prevention evidence as an open design question. |
