<!-- pgmcp:v1 id=validation_report pv=1.0.0 pf=dfPHW469kz8S1nLL sf=HGdpMOxjoeOCQZLf -->

# POL-01 typed resume validation report

**Status:** Validation evidence for independent review
**Version:** 1.0
**Last Updated:** 2026-12-06

## Purpose

Validate the bounded typed bootstrap and existing SQLite resume change; producer evidence does not grant independent approval.

## Scope In

Validated bootstrap, paired existing SQLite endpoint resume and compatible raw entrypoints.

## Scope Out

New pairing, onboarding, device inference, managed installation verifier and Windows integration.

## Prerequisites

- Independent Implementation GO on b7c44985eb79b01386171fde42845e82a36678f1.
- Use the public pinned REG-01 source and verified offline Go database dependencies for a fresh checkout.

## Issue Number

#28

## Validation Status

PASS

## Scope

Implementation b7c44985eb79b01386171fde42845e82a36678f1 with synthetic SQLite state and the native test binding.

## Obligations

### D\_1.1: decode and hash the same private snapshot; resume only an existing paired v1 endpoint with matching schema and hash and stored device identity; preserve raw entrypoints.

**Evidence:**

- [Endpoint implementation](<../../../../src/policy/app/endpoint/endpoint.go>)
- [Public endpoint tests](<../../../../src/policy/app/endpoint/endpoint_contract_test.go>)

**Outcome:** Actual SQLite tests passed paired reopening and fail-closed missing, mismatched, unpaired and incomplete schema cases; input mutation does not alter the validated view or digest.

### D\_1.2: preserve compatible endpoint behavior and record focused native evidence.

**Evidence:**

- [Endpoint contract tests](<../../../../src/policy/app/endpoint/endpoint_contract_test.go>)
- [Endpoint boundary tests](<../../../../src/policy/app/endpoint/boundary_test.go>)

**Outcome:** Named existing SQLite reopening and offline conflict tests and new resume tests passed, with package pass and format gate.

## Evidence

### Configured native tests

Configured selection runs the dependency-free policy Go tests; it does not select the SQLite endpoint package.

**Sources:**

- [Original planning](<../planning.md>)

**Invocation:** run_tests(scope=configured)

**Observed Result:** passed, exit 0; local original result SHA-256 e20fbb8f455f144be54bd6cc525d0f8de70e09b74cb13adaa4bd1f8fbade14f8.

### Branch-wide repository checks

Markdown links passed; YAML and JSON checks were not applicable to this branch selection.

**Sources:**

- [Typed resume planning](<planning.md>)

**Invocation:** run_checks(scope=branch, profile=repository_review)

**Observed Result:** passed; local original result SHA-256 728e87466811f71ed23ae5f6fa2a1c336c1924f206c424103abafc132a1a35c3.

### Real SQLite endpoint tests

The final corrected implementation passed the schema rejection, paired reopen, unpaired and partial state, and existing SQLite reopen named tests, including package pass. The schema regression first failed with its intended assertion.

**Sources:**

- [Public endpoint tests](<../../../../src/policy/app/endpoint/endpoint_contract_test.go>)

**Invocation:** run_tests(scope=targets, targets=[src/policy/app/endpoint], tests=[mybrain_policy_db_tests], timeout_seconds=1800)

**Observed Result:** passed, exit 0, qualified adapter 1.1.0 fingerprint Bq0keGxeXkoQpKdb; original local GREEN SHA-256 2b387e0003282da1c2fd7e622539e14ff579ed8d768741d9bc808e46e230d900; RED SHA-256 4106b80ec4ec5d048f70d6e09255c77a35a6d6c79383bc521f56d1772f3beaae.

## Demonstration

The public endpoint tests open a real synthetic SQLite database, close and reopen it, and invoke ResumeValidated using the validated original bootstrap; negative tests verify unchanged state.

## Preservation

Original test, trust, and physical adapter bytes were restored after the SQLite test; the ordinary binding and YAML control passed.

## Containment

Synthetic data and the worktree-local SQLite test scope were used.

## Failures

## Caveats

- The configured profile does not select SQLite; the separately targeted native test provides real endpoint evidence.
- No Windows integration or onboarding is claimed.

## Risks

### A fresh checkout requires pinned contract source and offline Go dependencies.

Follow the existing database-test setup and verify the source and dependency lock.

## Deferred Work

### Independent Validation review on the resulting clean revision.

The producer cannot issue an independent verdict.

## Related Documents

- [Typed resume planning](<planning.md>)
- [Original design](<../design.md>)
- [Original research](<../research.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | Codex (@imp validator) | Record typed resume validation evidence. |
