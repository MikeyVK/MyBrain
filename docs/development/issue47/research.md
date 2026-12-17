<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# MyBrain-wide experience: initial research inventory

**Status:** Draft — initial research inventory; owner dialogue open  
**Version:** 0.2  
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

### Prior decisions and their scope

| Decision | Applicable boundary | Research consequence |
| --- | --- | --- |
| [D22–D24](../issue9/synchronization-policy-and-probe-contract.md#presentation-principles) | Policy choices and confirmation: explain intention and effects in plain language; never hide essential consequences in advanced settings; summarize inheritance, exceptions, reusable scope and MyBrain together; distinguish draft, confirmed, active and pending state from actual effects. | Investigate what an owner needs to know and do in each situation before comparing presentation options. No option may silently weaken these obligations. |
| [Shared web wizard](../issue17/research.md#owner-decision-on-one-cross-device-web-client) | For this v1 policy interaction the web wizard replaces issue 9's earlier native Windows wizard. Windows still enforces local rules and supports offline policy work and reconciliation. | Do not treat the superseded wizard host as an open choice. Platform-specific limits and any departure require owner discussion. |
| [Folder-time and file history](../issue17/research.md) | An ordinary search result and a historical folder result lead to the same recorded history for the selected source. The folder cutoff selects members, not the versions later offered; the owner chooses a version before exact content is retrieved. | Ask how people understand membership time, history and availability; do not assume the folder cutoff filters the selected file's history. |
| [Second Windows device](../issue17/research.md#owner-decision-on-connecting-a-server-folder-on-another-device) | For connecting an existing server folder to a second authorized Windows device, a concise confirmable effective plan starts with the file list collapsed and a visible route to specific choices. | This decision applies to that workflow; it does not prescribe every folder overview. |

### Baseline and parallel work comparison

The [screened public baseline](../../research/public/research-baseline.pdf), pages 1–4, is a conceptual research synthesis, not an approved architecture. Beyond files it proposes a daily overview of actions, dependencies, new evidence and unresolved interpretation, linked to authoritative records. It distinguishes source statements, declarations, inferences, corrections, mandates, attempts and observed outcomes; unknown outcomes require reconciliation. Its synthetic examples and migration options are research proposals, not accepted product behavior. This broadens the questions below without choosing a case model or presentation.

| Source at inspected revision | Bounded observation | Open comparison |
| --- | --- | --- |
| Windows [#35](https://github.com/MikeyVK/MyBrain/issues/35), `docs/development/issue35/windows-managed-folders-design.md` at `5d24de0e18a1f0fbd5c2dedfefdd4be7d4956e9c` | A review-status design describes locally managed metadata and distinguishes pending, active, held and paused coverage, last successful check and detected change. It is local-only and does not establish synchronization or NAS confirmation. | Compare its information needs and matching Web/agent contract with the shared overview; the design alone is not integrated runtime evidence. |
| Web [#35](https://github.com/MikeyVK/MyBrain/issues/35), `docs/development/issue35/implementation-evidence.md` at `50f1aa982204eec394c821712d5504b055185643` | The producer reports synthetic WebView-double tests for status, activity, last check, change time and keyboard focus. The cited tests do not exercise a real Windows host, watcher, agent or user files. | Joint verification and owner assessment remain open; the candidate's local status is not a general MyBrain-wide decision. |

These comparisons use the named local committed revisions, not an assertion that parallel branches have been integrated or accepted. Neither revision is reachable from the locally known remote-tracking refs; their future publication and remote availability are unverified. The initial QA comments are intermediate findings, not a phase verdict.

## Questions

- In which situations does the owner inspect a connected folder or other MyBrain item, what are they trying to accomplish, and what information and actions are needed to proceed confidently? Which consequences must remain apparent under D22–D24?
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
| 0.2 | 2026-12-17 | Codex (@imp researcher) | Address intermediate QA findings and compare the screened baseline and pinned Windows and Web work. |
