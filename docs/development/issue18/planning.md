<!-- pgmcp:v1 id=planning pv=1.0.0 pf=OSfLTQ1qMuWvM9fi sf=WI5iXHBKVOU91bYE -->

# Epic REG - NAS register, authority and retained storage planning

**Status:** Planning draft for independent review

**Version:** 1.0

**Last Updated:** 2026-11-30

## Purpose

Coordinate the four existing REG children and their evidence without redefining approved design.

## Scope In

Existing child boundaries, prerequisite order, shared contract revisions, verification and integration ownership.

## Scope Out

Issue creation, child design and implementation, new policy choices, product deployment and the future contract reuse experiment.

## Prerequisites

- Approved Research revision 5725afe082cc2c90b48a8b6b4bf4290eab9e8690 and original independent Research GO.
- Issue 17 reviewed design b2c32849686542aa46de7409fa6ffe9b19214e6b and planning 4e58c8570f00ba64c97050e9a16da09ecb080954.

## Summary

The existing children implement the approved REG epic: #24 supplies versioned contracts; #25 supplies the authority guard; #26 supplies the register and certified history; #27 integrates exact retention and NAS placement. Each issue retains its own workflow and independent QA.

## Dependencies

- REG-01 precedes REG-04; REG-02 integrates both; REG-03 integrates REG-01, REG-02 and REG-04. REG-02 uses a prepared descriptor fixture and does not wait for REG-03.
- Consumer work uses an identified approved #24 contract and fixture revision; a later dedicated assignment must prove the actual cross-branch reuse while preserving each branch's PGMCP workflow state. Do not claim that proof yet.
- POL owns policy and admission, WIN owns desktop placement, OPS-02 owns export/restore and OPS-03 owns integrated release evidence. Consumer owners integrate the REG-04 guard into their own actual paths.

## Cutover and cleanup boundaries

The reviewed clean start does not import or bridge a previous service. Each connected root remains exclusively managed by MyBrain. REG-03 owns retention and promotion recovery within its boundary; OPS-02 owns export, restore and explicit destruction, and OPS-03 owns integrated release qualification. No operational cutover or cleanup is performed by this plan.

## Risks

### Contract reuse or shared integration could overwrite a branch's own PGMCP state.

Preserve branch-local workflow state and perform the real approved-contract reuse test in a separate authorized assignment before claiming integration evidence.

### Mocks or fixtures can be mistaken for storage, security or release proof.

Use actual PostgreSQL, real authority gate and qualified representative filesystem for their respective boundaries; OPS-03 verifies integrated paths.

## Milestones

- Existing issue identities and dependency graph are confirmed; no new child creation is needed.
- Independent QA reviews this exact epic Planning revision before phase exit.
- Each child follows its own phase and revision-bound QA boundaries; no release is inferred from a plan.

## Work Units

### REG-01 — Issue 24 - shared contracts and portable fixtures

**Goal:** Provide reviewed versioned wire, identity, receipt, startup and compatibility contracts for consumers.

**Owner:** Assigned Imp for issue #24

#### Scope In

Canonical intent, incarnation, CAS, typed errors, origin tags, NasBoot/1, AgentBoot/1 and WebCapabilities/1 with portable accept/reject fixtures.

#### Scope Out

Runtime registry, retained bytes, OS integration and semantic interpretation.

#### Deliverables

##### REG-01-D1

Reviewed versioned contracts and fixture revision for consumers.

**Owner:** Issue #24 Imp

#### Exit Criteria

The owning issue meets its acceptance criteria and required independent QA at each phase boundary; downstream reuse requires a specifically identified approved revision.

#### Dependencies

- Reviewed issue 17 design and approved issue 18 Research.

#### Verification

##### Portable compatibility and configuration

**Method:** Exercise managed and manual vectors, malformed and changed-intent rejection, closed schemas, documented default, typed secret-free errors and read-only behavior.

**Expected Result:** Invalid requests dispatch no command; neutral 5 yields different consumer outcomes with the same input and two pinned definitions; no storage interpretation is implied.

### REG-04 — Issue 25 - owner authority and protected release

**Goal:** Provide the NAS authority and bounded release guard for protected consumers.

**Owner:** Assigned Imp for issue #25

#### Scope In

Session/device scopes, incarnation, revocation generations, guard and source-free custody-receipt exception.

#### Scope Out

Policy authoring, UI and production exporter/viewer/transfer integrations.

#### Deliverables

##### REG-04-D1

Guard and public fixtures for protected consumers.

**Owner:** Issue #25 Imp

#### Exit Criteria

The actual NAS gate and transport satisfy the owning issue's bounded-unit and revocation acceptance cases and independent QA.

#### Dependencies

- Approved contract and fixture revision from REG-01 #24.

#### Verification

##### Revocation and scope

**Method:** Use real gate and transport with typed synthetic producers; revoke between units, mid-stream and before replay; exercise wrong owner, device, root and stale context.

**Expected Result:** No later protected unit is released or accepted and the narrow custody exception cannot be misused.

### REG-02 — Issue 26 - register and certified history

**Goal:** Publish source and membership history with certified time and read-only queries.

**Owner:** Assigned Imp for issue #26

#### Scope In

PostgreSQL publication and CAS, immutable branches, direct membership, certified coverage, query ports, receipt replay and NAS composition reader.

#### Scope Out

Physical placement owned by REG-03; integrated release evidence owned by OPS-03.

#### Deliverables

##### REG-02-D1

Register, certified time and authorized read interfaces.

**Owner:** Issue #26 Imp

#### Exit Criteria

Real PostgreSQL and gate satisfy the issue's reference-only, late confirmation, crash/replay, concurrency, time and startup acceptance; independent QA reviews the relevant phase revisions.

#### Dependencies

- Approved REG-01 #24 contract revision.
- REG-04 #25 real gate for public reads and replay.

#### Verification

##### Truthful history and pure reads

**Method:** Exercise locator-only Monday link, later prepared content, move, partial listings, CAS, pending certification, idle coverage and publisher-pause reads with real PostgreSQL and gate.

**Expected Result:** No false backdating or receipt, no read-side mutation or scheduling, and uncertified intervals return pending or uncertain without a cursor.

### REG-03 — Issue 27 - exact retained bytes and NAS placement

**Goal:** Retain exact bytes durably and certify actual authorized NAS placement.

**Owner:** Assigned Imp for issue #27

#### Scope In

Bytea and immutable filesystem adapter, no-replace promotion, capacity and authorized empty directory materialization.

#### Scope Out

Independent NAS intake, desktop placement and release-wide acceptance.

#### Deliverables

##### REG-03-D1

Retained payload and placement integration with the register.

**Owner:** Issue #27 Imp

#### Exit Criteria

The real representative storage target meets the issue's durability, recovery, size-boundary and structural placement acceptance, subject to independent QA.

#### Dependencies

- Approved REG-01 #24 contracts.
- REG-02 #26 register and REG-04 #25 authority integration.

#### Verification

##### Physical retention and placement

**Method:** Exercise both size-boundary sides, zero bytes, disk full, short writes, existing objects and process loss around flush and promotion on a representative target; create and replay an empty directory.

**Expected Result:** Exact retained payload is retrievable, structural receipt follows actual creation, and failure never certifies missing placement.

## Related Documents

- [Approved REG research](<research.md>)
- [Issue 17 reviewed planning at governing revision](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#epic-reg--nas-register-authority-and-retained-storage>)
- [Issue 17 reviewed design at governing revision](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md>)
- [REG-01 issue 24](<https://github.com/MikeyVK/MyBrain/issues/24>)
- [REG-02 issue 26](<https://github.com/MikeyVK/MyBrain/issues/26>)
- [REG-03 issue 27](<https://github.com/MikeyVK/MyBrain/issues/27>)
- [REG-04 issue 25](<https://github.com/MikeyVK/MyBrain/issues/25>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-11-30 | Codex (@co epic-planner) | Coordinate existing REG children and shared evidence. |
