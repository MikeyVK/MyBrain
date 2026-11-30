<!-- pgmcp:v1 id=planning pv=1.0.0 pf=OSfLTQ1qMuWvM9fi sf=WI5iXHBKVOU91bYE -->

# MyBrain v1 delivery plan and draft issue packages

**Status:** Planning proposal for independent review

**Version:** 1.1

**Last Updated:** 2026-11-30

## Purpose

Turn the reviewed architecture into independently assignable work. The six epic drafts and nineteen implementation drafts below are ready for issue preparation when the owner authorizes publication.

## Scope In

The NAS, managed Windows files and shared web client for the first usable release, early Android integration, and owner-verifiable operations.

## Scope Out

Application code or product verification on issue 17, issue publication, deployment, legacy migration, alternative clients and iOS delivery.

## Prerequisites

- Independent Design GO at ecc679c7253ebc6c4420f5524890873daed8c0fd, covering design.md, transfer-contract.md and endpoint-policy.md. The owner-approved issue 17 Research strategy supplies product scope.

## Summary

The initial web and Windows release can enter use once its own evidence passes, including ordinary phone-browser upload, search and version viewing. Android's two native entries may progress alongside it. The following draft keys are local cross-references, with no assigned GitHub issue numbers.

## Dependencies

- The dependency list in each child draft describes integration prerequisites. A team may develop against agreed fixtures beforehand; a mock cannot establish the stated physical exit evidence.

## How to publish and verify the work

Each epic and child below has a problem, expected behavior and scope, contract context, and acceptance evidence. The draft keys identify dependencies before GitHub numbers exist. On separately authorized publication, Co copies the four fields, keeps the exact-revision contract links (verify the reviewed commit is reachable in the destination repository before publishing), includes the common verification and stop conditions below in each new issue body, associates parent/child issues and substitutes the assigned issue numbers in dependency links. None of the drafts is an active worktree or a completed deliverable. The one stored cycle, C_1/D_1.1, is a documentation handoff for issue 17's configured feature workflow. No product change or cycle activation is authorized here.

**Decision inheritance.** Reuse issue 6's durable register, exact references, publication/selection evidence, revocation, preservation and neutral content model. Issue 17 supplies certified civil time, first completed NAS file/structural registration, native working placements and rules for incomplete transfers. Issue 9's D01–D36 supply scoped, versioned policy, genuine bulk checks, staged activation, takeover and independent work. Issue 17 supersedes OpenCloud-specific packaging and independent optional registration of a completed authorized NAS sync. Scoped index-only discovery and deliberate locator-only registration remain independent. Data and open export stay under owner control. No semantic interpretation, forced vendor dependency, second UI or legacy-data import enters these packages. [Issue 6 storage contract](../issue6/storage-operations.md) · [Issue 6 preservation](../issue6/storage-preservation.md) · [Issue 9 decision and probe contract](../issue9/synchronization-policy-and-probe-contract.md) · [Issue 17 Research](research.md#approved-strategy) · [Charter translation into observable behavior](design.md#owner-sovereignty-and-preservation).

**Contracts and change control.** REG-01 owns the versioned envelopes and shared compatibility fixtures against the reviewed revision. A downstream child consumes that baseline through its public port and owns only the seams named below. NAS registry/query/time belong to REG-02, physical retained objects to REG-03, authority to REG-04; policy, job, capacity and attempt publication orchestration each have a separate owner. Native integrations own operating system evidence, and the web client owns human-facing workflows. Cross-surface contracts are changed first at the owning issue, with old/new fixture results and affected consumers listed. Co routes an implementation-changing incompatibility back to Design and the original owner if a product decision changes. Consumers resume against the reviewed compatible revision. Pin consumer and service revisions in integration evidence.

**Parallel work and QA.** REG-01 establishes the common vocabulary. REG-04, POL-01 and OPS-01 can then qualify their own boundaries independently. REG-02 integrates the delivered authority gate, followed by REG-03 for real NAS directory and storage placement. Other producers may prepare against compatible fixtures before their integration prerequisites finish. Either Android adapter can start against versioned fixtures as soon as its port is defined. Its native acceptance uses the listed working dependencies, including the common web workflow. Neither adapter depends on the web/Windows release verdict or OPS-03, and neither delays that verdict. No calendar deadlines or mandatory post-release start are assigned. Co admits and initializes each actual issue separately, verifies the issue/branch and exact named PGMCP binding in its dedicated worktree, and assigns at most one mutating Imp per worktree. A separately appointed QA reviews the committed revision at each applicable boundary. A producer's checks provide evidence; the original independent QA chat owns the verdict. Public issue creation and release remain separately authorized acts.

**Verification and stops.** For implementation that changes behavior, use a small failing public-seam scenario, make it pass, then refactor and rerun what changed. Reuse existing fixtures, adaptation and native checks. Documentation, mechanical packaging and environment evidence do not need artificial failing tests. Exercise storage/OS boundaries on a representative qualified target; a mock or documentation link cannot prove durable bytes, safe release, lack of egress or OS behavior. Stop the owning child on a failed acceptance case, unsupported capability, missing authority or unresolved design conflict. Report observed state and retain pending data; do not silently widen scope, lose an owner edit or mark a requirement delivered. Reserve the full configured native suite and branch gates for the owning issue's Validation. On this documentation branch use only scoped Markdown/link and diff checks.

| Release obligation | Implementation lead | Release evidence |
| --- | --- | --- |
| Confirmed source, certified direct membership and exact recoverable contents | REG-02, REG-03, POL-04 | Monday confirmed link, Wednesday first bytes, crash gap/retry and conflict versions |
| Scope, first-byte permission, offline control, bulk and NAS capacity | POL-01–04, WIN-01, WEB-01 | Synthetic allow/hold, offline merge, stale grant, partial-file progress and free-space examples |
| Normal Windows files and deliberate per-device availability | WIN-01–03, WEB-01 | Real Explorer, full verified hydration, local release, restart, conflict and reconnect |
| One client and direct browser intake | WEB-01–03 | Phone browser upload/search/view with laptop off, selection exact and ordinary working file intact |
| Revocation, charter, clean installation, export, restore and independent interpretation | REG-01, REG-04, OPS-01–03 | P30 stream cutoff, P40 neutral 5 under two definitions, install/use with external network egress denied, stock-tool export and guarded restore |
| Android native delivery | AND-01 and AND-02 | One scoped system share and one explicitly enrolled Wi-Fi-governed folder; qualified independently of web/Windows |

All first-release obligations carry equal weight. The historical OpenCloud experiment informed one feasibility question. OPS-03 brings together real web, Windows, NAS and owner-operation evidence. The Android integration has its own acceptance; browser access on a phone already belongs to the first release.

## Epic REG — NAS register, authority and retained storage

**Problem.** The owner needs one durable source truth covering references, exact bytes, folder structure, scope and time-qualified confirmation.

**Expected behavior and scope.** Deliver a versioned authority, exact retention, certified history/read APIs and revocable protected access. Keep per-device working placement distinct from NAS confirmation.

**Context and dependencies.** None. Children: REG-01 through REG-04. [stored evidence and certified time](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#stored-evidence-and-confirmation-time).

**Epic acceptance.** Across these four children, confirm a reference link before content, store separate exact versions, recover lost replies without duplication, withhold uncertain time answers and stop disclosure after revocation. Verify the NAS backend's atomic/durable boundaries before release.

### REG-01 — Freeze v1 contracts and portable fixtures

**Problem.** Clients need to agree what counts as a source, authorization, version and receipt before they can be built independently.

**Expected behavior and scope.** Own the shared wire/fixture catalogue, canonical intent fingerprints, incarnation, CAS, typed errors, origin tags and compatibility vectors. Freeze versioned shapes and publish the fixture revision to consumers inside the repository. Runtime storage belongs to REG-02/03.

**Context and dependencies.** Starts from the reviewed Design. [versioned contracts and portable evidence](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#command-and-read-interfaces) · [accepted behavior and evidence](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#public-behavior-and-evidence).

**Acceptance.** Run the contract codec and fixture consumer for managed and unpaired manual jobs. Reject wrong incarnation, unknown members, a modified immutable-intent fingerprint and malformed exact references without dispatching a command. With a neutral 5 and two pinned definition revisions, the fixture consumer yields two different results while input bytes remain identical. Later register/export checks use these vectors with actual persisted data; this package defines neither an interpreter in storage nor a runtime database.

### REG-02 — Publish the source register and time-qualified history

**Problem.** A source, selected version, direct folder link and current working path have different histories. A late offline event must not rewrite an earlier confirmed answer.

**Expected behavior and scope.** Own PostgreSQL publication/selection CAS, immutable branch records, direct membership command, certified clock, query ports and idempotent receipt lookup. Serve both exact basis and certified civil time. Register tests can present an admitted-payload descriptor fixture for a prepared revision. Exercise the real PostgreSQL store and REG-04 gate for public reads, search, receipt and replay. REG-03 later couples this register to actual NAS placement; OPS-03 qualifies the full path.

**Context and dependencies.** Integration prerequisites: REG-01, REG-04. [stored evidence and certified time](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#stored-evidence-and-confirmation-time) · [search, history and exact retrieval](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#command-and-read-interfaces).

**Acceptance.** Confirm Monday's locator-only direct link without any file bytes and register its first prepared content revision Wednesday using a typed verified-descriptor fixture. Move a different file Tuesday. Query Friday at both cutoffs; link history is correct, folder revision unchanged, later source versions visible on selection. Positive mapping/CAS required, partial listing cannot detach. Crash between registry and ledger commits: pending with no receipt/cursor/outbox until certified, then replay once. Competing updates keep both branches and prior current; regress clock/restore incarnation and refuse unsupported time claims. Revoke a prefetched registry result/receipt at the real gate and release no later protected unit.

### REG-03 — Retain exact bytes and confirm NAS placement

**Problem.** A registration can survive while bytes are missing, or a filesystem operation can succeed without a committed registration.

**Expected behavior and scope.** Own the bytea/private immutable filesystem adapter, durable no-replace promotion, physical capacity reporting and authorized empty-directory materialization. Serve current web bytes from the same retained payload. An optional working projection reports and budgets its own placement. Do not add an independently writable NAS intake.

**Context and dependencies.** Integration prerequisites: REG-01, REG-02, REG-04. [retained placement and recovery](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#publication-recovery-and-cleanup) · [capacity and queue scheduling](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#capacity-and-deterministic-scheduling).

**Acceptance.** Exercise both sides of the designed size boundary, zero-length files, a real NAS-representative filesystem, short writes, disk full, existing objects and process loss around flush/promote. Read the same retained payload through the storage port without creating a second working copy. Create an empty NAS directory, verify its actual presence before its structural receipt is certified by the register, replay the job and obtain the same receipt. No file child is required. Simulate failed directory creation and expect no confirmed placement. Desktop placement belongs to WIN-03; OPS-03 checks the two-device journey.

### REG-04 — Enforce owner authority on each protected read and write

**Problem.** Authorization could expire after prefetch, download start, background dispatch or receipt lookup.

**Expected behavior and scope.** Own the NAS control, session/device scopes, incarnation and revocation generations and bounded intake/release guard. Define the guard's public fixtures for all protected consumers, including the isolated source-free custody receipt. Each consumer owns its actual integration with this guard. UI and policy authoring belong elsewhere.

**Context and dependencies.** Integration prerequisites: REG-01. [owner authority and per-unit release](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#command-and-read-interfaces) · [job origins, permit and revocation](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#wire-and-authority).

**Acceptance.** Run the real NAS authorization gate and transport against typed synthetic producers for prefetched names, export blocks, version ranges, device-worker units and receipts. Revoke between bounded units, mid-stream and before replay. Verify that the guard accepts/releases no later unit, preserves already handed-off evidence and denies wrong owner/device/root, stale contexts and misuse of the custody exception. No production exporter, viewer or transfer pipeline is a prerequisite. Their owners repeat the relevant race with actual data paths in REG-02, POL-02/04, OPS-02 and WIN-03; OPS-03 checks the integrated release for bypass routes.

## Epic POL — Policy decisions and file transfer

**Problem.** Authentication or discovery alone could move data or exhaust storage before the owner has authorized the whole offering.

**Expected behavior and scope.** Deliver the effective policy/ledger, scoped job grants and deterministic capacity, capture and publication orchestration. Exclude device UI, endpoint-specific file access and external storage management.

**Context and dependencies.** REG contracts, authority, retained store and registrar as stated per child. Children: POL-01 through POL-04. [job origins, permit and revocation](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#wire-and-authority).

**Epic acceptance.** One policy decision consistently gates managed and manual ingress, permits independent work, preserves verified progress and never announces an incomplete revision. Capacity and original queue order remain explainable across replays, changed content and pressure.

### POL-01 — Evaluate scoped policy and reconcile offline administration

**Problem.** Multiple enrolled devices, private exceptions and offline edits can disagree about what the owner authorized.

**Expected behavior and scope.** Own typed policy/kernel, offering control metadata, admin epoch, revisioned device/group rules, drafts/effective acknowledgments, scoped inventory interface, merge and conflict decisions. The Windows/Android adapters store only their operational state. No second owner register or semantic classifiers.

**Context and dependencies.** Integration prerequisites: REG-01. [decision evaluation and offline management](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#decision-evaluation-and-offline-management) · [endpoint evidence and commands](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#endpoint-records-and-messages).

**Acceptance.** With two typed endpoint drivers and durable policy state, confirm sticky permitted rules, override provenance, one active administrator, offline drafts after restart, takeover and reconciliation of stale or conflicting changes. Preserve the frozen round/pause/start choice; no last-writer-wins. Only demonstrably independent work continues. Return bounded scope, counters and freshness. An index-only decision requests no content read; observing physical filesystem opens belongs to WIN-01.

### POL-02 — Authorize each upload before its first content byte

**Problem.** A permitted root or authenticated browser session alone cannot authorize transferring an offered file.

**Expected behavior and scope.** Own control-only offerings, group totals, permission journals and the managed/manual job preflight and permit ports. Bind the same chosen destination/action/intent across retry. Include counting split or nested offerings and a pre-body rejection on each supported entry. Capacity eligibility is evaluated by POL-03.

**Context and dependencies.** Integration prerequisites: REG-01, REG-04, POL-01. [job origins, permit and revocation](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#wire-and-authority) · [decision evaluation and offline management](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#decision-evaluation-and-offline-management).

**Acceptance.** Send REG-01 control vectors over the actual authenticated NAS ingress and proxy to a recording content boundary. Cover ManagedEntry/1 and ManualSubmission/1, including the manual intent produced from a synthetic Android shared-file descriptor. No installed Android client or browser UI is required. An incomplete offer, revoked permit or wrong destination yields zero accepted file bytes. Cross a bulk limit in multiple batches and charge the whole offer once. Reject changed immutable intent. Check one-off job lookup under a fresh owner session before any receipt is certified. POL-04 and WEB-03 exercise certified receipt recovery; AND-01 alone verifies the native Android share handoff.

### POL-03 — Schedule NAS uploads within the owner's free-space floor

**Problem.** Several valid uploads can oversubscribe a shared NAS or starve older requests when free capacity changes.

**Expected behavior and scope.** Own the per-pool admission scheduler, remeasurement and per-item shortage port, original waiting evidence, deterministic tie handling and active/ready accounting. Exclude Windows download-space UX and physical reservations against other NAS services.

**Context and dependencies.** Integration prerequisites: REG-01, POL-02, REG-03. [capacity and queue scheduling](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#capacity-and-deterministic-scheduling) · [retained placement and recovery](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#publication-recovery-and-cleanup).

**Acceptance.** Drive actual scheduler/host capacity measurement with typed job, activity and progress events for transfer states; a real receiving/sealing loop is qualified in POL-04. With 35 GB free, 20 GB floor, older 12 GB proceeds and newer 5 GB reports 2 missing. With 23/20 and 6 remaining, pause immediately and show 3 missing. With 8 usable and two active remainders 7 older/2 newer, keep 7, show 1 missing. Credit reliable offline age; retain age for same pending edited job, skip non-fitting, reverse reconnect and replay ties with same winner. Account for received bytes/projection overhead once. Stop if the measured host semantics cannot support honest admission.

### POL-04 — Resume, seal and recover an authorized upload

**Problem.** Interruption, real edits and a lost confirmation can leave staged bytes that appear to be a complete revision.

**Expected behavior and scope.** Own attempt fencing, segment verification, NAS completeness, coherent seal port, bounded back-off on real invalidation, temporary cleanup and certified receipt recovery. Share the validation contract with WIN-02 and WEB-03; source registrar, storage backend and permissions remain single-owner ports.

**Context and dependencies.** Integration prerequisites: REG-02, REG-03, REG-04, POL-02, POL-03. [coherent capture without a snapshot](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#coherent-capture-without-a-client-snapshot) · [job origins, permit and revocation](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#wire-and-authority) · [retained placement and recovery](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#publication-recovery-and-cleanup).

**Acceptance.** Use a contract sender with deterministic content generations against the real NAS registry, store, P30 guard, capacity and segment/seal/receipt paths. Test revocation between two accepted units and after a receipt has been prefetched. WIN-02 and WEB-03 qualify real input capture on their platforms. With 6/8 GB verified, transfer only 2 after brief interruption. Supersede an active attempt on a genuine edit, never mix generations or take a client snapshot. After repeated active invalidations, apply capped per-file quiet waits; after success reset. Clean only long-inactive incomplete data and recheck permission. Crash before certification/lost reply yields pending or one existing original receipt. A conflict version is fully recoverable without changing selected current.

## Epic WIN — Windows filesystem integration

**Problem.** The ordinary working path must behave predictably during a restart, concurrent change, temporary disconnection or local release.

**Expected behavior and scope.** Deliver scoped observation, coherent capture and a normal current file in Explorer with verified local/server-only state. Preserve owner data and put policy and historical choices in the shared web UI.

**Context and dependencies.** REG, POL and approved native contracts as named per child. Children: WIN-01 through WIN-03. [identity and the Windows working path](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#identity-disagreement-and-working-file-explorer-behavior).

**Epic acceptance.** Exercise real Windows enrollment, invisible out-of-scope names, native edit/identity conflicts, ordinary delete, explicit local release and open-on-demand. Offline visibility and verified availability remain distinct.

### WIN-01 — Enroll Windows roots and observe scoped metadata

**Problem.** Browsing or watching a filesystem can miss changes, disclose private names or hydrate files during indexing.

**Expected behavior and scope.** Own the local SQLite state and Windows root/entry resolver, observer, scan/coverage evidence and durable endpoint outbox. Enroll positive ordinary subtrees, validate containment/provider boundaries and keep stale observations separate from the source register. No per-child strict index veto engine.

**Context and dependencies.** Integration prerequisites: REG-01, POL-01. [endpoint evidence and commands](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#endpoint-records-and-messages) · [decision evaluation and offline management](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#decision-evaluation-and-offline-management).

**Acceptance.** With 12 project files in scope and 40,000 build files outside it, nothing reports ignored child names. Index a 4 GB file using metadata only. Interrupt enumeration, unplug a device, overflow a watcher, replace a path or encounter a virtual directory that might fetch: show bounded coverage/hold, never infer deletion or expand approval. Restart and reconcile last positive mappings on the same endpoint.

### WIN-02 — Synchronize coherent Windows changes and protect local edits

**Problem.** A file may change in place or be replaced between observation, reading and NAS publication. Offline concurrent edits can collide.

**Expected behavior and scope.** Own native capture guards/path re-resolution, seals, dirty or identity-ambiguous holds, device baselines, conflict and verified working delete propagation. Use NAS selection/recovery ports; no Windows-local history repository or inferred deletion from partial scans.

**Context and dependencies.** Integration prerequisites: WIN-01, REG-02, POL-04. [identity and the Windows working path](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#identity-disagreement-and-working-file-explorer-behavior) · [coherent capture without a snapshot](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#coherent-capture-without-a-client-snapshot).

**Acceptance.** Test mapped/replaced file handles, identical timestamp/length and rename/replacement while a prior handle remains readable. Reliable cut yields one exact version; inconclusive capture stays pending. Known workpath after restart continues its source absent contrary mappings; confirmed rename preserves identity, independent copy separates it. Two competing positive mappings hold bytes only locally and prevent overwrite. Divergent completed edits remain exact until owner resolves. Normal confirmed delete reaches participants on reconnect, source history survives.

### WIN-03 — Expose server-only working files in Explorer

**Problem.** An owner needs to see a file in its ordinary folder, release disk locally, and use the current version without a version picker.

**Expected behavior and scope.** Own the isolated Windows CfAPI sync-root, placeholder/pin/hydration and explicit clean-only release adapter. Policy chooses availability; physical verification drives each device's placement state. No automatic eviction or direct selection of historical versions in Explorer.

**Context and dependencies.** Integration prerequisites: WIN-01, WIN-02, POL-01, REG-04. [identity and the Windows working path](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#identity-disagreement-and-working-file-explorer-behavior) · [decision evaluation and offline management](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#decision-evaluation-and-offline-management).

**Acceptance.** Create an ordinary empty folder from a confirmed NAS structural change on a representative Windows device. Repeat through offline/reconnect, verify the directory is usable in Explorer and save its first child there without re-creating it. Replaying the placement cannot duplicate the folder. Feed confirmed availability decisions to the real Windows downloader: when space becomes sufficient, the previously authorized wait job rechecks and starts without another click; an editable draft stays idle. Release a clean file locally and list in Explorer without fetching. Open with reachable NAS and verify full current bytes before native application I/O, retain after close/restart/low disk and reopen offline. If unreachable, keep visible server-only without fabricated bytes. Pin intent alone cannot certify fully local. Protect dirty files, change selected source revision before download and retrieve the newly current authorized version. Revoke hydration between two protected units and verify truthful pending availability. Qualify on a representative Windows sync root; pause rollout if OS behavior breaks the contract.

## Epic WEB — One web client on desktop and phone

**Problem.** An owner needs the same approachable workflows on different devices, including phone access when the laptop is off.

**Expected behavior and scope.** Deliver one web bundle for policy management, search and viewing and one-off submission, online at the NAS and through a narrowly protected local endpoint for supported offline policy work.

**Context and dependencies.** REG and POL contracts; WIN-01 for local policy bridge only. Children: WEB-01 through WEB-03. [search, history and exact retrieval](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#command-and-read-interfaces).

**Epic acceptance.** Without enrolling the phone, upload, find and view a chosen retained version while the laptop is off; recover an interrupted acknowledgment. In the same UI on Windows, confirm ordinary plans and persist offline edits for reconciliation.

### WEB-01 — Deliver one web client and its policy wizard online and offline

**Problem.** Owners need one understandable management experience on phone and desktop, also when an installed Windows endpoint cannot reach the NAS.

**Expected behavior and scope.** Own the shared responsive TypeScript shell/owner wizard and paired local protected same-origin adapter glue. Own the common typed folder-enrollment UI/port: the chosen OS adapter supplies a narrowly scoped folder capability, and the web wizard previews its device, action, scope and policy and records the owner's confirmation. Use the Windows adapter and a typed Android capability fixture; actual Android folder permission and access belong to AND-02. The endpoint persists drafts and confirmations; server remains sole publisher. Pairing, access and durable reconciliation use REG-04 and POL-01. No alternate native management UI or arbitrary filesystem RPC.

**Context and dependencies.** Integration prerequisites: REG-01, REG-04, POL-01, WIN-01. [decision evaluation and offline management](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#decision-evaluation-and-offline-management) · [endpoint evidence and commands](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#endpoint-records-and-messages).

**Acceptance.** Show effective group/exception summary, short path to subfolder plus single-file choices, editable on-open fallback for unmatched files and one confirmation. Empty second-device root does not silently enroll. For 12 GB vs 8 GB free present preference A (explicitly queue for space) or B (draft); verify the rechecked decision and emitted eligible download intent through a recording downstream port. WIN-03 verifies actual Windows placement. Restart endpoint/browser during offline edits and show pending vs effective on reconnect. Deny unrelated origin, wrong OS user and raw-path requests. Closing the page leaves approved intents in the real agent outbox. For an injected Android capability, show its scope in the common workflow, cancel without enrollment, and confirm only that chosen scope. Native Android integration is not required here.

### WEB-02 — Search the NAS and view a chosen exact version

**Problem.** A phone should be able to find and view an older synchronized file when its originating laptop is off.

**Expected behavior and scope.** Own shared web search, dated direct-folder result, source history selector, compatible isolated viewer and exact download presentation. Use REG-02 view ports and REG-04 release gate. No content-level semantic search, silently chosen cutoff version, or overwriting the working file.

**Context and dependencies.** Integration prerequisites: REG-02, REG-03, REG-04, WEB-01. [search, history and exact retrieval](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#command-and-read-interfaces) · [stored evidence and certified time](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#stored-evidence-and-confirmation-time).

**Acceptance.** Use seeded, certified NAS versions and a phone browser with laptop off. Search, display an earlier PDF, compare exact digest and verify the NAS current selection is unchanged. OPS-03 checks the actual Windows working copy alongside the phone. A Monday folder query returns that day's confirmed members; selection opens all recorded available versions, including Wednesday's first content. A reference can have no content at all. Report explicit unavailable/gap/revocation and prevent viewer external fetches. Cursor remains pinned to its certified basis.

### WEB-03 — Submit one browser-selected file without a filesystem client

**Problem.** Owners on browser-only devices need to add a file before any OS integration exists.

**Expected behavior and scope.** Own browser file selection, destination, single confirmation, secure submission recovery and selected-File streaming through the ManualSubmission/1 contract. Offer the same entry to Android Share. No parent-folder enrollment, background offline submission or local path watch.

**Context and dependencies.** Integration prerequisites: WEB-01, POL-02, POL-04. [managed and manual origins](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#wire-and-authority) · [coherent capture without a snapshot](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#coherent-capture-without-a-client-snapshot).

**Acceptance.** A phone without a paired device/root uploads one selected file to an allowed NAS destination, recovers one certified receipt and retrieves its exact bytes through the real NAS read port. OPS-03 tests the full browser upload, search and version-picker journey. This child uses the NAS read API independently of WEB-02 and the Android adapter. If never submitted and NAS unreachable show retry-later; if reply lost reauthenticate/recover the original job without second registration. Reject wrong scope or changed immutable intent, changed/unreadable selection and short/mixed input. No bytes before consent. Manual selection/failure grants no sibling access.

## Epic OPS — Owner operations and release qualification

**Problem.** Feature demos do not also prove ownership, reproducibility, correct restore or absence of required outside services.

**Expected behavior and scope.** Deliver owner-controlled builds, inspectable exit and backup/destruction, and a full release evidence set. Use screened synthetic data. Operating the owner's live NAS or externally publishing a release needs separate authorization.

**Context and dependencies.** REG, POL, WIN and WEB per child; Android qualifies separately. Children: OPS-01 through OPS-03. [owner sovereignty and preservation](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#owner-sovereignty-and-preservation).

**Epic acceptance.** Use owner-held artifacts without required external accounts/services, independently inspect an open export and safely restore. Verify all reviewed web/Windows journeys, P30/P40 and recoverable failures; publish limits with exact candidate evidence.

### OPS-01 — Admit reproducible owner-controlled builds and runtime

**Problem.** A nominally self-hosted application can still depend on proprietary binaries, calling a hosted service or a mandatory external account.

**Expected behavior and scope.** Own the open-source/license and transitive dependency inventory, reproducible build/signing/update procedure, artifact admission rules and representative host qualification recipe for the approved stack. Supply a tested baseline that the owners of final integrated packages can apply. No release candidate or Android binary is an input to this child.

**Context and dependencies.** Integration prerequisites: REG-01. [open stack and platform assumptions](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#chosen-stack-and-alternatives) · [accepted behavior and evidence](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#public-behavior-and-evidence).

**Acceptance.** Against pinned approved toolchain sources, dependencies and small representative packaging fixtures, rebuild the sample, inspect notices/SBOM, compare its recorded identity and exercise install/launch while denying external egress. Reject a fixture with a disallowed dependency, remote-account requirement or unexpected outbound call. Record host prerequisites and limits. This qualifies the procedure and actual baseline components; OPS-03 applies it to complete NAS/web/Windows binaries on representative hosts. AND-01 and AND-02 apply it to their actual Android binaries on their separate track.

### OPS-02 — Export, restore and destroy under owner control

**Problem.** A readable export and verifiable restore must preserve exact histories, while explicit destruction must not resurrect data or erase unintended files.

**Expected behavior and scope.** Own versioned open export, joint DB/retention backup, independent destruction freshness guard, explicit destruction controls, residual-copy inventory and recovery reports. Ordinary deletion, clearing sync history and releasing device space remain distinct operations.

**Context and dependencies.** Integration prerequisites: REG-02, REG-03, REG-04. [owner sovereignty and preservation](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#owner-sovereignty-and-preservation) · [stored evidence and certified time](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#stored-evidence-and-confirmation-time) · [owner authority and per-unit release](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#command-and-read-interfaces).

**Acceptance.** Export all authorized branches/link and locator histories, current selection, source/definition revisions, receipts, bytes/hash lengths, document missing/private/offline items. Using stock tools verify the manifest, selected exact data and neutral numeric 5 definition bindings. Crash a destroy/backup, restore an older copy with and without independent anti-rollback evidence; uncertain state stays offline, maintenance fences all release routes, no resurrection. Test export revocation and exactly recover the custody-control receipt without source-bearing leakage.

### OPS-03 — Verify the web and Windows release as a whole

**Problem.** Passing individual adapters does not establish that the owner can operate, recover and leave the complete system.

**Expected behavior and scope.** Own the release-wide evidence on named build revisions and screened synthetic data. Use all five first-release workstreams and the reviewed equality of obligations. Phone browser is part of this release; native Android and optional iOS are outside this gate.

**Context and dependencies.** Integration prerequisites: REG-02, REG-03, REG-04, POL-01, POL-02, POL-03, POL-04, WIN-01, WIN-02, WIN-03, WEB-01, WEB-02, WEB-03, OPS-01, OPS-02. [accepted behavior and evidence](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#public-behavior-and-evidence) · [open stack and platform assumptions](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/design.md#chosen-stack-and-alternatives).

**Acceptance.** Install the complete NAS, web and Windows candidate on representative systems using OPS-01, inspect the actual release artifacts/licenses and verify clean use with external egress denied. With the laptop off, upload on the phone, search, choose and view the exact registered version through production UIs; then verify the Windows selected-current data stays intact. Create an empty in-scope folder on one Windows device, confirm the actual NAS directory/receipt, reconnect a second Windows device and save the first child in its ordinary empty Explorer folder. Exercise offline/draft, conflict, delete vs release, capacity, crash/replay, certified folder time, P30 on actual protected workers/routes and denial of public backend bypasses, P40 and owner export/restore. Map every Design row to exact builds, environments and observations; an untested mandatory journey blocks this release.

## Epic AND — First Android OS integration

**Problem.** System sharing and ongoing folder synchronization are both needed, but they grant different scopes.

**Expected behavior and scope.** Deliver both mobile entries at the earliest feasible point using shared contracts; Android adds only platform integration and consumes the common UI. No iOS deliverable or additional browser-upload client.

**Context and dependencies.** REG/POL/WEB public fixtures, then actual dependencies named per child; the common web and endpoint contracts can mature while native adapters are developed. Their actual integration dependencies are listed per child and do not include the web/Windows release verdict. Children: AND-01 and AND-02. [Android entry points](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#android-device-entry-points).

**Epic acceptance.** Demonstrate Gallery share limited to one selected file and deliberate persistent scope for an enrolled folder, Wi-Fi default for automatic transfer, retries, revoked access and truthful unsupported capability handling. Native Android acceptance proceeds independently from web/Windows.

### AND-01 — Share one selected Android file through the shared web workflow

**Problem.** The Android share action should reach the same one-off submission used by a browser without enrolling the containing folder.

**Expected behavior and scope.** Own only the Android share handoff and scoped selected-file capability, error/permission lifetime and cellular wording integration. Reuse WEB-03, the same owner's confirmation and transfer/tagged job. No separate interface, alternate upload queue or persistent folder access.

**Context and dependencies.** Integration prerequisites: REG-01, WEB-03, REG-04, OPS-01. [Android entry points](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#android-device-entry-points) · [managed and manual origins](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#wire-and-authority).

**Acceptance.** Use Android Gallery/Files with one selected file. Deliver it through the shared upload, one explicit send-now-on-mobile-data action applicable only to this job; inspect the actual decision/receipt and prove no grant for peers or a folder. AND-02 verifies actual automatic folder behavior. If NAS unreachable before submission, retry later. If already accepted, query the existing job. Loss of file access has a truthful recoverable outcome; never widen permission. Qualify the Android package and scoped native share on a supported device with the OPS-01 provenance/egress method. Record OS limitations.

### AND-02 — Connect a chosen Android folder for policy-governed synchronization

**Problem.** Deliberately enrolling a local Android folder is a different operation from sending one photo.

**Expected behavior and scope.** Own scoped tree enrollment, positive observations, mobile network and background constraints, device outbox and native transfer/capture adaptation. Shared UI owns enrollment/consent; common policy/NAS owns both authority and confirmation. No unrestricted background access or all-storage grant.

**Context and dependencies.** Integration prerequisites: REG-01, REG-04, POL-01, POL-02, POL-04, WEB-01, OPS-01. [Android entry points](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#android-device-entry-points) · [decision evaluation and offline management](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/endpoint-policy.md#decision-evaluation-and-offline-management) · [coherent capture without a snapshot](https://github.com/MikeyVK/MyBrain/blob/ecc679c7253ebc6c4420f5524890873daed8c0fd/docs/development/issue17/transfer-contract.md#coherent-capture-without-a-client-snapshot).

**Acceptance.** Use WEB-01's shared enrollment flow with the real Android folder capability and owner confirmation. Connect an explicitly supported folder, create/change a file, verify policy and whole-offering gate before data. On cellular hold a synthetic 600 MB batch for Wi-Fi by default; Wi-Fi loss pauses sending unless permitted. Wi-Fi plus unreachable NAS is still pending. Exercise process death, reboot, permission loss and provider incapable of coherent reads. Resume only permitted work with verified source evidence, surface limitations and preserve exact versions. Inspect the real Android artifact using OPS-01 and qualify its actual on-device permission and egress boundaries. Both Android children remain required for its first integration; neither gates web/Windows.

## Work Units

### C\_1 — Architecture handoff verification

**Goal:** Verify the architecture handoff before any separately authorized issue publication.

**Cycle Number:** 1

**Owner:** The Imp assigned by Co for issue 17; independent QA owns its verdict.

#### Scope In

Documentation and coordination only, including any correction requested by QA.

#### Scope Out

Product code, trials, deployment, creation of epics/issues, and execution of child projects.

#### Deliverables

##### D\_1.1 — Verified issue package handoff

Check the six epic and nineteen child drafts in docs/development/issue17/planning.md against the reviewed Design, their public contracts, dependency graph and release split; return the exact revision, actionable gaps and evidence to Co.

**Owner:** Assigned issue 17 Imp

#### Exit Criteria

The draft bodies resolve to the reviewed contracts, all product acceptance journeys have an owning child and decisive evidence, dependency edges resolve, the native documentation checks pass and independent QA reviews the exact handoff revision. Application implementation is excluded.

#### Dependencies

- Independent Design GO at ecc679c7253ebc6c4420f5524890873daed8c0fd; approved Planning is required for any later activation of this follow-up.

#### Verification

##### Portable issue handoff

**Method:** Read each draft against its cited public contract. Resolve dependencies, scope exclusions, product gates and QA evidence. Compare the stored C_1/D_1.1 to this document and run the repository's targeted markdown_links plus git diff --check.

**Expected Result:** A coordinator can prepare each independent issue without inferring a new behavioral decision. Record gaps before publication or implementation.

#### Stop Conditions

- An implementation-changing ambiguity, missing owner approval, missing independent verdict, or conflict with Design requires Co to return to the owning decision.

## Related Documents

- [Reviewed architecture](<design.md>)
- [Transfer contract](<transfer-contract.md>)
- [Endpoint and policy contract](<endpoint-policy.md>)
- [Owner-approved Research strategy](<research.md#approved-strategy>)
- [Repository quality policy](<../../../README.md#quality-policy>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.1 | 2026-11-30 | Codex (@imp planner) | Separate portable contract qualification from native and integrated acceptance; align child dependencies and ownership. |
| 1.0 | 2026-11-30 | Codex (@imp planner) | Prepare six epics and nineteen implementation issues with their contracts, dependencies and release evidence. |
