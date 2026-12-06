<!-- pgmcp:v1 id=planning pv=1.0.0 pf=OSfLTQ1qMuWvM9fi sf=HGdpMOxjoeOCQZLf -->

# POL-01 typed resume — implementation planning

**Status:** Planning for independent review
**Version:** 1.0
**Last Updated:** 2026-12-06

## Purpose

Plan the bounded existing SQLite endpoint resume extension.

## Scope In

Existing policy endpoint module and public endpoint SQLite tests.

## Scope Out

New pairing, onboarding, device inference, managed installer changes and platform integration.

## Summary

One cycle adds a validated immutable bootstrap and a fail-closed resume path, with real SQLite regression evidence.

## Dependencies

- Existing POL-01 design and public REG-01 contracts; qualified local SQLite test route.

## Work Units

### C\_1 — Typed bootstrap and paired SQLite resume

**Goal:** Safely resume a previously paired endpoint from a single validated bootstrap.

**Cycle Number:** 1

**Owner:** Imp

#### Scope In

Existing policy endpoint module and public endpoint SQLite tests.

#### Scope Out

New pairing, onboarding, device inference, managed installer changes and platform integration.

#### Deliverables

##### D\_1.1

Add DecodeBootstrap, opaque ValidatedBootstrap with View and Digest, and ResumeValidated. Decode and hash the same private copy; use only the stored device identity of an existing paired SQLite endpoint with matching schema and hash. Preserve Open and OpenManaged behavior.

**Owner:** Imp

##### D\_1.2

Use public entrypoints and actual SQLite to demonstrate paired reopen and unchanged identity, raw facade compatibility, no creation for missing or incomplete state, failure for invalid bootstrap, mismatched hash, wrong schema and missing metadata; include mutation of original bytes after decode. Record meaningful RED and GREEN with native named tests and format gate.

**Owner:** Imp

#### Exit Criteria

Actual SQLite public tests and existing endpoint regressions pass with named test and package events; missing, different, invalid or partial state fails closed without onboarding. Native format passes.

#### Dependencies

- Existing POL-01 design and public REG-01 contracts; qualified local SQLite test route.

#### Obligations

- Keep raw Open and OpenManaged compatible.
- Bind decoding and digest to the same immutable byte snapshot.
- Use RED, GREEN and focused native verification; independent QA at phase and final cycle exits.

#### Verification

##### Real paired reopen and failure boundaries

**Method:** Native public endpoint SQLite test including no-onboarding negatives and existing endpoint regression, plus go format.

**Expected Result:** Actual SQLite public tests and existing endpoint regressions pass with named test and package events; missing, different, invalid or partial state fails closed without onboarding. Native format passes.

#### Stop Conditions

- Stop if the native SQLite test binding is unavailable or the existing design is contradicted.

## Phase Deliverables

### Validation

#### D\_1

Run the configured applicable endpoint validation and branch checks; report actual results and reuse unaffected existing evidence.

**Owner:** Imp

### Documentation

#### D\_1

Document the typed bootstrap and safe existing-state resume API, dependencies, caller obligations and unchanged raw entrypoints.

**Owner:** Imp

## Related Documents

- [Original POL-01 planning](<../planning.md>)
- [Original design](<../design.md>)
- [Original research](<../research.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | Codex (@imp planner) | Plan typed bootstrap and existing SQLite resume. |
