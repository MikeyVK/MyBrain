<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# WEB-01 owner wizard research

**Status:** Research proposal for independent review
**Version:** 1.0
**Last Updated:** 2026-12-06

## Purpose

Establish evidence and strategy for the shared owner policy wizard and its protected integration boundaries.

## Scope In

Responsive owner wizard, selected folder capability, preview and deliberate confirmation; contract and offline integration boundaries.

## Scope Out

Product implementation, production NAS or Windows adapters, native Android permission, release qualification and deployment.

## Problem Statement

Owners need one understandable phone and desktop policy workflow, including while a paired endpoint cannot contact the NAS, without inventing authorization or claiming that a preview is a completed enrollment.

## Goals

- Identify existing contracts, consumers and missing integration evidence.
- Define an inherited strategy and observable outcomes for the shared wizard and its first fixture-backed slice.

## Background

The assigned branch starts at epic/21-web-client commit 0b01f134 with no src directory in its tracked tree. Issue 17 requires a shared TypeScript client. Fixture development is explicitly allowed before integration dependencies are ready.

## Findings

| Boundary | Observed evidence | Options and impact |
| --- | --- | --- |
| Presentation and selection | Issue 17 requires one responsive client; issue 35 requires a chosen scoped device/folder capability and cancellation without enrollment. | Reuse the shared web surface; a second native UI duplicates behavior and violates the approved direction. Arbitrary path entry broadens authority and is excluded. |
| Startup capability | REG-01 aa252a5 defines WebCapabilities/1, permitted action families and a TypeScript decoder. Local-agent mode cannot offer NAS confirmation. | Consume the pinned public contract; inventing another shape risks incompatible acceptance and false privileges. Unknown or invalid capability must fail closed. |
| Policy preview and confirmation | POL-01 d9e4ecb has a bounded preview handler and Go confirmation API; its guide says this is library composition, not a deployed end-user service. | Integrate the actual public boundaries when available; the initial named fixture exercises UI only and must not represent authority, persistence, installation or NAS acceptance. |
| Offline and platform | Issue 35 requires durable endpoint drafts, pending/effective distinctions and real outbox behavior, plus Windows and typed Android capabilities. | Build against a scoped fixture first as permitted by the plan; actual endpoint/OS integration remains an acceptance dependency, not evidence supplied by a mock. |
| Tests and tools | The epic base has no product src tree; REG-01 supplies TypeScript contract tests and POL-01 supplies Go public-boundary tests on separate revisions. The workspace quality policy covers docs/config while application checks remain deferred. | Preserve source pins and add meaningful public-seam evidence as work is authorized; do not claim a fixture or healthy server as real integration evidence. |
| Migration and consumers | Research 17 excludes legacy migration and a competing sync service. REG-01 owns shared contracts; POL-01, REG-04 and WIN-01 own their respective boundaries. | Preserve supported versioned contracts and use explicit adapters/fixtures. Incompatible contract changes go to their owner; no special migration policy is required for this new client. |

## Questions

- Which precise scoped folder capability and fixture vocabulary preserve the REG-01 startup contract and allow real Windows and Android adapters to replace the fixture without widening access?
- What exact public policy and endpoint adapters are available at integration time, and which remaining identity, persistence and reconciliation work is needed?
- Which local serving, reproducible build and accessibility choices meet the issue without claiming fixture behavior is production authority?

## References

- [Issue 35](<https://github.com/MikeyVK/MyBrain/issues/35>)
- [Issue 17 approved strategy](<../issue17/research.md#approved-strategy>)
- [Issue 17 design](<../issue17/design.md#configuration-and-startup>)
- [Issue 17 plan](<../issue17/planning.md#web-01--deliver-one-web-client-and-its-policy-wizard-online-and-offline>)
- [Pinned REG-01 capability schema](<https://github.com/MikeyVK/MyBrain/blob/aa252a5fb74b2c455e323fe5c3f99a17646e812c/schemas/web-capabilities-v1.schema.json>)
- [Pinned REG-01 TypeScript startup decoder](<https://github.com/MikeyVK/MyBrain/blob/aa252a5fb74b2c455e323fe5c3f99a17646e812c/src/contracts/typescript/startup.mts>)
- [POL-01 consumer guide](<https://github.com/MikeyVK/MyBrain/blob/d9e4ecb5194ff71996824711eccbe7f4fe761c06/src/policy/README.md>)

## Approved Strategy

Inherited owner-approved issue 17 strategy: one web interface for phone and desktop, explicit scoped choices and owner confirmation, with local filesystem enforcement owned by the platform. Preserve REG-01 versioned contracts and POL-01 authority semantics; no legacy migration or alternate native management UI. The delegated assignment prioritizes a local responsive first slice against an explicitly named capability fixture while retaining all issue 35 acceptance and actual integration boundaries. The fixture does not grant authorization or prove NAS/endpoint behavior. This applies the existing approved strategy rather than asserting a new owner decision.

## Expected Results

A user understands the selected device and authorized scope, inspects the proposed policy, cancels without enrollment, and deliberately confirms only the chosen scope. Fixture outcomes say what was simulated. At full issue acceptance, invalid capabilities disable protected operations, unrelated origins and users are denied, local drafts and confirmed outbox survive the required restart, pending versus effective is truthful, and the 12 GB / 8 GB choices are verified against actual downstream and platform boundaries. Phone and desktop usability are both exercised.

## Consumers

### Owner using phone or desktop

Choose scope and confirm deliberately

**Impact:** Needs readable preview and honest pending or simulated outcome.

### REG-01 / POL-01

Own startup contracts and policy authority

**Impact:** Consumers preserve pins and upstream wire semantics.

### WIN-01 / AND-02

Supply scoped platform capability and real OS evidence

**Impact:** Fixture cannot establish filesystem permissions or placement.

### Independent QA

Review exact phase revision and evidence

**Impact:** Requires distinct fixture versus integrated acceptance claims.

## Risks

### Simulated confirmation could be mistaken for real enrollment or NAS receipt.

Label the fixture and local result; keep real authorization, durable state and downstream acceptance explicitly open.

### Unsupported capability or unrelated origin could expose protected operations.

Reuse the versioned decoder and validate at composition; acceptance requires fail-closed and authorization tests.

### A narrow first slice could conceal unimplemented issue requirements.

Track full criteria and dependencies through Design, Planning and Validation; do not infer integration from a fixture.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | @imp researcher | Record WEB-01 source evidence, inherited strategy and expected outcomes. |
