<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# POL-01 — scoped decisions and offline policy conflicts

**Status:** Research findings for independent review  
**Version:** 1.0  
**Last Updated:** 2026-12-05

## Purpose

Establish what the reviewed contracts already supply and what issue #28 must demonstrate when two endpoints disagree about an owner's policy.

## Scope In

The typed evaluator, scoped inventory and offering metadata, device exceptions and group rules, administrator epoch, revisions, previews, drafts, conflict decisions and installation acknowledgments.

## Scope Out

File opens and transfer enforcement on a particular operating system, content ingress permits, capacity scheduling, storage registration, and UI implementation belong to other issues.

## Problem Statement

A disconnected administrator can retain a valid draft while another endpoint installs a different rule. A later arrival must not silently overwrite either record. An index observation, a policy preview, an accepted command and installation on an endpoint each establish a different fact.

## Goals

- Identify the authority and evidence for a scoped decision and for resolving an overlapping offline edit.
- Consume the fixed REG-01 dependency from a second worktree and separate its measured behavior from the future policy acceptance tests.

## Background

The [endpoint contract](../issue17/endpoint-policy.md#endpoint-records-and-messages) defines a read-only preview, a decision command bound to its preview, base and epoch, and a distinct takeover command. The [evaluation rules](../issue17/endpoint-policy.md#decision-evaluation-and-offline-management) require a whole-offering assessment and separate device acknowledgment. The [startup design](../issue17/design.md#configuration-and-startup) keeps process bootstrap immutable and owner policy separately versioned.

## Findings

The parent revision contains the endpoint contracts but no executable policy evaluator. REG-01 supplies startup validation and exact-reference read semantics. It supplies neither an effective device policy nor a conflict resolver.

### What the consumer actually read

The dependency was the local Git commit `08656f171d893591ae5e8937928cbf8d3029fdd1`. Its screened boundary comprises two `config/reg01-v1*-fixtures.yaml` files, the three startup JSON schemas, and the tracked Go and TypeScript contract packages under `src/contracts/`. Each of the 26 regular files was read from its Git blob and its object ID verified. The SHA-256 of sorted, LF-terminated `git ls-tree -r` rows for those paths was `0ea786195c5b1302759314032d1e79c337fc7529ad744bae20ef16f42217564c`. This Research commit carries no REG-01 history. A fresh clone needs the reviewed objects or an equivalent screened release of those bytes to repeat the run.

Only four TypeScript modules and `config/reg01-v1-startup-fixtures.yaml` were needed at execution. The catalogue SHA-256 was `cab61df2a48bf0d98dded8dd0ec5fbad2890f49d40eacb34cfa22da87cf02be2`. In isolated scratch, Node v24.14.0's built-in `stripTypeScriptTypes(source, {mode: 'transform'})` emitted `json-profile`, `shape`, `startup` and `neutral` as same-basename ES modules. Node reported that transform API as experimental. No new package, compiler configuration or adapter was installed. This direct consumer run did not test the Go package or qualify a native language binding for #28.

| Existing public call and fixed input | Observed outcome |
| --- | --- |
| `decodeAgentBoot` on JSON encoding of `agent-paired-offline` and `agent-unpaired` | Both accepted. Returned top-level views were frozen with enrollment `paired` and `unpaired` respectively. Input bytes were unchanged. |
| Same call on `agent-missing-device-ref` | Rejected with `INVALID_ENVELOPE`, `REQUIRED_MEMBER`, pointer `/enrollment/device_credential_ref`. Input bytes were unchanged. |
| `readNeutralFixture` on the catalogue's single byte `0x35` and its two exact definition references | Minimum 4 matched. Minimum 6 did not. The returned input bytes were identical to the supplied byte. |
| `readNeutralOutcome` on the earlier reference after both evaluations | Recovered the earlier match. The outcome reader received only the earlier revision, and no new definition read occurred. |
| `readNeutralFixture` with that item ID and absent revision ending in `0099` | Returned `ITEM_NOT_FOUND`. The reader observed that exact missing revision. |

To reproduce, use the three named bootstrap rows' `input` members and the catalogue's `neutral` mapping. Supply `readDefinition(ref)` with the two recorded entries, comparing both IDs. Return the matching `NeutralFixtureDefinition/1` or no record. Supply only `readOutcome(ref)` to historical retrieval and return the earlier measured outcome on its exact key. Across the two evaluations and missing lookup there were three definition reads and one separate historical read. Neither reader exposed a command or scheduling operation. The process exited 0 and its scratch directory was absent after cleanup. These measurements establish dependency behavior on synthetic data. They do not establish offline policy persistence, authorization or lack of physical file opens.

## Questions

- Which durable revision, draft and acknowledgment records must be inspected after restart to distinguish a rejected command from an incomplete installation?
- What bounded inventory facts are sufficient to demonstrate disjoint work, and what should remain held when coverage or shared budget is unknown?
- How will the reviewed contract package be made available to a fresh independent consumer checkout? The local source pin worked here.

## References

- [POL-01 delivery scope](<../issue17/planning.md#pol-01--evaluate-scoped-policy-and-reconcile-offline-administration>)
- [Repository quality and content independence](<../../../README.md#reviewing-content-independence>)

## Approved Strategy

Co confirmed the following decisions for this issue under the delegated v1 mandate.

| Boundary | Decision and trade-off |
| --- | --- |
| Existing REG-01 startup, reference and error contracts | Preserve the reviewed v1 schemas, Go package and vectors. A local reimplementation would avoid sharing the package but risks divergent defaults and diagnostics. Do not copy machine settings or branch state. |
| Policy reads, commands and installation | Preserve the #17 query/command split, preview hash, expected revision, admin epoch and device-specific acknowledgment. A last-writer-wins bridge would be simpler to reconcile but could erase an owner edit or falsely report installation. |
| New policy records | Introduce v1 records for the fresh service. No legacy service import or translation is in scope. Preserve accepted history, earlier valid drafts, operation IDs and conflict evidence. On an unsupported version or invalid transition, keep the previous effective revision and immutable bootstrap intact. Any future migration needs a separate compatibility decision. |

## Expected Results

Start both proposed scenarios with two enrolled synthetic endpoints, one explicitly enrolled root, one 12-byte entry, one effective group rule allowing metadata indexing, and recorded coverage and freshness.

1. An in-scope preview reports the applicable rule and its origin, bounded count and size, coverage, freshness, and the permitted metadata action. It requests no content read, fingerprint, transfer or registration. A preview creates no activation or queue entry. An explicit device exception must supersede its inherited rule and identify its origin.
2. While the former administrator is offline with an edited draft, the owner explicitly takes over on the other endpoint and confirms a conflicting change on the same selector. Submission against the old epoch and base requires re-evaluation. Both versions remain inspectable, the current effective revision is unchanged by the rejected request, and there is no dispatch or spurious device acknowledgment.

Further acceptance requires two typed endpoint drivers and restart against a real durable transactional policy store. Verify scoped sticky grants, one administrator, retained draft and frozen round membership, explicit pause/restart choices, separate confirmed-pending and installed states, and no overwritten bootstrap after an invalid durable transition. An independent operation may proceed only with disjoint effects, resources and bulk budget. An incomplete offering or uncertain overlap holds the affected work. Physical file-open evidence belongs to WIN-01.

## Consumers

### NAS and native endpoint policy consumers

Evaluate typed technical inputs and record policy changes only within the proper authority.

**Impact:** Keep shared vectors, revision identity and visible rule provenance consistent across both drivers.

### Windows, Android and shared web client

Report actual endpoint state or render the scoped preview.

**Impact:** An observation, UI choice or server confirmation cannot establish a device installation or physical read.

### POL-02 and WIN-01

Own pre-body transfer grants and physical file-open evidence respectively.

**Impact:** Consume explicit decisions and retain their own release and platform checks.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Codex (@imp researcher) | Record pinned REG-01 consumption, policy acceptance boundaries and the agreed compatibility strategy. |
