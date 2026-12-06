<!-- pgmcp:v1 id=validation_report pv=1.0.0 pf=dfPHW469kz8S1nLL sf=HGdpMOxjoeOCQZLf -->

# POL-01 validation report

**Status:** Validation evidence for independent review
**Version:** 1.0
**Last Updated:** 2026-12-06

## Purpose

Validate the approved implementation against the accepted issue 28 plan; the authored outcome does not grant independent QA approval.

## Scope In

Public policy preview, whole-offer grants and budgets, authority and history, private and offline choices, and two-endpoint reconciliation with durable installation.

## Scope Out

Operating-system actions, live operating-system identity providers, actual content ingestion, transport release and user interface.

## Prerequisites

- The independent Implementation verdict is GO for revision 01342500b68e78897fc056d4fbf41235f5e25f87.
- For a fresh checkout, use the public REG-01 contract commit aa252a5fb74b2c455e323fe5c3f99a17646e812c and the separately pinned offline Go inputs and local test environment described in the database quality README.

## Issue Number

#28

## Validation Status

PASS

## Scope

Implementation revision 01342500b68e78897fc056d4fbf41235f5e25f87; validation is performed with synthetic data and separate local PostgreSQL and SQLite stores.

## Obligations

### C1: public bounded, read-only preview and metadata shielding.

**Evidence:**

- [Kernel preview tests](<../../../src/policy/go/preview/preview_test.go>)
- [Product preview tests](<../../../src/policy/app/authority/public_preview_test.go>)

**Outcome:** Passed for complete, incomplete, unsealed and foreign-root offerings.

### C2: frozen membership, reusable grants and cumulative scoped budgets.

**Evidence:**

- [Frozen grants tests](<../../../src/policy/app/authority/frozen_grant_test.go>)
- [Public preview tests](<../../../src/policy/app/authority/public_preview_test.go>)

**Outcome:** Passed grant, changed membership, shared budget and retry cases.

### C3: active authority, CAS and epoch, trusted preview, history and real REG-01 consumer.

**Evidence:**

- [Authority contract tests](<../../../src/policy/app/authority/authority_contract_test.go>)
- [REG-01 consumer tests](<../../../src/policy/app/authority/reg01_consumer_test.go>)

**Outcome:** Passed in the PostgreSQL product package.

### C4: private and offline choices and durable endpoint restart.

**Evidence:**

- [Endpoint contract tests](<../../../src/policy/app/endpoint/endpoint_contract_test.go>)
- [Endpoint boundary tests](<../../../src/policy/app/endpoint/boundary_test.go>)

**Outcome:** Passed with real SQLite and reopening.

### C5: two endpoints, reconciliation, installation and historical continuity.

**Evidence:**

- [Reconciliation tests](<../../../src/policy/app/authority/reconciliation_contract_test.go>)
- [Long history tests](<../../../src/policy/app/authority/long_history_test.go>)
- [Endpoint contract tests](<../../../src/policy/app/endpoint/endpoint_contract_test.go>)

**Outcome:** Passed on synthetic PostgreSQL and SQLite including the 1025-decision boundary and stale installation rejection.

## Evidence

### Configured native tests

The configured selection runs the dependency-free preview package, not the database packages.

**Sources:**

- [Preview tests](<../../../src/policy/go/preview/preview_test.go>)

**Invocation:** run_tests(scope=configured)

**Observed Result:** passed, exit 0; original local evidence SHA-256 1344f58d0e50a30dd2c2a1491308fc8ed93fd14764f3aa8e9021cec778117cd0.

### Branch-wide repository checks

Markdown links and YAML configuration passed; JSON shape and metaschema were not applicable.

**Sources:**

- [Planning](<planning.md>)

**Invocation:** run_checks(scope=branch, profile=repository_review)

**Observed Result:** passed; original local evidence SHA-256 ed17e6b32e22261bd589885463b02c8d8775dffda466d580cd732faf61b9de17.

### PostgreSQL authority product package

Named test events and package pass include reconciliation, public preview, shared budgets, REG-01 consumption and 1025-decision installation.

**Sources:**

- [Long history tests](<../../../src/policy/app/authority/long_history_test.go>)
- [Reconciliation tests](<../../../src/policy/app/authority/reconciliation_contract_test.go>)

**Invocation:** run_tests(scope=targets, targets=[src/policy/app/authority], tests=[mybrain_policy_db_tests], timeout_seconds=1800)

**Observed Result:** passed, exit 0, qualified adapter 1.1.0 fingerprint Bq0keGxeXkoQpKdb; original local evidence SHA-256 e4a4a54ce6a7957e1da6fd57773b3d15feb3dbf76d7a4dfe8f1c08b89ac2a4e2.

### SQLite endpoint product package

Named test events and package pass include durable reopening and delayed older installation.

**Sources:**

- [Endpoint contract tests](<../../../src/policy/app/endpoint/endpoint_contract_test.go>)
- [Endpoint boundary tests](<../../../src/policy/app/endpoint/boundary_test.go>)

**Invocation:** run_tests(scope=targets, targets=[src/policy/app/endpoint], tests=[mybrain_policy_db_tests], timeout_seconds=1800)

**Observed Result:** passed, exit 0, qualified adapter 1.1.0 fingerprint Bq0keGxeXkoQpKdb; original local evidence SHA-256 3fdcaa6ace64a0d4a694db7da440ca4654bbe918bc8839ec23229091dd626069.

## Demonstration

The executable product tests provide the repeatable demonstration: real PostgreSQL and SQLite stores, synthetic two-endpoint reconciliation and installation, and public preview and confirmation routes. No physical operating-system operation is claimed.

## Preservation

Original untruncated native outputs are preserved in local ignored review scratch with the recorded digests. Normal tests, trust and all four physical adapter package files were restored byte-for-byte; the normal named binding and YAML check passed after each database run. The temporary PostgreSQL service was stopped.

## Containment

Synthetic data, separate worktree-local scratch, private database directories and an exclusive loopback service were used. SQLite received no PostgreSQL connection value.

## Failures

## Caveats

- The configured profile alone does not run the database product tests; the two explicitly targeted native tests above supply that evidence.
- JSON checks had no applicable branch targets, and are not represented as passes.
- Authentication and receipt tests use the product composition with synthetic dependencies; they do not prove a platform identity provider or physical OS integration.

## Risks

### A fresh checkout needs the pinned public REG-01 source and verified offline database dependencies and local tooling.

Follow the documented setup and verify source, lock and cache identities before a locally authorized native test.

## Deferred Work

### Independent Validation review on the resulting clean revision.

Producer evidence is not an independent phase verdict.

## Related Documents

- [Research](<research.md>)
- [Design](<design.md>)
- [Planning](<planning.md>)
- [Database test setup](<../../../tools/quality/go_database/README.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | Imp | Record native validation and product evidence. |
