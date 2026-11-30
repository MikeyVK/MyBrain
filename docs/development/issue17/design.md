<!-- pgmcp:v1 id=design pv=1.0.0 pf=Uk1D2XWpiag1c6nn sf=WI5iXHBKVOU91bYE -->

# MyBrain v1 — architecture for owner-controlled storage, retrieval and synchronization

**Status:** Design proposal for independent review  
**Version:** 1.0  
**Last Updated:** 2026-11-30

## Purpose

Make the owner-approved v1 journeys implementable. This is a design proposal for independent review. Product behavior and platform qualifications below are requirements for implementation evidence.

## Scope In

One owner, an owner-hosted NAS, one web client, a Windows filesystem integration, the first Android integration and the boundaries for their independent delivery. One durable registry supports retained bytes, references, folders, portable owner export and generic compact input.

## Scope Out

Semantic processing, LLMs, recommender systems, third-party sharing, migration/import of earlier provider history, simultaneous independent sync engines on the same working folder, mandatory external services, and iOS-specific delivery.

## Problem Statement

Keeping a Windows working file available, recording its location, authorizing a transfer and retaining historical bytes are different operations. Closing a browser or losing an acknowledgment must not bypass the owner's scope or strand a second source identity. A phone must be able to find and view an earlier version using the NAS while the originating computer is off.

## Functional Requirements

- One shared web workflow for policy, search, direct folder membership at a chosen time, server-held version selection/viewing, and deliberate one-file upload. Windows adds ordinary current working paths and per-device retention.
- Discover only explicitly connected locations. Apply one integrated policy decision before the first content byte; prove actual completion separately for each destination. Keep management drafts and authorized pending work through disconnection.
- Register each synchronized file or folder once on its first completed authorized NAS synchronization. Preserve every confirmed content variant and its selection history. Keep reference-only registration, qualified index-only observations and exact historic reads distinct.
- Run Android Share and intentionally connected folder workflows as early as dependencies permit. Web and Windows can enter use when their own acceptance criteria are met.

## Nonfunctional Requirements

- All mandatory application components, updates and their distributable dependencies must be auditable open source. Supported operating systems are host boundaries. No cloud identity, subscription, telemetry, remote schema resolver or proprietary add-on may be required.
- Crash recovery, revocation, concurrent submissions, held ambiguities, partial scans, stale policy and time evidence must produce observable, truthful states. Preserve secrets, opaque original bytes and owner control of reversible choices.
- A fresh MyBrain installation owns each sync root exclusively. Existing ordinary files are eligible only through selection and policy. No migration or rollback into a previous service.

## Production Design

### Process and authority boundaries

```mermaid
flowchart LR
    Web["Phone or desktop web client"] -->|"HTTPS search, history, policy, one-off upload"| NAS["MyBrain NAS service"]
    LocalUI["Same bundle on protected local origin"] -->|"Scoped endpoint commands"| Agent["Windows agent and Windows Cloud Files adapter"]
    Explorer["Explorer and native applications"] --> Agent
    Agent -->|"Scoped metadata, permits, segments, receipts"| NAS
    Android["Android share or enrolled folder adapter"] -->|"Same workflow or approved sync protocol"| NAS
    NAS --> PG["PostgreSQL register, policies and operation state"]
    NAS --> Files["Private retained objects and separate working namespace"]
    Agent --> Local["Durable endpoint state"]
```

| Component and trust boundary | Owns and exposes | Deliberately separate authority |
| --- | --- | --- |
| Shared TypeScript UI, vendored static assets | Explicit search and upload, version history, bounded viewer, policy preview and owner commands. A narrow client adapter selects NAS online or paired endpoint local capabilities. | The UI never asserts receipt, grants itself permission or enumerates arbitrary device directories. A selected browser file is limited to that submission. |
| Go NAS service, modular monolith | HTTPS access, local owner auth and device pairing; application services for policy/admission, scheduler, synchronization, custody publication, search and exact release. One deployment on the NAS, internal interfaces suitable for contract tests. | A policy editor cannot write payloads. Transfer staging cannot select a head. Search and version reads cannot register, acknowledge placement or schedule processing. |
| PostgreSQL 18 and protected Linux filesystem | One durable authority for IDs, revisions, publication order, scopes and receipts. Short exact bytes may live in bytea; large bytes belong to server-generated immutable objects. A current view references its selected retained version, requiring no second content copy for the web. | Mutable NAS working folders and private retention occupy distinct paths/roles. Endpoint/local SQLite contains operational state only. |
| Windows agent in owner's session | Go policy/execution core, small isolated Win32 Cloud Files boundary, scoped enumeration and local state, authorized sync after the page closes. Ordinary working paths supply current version only. | No autonomous native policy UI, hard-coded file meaning, independent registry or second sync engine on this root. |
| Android integration | OS share entry preselects the one file in the shared workflow. Separate explicit folder access, reconciliation and scoped queue. | User can always select a file in a browser. Web + Windows readiness does not depend on native Android; iOS integration is optional/last. |

The NAS is initially the same host as storage. An authenticated owner reaches it through owner-managed HTTPS (LAN or owner-provided remote path); no vendor rendezvous/cloud fallback. If the host is unreachable, new one-off uploads through browser or Android Share ask the owner to try again later. A lost reply to an already submitted operation recovers that operation. Endpoint Go and portable library code share pure decision/identity contracts. Native interop stays behind typed interfaces. Construct adapters in the composition root; domain code consumes narrow query/command ports and injected clocks, credentials, storage and transports. No OS callback may call the archive directly. This design adds no runtime or tests to the development-harness repository. The existing [isolated research toolkit](../../../tools/eboekhouden/README.md) supplies no reusable sync/registry runtime.

### Chosen stack and alternatives

| Choice | Selection, cost and discriminating evidence |
| --- | --- |
| Self-hosted service and snapshot-free archive | Go, PostgreSQL 18 core, local POSIX archive, SQLite endpoint state and one TypeScript web bundle. One authority and a small number of processes are feasible on a personal NAS. Costs include owning native packaging, consistency, backup and updates. Use issued maintenance versions, pin builds with provenance and verify target filesystem rather than assume a NAS brand proves durability. [Go licence](https://go.dev/LICENSE), [PostgreSQL licence](https://www.postgresql.org/about/licence/), [SQLite dedication](https://www.sqlite.org/copyright.html), [TypeScript licence](https://github.com/microsoft/TypeScript/blob/main/LICENSE.txt). |
| Native desktop sync suite plus intake plug-in | OpenCloud's measured filters, pause/activation paths and desktop behavior are useful counterexamples. No integrated whole-job first-byte barrier and immutable v1 retention have been proven across all entry paths; maintaining a separate wizard and service would duplicate authority. Do not require OpenCloud, its commercial identity stack, or import its old history. [Issue 9 feasibility comparison](../issue9/independent-windows-nas-sync-feasibility.md). |
| Separate general-purpose sync engine plus policy controller | An independent watcher/transfer engine outside MyBrain can start transfer around a UI-only hold, conflate deletes with destruction or conflict with the one supported working-root owner. Reuse an OSS transport primitive behind the admission port only after the wire-level negative oracles pass; do not give an external sync daemon unattended root access. [Issue 9 open-source cores](../issue9/open-source-synchronization-cores-and-contracts.md). |
| Central database for every byte, or archive copies of every local edit | PostgreSQL-only simplifies integrity but makes large video receipt/restore and temporary reservations costly. Pure filesystem history lacks atomic source/link/current receipts. The split follows the [issue 6 design](../issue6/design.md). Keep original bytes once per admitted payload where possible; no client snapshots or promise for unsynchronized edits. |
| Browser-only filesystem management | Phone and desktop web browsing/one-off upload work without an agent. Durable offline policy enforcement, ordinary Explorer paths, guarded source identity and background sync need the native endpoint. Packaging must keep the *same* UI and auditable OS adapter. If a required surface cannot be qualified, report the precise limitation to the owner before replacing it with a second workflow. |

Windows, NAS firmware and stock device OS facilities are host prerequisites. Prefer an owner-installable OSS browser; distribute web assets locally. Choose source-available-to-build Go/TypeScript toolchains, PostgreSQL-licensed server and public-domain SQLite; runtime OS APIs stay across an adapter. Optional browser PDF rendering uses an auditable locally bundled compatible renderer (e.g. [PDF.js](https://github.com/mozilla/pdf.js/blob/master/LICENSE)), without a cloud viewer. Reject mandatory proprietary SDK runtime, signing subscription, managed account, telemetry or hosted add-on. Audit source and actual distributions/transitive modules, generated artifacts, compiler redistribution, update/signing path, per-host native builds and offline installation. Keep signed release manifests/SBOM, dependency hashes and notices; demonstrate rebuild and offline operation with independent network capture. An owner-provisioned package/container is acceptable only if it meets these obligations. The platform docs establish capabilities, not proof of target integration.

## Test Design

### Public behavior and evidence

The earlier OpenCloud feasibility work informs the consent boundary. Each approved journey carries the same release obligation, including web access, storage and history, synchronization, reconciliation, the owner's interaction and control of the system. Sequence physical proofs by dependency and platform availability.

There is no existing application sync suite to adapt. Keep the issue 6 [acceptance baseline](../issue6/storage-acceptance.md), the issue 9 [W/R/G/B/T/I behavioral oracles](../issue9/synchronization-policy-and-probe-contract.md) and the [issue 17 examples](research.md) as contract fixtures with synthetic data. Policy/identity/scheduler tests exercise public typed commands and outputs in table-driven and generated sequences using injected clocks, offline endpoints and deterministic storage quantities. Use the real PostgreSQL publication path and real same-volume POSIX staging for crash/durability/concurrency cases. Use a controlled recording HTTP receiver, real packaged web client and native Windows/Android adapters to measure first payload ingress, offline access, hydration and network handoffs. Substituting an in-memory store or a mock “success” for those physical boundaries cannot pass the corresponding oracle. No production code, product trial, benchmarks or release proof is claimed here.

| Evidence surface | Exercised public journey and decisive result |
| --- | --- |
| Consent, bulk and discovery | Connect Work with 12 files, leave sibling Build with 40,000 unconnected; do not report those child names anywhere. An index-only 4 GB file has zero content opens or digest calls. Revoke/interrupt between preview, permit and first segment from Windows, browser and Android Share. Verify zero accepted contents before grant, no transfer to other destinations and one correct result after retry. Combine nested/joint offers over one bulk limit, split notifications and prove full totals/hold. |
| Offline rules and UI | Author/confirm offline, crash and restart local agent, then change independent and overlapping server rules while unreachable. Check durable local draft, epoch and one-off scope. Validate D08–D15 activation and D31 takeover without last-writer wins, visible stale devices and independent effects only. A newcomer can explain the summary, inherited scope, one combined confirmation and affected destinations. |
| Integrity and identity | Verify empty, binary and structured inputs, two coherent edits, mid-upload edit, 6/8 GB verified resumption, inactivity cleanup, exact retries and same ID with different digest. Force mapped-write/rename during validation and a dirty offline incoming change. No mixed or superseded bytes become a version; reference-only, copy, known-path restart replacement and contradictory A/B mappings yield their documented results. |
| History and preservation | Two edits 12 and 15 from base 10, both exactly retrievable, previous selected remains usable until resolution. Lost commit or resolution reply and stale CAS preserve branches. A file delete propagates, release stays local, no removal on partial scan. Crash before/after archive fsync, before/after publication and outbox replay. Restore an old backup with recent destruction and delayed device report. Owner-verifiable export or explicit gap. |
| Folder/time and search | Materialize an empty NAS and desktop Concepten folder while no files exist; late desktop completion never duplicates the folder source. Run the Monday/Tuesday query/selection example above; concurrent reads use one basis. Lose a direct member and confirm that the folder revision stays the same and all confirmed file versions remain visible. |
| Capacity and eligibility | Use the three numerical examples in the transfer contract, older 8 GB changed while waiting, offline Monday job vs online Tuesday job, reversed reconnect/replay and active jobs previously admitted. Exercise real disk-full, physical headroom change/recovery and back-off after editing. Observe per-item shortage, no forced latest-write transfer and no eviction of confirmed bytes. |
| Windows local and remote | Exercise a second device with group/exception, subset plus individual file, editable default on-demand and one confirmation. A 12 GB request against 8 GB free queues only after choice A; B stays a draft. Fetch selected current v4 after a pending v3 request. Free clean space, list (zero content reads), open (exact verified bytes), close/disconnect/reopen, low disk (still local), reconnect with divergent copy; no unresolved edit lost. |
| NAS web and Android | Phone browser without agent, laptop powered off, self-hosted NAS reachable. Upload permitted file, search, inspect versions, view chosen compatible older PDF identified by digest, with current working path untouched. Browser and Android Share choose the same upload and both retry manually if never submitted. Cellular confirmation applies only to selected item; auto-folder waits for Wi-Fi and pauses on switch. Native Android acceptance is independent of web/Windows release. |
| Content independence and freedom to leave | Fix exact tested input bytes containing numeric 5, store neutral input as an ordinary source, retain two immutable definition revisions (“at least 4”, “at least 6”) and exact refs to the input and the chosen definition. A separate test contract consumer computes true then false using the same implementation. Persist its two attributed result records outside the storage evaluator. Earlier result still pins v1 after v2 becomes current, even on export/restore. An opaque token says nothing about truth or value. No threshold in the sync/storage schema, defaults or transfer path. Verify UI asset/dependency egress, self-contained export and revocation as above. |

## Contracts

### Command and read interfaces

Public façades use closed versioned envelopes. IDs, canonical request identity, error shape, pagination, service incarnation and exact-payload custody inherit the [operations contract](../issue6/storage-operations.md). NAS sync/ingress endpoints and failure semantics are specified in [transfer contract](transfer-contract.md); endpoint policy, identification and desktop/mobile boundaries in [endpoint policy](endpoint-policy.md). One copy of each rule is normative there. NAS access authenticates the owner or the narrowed paired device for every operation/read. Existence, history, search results, signed URLs and retained paths must not leak outside the grant. No exposed storage backend listing or unbounded raw path endpoint.

| Read/write port (v1) | Binding and result |
| --- | --- |
| Search matching sources/observations | GET /view/v1/search with explicit term, search scope, page limit and opaque cursor. Technical name/location and reference fields only. Return source-ID-bearing matches and separately labeled index-only observations with device/coverage/freshness; a located candidate is not represented as a confirmed source. A reference may report a locator history and no content. No file reads, registration or analytics as a side effect. |
| Folder history | GET /view/v1/folders/{folder_id}/members?as_of=UTC. Return basis UUID/ordinal, observed-through time, confirmed direct file IDs/names at that basis and stable cursor. Resolve the folder by enduring identity after rename. Exclude unopened descendant trees and child content. Later observation of an earlier offline event cannot backdate confirmed membership. |
| Version list and exact view | GET /view/v1/sources/{id}/versions returns the authorized source's recorded synchronized content versions, selected-current marker, branch and integrity status at read time. Selecting a search result (also dated) always gives the same version history, including later available versions. If none, say so. GET /view/v1/sources/{id}/versions/{version}/content checks exact ownership, custody and authorization before release. Owner picks the specific version. Server streams only its verified bytes. PDFs/images under an admitted size/format can be viewed on the phone, offline laptop irrelevant. Unsupported types can be retrieved exactly as downloads with a truthful message. No script execution from owner file content in the trusted UI; isolate rendering, narrowly scope media tickets and disable viewer external fetching. |
| Source reference and folder creation | Authorized RegisterReference(locator,context,requestId) calls the registrar; no network probe/hash of the target. An offline reference intent is retained locally, confirmed only by the register. Affirmed locator mapping later binds the first synchronized content to that same ID. SyncFolderStructure(root,parent,entry,job) ensures a real authorized destination directory exists, then confirms one minimal source and direct relationship per positive directory, including intermediate and empty folders. Children need no enumeration for this step and acquire no permission. |
| Conflict resolution and ordinary restore | ResolveConflict(source, expectedSelection, candidateSet, action, ownerDecision) compares the observed heads and unresolved set, records a choice/outcome, retains both originals. Historical read-only access never changes the working path. Owner deliberately saving exact historic bytes over the current file creates a fresh normal revision, subject to recognition and sync checks. |
| Lifecycle/exit | Explicit export reads a bounded publication as described below; ConfirmDestruction is an independently authorized custody command with exact scope. RevokeGrant stops future access/transfer at server enforcement; it cannot recall bytes already delivered. File deletion, local space release, sync-history cleanup and unfinished-data cleanup are separate commands. |

Use bounded requests/results and signed opaque cursors pinned to query, owner, basis, incarnation and last ordering key. Unknown versions/schema members are rejected with no writes. Session expiry or revoked access is not disappearance of an item. Request/status errors distinguish not authorized, stale policy, partial/unreadable, unsupported platform, uncertain identity, content conflict, changed source, full disk, no history, unavailable/corrupt/destroyed bytes and a retryable transport interruption. Map these to a clear remedy without leaking file names to unauthorized callers. Repeated valid read cannot consume an approval or create another receipt.

### Stored evidence and confirmation time

Retain issue 6's generic immutable item/revision/binding/publication distinction. A folder is an ordinary minimal source with no byte payload. A reference's revision can record a different locator but supplies no evidence of target bytes, change, existence or availability. A file/later upload can reuse the established source or create a separate one under the identity rules. Keep one source registration and stage/lifecycle observations with that same source. A local index row has no implicit source. A source classification supplied with an upload is owned source content or an attributed assertion, never silently promoted to a registrar fact. Keep optional exact references for definitions/inputs rather than prescribing a domain schema or a “truth” column.

| Additional logical relation | Key, ownership and invariant |
| --- | --- |
| Scope observation / device slot | (device,root,entry,observation seq). Separately store current locator, native evidence, last affirmed source mapping and base, scope/rule, freshness, coverage. Store minimal local data; approved server projection is last-known. No durable registry item for each indexed child. |
| Source, content version, selection | Enduring source ID has ordered immutable content or locator revisions; retained payload owns exact length, hash and backend identity. Revision has source/base/publication. Separate append-only selected-head record with CAS. Source ID cannot be inferred from equal hash. No version is created by checking membership, reading files or selecting an already existing revision. |
| Direct membership | Link identity references stable folder and file IDs. Append (link ID, parent, child, technical name, attach/detach, confirmed publication, source evidence). Indexed by parent and child and publication. A confirmed move closes the old link and opens the new in one publication. Store direct child membership only; path walk guards cycles for folder hierarchy. Changes to a file's membership do not advance the containing folder's own revision. A folder rename/parent change can update its own descriptive history while retaining its identity. Index by source/publication, operation and destination; no complete manifest per folder revision. |
| Operation and working placement | Decision/job, attempt, durable segments, reservation, verified source generation, destination acknowledgment, conflict and outbox IDs are operational. Immutable result references the publication, exact source/variant and selected/branched state. Device hydration/placement is separate. Protected archive material must not be copied into logs. |
| Confirmation timeline | Under one serialized registry clock, each publication obtains its immutable basis and ordinal; a transaction/sequence allocated before commit cannot prove wall-clock confirmation. Enable PostgreSQL commit timestamps for publication transactions and persist a permanent basis-to-commit-time ledger in ordinal order before allowing any new confirmed basis to be reported. Recover an outstanding ledger row by its recorded full transaction identity immediately on restart; keep the publisher from advancing before the watermark is caught up. Read views use only the last complete watermark, and signal bounded lag. Pin historical queries to the last ordinal confirmed by the UTC cutoff in that incarnation. Use monotonic effective times for a healthy server clock, ordinal ties, check backwards clock steps and return an explicit uncertain interval rather than guessing. Preserve the immutable mappings in backup/export; fail closed if commit evidence expires before capture or time cannot be placed. Acknowledgment arrival on a client is not the authority. [PostgreSQL commit timestamps and their lifetime](https://www.postgresql.org/docs/18/functions-info.html). |

Monday evening the NAS confirms Schets.pdf and Begroting.xlsx in Concepten. On Tuesday it confirms Schets moving to Definitief. On Friday the same stable folder queried at either cutoff returns both files for Monday and just Begroting after Tuesday's move; its folder source revision remains unchanged throughout. Selecting Schets from Monday gives the full history available on Friday; selecting Monday v1 returns v1 and choosing Wednesday v2 returns v2. If Begroting's first confirmed content was Wednesday, its Monday membership still leads to its recorded history; with no confirmed contents ever, report that. No reconstruction of unobserved offline reality.

### Owner sovereignty and preservation

Separate deployment control, enrollment, credentials, ciphertext and data paths. The owner chooses storage/backup location, approves root and destinations, can list/revoke sessions/devices, and can stop a flow without losing retained data. Ship no external account requirement, engagement metrics, advertising beacons, automatic AI analysis or third-party viewer. Operational logs contain job IDs and reason codes by default; detailed names/metadata are sensitive owner data and scoped like the index. No remote upload diagnostics by default. Secure state and backups with owner-controlled keys, TLS and OS ACLs. The NAS and authenticated owner's endpoints can read plaintext to serve content; this is not an end-to-end secrecy claim against the owner’s NAS admin, device malware or physical acquisition.

Implement an owner-initiated, documented export of one pinned publication: versioned UTF-8 JSON/NDJSON schema, all authorized stable IDs and revisions including branches and exact bytes, locator/reference history, link/selection history, decisions, receipts, definitions/bindings, private/non-exported endpoint states declared by scope, hashes/lengths and a readable manifest listing missing/unavailable states separately. Export current and historical files under safe generated relative names, with a cross-reference to original names, duplicate-name/path handling and no following external links. Include a manifest of the exported system state and schema, exclude live secrets, and list device-private or offline information that was unavailable. For full owner exit collect authorized private endpoint exports when available rather than claiming central omniscience. Reading a finished export, checking digest/byte length, identifying the current selection and following a link requires no MyBrain binary. Restore is a different controlled operation.

Adopt the [issue 6 joint backup, destruction and restore guard](../issue6/storage-preservation.md). Pin database/retention basis under custody controls, hash and verify every retained object referenced by the snapshot, capture schema/config/version manifest, close backup last. On restore offline verify complete set, owner-held independent freshness evidence for destruction, surviving exact IDs, metadata and payloads, rotate incarnation/credentials and reconcile device baselines before release. If the external anti-rollback evidence is unavailable, keep the restore offline. Native/external copies already given to devices, unmanaged backups and physical media erasure require separate truthful residual disclosure. A previewed owner-authorized whole-source destruction inventories dependencies/backups, fences new reads/publications and performs independently auditable removal. Never infer it from normal delete, revocation or expiry. Narrow custody paths and an independently retrievable control receipt survive a lost reply. Scope/guarantee that cannot be met is refused before destructive effects.

| Charter evidence | Architecture consequence | Independent owner observation |
| --- | --- | --- |
| P1/P7, both editions: inspectability and exit | Open schemas, exact bytes and verifiable hashes, versioned rules/receipts, self-hosted storage | Restore and inspect an export with stock tools and network denied. Reconcile declared missing/retained data. |
| P3/P8: honest record of reality | Partial/superseded/stale/uncertain states, branch retention, last-known device time | With disconnected endpoint, distinguish confirmed NAS bytes, known location and a reference. |
| P4/P5/P9: quiet use and explicit reversible consent | First-byte gate in sender and NAS, no engagement notifications, delayed confirmation, withdraw without destroying data | Capture zero content before authorization, revoke during transfer, observe tangible hold and retained history. |
| P2/P6 and open-core/anti-lock-in spirit | No external inference/vendor account or special input class required for storage and search | Register opaque bytes or a small neutral record, export exact bytes and definitions without an external request. |

[Charter 1.0, principles and anti-principles](https://github.com/MikeyVK/ypsia/blob/a66f12ed3ac1bd717aa715932886a55206e64556/docs/CHARTER.md#L103-L165) and [charter 0.6, open core](https://github.com/MikeyVK/ypsia/blob/a66f12ed3ac1bd717aa715932886a55206e64556/docs/development/issue16/CHARTER%20Gemini.md#L219-L227). These are transferable design constraints. Ypsia healthcare, AI and commercial policy are outside MyBrain v1.

## Transition and Cleanup

Start clean with deliberate root enrollment. Preserve old systems separately if the owner needs their history. No legacy-version import, bridge, dual writer or coordinated migration ship in v1. Component updates are manifest-pinned under owner control, migrate the registry only after a verified joint backup and schema compatibility check, leave working files intact, and fail closed when downgrade cannot read the new durable state. Reinstalling a device does not mint a second source or repair a lost central register. Pause transfers and export/restore through custody controls when rollback requires restored state.

## Planning Consequences

Independent vertical acceptance units can bind to the registry/retention ports, policy/offline ports, transfer/capacity operations, Windows adapters, browser search/registration and mobile adapters. The release boundary is web plus Windows. Android has two early parallel-capable deliveries, and a possible iOS adapter follows later. Planning owns issue dependencies, build admission, evidence and release gates. Cross-cutting risks stay attached to reversible checkpoints: unsupported Windows capture/eviction semantics, NAS promotion/durability and usable-disk accounting, secure offline local UI, mobile grant persistence and complete owner export. No host, timing, third-party licence or qualification measurement is established by this design.

## Sources

- [Issue 17 owner decisions and expected outcomes](<research.md>)
- [MyBrain foundational principles](<../../architecture/decisions/0001-digital-brain-foundational-principles.md>)
- [Repository quality policy](<../../../README.md#quality-policy>)
- [NAS transfer and capture contracts](<transfer-contract.md>)
- [Endpoint and policy contracts](<endpoint-policy.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-11-30 | Codex (@imp designer) | Specify the v1 architecture and its acceptance obligations. |
