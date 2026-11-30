<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# REG - NAS register, authority and retained storage

**Status:** Research draft for independent review

**Version:** 1.0

**Last Updated:** 2026-11-30

## Purpose

Establish the shared problem, inherited v1 strategy, boundaries and evidence obligations for epic 18.

## Scope In

Reference and folder identity, authoritative history, exact custody, protected release and their shared consumer contracts.

## Scope Out

New product decisions, child decomposition, implementation, migration of earlier provider history and deployment to the owner's NAS.

## Problem Statement

A device observation, reference, retained version and confirmed NAS placement are distinct facts. The owner needs durable, authorized and time-qualified truth without losing exact bytes or disclosing them after revocation.

## Goals

- Trace the v1 strategy and cross-issue boundaries to the reviewed design and planning pins.
- Name the shared evidence and unresolved qualification obligations without redesigning the product.

## Background

Issue 18 is the REG epic; its children cover shared contracts, source history, retained bytes and owner authority. The reviewed issue 17 design and planning are governing inputs; the research does not reopen their product choices.

## Findings

| Boundary | Evidence and implications |
| --- | --- |
| Identity and history | A reference may exist without content; positive scoped folder links and later content attach to the same source identity. An index-only observation is not NAS confirmation. Certified historical membership must not backdate later observations. |
| Custody and publication | PostgreSQL is the authoritative register; private retained bytes and mutable working paths have separate roles. Confirmed versions remain individually retrievable and an interrupted reply must recover the same operation. A real target must prove durable publication and crash recovery. |
| Authority | Each protected query or release has current authorization; source-bearing results and paths are not exposed outside the grant. Queries are read-only and do not advance coverage. Revocation during protected units must stop subsequent disclosure. |
| Consumers | Policy and transfer own admission and the first-byte barrier; Windows and Android own scoped endpoint behavior; the web consumes history and exact read ports. Operations owns export, restore and release qualification. Shared fixtures must not stand in for physical target proofs. |

Sources: [reviewed design, pinned](https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md), [reviewed planning, pinned](https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#epic-reg--nas-register-authority-and-retained-storage), and [epic issue](https://github.com/MikeyVK/MyBrain/issues/18).

## Shared evidence and Planning inputs

- Contract fixtures must cover reference-only registration followed by later content, scoped positive membership, exact replay and changed-intent rejection. POL owns admission; REG owns confirmed authority and custody. Clients cannot convert an observation into confirmation.
- On real PostgreSQL and representative same-volume staging, exercise interruption before and after durable archive promotion and publication, lost replies, concurrent versions and replay. Exact bytes, receipts and selected history must agree; a mock cannot qualify the physical boundary.
- For time-qualified folder reads, verify certified coverage, a later observation that cannot be backdated, stable cursors and an explicit pending or uncertain outcome. Reads must not advance coverage or schedule work.
- Exercise revocation between protected units across read, export and release paths, including denial of direct backend bypasses. Restore and export must preserve histories or explicitly report gaps; OPS owns the integrated proof.
- Apply the repository P40 neutral example: one fixed input containing 5 and two separately versioned definitions, at least 4 and at least 6. The consumer produces true and false respectively; retained input, both definitions and the earlier result's version reference survive export and restore. REG stores and transports these records without interpreting the number.
- Planning must assign ownership and evidence for shared interfaces, negative cases, representative target qualification and cross-epic release; it must preserve the existing issue 17 dependencies rather than infer that scaffolding or healthy startup proves a product requirement.

## Questions

- Which representative NAS and filesystem will qualify the required atomicity, crash recovery and durable publication?
- Which exact integration evidence and revisions will establish shared contract conformance and independent release qualification?

## Approved Strategy

The owner-approved issue 17 strategy and reviewed v1 design are inherited, not newly decided here. A fresh MyBrain installation is the boundary: do not migrate earlier provider history or support two independent sync engines on one working root. Maintain explicit versioned contracts between registry, custody, policy and consumers; retain admitted exact content and historical identities while reporting uncertainty and unavailability. Use the chosen Go NAS service, PostgreSQL authority and protected local filesystem; device-local state is operational and does not assert NAS confirmation.

Alternatives and trade-offs from the pinned design: database-only bytes simplify integrity but increase large-object and temporary-space costs; filesystem-only history lacks atomic register and receipt authority. A separate sync engine or OpenCloud intake could duplicate authority or bypass the first-byte hold; their integration is not proven. The selected split incurs ownership of consistency, backup, platform qualification and operations. Do not replace it silently if target evidence fails; reopen the affected boundary through Co.

The inherited v1 boundary is one confirming registry on the owner-hosted NAS, with exclusive MyBrain management for each deliberately connected synchronization location. The reviewed sources set no maximum number of shares or roots. Closed, versioned reviewed contracts define compatibility between REG and its consumers. The storage core remains independent of semantics and business content; interpretation is a separate consumer responsibility.

## Expected Results

Reference-only registration and a scoped folder link remain distinguishable from content custody; exact replay avoids duplication; separate retained versions can be retrieved; uncertified time produces no authoritative result; and revocation stops subsequent protected disclosure. Crash and durability claims require real PostgreSQL and representative same-volume filesystem evidence. No product behavior is proven by this document.

## Risks

### The target may not satisfy durability and time-coverage boundaries.

Qualify the real target; stop the affected work if the required capability is absent.

### Cross-workstream contract drift or replay ambiguity could create false custody or disclose protected data.

Use shared versioned fixtures and negative oracles; independently verify real integration and revocation.

## Assumptions

- The cited issue 17 revisions remain governing inputs for this epic; later changes require reassessment.
- Only screened synthetic data is used for future demonstrations.

## Related Documents

- [Repository quality policy](<../../../README.md#quality-policy>)
- [Reviewed v1 design at governing revision](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md>)
- [Reviewed v1 planning at governing revision](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#epic-reg--nas-register-authority-and-retained-storage>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-11-30 | Codex (@co epic-researcher) | Research epic boundaries and inherited v1 strategy. |
