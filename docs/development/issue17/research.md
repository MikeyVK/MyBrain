<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# Storage, registration and synchronization: research starting point

**Status:** Draft — research dialogue starting point

**Version:** 0.4

**Last Updated:** 2026-11-26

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

### File discovery and the cost of sharing it

A Windows laptop can list an ordinary local folder and read each entry's name, attributes, reported file size and available timestamps without opening its contents. A folder entry supplies no recursive count or size. To report a total, the laptop must visit the eligible children or use an earlier observation with known coverage. A link or a virtual folder can lead elsewhere. Some providers fetch data when a directory is listed or a placeholder opened. The scope therefore matters **before** the client expands the folder. [FindFirstFileExW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-findfirstfileexw), [WIN32_FIND_DATAW](https://learn.microsoft.com/en-us/windows/win32/api/minwinbase/ns-minwinbase-win32_find_dataw) and [Windows file attributes](https://learn.microsoft.com/en-us/windows/win32/fileio/file-attribute-constants)

| What the owner wants to know | What needs to leave the device | What the owner's server needs to remember |
| --- | --- | --- |
| “How much is in this offering?” | An optional summary with the folder or offering reference, effective rule version, observation time, eligible count, combined reported size and coverage. Local review needs no transmission. | One summary can answer the bulk question. It supplies no per-file location history. |
| “Which file is on the laptop?” | A scoped listing can send relative names, device/folder references and freshness. A live, authorized browse can return just the requested details. Filenames can themselves reveal private information. | A shared listing supports last-known browsing when the laptop is offline. With only a summary, detailed browsing must wait for the laptop. |
| “Has it been copied or registered?” | Copying sends content to the approved destination. Registration can send a source reference and request evidence while all content stays on the laptop. Retaining exact bytes requires separate custody authority. | The sync view needs observed placement per destination and version. The single v1 register confirms a new source or a change to an existing one. Lifecycle history stays on the same source registration. |

Issue 9 permits an accepted rule to handle matching files automatically (D02), subject to the bulk safeguards for the whole related offering (D18–D19, D35). Within consciously connected locations the default is a shared per-file overview, including local-only files, and retained observed location, decision and execution history (D32–D34). Rules are shared and manageable by default. Intake needs its own applicable rule or explicit decision (D36). The owner is exploring whether entering a managed scope could itself be such a rule, and whether an explicit exclusion should stop discovery at the folder. An exclusion from synchronization alone still permits independent intake. Excluding a subtree from discovery changes the inventory boundary. An earlier independent intake decision retains its own scope. Narrowing discovery alone leaves existing registrations, observed history and copies under their respective retention rules. [Issue 9 policy decisions](../issue9/synchronization-policy-and-probe-contract.md) and [P19 on intake scope](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p19-selectivity-defines-intake-scope-rather-than-value)

Where a rule is evaluated determines what must travel. A folder rule can match the new folder's name and parent before descent. An extension rule needs the names of children where it is evaluated. A laptop enforcing that rule can send only the eligible offering. A server asked to apply the same rule needs the relevant names or extensions first. Managing rules centrally does not require sending every name to the server.

#### Three everyday decisions

The quantities below describe synthetic workloads. Counts refer to distinct files, locations or confirmations. Physical database rows, index sizes and network overhead depend on the design.

| Workflow | What is read and transferred | Impact on MyBrain |
| --- | --- | --- |
| **A project with 12 working files and 40,000 generated files in `build`.** Consider a discovery exclusion for `build` and an approved rule to copy the working files to the NAS. | The laptop sees the `build` folder name and can skip descent. It can report the 12 eligible files and their combined size. The client has no observed count for the skipped folder. Within the rule's approved bulk conditions, the copy can proceed without another click. | One rule can explain the excluded branch. The shared overview can hold 12 laptop locations and, after verification, 12 NAS locations. A sync-only rule yields zero sources under the existing policy. Per-child records in logs or history would reconstruct the excluded inventory. |
| **Import 240 photos of 5 MB each across two folders.** The owner selects six for NAS copying and explicit registration as six new sources. | A summary of both folders gives 240 files and 1,200 MB. During local selection, names can stay on the laptop. Sharing a detailed list discloses 240 names. The selected files account for 30 MB of source content to copy. Sending thumbnails would disclose image content as well. | One summary can inform the decision. Within the D32 shared overview, another device could browse 240 last-known locations. Six verified copies add six NAS locations. Six confirmed reference registrations establish six sources without a second content transfer. A permanent summary-only view would narrow that default. |
| **Keep a reference to a manual on a removable drive.** | The client can send the authorized drive and file reference with the request. A content hash, if needed for later verification, requires reading the file to compute it. | One confirmation establishes a durable source reference with zero retained payloads. Once the drive is unplugged its location is last-known. A hash can check bytes found later. Opening Monday's bytes needs a retained copy or an available version-specific external reference. |

#### What survives disconnection

With centrally managed rules, a thin client still needs its effective scoped rule revision and enough durable local information to enforce the hold, preserve offline decisions and retry authorized work. Suppose revision 1 allowed a copy and revision 2 narrows its scope while the laptop is offline. Other devices can show only what the laptop last reported. On reconnect, pending work is checked against the applicable revision and activation decision. Earlier outcomes keep their revision. Later arrivals fall outside a one-off approval. Changed content or effects require re-evaluation. A lost registration reply follows the single-register recovery decision above. [Issue 9 decisions D05, D12–D15 and D29–D30](../issue9/synchronization-policy-and-probe-contract.md)

Directory enumeration observes entries over time. A name can change between observation and transfer. Access errors or disconnection leave a scan partial, and a watcher can lose detailed notifications. Re-enumerating the authorized scope can restore a current view. Neither a missing entry in a partial scan nor silence from an offline device proves deletion. History can show a gap without inventing the events in it. [FindFirstFileExW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-findfirstfileexw) and [ReadDirectoryChangesW](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-readdirectorychangesw)

### Synthetic dialogue example

A new file notes.txt containing synthetic bytes “hello” appears in an explicitly connected Windows folder. Suppose no accepted rule covers this file. Before content transfer, the wizard shows the file, destination and proposed action. The file stays local pending authorization. The owner may choose synchronization only: once placement is verified, the location view can show the NAS copy and observation freshness; no registration follows merely from that copy. Or the owner may also authorize registration: a receipt must distinguish requested, pending and confirmed work, and link the source and admitted version to retrievable exact bytes when that custody guarantee applies. An observed candidate does not prove authorization or completed registration.

If the file changes to “hello again”, distinguish a new observation and pending transfer from verified placement and, if authorized, a subsequent source version. What establishes continuity and supplies historic bytes remains open. If registration succeeds but its acknowledgement is lost after submission, automatically recover the existing confirmation or safely resume the same authorized request when it cannot duplicate a source. While the register is temporarily unreachable, remain pending and recheck; show Registered only on register confirmation. Ask the owner only if source identity is ambiguous. The identity and completion evidence that prevent duplicate sources remain design questions, not proven behavior.

A small synthetic structured record containing the number 5 can be registered without knowing its meaning. Under definition v1 “at least 4” an external contract consumer would match; under v2 “at least 6” it would not. Storage must retain both definitions and the reference to v1 for an earlier result; applying meaning is outside this release. This is a P40 oracle, not implemented behavior.

### Evidence and impact

Issue 6 proposes retained originals, historical reads and idempotent operation results, but is not proof of an implemented service or a selection here. Issue 9 reports separately measured stock Windows hold and activation components; full integrated W01/W02 and recovery evidence remain open. Consult its [probe contract](../issue9/synchronization-policy-and-probe-contract.md) and [research](../issue9/research.md) for limits and observations.

The eventual architecture affects the Windows owner workflow and policy, NAS custody, registrar and retrieval consumers, versioned contracts, offline and bulk reconciliation, and sovereignty of required components. Application code, configuration, tests and helpers are prospective. Existing documentation and agent/template or enforcement boundaries need assessment if a design proposes changes; this draft changes none of those interfaces.

## Open Questions

- What information is needed to establish the pre-transfer hold and later verified NAS placement across supported entry paths?
- When a new subfolder first appears, may the client list its children, share only a summary, or disclose individual names? When does the shared per-file overview begin? Would the owner make entry into a managed scope an explicit intake rule for a minimal source reference?
- How do retained content and reference-only custody differ in availability, integrity and historical-byte retrieval when the target changes or disappears?
- What identity, receipt and completion evidence can support automatic recovery or safe resumption without a duplicate source, including across devices and offline queues? How is ambiguous source identity recognized?
- How do offline edits, policy revisions, device/group scope, conflicts and bulk offerings reconcile without silent permission or false completion?
- What compatibility and migration strategy fits synchronization, registration, retrieval and custody, including consumer impact and recovery costs?
- How will required components and dependencies satisfy open-source and owner-sovereignty requirements on Windows and NAS hosts?

## Approved Strategy

Not yet approved for issue 17. Before Research exit, the owner must decide per affected compatibility, migration and breakage-sensitive boundary. Options include preserving a supported contract, a temporary bridge or a clean break; compare consumer impact, cost and risk against evidence. No option is selected here.

## Expected Results

A later reviewed architecture can explain which discovery details each device needs, what crosses each boundary, and how operational history and source registrations grow under each choice. It can trace authorization, verified placement, registration, exact retrieval and the P40 cases to their owning components and versioned contracts. This draft does not establish those results.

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
| 0.4 | 2026-11-26 | Codex (@imp researcher) | Compare discovery, metadata sharing, content transfer and database growth in three everyday workflows, including excluded folders and offline devices. |
