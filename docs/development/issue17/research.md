<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# Storage, registration and synchronization: research starting point

**Status:** Draft — research dialogue starting point

**Version:** 0.7

**Last Updated:** 2026-11-26

## Purpose and Scope

The first release covers file discovery, reference registration and synchronization from Windows to a self-hosted NAS, with an integrated wizard before content transfer. This draft records the Research discussion for [issue 17](https://github.com/MikeyVK/MyBrain/issues/17). Interpretation, semantic classification, LLMs, deterministic processing and scheduling are outside this release. Future interpretation may occur at any time, including during registration, as a separate responsibility. Product code, technology selection and development issues are outside this document.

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
| Owner control | The wizard holds content until an applicable rule or owner decision permits transfer. Authorizing synchronization to the MyBrain server covers source registration on completion and retention of each synchronized version. Indexing alone creates no source. The owner can also register a reference while keeping the content on the device. Issue 9 supplies the rules for connected scope, device groups, offline reconciliation and bulk safeguards. |

### Owner decision: registration and synchronization

The owner has settled three outcomes for files in scope. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

| Owner action | What MyBrain can confirm |
| --- | --- |
| Index the file | Its observed location, time and permitted metadata can appear in the overview. Indexing alone creates no source registration or restorable content version. |
| Register the reference | The single v1 register confirms the reference as a source. Its target can stay on the device and may change or become unavailable. |
| Synchronize the content to the MyBrain server | The first completed authorized synchronization registers the source. If the register already recognizes a confirmed reference to the same source, the version belongs to that registration. Every completed content version remains exactly recoverable from the server after later edits and while the client is offline. The server may reuse previously stored data. Intermediate client edits that never completed synchronization have no server recovery guarantee. |

The earlier decisions on offline requests, destinations and confirmation still apply. [Issue 17 offline registration decision](https://github.com/MikeyVK/MyBrain/issues/17#issuecomment-7123912123)

- When offline, locally queue a requested reference registration. Show **Registered** only after the MyBrain register confirms the durable reference; local queuing or submission alone does not confirm registration. The content may permanently remain on the device.
- Synchronization is independent per destination and version. A local-only policy is distinct from synchronization queued for a destination.
- The [subsequent owner decision](https://github.com/MikeyVK/MyBrain/issues/17#issuecomment-7124190366) sets one register as the confirmation authority in v1. Multiple synchronization devices and offline queuing are supported. Distributed-register work is out of scope now; it remains a future possibility without compatibility promises.
- After a confirmation is lost following submission, automatically recover the existing confirmation or safely resume the same authorized request when it cannot duplicate a source. Recovery of a synchronized version must also avoid duplicating that version. If the service is temporarily unreachable, remain pending and recheck. Ask the owner only when source identity is ambiguous; show **Registered** only on register confirmation.

### Owner decision on renames and independent copies

When the evidence establishes that the owner renamed `draft.txt` to `final.txt`, MyBrain automatically keeps the existing source and its history under the new name. When the evidence establishes an independent copy, MyBrain automatically starts a separate history for it upon registration. Its first version may contain the same bytes as the original. If all MyBrain observed was that `draft.txt` disappeared and `final.txt` appeared with matching content, both explanations remain possible. MyBrain asks the owner which history applies only when the evidence leaves the source identity ambiguous. [Issue 17 expected behavior](https://github.com/MikeyVK/MyBrain/issues/17) and [P20 on continuing identity](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p20-identity-state-and-exemplar-are-distinct)

### Owner decision on conflicting offline edits

A desktop and a laptop start with the same order for 10 items. The desktop changes the quantity to 12 and synchronizes. That version is current when the laptop synchronizes its independent change from 10 to 15. Both completed versions belong to the same source. While the conflict remains open, opening the order still shows 12 by default. MyBrain flags the unresolved conflict and explains that the two edits started from 10. Arrival order cannot tell the owner which quantity was intended. [Issue 17 expected behavior](https://github.com/MikeyVK/MyBrain/issues/17)

The owner can keep 12 as current or choose 15 so that the order opens with the laptop's value. Where the file format and available tools support it, the owner can compare the versions or save a manually combined result as a further version. MyBrain presents feasible choices with their effects and waits for the owner to resolve the conflict. The exact bytes of both synchronized inputs remain recoverable after any choice. [P36 on historical records and current views](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p36-enduring-identity-historical-records-and-current-views-are-distinct)

### File discovery and the cost of sharing it

A Windows laptop can list an ordinary local folder and read each entry's name, attributes, reported file size and available timestamps without opening its contents. A folder entry supplies no recursive count or size. To report a total, the laptop must visit the eligible children or use an earlier observation with known coverage. A link or a virtual folder can lead elsewhere. Some providers fetch data when a directory is listed or a placeholder opened. The scope therefore matters **before** the client expands the folder. [FindFirstFileExW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-findfirstfileexw), [WIN32_FIND_DATAW](https://learn.microsoft.com/en-us/windows/win32/api/minwinbase/ns-minwinbase-win32_find_dataw) and [Windows file attributes](https://learn.microsoft.com/en-us/windows/win32/fileio/file-attribute-constants)

| What the owner wants to know | What needs to leave the device | What the owner's server needs to remember |
| --- | --- | --- |
| “How much is in this offering?” | An optional summary with the folder or offering reference, effective rule version, observation time, eligible count, combined reported size and coverage. Local review needs no transmission. | One summary can answer the bulk question. It supplies no per-file location history. |
| “Which file is on the laptop?” | A scoped listing can send relative names, device/folder references and freshness. A live, authorized browse can return just the requested details. Filenames can themselves reveal private information. | A shared listing supports last-known browsing when the laptop is offline. With only a summary, detailed browsing must wait for the laptop. |
| “Has it been copied or registered?” | An authorized server sync transfers what the server needs to recover the content version. A reference-only request sends the locator and request evidence while content stays on the laptop. | The sync view records completed placement per destination and version. Server sync binds each completed version to its source and preserves exact recovery. Lifecycle history stays on the same registration. |

Issue 9 permits an accepted rule to handle matching files automatically (D02), subject to the bulk safeguards for the whole related offering (D18–D19, D35). Within consciously connected locations the default is a shared per-file overview, including local-only files, and retained observed location, decision and execution history (D32–D34). Rules are shared and manageable by default. Issue 17 revises the earlier D03/D36 separation of synchronization and intake for completed client-to-server content sync. Authorization for that sync now covers registration. Reference-only intake still requires an applicable rule or explicit choice. The owner is exploring whether an explicit discovery exclusion should stop at the folder. A synchronization exclusion still permits a separately authorized reference registration. Excluding a subtree from discovery changes the inventory boundary. An earlier independent intake decision retains its own scope. Narrowing discovery alone leaves existing registrations, observed history and copies under their respective retention rules. [Issue 9 policy decisions](../issue9/synchronization-policy-and-probe-contract.md) and [P19 on intake scope](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p19-selectivity-defines-intake-scope-rather-than-value)

Where a rule is evaluated determines what must travel. A folder rule can match the new folder's name and parent before descent. An extension rule needs the names of children where it is evaluated. A laptop enforcing that rule can send only the eligible offering. A server asked to apply the same rule needs the relevant names or extensions first. Managing rules centrally does not require sending every name to the server.

#### Three everyday decisions

The quantities below describe synthetic workloads. Counts refer to distinct files, locations or confirmations. Physical database rows, index sizes and network overhead depend on the design.

| Workflow | What is read and transferred | Impact on MyBrain |
| --- | --- | --- |
| **A project with 12 working files and 40,000 generated files in `build`.** Consider a discovery exclusion for `build` and an approved rule to synchronize the 12 previously unregistered working files to the MyBrain server on the NAS. | The laptop sees the `build` folder name and can skip descent. It can report the 12 eligible files and their combined size. The client has no observed count for the skipped folder. Within the rule's approved bulk conditions, the copy can proceed without another click. | One rule can explain the excluded branch. The shared overview can hold 12 laptop locations and, after verification, 12 NAS locations. Completing all 12 first synchronizations registers 12 sources with one recoverable version each. The excluded subtree contributes zero new registrations through this operation. Per-child records in logs or history would reconstruct the excluded inventory. |
| **Import 240 photos of 5 MB each across two folders.** The owner selects six previously unregistered photos for synchronization to the MyBrain server. | A summary of both folders gives 240 files and 1,200 MB. During local selection, names can stay on the laptop. Sharing a detailed list discloses 240 names. The selected files account for 30 MB of source content to copy. Sending thumbnails would disclose image content as well. | One summary can inform the decision. Within the D32 shared overview, another device could browse 240 last-known locations. Completing those six synchronizations gives six NAS locations, six sources and six recoverable first versions. The other 234 photos remain index entries unless separately admitted. A permanent summary-only view would narrow that default. |
| **Keep a reference to a manual on a removable drive.** | The client can send the authorized drive and file reference with the request. A content hash, if needed for later verification, requires reading the file to compute it. | One confirmation establishes a durable source reference with zero retained payloads. Once the drive is unplugged its location is last-known. A hash can check bytes found later. Opening Monday's bytes needs a retained copy or an available version-specific external reference. |

#### What survives disconnection

With centrally managed rules, a thin client still needs its effective scoped rule revision and enough durable local information to enforce the hold, preserve offline decisions and retry authorized work. Suppose revision 1 allowed a copy and revision 2 narrows its scope while the laptop is offline. Other devices can show only what the laptop last reported. On reconnect, pending work is checked against the applicable revision and activation decision. Earlier outcomes keep their revision. Later arrivals fall outside a one-off approval. Changed content or effects require re-evaluation. A lost registration reply follows the single-register recovery decision above. [Issue 9 decisions D05, D12–D15 and D29–D30](../issue9/synchronization-policy-and-probe-contract.md)

Directory enumeration observes entries over time. A name can change between observation and transfer. Access errors or disconnection leave a scan partial, and a watcher can lose detailed notifications. Re-enumerating the authorized scope can restore a current view. Neither a missing entry in a partial scan nor silence from an offline device proves deletion. History can show a gap without inventing the events in it. [FindFirstFileExW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-findfirstfileexw) and [ReadDirectoryChangesW](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-readdirectorychangesw)

### Synthetic dialogue example

On Monday the laptop indexes `notes.txt`, containing “hello”. The index can show its location. The owner could register its reference and keep the bytes local. Instead, the owner authorizes synchronization to the MyBrain server. Once the server has received the version, bound it to the source and can return its exact bytes, the register confirms the source and Monday's version. If a confirmed reference already identifies this source, Monday's version attaches to it.

On Tuesday the owner makes several offline edits. On Wednesday synchronization of the final text “hello again” is interrupted. Monday's bytes remain available, and the partial upload cannot be confirmed as Wednesday's version. After Wednesday's synchronization completes, both “hello” and “hello again” are recoverable from the server even with the laptop offline. Earlier unsynchronized Tuesday edits fall outside that promise. If the reply is lost after completion, the laptop stays pending and automatically recovers the existing confirmation or safely resumes the same request. The result is one source and two completed versions. Ambiguous source identity goes to the owner.

A small synthetic structured record containing the number 5 can be registered without knowing its meaning. Under definition v1 “at least 4” an external contract consumer would match; under v2 “at least 6” it would not. Storage must retain both definitions and the reference to v1 for an earlier result; applying meaning is outside this release. This is a P40 oracle, not implemented behavior.

### Evidence and impact

Issue 6 proposes retained originals, historical reads and idempotent operation results, but is not proof of an implemented service or a selection here. Issue 9 reports separately measured stock Windows hold and activation components; full integrated W01/W02 and recovery evidence remain open. Consult its [probe contract](../issue9/synchronization-policy-and-probe-contract.md) and [research](../issue9/research.md) for limits and observations.

The eventual architecture affects the Windows owner workflow and policy, NAS custody, registrar and retrieval consumers, versioned contracts, offline and bulk reconciliation, and sovereignty of required components. Application code, configuration, tests and helpers are prospective. Existing documentation and agent/template or enforcement boundaries need assessment if a design proposes changes; this draft changes none of those interfaces.

## Open Questions

- **If the requested historical content of a reference is unavailable, how should the owner open today's file?** On Monday the owner registers only a reference to a manual. On Friday that location holds a revised manual. The owner can open the current target directly when that is what they request. For “open Monday's version”, MyBrain can show Monday's reference and report that the exact historical bytes are unavailable. Should opening Friday's manual from that result require a separate, explicit choice?
- Which observations reliably demonstrate a rename or an independent copy on each supported client, particularly after missed notifications or an offline interval?
- What information establishes the pre-transfer hold and later verified NAS placement across supported entry paths?
- When a new subfolder first appears, may the client list its children, share only a summary, or disclose individual names? When does the shared per-file overview begin?
- What completion and receipt evidence lets the server return each synchronized version exactly and recover its original confirmation on retry, including across devices and offline queues?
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
| 0.5 | 2026-11-26 | Codex (@imp researcher) | Record source registration on first completed server sync and exact server recovery of each completed version. Update the file journeys and identify source continuity as the next question. |
| 0.6 | 2026-11-26 | Codex (@imp researcher) | Record source continuity through a demonstrated rename, a separate history for an independent copy, and the open choice of current version after divergent offline edits. |
| 0.7 | 2026-11-26 | Codex (@imp researcher) | Record the visible conflict, owner recovery choices and preservation of both synchronized edits. Ask how historical reference retrieval should offer a changed current target. |
