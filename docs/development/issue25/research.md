<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# REG-04 research — authority at the NAS transport boundary

**Status:** Research for independent review

**Version:** 1.0

**Last Updated:** 2026-12-05

## Purpose

Determine what a consumer of a protected NAS read or write must be able to observe when authority changes during a request.

## Scope In

Owner control, current owner sessions and paired-device grants, service incarnation, revocation generations, bounded intake and release, and the isolated custody-control receipt.

## Scope Out

Registry publication, physical retention, policy authoring, the production exporter, viewer and transfer pipelines. Their owners integrate with the guard. This research makes no claim about a running NAS.

## Problem Statement

A permitted request can lose its authority after a name has been prefetched, a descriptor opened, a segment received or a receipt queued. Authority at request start cannot decide whether the next unit may cross the transport boundary.

## Goals

- Distinguish data identity and earlier permission from authority at the instant of handoff.
- Give the first consumer-visible cutoff and identify the remaining obligations for the whole issue.

## Background

REG-01 validation revision `08656f171d893591ae5e8937928cbf8d3029fdd1` is available as a local Git object. Its Go package `github.com/mikeyvk/mybrain/contracts/go` exposes `JobIntent`, `JobOrigin`, `OperationKey`, `DecodeAndAdmit`, `CompareRecordedIntent` and `DecodeExactRef`. They establish canonical intent, origin, exact identity and replay equality. None consults a live session, coordinates a revoke commit or hands off a unit to TLS. The accepted codec evidence covers its Go package and four TypeScript test files. The NAS Research branch starts at the public REG epic and does not include that implementation or a qualified product profile. The public design and plan are cited at the reviewed revisions because this epic checkout predates their integration.

**Evidence and affected surfaces.** At the pinned revision, `src/contracts/go/wire.go` defines the dispatch and replay interfaces and `src/contracts/go/go.mod` identifies the module. `config/reg01-v1-fixtures.yaml` contains 30 shared wire vectors. The Go and TypeScript consumers of those vectors and their startup suites remain REG-01 evidence. `tools/quality/go/adapter.py` enforces module and selected-package boundaries. Research introduces no adapter, fixture, template, agent rule or enforcement change. When an implementation root is selected, its own native check and test profile must exercise a real NAS package target and refuse a target outside its granted scope. A passing contract-only run would miss the new guard.

## Findings

| Boundary | Inherited requirement | Consequence for evidence |
| --- | --- | --- |
| Owner control | One owner. Provision and store secret hashes under the approved control contract. Session creation and rotation serialize on current control. A paired credential is narrowed to the authenticated device, root and permitted action. Manual owner operations need no invented device. | Wrong owner, wrong audience, device and root fail without revealing names or existence. A credential from the previous control generation cannot create a session after rotation commits. |
| Prepared reads | Capture incarnation and release generation under shared maintenance before consulting a snapshot, cache or descriptor. Bind all units to their original context. | A previously prepared unit stays stale across revocation, destruction, barrier removal and retry. A fresh request starts from current controls and authorized source evidence. |
| Release | Acquire maintenance before session/device/grant locks. With those locks held, independently read current control state at READ COMMITTED, including scope, expiry and barriers. Hold through actual TLS handoff of at most 64 KiB. Begin only with the full five-second budget remaining and bound the deadline by expiry. Revocation takes conflicting locks and becomes effective at commit. | Before headers, deny without protected fields. Mid-stream, abort and discard the remainder. Already handed-off bytes may arrive later. An application queue or an HTTP writer that can buffer protected plaintext beyond the lock is insufficient evidence of handoff. |
| Intake | Recheck the grant and live control generations, lease, fence, custody, capacity and effective policy for each bounded unit, including duplicates. | No later accept, drain or persist after revocation under that authority. Prior accepted partial bytes remain unconfirmed. A partial segment cannot earn a durable acknowledgment. |
| Receipt and replay | Ordinary receipt/status reads always need current source-release authority. A lost reply never authorizes repeating the command. Only the documented custody execute/anchor-confirmation responses and custody-receipt lookup can use the separate source-free capability. | Match the original execute operation and committed job under a fresh authorized control read. Return only closed control fields, including the guard anchor. Old source buffers, ordinary job responses and revoked sessions cannot use this exception. |

## Questions

- Which admitted Go module arrangement can consume the unchanged contract package and run actual NAS package checks without relaxing the existing adapter's root/dependency restrictions?
- Which representative target, control database and authenticated TLS path are available to measure both sides of the handoff and to rule out downstream plaintext buffering? No such measurement has been made here.

## References

- [REG-04 issue and acceptance cases](<https://github.com/MikeyVK/MyBrain/issues/25>)
- [Reviewed REG-04 delivery plan](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#reg-04--enforce-owner-authority-on-each-protected-read-and-write>)
- [Reviewed NAS command and read interfaces](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md#command-and-read-interfaces>)
- [Reviewed transfer wire and authority rules](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/transfer-contract.md#wire-and-authority>)
- [Owner session and release linearization](<../issue6/storage-operations.md#authorization-and-release-linearization>)
- [Isolated custody-control receipts](<../issue6/storage-operations.md#post-commit-custody-control-receipts>)
- [REG epic design](<../issue18/design.md>)
- [REG-01 contract ownership](<https://github.com/MikeyVK/MyBrain/issues/24>)

## Approved Strategy

Co confirmed the inherited v1 compatibility strategy under the owner's implementation mandate for this Research revision.

| Affected boundary | Decision and trade-off |
| --- | --- |
| Public codecs and identities | Preserve the #24 wire formats, canonicalization, exact references and failure vocabulary. Consume the reviewed public package where a protected operation has such a field. Do not invent a job envelope for a plain read. A duplicate codec or a check bolted onto the wire decoder would create two owners and would not cover later handoffs. Route an actual contract incompatibility to REG-01 before changing consumers. |
| Guard and consumers | Add a distinct, typed NAS authority boundary. Preserve #17 and #6 lock, generation, expiry and receipt rules. No production guard or legacy public route was found in the epic parent to migrate. A request-only token check is cheap but leaves queued units unprotected. In-memory control doubles can exercise decision cases only. Acceptance of database ordering and transport handoff requires the real boundaries. |
| Packaging and native quality | Keep the pure contract source unchanged and the authority implementation in its own package. A subpackage in the admitted dependency-free Go module can reuse its public API directly but shares the module lifecycle. A separate NAS module retains a separate lifecycle but needs a reviewed local dependency route. The #24 adapter requires an exact dependency-free module, disables workspace resolution and rejects a go.sum. Select the physical layout in Design after checking native target admission, without weakening those controls or importing #24 workflow history. |

## Expected Results

**Smallest observable result.** A typed producer prepares two distinct synthetic name units under one valid context. With a real authenticated TLS peer, the first is handed off and observed. While the second is paused before handoff, the owner revokes the grant and the conflicting control transaction commits. The stream then ends with only the first unit visible. Reusing the stale context releases nothing. Record the ordered commit and handoff events as well as receiver bytes. A schedule delay or sender-side counter alone cannot establish the cutoff.

**Full REG-04 acceptance.** Repeat the public boundary with prefetched names, export blocks, version ranges, device-worker units and ordinary receipts, including before headers, mid-stream and before replay. Cover upload intake, duplicates, expiry/deadline exhaustion, wrong owner/device/root, an old incarnation, a changed generation and the separate custody allow/deny cases. Verify that a control commit cannot overtake a prior locked handoff and that the next unit is refused. Report a capability gap if the real TLS transport, current control transaction or representative target cannot establish its part of the proof. Other implementation issues repeat the relevant race with their actual data paths.

## Consumers

### REG-02 and REG-03

Registry queries and receipts, and retained-object placement.

**Impact:** Registry reads consume current release authority. Physical placement and destruction barriers remain owned by their implementation issues.

### POL-02, POL-04, OPS-02 and WIN-03

Jobs, transfer, export and device data paths.

**Impact:** Consume the typed gate and repeat their matching revocation race with real data-path integration.

### OPS-03

Integrated release verification.

**Impact:** Checks all deployed routes for unguarded access and unintended buffered disclosure.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Implementation role | Trace the inherited authority contracts and define observable release and intake outcomes. |
