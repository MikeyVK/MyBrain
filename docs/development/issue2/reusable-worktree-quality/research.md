<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# Reusable worktree quality profiles research

**Status:** RESEARCH - strategy confirmed, independent review pending
**Version:** 1.0
**Last Updated:** 2026-12-05

## Purpose

Define the next bounded quality-tooling slice for durable development worktrees and identify the supported native formatting boundary.

## Scope In

The common PGMCP quality profile, portable Go and TypeScript check/test configuration, reusing a worktree across issues, and the decision boundary for one explicit, recoverable Go formatting fix on synthetic files.

## Scope Out

Application source or release changes, repo-wide fix activation, upstream PGMCP edits, global installation, choosing a TypeScript formatter, provisioning PostgreSQL 18 for issue 26, and closing the overall issue 2 backlog.

## Prerequisites

- A distinct named PGMCP connection and local server data for each admitted worktree.
- Verified portable source and native tool identities before any profile is activated.

## Problem Statement

The baseline qualifies documentation and configuration checks. It does not select the Go and TypeScript tools, package roots and configured test targets for each durable worktree. Copying active state or paths between worktrees risks directing checks, tests or fixes at the wrong branch or files. The current Go format check can report formatting differences, but the reviewed check/test package cannot apply a native fix.

## Goals

- Identify the existing deployment and adapter interfaces that can be reused across the NAS, policy and build worktrees.
- Distinguish package availability, selected native execution and scoped mutation evidence.
- Record the approved compatibility, activation and deferral decisions for this slice.

## Background

Issue 2 remains open for later adapter capabilities. Its initial documentation/configuration slice was delivered in PR 3. This Research artifact records a new slice under the same issue and retains the original research, validation and documentation.

## Findings

| Capability | Observed baseline | Follow-up and evidence boundary |
| --- | --- | --- |
| Common checks | PGMCP 4.0.0, Lychee 0.24.2, check-jsonschema 0.38.2, orjson 3.13.0, ruamel.yaml 0.18.16, jsonschema 4.26.0 and regress 2026.9.1 are the existing profile pins. The tooling binding ran all four required checks with native exit 0. | Keep `setup/quality` as the portable baseline and keep `repository_review` and family-specific file selection. Verify current identity and existing checks after profile admission. |
| Go check and test | The reviewed issue 24 workspace adapter manifest declares only check and test roles at 1.1.0. The validated Windows amd64 baseline used Go 1.27.4. The check is non-mutating and configured tests read package `test_targets` from worktree-local adapter configuration. | Reuse the reviewed driver and target-selection semantics. Resolve the real toolchain and package paths for each worktree. Exercise configured and explicit scope, positive and negative outcomes, and refusal before dispatch for an unadmitted target. |
| TypeScript check and test | The reviewed issue 24 workspace adapter manifest declares only check and test roles at 1.1.0. The validated baseline used Node 24.14.0 and TypeScript 6.0.3. TypeScript's bundled syntax adapter is a separate content check. | Reuse the reviewed typecheck and Node test route where applicable. Verify compiler origin and worktree-local targets. A formatter requires a separate applicable source, explicit rules and an approved pin. |
| Go formatting fix | The live `apply_fixes` schema admits only explicit, nonempty file `targets`. The current fix IDs are `python_format` and `python_lint`, both unresolved in the existing profile. The bundled Ruff manifest provides those fix roles. No bundled Go fix or Go 1.1.0 fix role is present. | The supported candidate is a reviewed workspace-adapter `fix` role bound to the existing Go format check through `addresses` and a distinct worktree-local fix binding. Callable `apply_fixes` alone does not establish that a Go fix is available or executed. |
| Deferred stacks | The initial issue 2 Python/Ruff, Commitlint and network-check deferrals still apply. PostgreSQL 18 belongs to issue 26. | Revisit each when its owning scope supplies tools, roots, applicable rules and evidence. Keep these out of the first fix and this activation. |

The FixManager resolves and admits the full file selection before dispatch, refuses missing, unresolved or non-file selections, and resolves paths again before a later selected fix. Its native outcome and termination diagnostics are part of the evidence. It passes a workspace root, normalized file targets and adapter arguments to the driver. This gives a workspace-level selection boundary. The admitted adapter must enforce its own narrower disposable roots, exact source file types and closed argument policy. A failed operation is no proof of rollback. The fixture owner must be able to restore original bytes from the controlled before-state.

A formatter check, a shell command that changes bytes and a native PGMCP fix are three distinct operations. The first is evidence of a violation or conformance. The second can measure the underlying formatter on a disposable case but cannot establish `apply_fixes` admission or outcome. The third requires the reviewed manifest, registered binding, real execution and before/after byte evidence. If that path is unavailable, retain the read-only check and record the precise missing capability.

Use the maintained quality sources and portable deployment model for reuse. Separate versioned driver, manifest, pins and profile declarations from generated local configuration, templates, trust admission and mutable server state. Preserve each worktree's own configuration and maintain one named binding per physical checkout. On issue switch, quiesce the current writer and server calls, verify the next issue/branch/parent through that binding, compare the effective profile and roots, and rerun representative native checks only on changed or newly applicable bindings. An issue switch within an existing profile needs no second install when the verified configuration and pins still apply.

## Questions

- Which exact NAS, policy and build source/test roots are applicable at each profile handover? Derive these from each owning issue rather than adopting the issue 24 product roots.
- What exact portable/local split and adapter packaging changes realize the supported fix role? Verify this against the real PGMCP consumer before trust or deployment.
- Which host-compatible pins repeat outside the validated Windows toolchain? A different artifact needs its own provenance and admission.

## References

- [Maintained quality setup](<../../../../setup/quality/README.md>)
- [Worktree admission and portable deployment](<../../../../setup/pgmcp/README.md#one-server-instance-per-worktree>)
- [Initial issue 2 validation](<../validation.md>)
- [Current portable fix override](<../../../../setup/quality/fixes.yaml>)
- [Existing workspace-adapter deployment precedent](<../../../../tools/eboekhouden/quality/README.md>)
- [Quality tooling backlog, issue 2](<https://github.com/MikeyVK/MyBrain/issues/2>)

## Approved Strategy

Co confirmed the existing portable interfaces, reviewed dependency baseline and worktree-local overrides are preserved. Add profile sources and local activation only where the actual worktree and issue need them. Re-evaluate the exact sources, fingerprints and target selection when their inputs change. Reuse the reviewed Go/TypeScript 1.1.0 check/test behavior and its configured targets. Preserve the current fix policy for other roots and worktrees. Only the explicit disposable Go formatter is in this slice. Trust and activation require a separate exact review. Keep host paths, credential values and workflow state out of portable profile sources.

## Expected Results

- A repeatable profile derives the intended local configuration for each admitted worktree from the same portable source. Its verification shows unchanged existing overrides, retained document checks, and positive and negative native Go and TypeScript results for applicable roots.
- A short issue handover verifies clean ownership, exact live issue/branch/parent and correct local target selection while reusing compatible installed dependencies.
- For the first format fix, select one badly formatted disposable .go file and an unselected neighbor. Predict the full diff and expected bytes before calling `apply_fixes`. Verify only the selected file changes as predicted, the format check now passes, and a second invocation makes no change. Record the native fix result, actual configured tool, unchanged neighbor bytes and successful restoration of the starting bytes.
- Verify rejection or unavailability on wrong roots, missing targets, invalid argument requests and missing formatter, without file changes. Treat errors, timeout and unconfirmed termination as failed evidence; check actual file state before further action.

## Evidence

### The dedicated tooling binding preserves the common native checks.

Via pgmcp-mybrain-tooling, four separate run_checks calls used scope=targets. The targets were a local synthetic Markdown link, setup/quality/checks.yaml and setup/deployment/manifest.schema.json for both schema checks.

- [Maintained quality setup](<../../../../setup/quality/README.md>)
- [Worktree admission and portable deployment](<../../../../setup/pgmcp/README.md#one-server-instance-per-worktree>)

**Observed Result:** markdown_links, yaml_configuration, json_schema_shape and json_schema_metaschema each passed with native exit 0. The sibling-only docs/development/issue38/research.md returned scope_resolution_failed with reason missing and no adapter result.

### The installed fix interface and reviewed Go/TypeScript manifests have different capacity.

Read the named server apply_fixes input schema, PGMCP 4.0.0 tools/fix_tools.py, execution/fix_service.py, config/schemas/adapter_manifest.py and bundled_adapters/ruff/manifest.yaml. Compared the reviewed issue 24 tools/quality/go/manifest.yaml and tools/quality/typescript/manifest.yaml at source revision 9fd3ce1ed69e4f340b3c349ebd57105e3b1c591d.

- [Current portable fix override](<../../../../setup/quality/fixes.yaml>)
- [Existing workspace-adapter deployment precedent](<../../../../tools/eboekhouden/quality/README.md>)
- [Quality tooling backlog, issue 2](<https://github.com/MikeyVK/MyBrain/issues/2>)

**Observed Result:** The native fix route exists, but neither reviewed 1.1.0 package declares a fix role. Research made no fix call or activation.

## Consumers

### NAS, policy and build worktrees

Select the profile relevant to their actual assigned source and test roots.

**Impact:** Keep independent launch roots and choose separate configured test targets; existing writers continue independently.

### Tooling implementation and coordination

Prepare portable inputs and admit reviewed capability changes per worktree.

**Impact:** Reuse the current setup mechanisms; retain prior local state and overrides.

### Independent QA

Review exact source, activation boundaries and factual native outcomes.

**Impact:** Needs a stable revision with testable scope, before/after evidence and openly deferred capabilities.

## Risks

### Root or version drift when reusing the checkout

Keep the profile source portable, derive local paths for the named workspace and verify live context and tool versions at issue handover.

**Consequence:** A passed check or suite could belong to the wrong workspace or target set.

### Broad or unrecoverable formatting mutation

Start with one explicitly selected regular synthetic Go source under a confined disposable root. Refuse unadmitted arguments and targets, record expected bytes and preserve a checked restore path.

**Consequence:** Sibling or product files could change and a partial or uncertain fix could be mistaken for success.

### Treating an operational success or empty selection as a quality pass

Require the exact native adapter identity, result, relevant native exit and observed target effects. Record unavailable, unexecuted and refusals separately.

### Scope expansion beyond a maintenance slice

Return changes to PGMCP core, arbitrary fix discovery, global dependency policy, general mutating commands or additional formatter choices to Co before modifying those boundaries.

## Related Documents

- [Maintained quality setup](<../../../../setup/quality/README.md>)
- [Worktree admission and portable deployment](<../../../../setup/pgmcp/README.md#one-server-instance-per-worktree>)
- [Initial issue 2 validation](<../validation.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | MyBrain tooling implementation | Record the reusable profile and scoped native Go formatting research boundary. |
