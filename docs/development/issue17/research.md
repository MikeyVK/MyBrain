<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# Storage, registration and synchronization: research starting point

**Status:** Draft — research dialogue starting point

**Version:** 0.29

**Last Updated:** 2026-11-26

## Purpose and Scope

The first release starts with a fresh MyBrain register and its own synchronization policy. It covers file discovery, reference registration and synchronization from Windows to a self-hosted NAS, with an integrated wizard before content transfer. This draft records the Research discussion for [issue 17](https://github.com/MikeyVK/MyBrain/issues/17). Interpretation, semantic classification, LLMs, deterministic processing and scheduling are outside this release. Future interpretation may occur at any time, including during registration, as a separate responsibility. Product code, technology selection and development issues are outside this document.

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
| Admitted original | [P03](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p03-preserve-the-admitted-original) requires preservation as received without silent loss, subject to explicit destruction. Under [P34](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p34-universal-registrability-without-prior-understanding), preserving a reference alone does not establish target preservation, integrity or availability. Exact recovery of synchronized file contents rests on the retained server versions. |
| Intake and recognition | [P18](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p18-explicit-intake-behavior-and-observable-completeness) separates observation, receipt and complete storage; completeness is relative to authorized scope. [P22](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p22-explicit-contracts-justify-recognition) requires versioned recognition evidence: identity, unchanged content and completed capture differ. Exactly-once delivery is not guaranteed. |
| Registration | P34 requires generic registrability without understanding or a predetermined source class, not blanket authorization. A supplied semantic classification is content, not registration metadata; distinguish technical observations, supplied claims and semantic judgments. [P38](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p38-lifecycle-metadata-stays-with-the-source-registration) keeps lifecycle metadata and staging on the same registration. Observation alone does not authorize registration. |
| Content independence | [P40](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p40-content-independent-core-behavior) requires versioned definitions to govern meaning and policy, with earlier outcomes attributable to the version used; storage and transport preserve versions and references. |
| Owner control | The wizard holds content until an applicable rule or owner decision permits transfer. Authorizing synchronization to the MyBrain server covers source registration on completion and retention of each synchronized version. Indexing alone creates no source. The owner can also register a reference while keeping the content on the device. Issue 9 supplies the rules for connected scope, device groups, offline reconciliation and bulk safeguards. |

### Owner decision: registration and synchronization

The owner has settled three outcomes for files in scope. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

| Owner action | What MyBrain can confirm |
| --- | --- |
| Index the file | The overview uses filesystem metadata such as name, location, reported size and available timestamps. Indexing leaves file contents unopened and computes no content fingerprint. It creates no source registration or restorable content version. |
| Register the reference | The single v1 register confirms the locator and its registration context. If the recorded locator is updated, its history shows which address was recorded at each time. The reference contains no target bytes or evidence of a target content version. It cannot establish whether the target existed, still exists, was lost, is reachable now, or has changed or stayed the same. |
| Synchronize the content to the MyBrain server | The first completed authorized synchronization registers the source. The captured contents start the file's MyBrain content history. If the register already recognizes a confirmed reference to the same source, the first content version belongs to that registration. Every completed content version remains exactly recoverable from the server after later edits and while the client is offline. The server may reuse previously stored data. Intermediate client edits that never completed synchronization have no server recovery guarantee. |

The earlier decisions on offline requests, destinations and confirmation still apply. [Issue 17 offline registration decision](https://github.com/MikeyVK/MyBrain/issues/17#issuecomment-7123912123)

- When offline, locally queue a requested reference registration. Show **Registered** only after the MyBrain register confirms the durable reference; local queuing or submission alone does not confirm registration. The content may permanently remain on the device.
- Synchronization is independent per destination and version. A local-only policy is distinct from synchronization queued for a destination.
- The [subsequent owner decision](https://github.com/MikeyVK/MyBrain/issues/17#issuecomment-7124190366) sets one register as the confirmation authority in v1. Multiple synchronization devices and offline queuing are supported. Distributed-register work is out of scope now; it remains a future possibility without compatibility promises.
- After a confirmation is lost following submission, automatically recover the existing confirmation or safely resume the same authorized request when it cannot duplicate a source. Recovery of a synchronized version must also avoid duplicating that version. If the service is temporarily unreachable, remain pending and recheck. Ask the owner only when source identity is ambiguous; show **Registered** only on register confirmation.

### Owner decisions on renames, replacements and restart reconciliation

When the evidence establishes that the owner renamed `draft.txt` to `final.txt`, MyBrain automatically keeps the existing source and its history under the new name. When the evidence establishes an independent copy, MyBrain automatically starts a separate history for it upon registration. Its first version may contain the same bytes as the original. If all MyBrain observed was that `draft.txt` disappeared and `final.txt` appeared with matching content, both explanations remain possible. MyBrain asks the owner which history applies only when the evidence leaves the source identity ambiguous. [Issue 17 expected behavior](https://github.com/MikeyVK/MyBrain/issues/17) and [P20 on continuing identity](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p20-identity-state-and-exemplar-are-distinct)

A drawing application saves an edit to `Floor plan.pdf` by writing a temporary file and replacing the registered working file at its existing path. When the client observes that complete replacement, MyBrain automatically continues the same source, even if the filesystem assigns a different file identifier. Completed, authorized synchronization of the changed contents adds a recoverable version. Concurrent edits remain subject to the conflict rules. Indexing alone still creates no source or content version. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

On restart, the laptop compares the file at its known registered working path with the last state confirmed for that device, then reconciles that source and path with the server's confirmed records. An authorized synchronization can compare contents when names, sizes and timestamps are insufficient. If the file cannot be read, verification stays pending. An index-only folder keeps its metadata-only scope. Changed contents at the same known path continue the existing source history by default, even if the owner put an unrelated file there while the client was stopped. Only a completed, authorized synchronization confirms the changed contents as a recoverable version. The check covers the state found on restart. Intermediate saves that never synchronized have no recovery guarantee. Concurrent edits of that same source follow the existing content-conflict policy. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

A restart, changed timestamps, a different filesystem identifier or different bytes alone give MyBrain no reason to propose a different source. At a known registered path, an identity question requires concrete evidence of competing sources that reconciliation cannot resolve. For example, two devices can have confirmed different assignments for that path. The laptop last synchronized `Plan.pdf` as source A. While its client was stopped, the desktop synchronized a rename of A to `Plan-A.pdf`, then synchronized a separate source B at `Plan.pdf`. On restart, the laptop has local changes at the old path. Its last confirmation identifies A there, while the server identifies B there. If reconciliation cannot establish which source the local edit belongs to, MyBrain preserves the change and asks the owner before assigning the history. This comparison uses the recorded source assignments and requires no interpretation of the plan. [P22 on evidence for recognition](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p22-explicit-contracts-justify-recognition)

While the laptop's `Plan.pdf` could belong to either A or B, MyBrain keeps the changed contents intact on the laptop. It holds the upload even if both sources separately allow transfer to the NAS. The NAS receives no temporary copy, neither history gains a version, and the pending change is not distributed. An incoming copy of B must wait if it could overwrite the local edit. A separate file whose synchronization is demonstrably independent can finish. Once the owner identifies the source, MyBrain rechecks the applicable authorization and safeguards. Only completed, authorized synchronization confirms the new version. [Issue 17 acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17) and [issue 9 decision D28](../issue9/synchronization-policy-and-probe-contract.md#policy-resolutions-accepted-on-2026-11-08)

### Owner decision on the working file and earlier versions

In the first Windows release, File Explorer and ordinary applications open the source's current working version at its normal path. The owner sees one working file, without numbered copies or a version chooser. While offline, the device can open only the working contents it actually holds. When it reconnects, synchronization needs to recognize the revision on which a local edit was based and the revision currently selected on the server. That evidence lets MyBrain identify conflicting edits. It does not require a local history repository. If a conflict remains open, the previously selected current version retains its place regardless of arrival order. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

Suppose the owner requests offline access to `Floor plan.pdf` when version 3 is current. While the download waits, version 4 becomes current for the same source. Once the selected source, destination, available space, effective policy and safeguards have been checked, the permitted download fetches version 4 without another confirmation. Opening the usual path then shows version 4. If the owner explicitly requests historical version 3, a separate retrieval entry point delivers its exact contents and leaves the working file on version 4. A separate application or web interface could provide historical access. The choice of interface is open. [Issue 17 acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

To work from the older floor plan, the owner retrieves version 3 separately, then deliberately saves or copies its contents over `Floor plan.pdf` at the usual working path. If MyBrain recognizes that replacement as an edit of the same source, ordinary authorized synchronization records it. With no conflict, version 5 becomes current with the exact contents of version 3. Versions 3 and 4 remain retrievable. Independent edits follow the conflict rules, and ambiguous source identity goes to the owner. This uses ordinary file operations and requires no dedicated restore command. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

Keep dependencies on the device's operating system and filesystem to the minimum needed for the agreed behavior. For this workflow, Windows supplies ordinary working-file access, observations of local changes, and Explorer integration for the server-only entry and retrieval on open. The rules for recognizing sources, applying policy, reconciling conflicts and retaining and retrieving exact versions must work independently of a particular shell or filesystem. [Issue 17 expected behavior](https://github.com/MikeyVK/MyBrain/issues/17)

### Owner decision on conflicting offline edits

A desktop and a laptop start with the same order for 10 items. The desktop changes the quantity to 12 and synchronizes. That version is current when the laptop synchronizes its independent change from 10 to 15. Both completed versions belong to the same source. While the conflict remains open, opening the order still shows 12 by default. MyBrain flags the unresolved conflict and explains that the two edits started from 10. Arrival order cannot tell the owner which quantity was intended. [Issue 17 expected behavior](https://github.com/MikeyVK/MyBrain/issues/17)

The owner can keep 12 as current or choose 15 so that the order opens with the laptop's value. Where the file format and available tools support it, the owner can compare the versions or save a manually combined result as a further version. MyBrain presents feasible choices with their effects and waits for the owner to resolve the conflict. The exact bytes of both synchronized inputs remain recoverable after any choice. [P36 on historical records and current views](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p36-enduring-identity-historical-records-and-current-views-are-distinct)

### Owner decisions on deletion and freeing local space

Suppose `Planning.xlsx` is synchronized to the laptop and desktop. The owner deletes it in Windows Explorer on the laptop. Once that deletion is established, synchronization removes the working entry from the folder on every participating device under its applicable policy. An offline desktop reconciles when it reconnects. If the desktop has an independent edit, MyBrain shows the conflict and recovery options and waits for the owner's choice before removing its working copy. An incomplete directory listing or an unreachable desktop provides insufficient evidence of deletion. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

For the first Windows release, choosing **Free up space on this device** on the laptop must leave `Planning.xlsx` visible at its original path in File Explorer, clearly marked **Only on the server** for this device. Listing or indexing the folder leaves the file contents on the server. Opening the entry in Explorer retrieves the contents when the server is reachable, so the owner's usual application can open the file. If the server is unreachable, the entry remains visible and marked server-only, and opening it reports that the contents are unavailable on this device. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

After `Planning.xlsx` has been fully retrieved, the owner can close it, disconnect the laptop and reopen it offline. MyBrain keeps the contents on the laptop until the owner explicitly chooses **Free up space on this device**. Closing the file, elapsed time and low disk space do not release it. The first release has no automatic space-release setting. An explicit space release returns the entry to its server-only state on that device. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

Freeing space on the laptop leaves the desktop's working copy untouched. Both deletion from the synchronized working folder and local space release preserve the source registration and every previously synchronized version on the MyBrain server. Destroying retained history requires a separate explicit owner decision. [P16 on preservation and explicit destruction](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p16-preservation-by-default-and-explicit-destruction)

### Owner decision on connecting a server folder on another device

Suppose the owner connects the existing `Projects` server folder to an empty folder on a second, authorized Windows laptop. The integrated wizard first shows which contents the applicable group rules make available offline, which are on demand, and where any explicit device exceptions apply. For example, a group may keep current projects offline and archives on demand, while a recorded exception keeps archived maps offline on this laptop. The wizard identifies the origin of each setting. Compatible group rules combine and conflicting group instructions go to the owner. [Issue 9 group policy](../issue9/synchronization-policy-and-probe-contract.md#reconciliation-and-group-policy)

In the first Windows release, the owner starts with a concise summary of the effective plan for this device. The file list stays collapsed. The owner can accept a complete plan from this summary, choose the entire folder for offline use, or follow a clearly visible option to choose specific subfolders and files. Detailed choices appear on request, with a short, direct route to the items. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

For a site visit, the owner chooses the whole `Visits` subfolder and adds `Drawings/Site plan.pdf` in the same flow. For the remaining server files in the selected folder on this laptop that match neither an applicable availability rule nor an explicit selection, the summary proposes **Fetch when opened**. The owner can keep that proposal or change it before confirming. Inherited settings, device exceptions and explicit selections still govern the files they cover.

One confirmation covers the combined plan. The summary identifies the files to download for offline use, their count and total size, with the existing bulk safeguards. Files confirmed for **Fetch when opened** appear in Explorer and stay server-only until opened. The choices leave the connected folder's index scope and other devices' policies intact. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

### Owner decision when an offline download exceeds free space

Suppose the owner selects 12 GB to keep offline and the laptop has 8 GB free. A saved preference in the first Windows release determines the wizard's proposal. The default is **Start when enough space is available**. The preference alone creates no job. Explicitly confirming that plan once creates a visible **Waiting for space** job. Once enough space is available, MyBrain rechecks the authorized selection, available space, effective policy and bulk safeguards. If they still permit the work, downloading starts without a second confirmation. Work outside the authorization stays pending.

With the alternative **Save as draft** preference, the selection remains editable. Even after space becomes available, the owner must return and confirm the plan before it starts. In either case the owner can reduce the selection. MyBrain keeps other local files in place and reports the full selection as available offline only when all required contents are on the device. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

### File discovery and the cost of sharing it

**Owner decision for v1.** Connecting a folder authorizes recursive indexing of its ordinary files and subfolders, including later additions. A newly created ordinary subfolder enters the shared index under the existing choice. Files whose names or locations must stay out of the index belong outside the connected folders. The owner deferred a separate system of subfolder index exclusions unless a concrete workflow requires keeping otherwise inseparable material together. Large caches raise questions about speed, storage and clutter. Their size alone does not establish a privacy requirement. Indexing alone authorizes neither content transfer nor source registration. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

Take a 4 GB video in a folder connected only for indexing. Its name, location, reported size and available timestamps suffice to list it. The laptop leaves its 4 GB of content unread. If the owner later authorizes an action such as comparing two files by content, and that action needs a fingerprint, the laptop can read the files and compute it then. A local read or fingerprint calculation alone authorizes neither uploading file contents nor registering a source. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

A Windows laptop can list an ordinary local folder and read each entry's name, attributes, reported file size and available timestamps without opening its contents. A folder entry supplies no recursive count or size. To report a total, the laptop must visit the eligible children or use an earlier observation with known coverage. A link or a virtual folder can lead elsewhere. Some providers fetch data when a directory is listed or a placeholder opened. The scope therefore matters **before** the client expands the folder. [FindFirstFileExW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-findfirstfileexw), [WIN32_FIND_DATAW](https://learn.microsoft.com/en-us/windows/win32/api/minwinbase/ns-minwinbase-win32_find_dataw) and [Windows file attributes](https://learn.microsoft.com/en-us/windows/win32/fileio/file-attribute-constants)

| What the owner wants to know | What needs to leave the device | What the owner's server needs to remember |
| --- | --- | --- |
| “How much is in this offering?” | An optional summary with the folder or offering reference, effective rule version, observation time, eligible count, combined reported size and coverage. Local review needs no transmission. | One summary can answer the bulk question. It supplies no per-file location history. |
| “Which file is on the laptop?” | A scoped listing can send relative names, device/folder references and freshness. A live, authorized browse can return just the requested details. Filenames can themselves reveal private information. | A shared listing supports last-known browsing when the laptop is offline. With only a summary, detailed browsing must wait for the laptop. |
| “Has it been copied or registered?” | An authorized server sync transfers what the server needs to recover the content version. A reference-only request sends the locator and request evidence while content stays on the laptop. | The sync view records completed placement per destination and version. Server sync binds each completed version to its source and preserves exact recovery. Lifecycle history stays on the same registration. |

Issue 9 permits an accepted rule to handle matching files automatically (D02), subject to the bulk safeguards for the whole related offering (D18–D19, D35). Within connected folders the default is a shared per-file overview, including files that remain local, and retained observed location, decision and execution history (D32–D34). Rules are shared and manageable by default. Issue 17 revises the earlier D03/D36 separation of synchronization and intake for completed client-to-server content sync. Authorization for that sync covers registration. A file excluded from content sync remains indexed and can be registered by reference under a separate applicable rule or explicit choice. Narrowing discovery alone leaves existing registrations, observed history and copies under their respective retention rules. [Issue 9 policy decisions](../issue9/synchronization-policy-and-probe-contract.md) and [P19 on intake scope](../../architecture/decisions/0001-digital-brain-foundational-principles.md#p19-selectivity-defines-intake-scope-rather-than-value)

Rule evaluation determines what a transfer decision needs. For example, the laptop can evaluate an extension-based sync rule using indexed names and offer only the matching files for transfer. To evaluate the same rule centrally, the server needs the relevant names or extensions. In either case the shared index can still show files that the sync rule leaves on the laptop.

#### Three everyday decisions

The quantities below describe synthetic workloads. Counts refer to distinct files, locations or confirmations. Physical database rows, index sizes and network overhead depend on the design.

| Workflow | What is read and transferred | Impact on MyBrain |
| --- | --- | --- |
| **A project with 12 working files and 40,000 generated files.** The owner connects `Project/Work`. The generated files are in its unconnected sibling `Project/Build`. | The laptop indexes the 12 working files, including two in a newly added `Work/Drafts` folder. A sync rule keeps the drafts local and authorizes the other ten previously unregistered files for NAS sync, subject to count and size checks. The unconnected `Project/Build` stays outside discovery. | The shared index can show 12 laptop locations. Completing the ten first server synchronizations registers ten new sources with one recoverable version each. The two drafts remain index entries. Connecting `Project` instead would also bring the 40,000 generated files into index scope, even if a sync rule kept their contents local. |
| **Import 240 photos of 5 MB each across two folders.** The owner selects six previously unregistered photos for synchronization to the MyBrain server. | A summary of both folders gives 240 files and 1,200 MB. During local selection, names can stay on the laptop. Sharing a detailed list discloses 240 names. The selected files account for 30 MB of source content to copy. Sending thumbnails would disclose image content as well. | One summary can inform the decision. Within the D32 shared overview, another device could browse 240 last-known locations. Completing those six synchronizations gives six NAS locations, six sources and six recoverable first versions. The other 234 photos remain index entries unless separately admitted. A permanent summary-only view would narrow that default. |
| **Record a manual's location on a removable drive.** | On Monday the owner registers the drive and path for `manual.pdf`. The client sends that locator and the registration context. | One confirmed reference, zero file-content versions. On Friday, “Which location did I record on Monday?” returns Monday's locator. The answer is the same whether or not anyone edited the manual. Opening the locator attempts to access that address at the time of opening. |

#### What survives disconnection

With centrally managed rules, a thin client still needs its effective scoped rule revision and enough durable local information to enforce the hold, preserve offline decisions and retry authorized work. Suppose revision 1 allowed a copy and revision 2 narrows its scope while the laptop is offline. Other devices can show only what the laptop last reported. On reconnect, pending work is checked against the applicable revision and activation decision. Earlier outcomes keep their revision. Later arrivals fall outside a one-off approval. Changed content or effects require re-evaluation. A lost registration reply follows the single-register recovery decision above. [Issue 9 decisions D05, D12–D15 and D29–D30](../issue9/synchronization-policy-and-probe-contract.md)

Directory enumeration observes entries over time. A name can change between observation and transfer. Access errors or disconnection leave a scan partial, and a watcher can lose detailed notifications. Re-enumerating the authorized scope can restore a current view. Neither a missing entry in a partial scan nor silence from an offline device proves deletion. History can show a gap without inventing the events in it. [FindFirstFileExW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-findfirstfileexw) and [ReadDirectoryChangesW](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-readdirectorychangesw)

### Owner decision on free space at the NAS

In the first release the owner can set how much free space MyBrain must leave on the NAS. Before admitting an upload, MyBrain accounts for the additional space it will need and the space still needed by other uploads it has admitted. If admitting the upload would leave less than the configured minimum, it remains visibly **Waiting for space on the NAS**. An upload that leaves exactly the minimum is eligible if the other checks pass.

For example, suppose the NAS has 35 GB free and the owner chose a 20 GB minimum. With no competing admissions, an upload needing another 20 GB waits because only 15 GB would remain. One needing 15 GB leaves the required 20 GB and can proceed. These figures illustrate the rule. Other NAS services can consume space independently. Waiting preserves confirmed versions, and the Windows setting for local offline downloads continues to govern that device's own storage. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

### Owner decisions on interrupted uploads and changes during transfer

A laptop is uploading an 8 GB video to its authorized NAS destination when the connection briefly drops. The NAS has already received 6 GB. On reconnection the contents are unchanged, the same source and destination remain authorized under the effective policy, and the NAS can verify that those 6 GB belong to this upload of these contents. MyBrain must automatically resume by sending only the remaining 2 GB. The owner does not need to confirm again. Until the authorized upload completes, the partial contents provide no confirmed or recoverable source version. Completion confirms one version. If only the final reply was lost, the client recovers the existing confirmation under the earlier decision. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

If the laptop stays away for a prolonged period, the NAS may automatically reclaim the temporary 6 GB received for this unfinished upload. The inactivity period remains to be decided. Cleanup affects only those temporary bytes. The local file, confirmed source versions, synchronization history and authorization for the job retain their existing rules. If the laptop returns after cleanup, MyBrain rechecks the current file, the effective authorization and the safeguards. If the file is unchanged and the upload still permitted, it may need to send all 8 GB. Only completion confirms the new recoverable version, once. [Issue 17 acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17) and [issue 9 decisions D29 and D34](../issue9/synchronization-policy-and-probe-contract.md)

The v1 client takes no snapshot for an upload. Suppose the NAS has received 6 GB of the project video when a new export changes the file's contents. If the original upload is still incomplete, MyBrain abandons that attempt, even if the old contents remain readable. It checks the new contents against the effective authorization and safeguards, then synchronizes the current export when permitted. The abandoned upload adds no version. A confirmed version must restore one complete export, with no mixture of bytes from different saves. Earlier completed versions remain recoverable. If the NAS had already completed the upload and only its response was lost, MyBrain recovers that confirmation and handles the new export as a subsequent change. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

If repeated content changes during active uploads invalidate successive attempts for the same file, MyBrain keeps that file visibly queued and progressively increases the quiet period required before retrying, up to a maximum. For example, when a log changes again while MyBrain is waiting, the quiet period starts over at its current length. The interval grows only when a content change invalidates another active attempt. A file that changes continuously can therefore remain pending even at the cap. When the file stays quiet for the required interval, MyBrain automatically tries its current contents if the upload remains permitted. A successful upload resets that file to its normal waiting time. Independent files keep their own timing. The intervals, rate of increase and cap remain open design parameters. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

### Synthetic dialogue example

On Monday the laptop indexes `notes.txt`, containing “hello”. The index can show its location. The owner could register its reference and keep the bytes local. Instead, the owner authorizes synchronization to the MyBrain server. Once the server has received the version, bound it to the source and can return its exact bytes, the register confirms the source and Monday's version. If a confirmed reference already identifies this source, Monday's version attaches to it.

On Tuesday the owner makes several offline edits. On Wednesday synchronization of the final text “hello again” is interrupted. Monday's bytes remain available, and the partial upload cannot be confirmed as Wednesday's version. After Wednesday's synchronization completes, both “hello” and “hello again” are recoverable from the server even with the laptop offline. Earlier unsynchronized Tuesday edits fall outside that promise. If the reply is lost after completion, the laptop stays pending and automatically recovers the existing confirmation or safely resumes the same request. The result is one source and two completed versions. Ambiguous source identity goes to the owner.

A small synthetic structured record containing the number 5 can be registered without knowing its meaning. Under definition v1 “at least 4” an external contract consumer would match; under v2 “at least 6” it would not. Storage must retain both definitions and the reference to v1 for an earlier result; applying meaning is outside this release. This is a P40 oracle, not implemented behavior.

### Evidence and impact

Issue 6 proposes retained originals, historical reads and idempotent operation results, but is not proof of an implemented service or a selection here. Issue 9 reports separately measured stock Windows hold and activation components; full integrated W01/W02 and recovery evidence remain open. Consult its [probe contract](../issue9/synchronization-policy-and-probe-contract.md) and [research](../issue9/research.md) for limits and observations.

The eventual architecture affects the Windows owner workflow and policy, NAS custody, registrar and retrieval consumers, versioned contracts, offline and bulk reconciliation, and sovereignty of required components. Application code, configuration, tests and helpers are prospective. Existing documentation and agent/template or enforcement boundaries need assessment if a design proposes changes; this draft changes none of those interfaces.

## Open Questions

- **Which upload should go first when two ready files compete for the same NAS space?** On reconnect, 35 GB is free and the owner wants MyBrain to leave 20 GB, so 15 GB is available for uploads. Two authorized requests are ready. The older one needs 12 GB for a project file and the newer one needs 5 GB for a single archive file. Each fits on its own. Should the oldest eligible request go first, leaving the archive waiting, or should the smallest eligible file go first, leaving the project file waiting? Choosing smaller files first can repeatedly postpone a large file when new small files arrive. This choice concerns competition for the same capacity. Demonstrably independent work may continue under the existing rule. [Issue 9 decision D28](../issue9/synchronization-policy-and-probe-contract.md#policy-resolutions-accepted-on-2026-11-08)
- What information establishes the pre-transfer hold and later verified NAS placement across supported entry paths?
- What completion and receipt evidence lets the server return each synchronized version exactly and recover its original confirmation on retry, including across devices and offline queues?
- How do offline edits, policy revisions, device/group scope, conflicts and bulk offerings reconcile without silent permission or false completion?
- How will required components and dependencies satisfy open-source and owner-sovereignty requirements on Windows and NAS hosts?

## Approved Strategy

**Standalone first release.** Each synchronized working folder has one active service managing its content transfers. MyBrain can start with a folder that already contains ordinary files. For example, connecting a folder with an existing budget makes it eligible for the shared index. The owner can register its reference while the content stays local. Its first completed authorized synchronization to the MyBrain server supplies content version 1, and a later completed edit supplies version 2. Earlier index observations and reference registrations have their own histories. [Issue 17 expected behavior and acceptance criteria](https://github.com/MikeyVK/MyBrain/issues/17)

MyBrain requires no previous system. Migration tools, a coordinated handover between services, overlapping independent synchronization of the same working folder, and import of older content versions are outside v1. If an earlier system holds older versions, they remain accessible there only while it retains and serves them. Research continues on which eligible upload should go first when NAS capacity is scarce, the evidence for verifying received contents, reconciliation after restart and confirmation recovery.

## Expected Results

A later reviewed architecture can explain which discovery details each device needs, what crosses each boundary, and how operational history and source registrations grow under each choice. It can trace authorization, verified placement, registration, exact retrieval and the P40 cases to their owning components and versioned contracts. This draft does not establish those results.

## Risks

| Risk | Investigation |
| --- | --- |
| Conflating an observed file, verified copy and admitted original can overstate preservation or completion. | Separate each claim and require evidence at each boundary. |
| A recorded locator can be mistaken for evidence about its target. Retries can duplicate sources when identity evidence is weak. | Check which facts the registration supports and which evidence permits recovery of the original confirmation. |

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
| 0.8 | 2026-11-26 | Codex (@imp researcher) | Correct the external-reference example and withdraw the question that assumed knowledge of a change to the manual. Only the recorded locator and its registration context supply this history. |
| 0.9 | 2026-11-26 | Codex (@imp researcher) | Record recursive indexing within explicitly connected folders, revise the project example, and distinguish deletion of working copies from destruction of retained versions. |
| 0.10 | 2026-11-26 | Codex (@imp researcher) | Record the effects of a synchronized deletion and local space release, including offline conflicts and preservation of server history. Make the historical-version migration question concrete. |
| 0.11 | 2026-11-26 | Codex (@imp researcher) | Record the start of file content history at first completed synchronization, defer import of earlier versions, and identify the open choice about overlapping sync services during a folder transition. |
| 0.12 | 2026-11-26 | Codex (@imp researcher) | Record standalone startup with one active sync service per working folder. Replace the handover question with the open choice about local content reads during indexing. |
| 0.13 | 2026-11-26 | Codex (@imp researcher) | Record filesystem-only metadata reads during indexing and fingerprints for specific authorized actions. Ask how the owner reopens a file after freeing local space. |
| 0.14 | 2026-11-26 | Codex (@imp researcher) | Require a visible server-only Explorer entry and retrieval on open in the first Windows release. Ask how long retrieved contents should remain on that device. |
| 0.15 | 2026-11-26 | Codex (@imp researcher) | Record retention of retrieved contents until explicit local space release. Ask what the wizard should propose for an existing server folder on a second device. |
| 0.16 | 2026-11-26 | Codex (@imp researcher) | Record inherited availability, device exceptions and whole-folder or targeted offline choices. Ask whether individual files must be selectable. |
| 0.17 | 2026-11-26 | Codex (@imp researcher) | Record summary-first selection of whole folders, subfolders and individual files on Windows. Ask how to present server items without an applicable rule or explicit choice. |
| 0.18 | 2026-11-26 | Codex (@imp researcher) | Record the editable fetch-on-open proposal for remaining files and a single plan confirmation. Ask whether a new download plan that cannot fit may be queued or should remain a draft. |
| 0.19 | 2026-11-26 | Codex (@imp researcher) | Record the saved preference for confirmed waiting jobs or editable drafts when space is insufficient. Ask how a newer current revision affects a pending offline request. |
| 0.20 | 2026-11-26 | Codex (@imp researcher) | Record ordinary Windows access to the current working version and separate exact historical retrieval. Ask whether restoring earlier contents as current belongs in v1. |
| 0.21 | 2026-11-26 | Codex (@imp researcher) | Record ordinary replacement with retrieved historical contents as a new synchronized revision. Limit platform dependencies and clarify the open recognition question at a reused path. |
| 0.22 | 2026-11-26 | Codex (@imp researcher) | Record same-source continuity after a fully observed replacement. Ask where authorized contents may wait when a gap leaves source identity ambiguous. |
| 0.23 | 2026-11-26 | Codex (@imp researcher) | Record same-source continuity at a known working path after restart and illustrate two conflicting confirmed source assignments. Narrow the transfer question to that unresolved case. |
| 0.24 | 2026-11-26 | Codex (@imp researcher) | Keep an identity-ambiguous edit on its originating device while independent synchronizations proceed. Ask whether an interrupted upload must reuse verified data. |
| 0.25 | 2026-11-26 | Codex (@imp researcher) | Record automatic resumption after a short interruption using verified received data. Ask how long the NAS should retain temporary upload data after prolonged inactivity. |
| 0.26 | 2026-11-26 | Codex (@imp researcher) | Allow automatic cleanup of temporary upload data after prolonged inactivity, with the interval deferred. Ask which export should finish when a file changes during an active upload. |
| 0.27 | 2026-11-26 | Codex (@imp researcher) | Record upload without a client snapshot and abandonment of an incomplete attempt when the file contents change. Ask when to retry a frequently changing file. |
| 0.28 | 2026-11-26 | Codex (@imp researcher) | Record bounded per-file back-off for repeated uploads invalidated by edits, with a reset after success. Ask whether MyBrain should leave a minimum amount of free space on a shared NAS. |
| 0.29 | 2026-11-26 | Codex (@imp researcher) | Record the owner-set minimum free space for NAS uploads, including concurrent admissions. Ask which eligible upload should go first when only one fits. |
