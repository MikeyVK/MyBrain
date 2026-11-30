<!-- pgmcp:v1 id=adr pv=1.0.0 pf=oghRUmcCvPBl7mJ- sf=WI5iXHBKVOU91bYE -->

# MyBrain v1 storage, registration and synchronization

**Status:** proposed

**Version:** 1.0

**Last Updated:** 2026-11-30

**ADR:** 0002

## Context

The owner wants one self-hosted source register that can recover every completed synchronized version, an ordinary Windows working folder, and one web client on phone and desktop. Earlier OpenCloud feasibility research describes one consent boundary. All approved requirements have equal standing. The product decisions in issue 17 Research are established; this ADR records the technical choice proposed to implement them.

## Decision Drivers

- Keep effective owner authorization in force before transfer and during disclosure.
- Distinguish index observations, locator registrations, directly confirmed links, retained versions and working-file availability.
- Preserve exact, independently exportable evidence without mandatory external accounts, opaque hosted services or speculative interpretation.
- Give the web/Windows release and Android integrations separate delivery boundaries while sharing one interface.

## Options

### Owner-hosted register with bounded endpoint adapters

Run one modular NAS authority with PostgreSQL for registration/publications and small values, an application-controlled filesystem for larger immutable bytes and a common web client. Native components handle only necessary local operations.

**Pros:**

- One certified history and one authority for receipts and scope, with a normal working file on Windows.

**Cons:**

- Requires qualifying durable NAS placement, Windows capture/hydration, cross-host reconciliation and a protected local offline entry.

### Extend an existing synchronized-folder suite

Reuse its native clients and server, integrating consent, registration and retained history.

**Pros:**

- Mature platform packaging and existing filesystem integration.

**Cons:**

- The required consent, custody and single shared UI would span independently evolving components. No complete match is demonstrated.

### Keep full peer registries or use an external storage authority

Distribute registry authority to endpoints or delegate publication to hosted storage.

**Pros:**

- Peers could make more decisions offline or reuse hosted operations.

**Cons:**

- Divergent authorities complicate certified history and recovery. A mandatory external dependency conflicts with owner control.

## Decision

Use the owner-hosted register and bounded endpoint adapters. The NAS authorities for policy, certified publication and custody remain distinct inside a modular service. The same web bundle handles human-facing workflows online and supported offline policy work. Windows provides ordinary current working paths, and Android sharing and folder synchronization consume the existing interfaces. Configuration is validated once at each composition root; read operations observe certified state without advancing it.

## Rationale

The same stable source and version can be found on a phone while its originating device is off. Separating retention from placement, and command ports from read ports, makes lost acknowledgments, time cutoffs and revoked disclosures independently testable. The [issue 17 Design](../../development/issue17/design.md) owns the normative interfaces and failure semantics.

## Consequences

The owner can verify retained bytes, registration, link history and export without a vendor account. Implementation must supply independent evidence on representative platforms for all reviewed journeys. Previous product approvals do not establish a working implementation or an accepted status for this proposed ADR.

## Related Documents

- [MyBrain foundational principles](<0001-digital-brain-foundational-principles.md>)
- [Issue 17 owner-approved Research strategy](<../../development/issue17/research.md#approved-strategy>)
- [Issue 17 Design and acceptance](<../../development/issue17/design.md>)
- [Transfer contract](<../../development/issue17/transfer-contract.md>)
- [Endpoint and policy contract](<../../development/issue17/endpoint-policy.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-11-30 | Codex (@imp designer) | Record the proposed architecture and its relationship to owner-approved behavior. |
