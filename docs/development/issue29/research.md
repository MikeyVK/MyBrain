<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=HGdpMOxjoeOCQZLf -->

# POL-02 — upload preflight research

**Status:** Research findings for independent review
**Version:** 1.0
**Last Updated:** 2026-12-06

## Purpose

Identify existing authority, immutable wire contracts and unresolved pre-body upload boundaries for issue 29.

## Scope In

Control-only whole offerings, managed and manual jobs, permission journals, retry and the pre-content permit boundary.

## Scope Out

Capacity scheduling (#30), certified recovery (#31), platform file opening (#32), UI and Android native handoff (#41).

## Problem Statement

Authentication or enrollment alone cannot authorize file content. The caller needs an actionable permit or wait result for the whole offered group before opening or transmitting its bytes.

## Goals

- Identify what the public REG-01 and integrated POL-01 surfaces already provide and do not provide.
- Establish expected complete, incomplete, revoked, changed-intent and wrong-destination behavior without claiming a deployed NAS ingress.

## Background

The parent issue defines both managed and manual submissions under a single owner and requires actual authenticated NAS ingress and proxy in final acceptance. The initial visible outcome is a callable metadata-only group preflight; it does not itself qualify the content boundary.

## Findings

| Boundary | Evidence and consequence |
| --- | --- |
| Existing wire | The pinned REG-01 `DecodeAndAdmit` validates strict `JobIntent/1`, incarnation and optional canonical fingerprint, then calls a supplied command port. Managed origin carries device/root/entry; manual carries submission ID. `CompareRecordedIntent` compares operation key and canonical intent. Neither is current authorization. |
| Existing policy | The integrated POL-01 preview and scoped grant implementation use `metadata-index`; a preview, registered offering or installation acknowledgment is not an upload permit. Frozen members and shared budget accounting provide useful policy concepts, but the action distinction must be maintained. |
| Ingress | The transfer contract requires current authorization before the first byte and at each bounded acceptance/release unit. A successful control preflight does not prove that a proxy avoided buffering or that a receiver rejected all bytes. |
| Integration | #29 requires REG-01 #24, REG-04 #25 and POL-01 #28; #28 is integrated, #24 has a pinned public source, and #25 is being developed independently. Final acceptance must use its actual authenticated ingress and proxy rather than a simulated boundary. |
| Blast radius | Public job and policy APIs, offered metadata and durable permission journal, the NAS ingress/proxy consumer, and existing contract, policy and database tests are affected. Shared agent/template sources and local test configuration are not product requirements and need not change for this investigation. |

## Questions

- How will an upload-specific policy decision and bounded whole-offering state be consumed without treating the existing metadata-index preview as transfer authority?
- Which actual #25 ingress and proxy interfaces are available for the required end-to-end negative tests, and when will their reviewed revision be available?
- How will current authorization and durable accounting remain consistent across retries, splits, revocation and concurrent requests?

## Approved Strategy

Under the original owner v1 mandate and this assigned #29 scope, preserve the existing REG-01 versioned job and canonical intent contracts, #28 scoped policy authority and the #17 pre-body/ongoing authorization contract. No legacy service migration or new wire compatibility break is authorized; new records for this new feature may be introduced without changing immutable accepted intents. Preserve retry identity and historical evidence, fail closed when scope, completeness, permission or destination is uncertain, and do not silently substitute metadata-index permission for upload. Duplicating the decoder or assuming an authenticated session grants upload would lower initial integration cost but risks incompatible replay or unauthorized bytes. Use the existing public source pin and worktree environment; defer actual NAS/proxy integration only until its real prerequisite is available, without claiming final acceptance.

## Expected Results

A caller can submit a complete synthetic group of files as metadata and receive an explicit eligible outcome when the actual relevant scoped permission and totals allow it; an incomplete or over-limit group receives a wait/hold outcome without requesting any file body. A second concrete offering provides a counterexample under the same public interface. Managed and manual intents retain destination, action, offering and operation identity across retries. A changed immutable intent is rejected. Final acceptance additionally proves, on the real authenticated NAS ingress and proxy, zero accepted content for incomplete, revoked or wrong-destination requests, cumulative whole-offering accounting, and fresh-session lookup before receipt certification.

## Evidence

### REG-01 pinned wire behavior

The public Go source exposes DecodeAndAdmit and CompareRecordedIntent, with separate managed and manual closed origins. The pinned checkout is clean at aa252a5fb74b2c455e323fe5c3f99a17646e812c. Its dispatch callback owns authorization. In the clean pinned checkout, `go test -v -count=1 -run "^(TestPinnedWireVectors|TestReplayAndExplicitEmptyFingerprint)$" .` passed both named tests and the package with exit 0 using the existing Go 1.27.4 tool and offline settings. This verifies wire vectors, not NAS authorization.

- [Pinned public wire source](<https://github.com/MikeyVK/MyBrain/blob/aa252a5fb74b2c455e323fe5c3f99a17646e812c/src/contracts/go/wire.go>)
- [Pinned contract setup](<../../../tools/quality/go_database/README.md>)

### POL-01 action boundary

The current preview and CreateGrant explicitly require metadata-index; accepting that result as upload authority would exceed their implemented action.

- [Preview evaluator](<../../../src/policy/go/preview/preview.go>)
- [Scoped grants](<../../../src/policy/app/authority/frozen_grant.go>)

### Required upload boundary

The transfer contract requires control before content, immutable intent, scoped permit and current per-unit gates; the existing product guide limits physical integration claims.

- [Transfer contract](<../issue17/transfer-contract.md#wire-and-authority>)
- [POL-01 consumer guide](<../../../src/policy/README.md>)

## Consumers

### NAS ingress and proxy

Authenticate and enforce current scoped permission before accepting or buffering content.

**Impact:** A preflight result alone does not establish zero-byte rejection.

### Managed and manual senders

Offer control metadata and preserve immutable identity before any authorized content read.

**Impact:** Both origins use the same permission and replay guarantees without granting ambient filesystem scope.

### POL-03 and POL-04

Own capacity admission and attempt/seal recovery respectively.

**Impact:** Consume explicit job and permission state without claiming those outcomes in POL-02.

## Risks

### The actual REG-04 ingress and proxy may not yet be available for acceptance.

Prepare bounded control behavior independently; keep end-to-end acceptance open until the real route can be tested.

### Split or repeated offerings may exceed limits or double-charge.

Require whole-group accounting and identical retry evidence; uncertain totals hold.

## Related Documents

- [POL-02 planned scope](<../issue17/planning.md#pol-02--authorize-each-upload-before-its-first-content-byte>)
- [Transfer contract](<../issue17/transfer-contract.md#wire-and-authority>)
- [POL-01 validation](<../issue28/validation.md>)
- [POL-01 consumer guide](<../../../src/policy/README.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | Codex (@imp researcher) | Record upload preflight boundaries and existing contract evidence. |
