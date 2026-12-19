<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# MyBrain-wide experience and independent personal memory

**Status:** Research outcome under owner direction, UX design and planning deferred

**Version:** 1.1

**Last Updated:** 2026-12-19

## Purpose

Record the development principles, the evidence behind them and the unresolved owner questions for future cross-device work.

## Scope In

Development principles, their research basis, independent human review and a handover of remaining UX questions. Cross-device and non-file cases below inform these documents only.

## Scope Out

All product choices about inventory and admission, mechanisms for meaning and replacement, and implementation of device access or disclosure are outside this outcome. So are screen design, UX planning, product changes, migration and revision of earlier decisions.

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

### What the owner chose on 19 December 2026

The owner redirected the result of #47 to a lasting [constitution for development](../../constitution.md), with open cross-device design and planning carried forward. The owner selected direction B. The personal digital brain has an independent existence from its first day. MyBrain is its first application. Other tools may operate on the same memory under the person's authority. A transfer that needs one last action from a dying application falls short. Ypsia remains the ambition.

The owner chose radical simplicity and “Hello World” as the starting point. The following example illustrates the promise without choosing a format, screen, location or delivery mechanism. Write a text, have its origin recorded, then correct its description. Now remove MyBrain unexpectedly. Can the person recognise the text, identify which description they corrected and continue independently with another tool? If only a reference was entrusted, what can the person still retrieve, and how did they know this before letting go of the only original? A readable text alone establishes only the first part. No trial is claimed.

Earlier owner statements called for a minimal registration for deliberately connected information, distinguishing metadata plus preservation of extra supplied fields per registration, controlled and versioned learning, and replaceability of even the first capabilities. The owner reopened investigation of independent development of new methods. This grants no authority to deploy a self-chosen change. The [screened conversation synthesis](../../research/public/registration-and-replaceable-capabilities.md) traces the move from files to sources, nested discovery, the difference between software and capability, self-description and the first working generation. The [comparative research](../../research/public/related-systems-and-prior-art.md) identifies precedents and counterexamples. A working system that preserves meaning across a change of registrar would be stronger evidence than a claim of originality.

### How the principles follow from the research

This is an editorial synthesis of the owner's Ypsia direction and MyBrain decisions. It preserves the argument independently of private working material. Ypsia's research separates an observation about the world, a human judgement about it and a possible means to honour that judgement. Charter 4.0 was a developing text. Earlier metaphors and ownership claims carry no automatic design or legal authority here.

| Human concern and source | Consequence for the constitution | Remaining uncertainty |
| --- | --- | --- |
| Ypsia's continuity inquiry distinguished loss of the source from loss of recorded connections. The latter can remove a document's function even when its bytes survive. ADR 0001 P02–P04, P08–P11, P20–P26 and P36–P38. | Articles 2–4 require the original where entrusted, roles, contributions, provenance, decisions and their context to remain usable beyond one product. | What can still be checked if an outside witness or a reference target vanishes? |
| Context can reveal information about others. Control of a private memory and control over disclosure differ. P13, P16–P19, P30–P35 and P39. | Articles 1, 3 and 5 keep control personal, bound intake and distinguish inspection from permission. | A shared memory may affect another person. Who can decide about subsequent use, disclosure and correction? |
| Attention influences judgement. Access barriers compound. Physical costs can be borne elsewhere. P06, P12 and the shared experiences above. | Articles 4, 7 and 8 protect understanding, accessible participation, proportionate effort and the option to stop. | Can a person with little time or an older device understand the consequence without opening every detail? |
| Concentrating operation, rule-making and appeal in one place gives that operator power. Financing and succession can deepen such dependence. P09–P11, P26, P35 and P40. | Articles 1, 5, 6 and 9 separate use, permission, review and amendment. A tool can describe itself without conferring authority on itself. | Can another independent provider take over after the successor has made fresh changes? |

### Lessons from work already begun

The following are bounded readings of committed snapshots. Paths are relative to the named snapshot. Some are local only. They are evidence about the work attempted, with no assertion of integration, current release readiness or independent product acceptance. Technical detail stays here so a constitutional reviewer can judge the human questions in ordinary language.

| Evidence examined | What it supports and where to stop | Human question to retain |
| --- | --- | --- |
| #25 `57f09db376d7c16615d6ad4eabc40cd3a0bbffd3`, `docs/development/issue25/c5-evidence.md` | Synthetic authority and custody exercises describe a later ordering failure separately from an earlier passing run. Physical acceptance remains unproven by this record. | Can I tell which action was allowed, attempted and actually completed? |
| #26 `a88b1d0d9efbaa5a728ec38e6875b0e8df295629`, `docs/development/issue26/c1-evidence.md` | The isolated history example at `c07318f11548a4ed0d8314fb877ed6911be5838e` distinguishes historical folder membership and version descriptions. It does not demonstrate retained content. | Can I follow a moved letter through time and tell which text remains available? |
| #28 `53f4e5b090f4516a8863c238b4b590a9c0e05c97`, `docs/development/issue28/validation.md` and #29 `bddfa81d9acefd3d1b8363ace73f7fe9cb8043a8`, `src/policy/go/preview/upload.go` | Policy preview, offline reconciliation and upload offer handling are separate from physical transfer. | Can I tell an intention from a confirmed outcome after reconnecting? |
| #30 `7d8aeb8ba29fe16345e622b3edd3f25ebc2e6f4b`, `src/policy/go/preview/capacity.go` | The preview checks the origin of a synthetic capacity observation and estimates whole-job needs without reserving space. | If space runs out, what can I recover of the old text and my latest changes, and when can I still choose? |
| #32 `8f62a87347efa1114413df9c3c2e67bcc470225b`, `docs/development/issue32/validation.md` and the two #35 snapshots above, including `src/web/folder.mts` | The Windows scope concerns local observation. The Web copy explicitly describes following names and sizes including subfolders without copying or synchronising. | Can I explain on either device whether I have only a reference, the content and my last correction before discarding the original? |
| #38 `116117f86fb96589021b672f8d24da68ba710520`, `docs/development/issue38/c3-install-evidence.md` | A synthetic installation exercise distinguishes a package from a running product. Even offline startup would not show independence from the application. | What can I still read, interpret and continue after the application itself disappears? |

### Constitutional review of the first edition

The separate reader identified two risks. A saved suggestion that informs a correction or decision might be mistaken for disposable assistance. A charter amendment might be mistaken for personal consent. The second reading of articles 2, 3 and 9 on 19 December found both concerns addressed and retained the question of what remains before an original is discarded. This is a reading of the promise. Human outcomes, software quality, safety and security, integrity and the formal workflow judgement still require their own evidence. The [standing review agreement](../../../README.md#independent-constitutional-review) applies throughout development.

## Questions

- In which situations does the owner inspect a connected folder or other MyBrain item, what are they trying to accomplish, and what information and actions are needed to proceed confidently? Which consequences must remain apparent under D22–D24?
- What context must remain visible while moving from overview into a source, version, result or operation and back?
- How should types be recognizable without relying solely on icons, color or prior familiarity?
- How should unknown, last-known, pending, partial and confirmed facts be distinguished across offline devices?
- How should source claims, generated context, uncertainty, corrections and historical versions be understood without implying a summary is independent confirmation?
- Which representative journeys and accessibility conditions should the owner use to judge consistency beyond storage?

## Approved Strategy

### Decision and authority

The owner selected independent existence from the first day (direction B), chose “Hello World” as the smallest starting experience and on 19 December 2026 directed that #47 close with a lasting constitution for development. The owner explicitly confirmed carrying the unresolved UX questions forward and creating a distinct continuing constitutional review role. The following limits apply to **this documentation outcome only**. They resolve what changes now and what remains in force. They give no design, implementation or data conversion mandate.

| Shared boundary in this outcome | Governing decision | Consequences here and reason |
| --- | --- | --- |
| Relationship between the personal brain and its first product | Direction B. Keep independent use possible from the outset. Dependence on a final export from a running product is insufficient. | Adopt a human test of continued use after unexpected disappearance. This creates a future compatibility obligation. It makes no claim that an existing application passes. |
| First step and scope of change | Start with the smallest meaningful “Hello World” experience. Preserve prior source, policy, transfer and device agreements. | Make the example a question for development. This postpones integration evidence. No simultaneous rollout, migration or retirement of existing work. No reclassification of an inventory or change in what a connector is permitted to read. |
| Human and technical judgement | The owner requires independent constitutional review throughout development, with software quality, safety and security, and integrity handled separately. | Incorporate the review agreement into contributor guidance now. Co routes the human account and retains disagreement. The added review costs attention and exposes value conflicts before technical approval could obscure them. |
| Cross-device work and existing commitments | Keep the prior scoped decisions intact. Carry the original UX design and planning forward as unfinished work. | Preserve D22–D24, D32–D34 and the issue 17 commitments above. Detailed consistency remains unproven until follow-up. No new UI, shared contract or changed device duty follows from closure. |

## Deferred product boundaries

The following alternatives are research leads for a later owner decision. **None is a pending choice for the constitutional documentation in #47.** No affected product behaviour can change on this authority. If future work crosses one of these boundaries, it must first obtain the applicable owner strategy and its own review.

| Excluded boundary | Costs to consider when the owner reopens this work |
| --- | --- |
| Inventory and deliberate connection | Preserve a separate inventory until admission or agree on explicit automatic admission for a bounded scope. Silent registration of every discovered item would expand access. Delayed intake can lose transient metadata. |
| Meaning and replacement | Read older meanings in place, compare versions in parallel or explicitly migrate. These trade continued compatibility work, duplicate processing and the risk of losing corrections respectively. |
| Device and disclosure | Share a common understanding while adapting actions to device capabilities. More detail may obscure an immediate risk. Hiding it can make a pending action look complete. Further disclosure involving others needs an owner discussion. |

These are questions for the owner before changing any affected boundary. No UX solution, migration method, new product release or implementation is authorised by this record.

## Expected Results

The research outcome is a durable charter, source-traceable lessons and the independent review duty. The original issue's cross-device design and implementation planning criteria remain **deferred** by owner direction. Closing this record cannot count as delivering those criteria.

### Handover for remaining UX work

- **Research to continue** — Start with the situations in Questions above. Collect the owner's explanation in their own words, including unknown outcomes. Explore a non-file source as well as a connected folder. Distinguish claims from observations.
- **Design still owed** — Bring overview, meaningful type cues with accessible alternatives, navigation back to the same context, summaries, history, status, keyboard and phone use, offline limits and mistakes to the owner. Include a pending operation mistaken for a copy. No screen or icon has been selected.
- **Planning still owed** — Relate approved tasks to #18 registration and custody, #19 policy and transfer, #20 Windows, #21 Web, #22 recovery and #23 Android. Establish the affected agreements and integration evidence before relying on device reports. Include Hello World, a renamed letter, low space, conflicting corrections and interrupted access. Assign each dependency and acceptance test against the then-current revisions.
- **Review still owed** — Keep the constitutional reviewer involved from the outset. Obtain independent workflow reviews of any future design and planning on their own revisions. A judgement on these documents cannot cover that work.

## Risks

### A folder summary could hide unavailable or stale content or imply transfer permission.

Distinguish fact types and freshness; evaluate synthetic offline and pending cases.

### A file-centric inventory could miss knowledge, retrieval, generated context and owner operations.

Expand representative tasks from the discussion map and public processing research.

### Parallel work may change contract assumptions.

Compare exact revisions and route incompatible changes through the owning issue and owner.

## Assumptions

- Examples are synthetic. Detailed interaction preferences and accessibility needs remain open.
- This synthesis records the confirmed direction. It does not claim working software or approval of open alternatives.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 0.1 | 2026-12-17 | Codex (@imp researcher) | Record initial source-bound decisions, gaps and questions for owner dialogue. |
| 0.2 | 2026-12-17 | Codex (@imp researcher) | Address intermediate QA findings and compare the screened baseline and pinned Windows and Web work. |
| 1.0 | 2026-12-19 | Codex (@imp researcher) | Record owner direction, the constitutional review, implementation evidence and explicit handover of remaining UX work. |
| 1.1 | 2026-12-19 | Codex (@imp researcher) | Clarify the owner-directed boundary of the constitutional outcome and separate future product alternatives after review. |
