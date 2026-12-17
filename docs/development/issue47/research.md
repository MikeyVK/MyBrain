<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# MyBrain-wide experience: initial research inventory

**Status:** Draft — initial research inventory; owner dialogue open  
**Version:** 0.1  
**Last Updated:** 2026-12-17

## Purpose

Early source-bound checkpoint for owner dialogue; research remains incomplete.

## Scope In

Cross-device recognition, overview, detail, status and accessibility across MyBrain, including files, intake, retrieval, descriptions, generated context, processing and owner operations.

## Scope Out

Screen design, product implementation, issue decomposition, changes to prior decisions and phase transition.

## Problem Statement

Individual workflow commitments do not yet establish how a person maintains understanding across the whole product, devices and levels of detail.

## Goals

- Trace existing decisions separately from proposals and observed behavior.
- Identify shared boundaries and open questions for owner decisions.

## Background

[Issue 47](https://github.com/MikeyVK/MyBrain/issues/47) is a MyBrain-wide epic, separate from web delivery. The [discussion map](../../architecture/digital-brain-discussion-map.md) includes functions beyond files; it is an agenda, not proof of implementation.

## Findings

### Recorded commitments

| Boundary | Established direction | Gap for this research |
| --- | --- | --- |
| Devices | [Issue 17](../issue17/research.md#owner-decision-on-one-cross-device-web-client) records one web client with shared workflows, adapted layout and device actions, including phone access to a chosen server-held version with the laptop off. | Consistency beyond v1 files without assuming identical device capabilities. |
| Connected folders | [D32–D34](../issue9/synchronization-policy-and-probe-contract.md#findings) specify the shared current or last-known overview within consciously connected scope, including local-only files. Observed location, decision and execution history remain accessible in details. | Readable summaries and freshness while retaining the existing overview. |
| Registration and content | [Issue 17](../issue17/research.md#owner-decision-registration-and-synchronization) distinguishes index, reference registration and completed content synchronization. A reference does not prove availability. | Distinguish metadata, permission, actual placement and confirmation. |
| Policy | [Issue 9](../issue9/research.md#accepted-policy-and-presentation-checkpoint) calls for plain-language intention and consequences, progressive disclosure and distinct draft, confirmed, active and pending state. | Explain status and offline reconciliation at overview and detail levels. |
| Meaning and history | [Foundational principles](../../architecture/decisions/0001-digital-brain-foundational-principles.md) require accessible use, provenance, uncertainty, corrections and historical references; current views do not rewrite history. | Explore presentation of sources, claims, generated context and version history. |

### Candidate investigation areas and dependencies

| Area | Consumers and limits | Evidence still needed |
| --- | --- | --- |
| Recognition and navigation | Files, sources, labels, generated context and retrieval in the [discussion map](../../architecture/digital-brain-discussion-map.md). | Non-file tasks, type cues including icons and accessible alternatives, continuity from overview to detail. |
| Truthful state and control | Registry #18, policy #19, Windows #20, web #21 and Android #23 have distinct responsibilities in the [v1 plan](../issue17/planning.md). | Synthetic cases for unavailable content, stale observations, pending changes, conflicts and confirmation. An indicator alone cannot prove backend state. |
| Owner operations | #22 owns export, restore and release evidence in the [v1 plan](../issue17/planning.md). [Processing research](../../research/public/processing-orchestration-responsibilities.md) separates retries and visibility from domain authority. | Progress, failure, reversibility and provenance beyond synchronization. |
| Shared contracts and acceptance | The [v1 plan](../issue17/planning.md) assigns versioned contracts to REG, human workflows to WEB and native behavior to OS adapters. | Compare actual consumer revisions and accessible tasks across devices; planning is not delivery evidence. |

### Initial alternatives for dialogue

For a connected-folder overview, consider leading with exceptions and actions; showing a compact policy and confirmed-status summary on every folder; or leading with a neutral content summary and exposing policy and status on request. The first can reduce noise but hide ordinary context; the second makes operational meaning more visible but uses scarce space; the third aids recognition but can make pending conditions less salient. These are questions, not selected designs. All must retain the existing file overview and distinguish last-known observation from confirmed effects.

The screened public baseline PDF is identified in the [repository entry point](../../../README.md#research-baseline), but has not yet been inspected in this checkpoint. The v1 documents are requirements and plans, not proof of a running product. Current Windows and Web work has not yet been compared.

## Questions

- Which information deserves priority at a glance for a connected folder, and when should ordinary policy and confirmed status remain visible?
- What context must remain visible while moving from overview into a source, version, result or operation and back?
- How should types be recognizable without relying solely on icons, color or prior familiarity?
- How should unknown, last-known, pending, partial and confirmed facts be distinguished across offline devices?
- How should source claims, generated context, uncertainty, corrections and historical versions be understood without implying a summary is independent confirmation?
- Which representative journeys and accessibility conditions should the owner use to judge consistency beyond storage?

## Approved Strategy

Not yet approved for this epic. Existing decisions remain in force. Compatibility, migration and any proposed departure for each affected shared boundary require explicit owner discussion; this draft authorizes no design or phase exit.

## Expected Results

Source-traceable owner decisions and representative observable cross-device tasks, including negative and incomplete states. Design and implementation proof remain future work.

## Risks

### A folder summary could hide unavailable or stale content or imply transfer permission.

Distinguish fact types and freshness; evaluate synthetic offline and pending cases.

### A file-centric inventory could miss knowledge, retrieval, generated context and owner operations.

Expand representative tasks from the discussion map and public processing research.

### Parallel work may change contract assumptions.

Compare exact revisions and route incompatible changes through the owning issue and owner.

## Assumptions

- Examples are synthetic; owner preferences and accessibility needs remain open.
- This checkpoint does not claim delivery, a complete source survey or an approved strategy.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 0.1 | 2026-12-17 | Codex (@imp researcher) | Record initial source-bound decisions, gaps and questions for owner dialogue. |
