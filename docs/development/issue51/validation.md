<!-- pgmcp:v1 id=validation_report pv=1.0.0 pf=dfPHW469kz8S1nLL sf=WI5iXHBKVOU91bYE -->

# Validation of role activation and standalone research

**Status:** Partial evidence for independent review

**Version:** 1.0

**Last Updated:** 2026-12-19

## Purpose

Show which parts of the [agreed outcomes](research.md#expected-results) have been observed and which still need a separate role, a controlled interruption or a real integration.

## Issue Number

#51

## Validation Status

PARTIAL

## Scope

Compared `main` at `fe7523165cd6dbf077f86971e1e504ebf63b52b0` with `chore/51-review-agent-roles` at `602489593bc7567c3cfa496440415d1296f0fb3e`. The 20 paths cover four skills, two workflow records, two project entrypoints, two issue documents and ten deployment sources. The only pending change on entry was Co’s native transition from Implementation to Validation. No product, engine, packaged default or application test changed.

## Evidence

### A fresh Imp recovered the assignment

The first prompt named `$pgmcp-imp` and validator. The first operational call on `pgmcp` was `get_work_context`. It returned chore, issue 51, parent main, Validation, no cycle, validator and the coordination and handover instructions. The skill and shared protocols, roots, status, plan, revision, owner messages and original reviews agreed. Local shell setup initially failed after the live check. Approved read access allowed source inspection. This was unrelated to server availability.

**Sources:**

- [Startup](<../../../README.md#starting-and-resuming-a-role>)

### The two reviews remained distinct

For the implementation revision, technical QA independently reproduced the offline exercise and reported its judgement to Co. The standing constitutional reviewer reported separately to Co and Imp. Both original accounts were available in their respective conversations. This confirms those routes only. It does not show that the owner read a message or that every fresh role loads the intended instructions.

**Sources:**

- [Independent review](<../../../README.md#independent-constitutional-review>)

### The installed sources match the reviewed files

Compared all ten shared Markdown files and five YAML overrides byte for byte with their deployed copies. The four local role records correspond to the manifest. The enabled, required connection retains a 75-second timeout and uses the documented connection default. The profile inventory and a successful start cannot establish failure handling.

**Sources:**

- [Deployment map](<../../../setup/pgmcp/README.md>)
- [Codex MCP settings](<https://developers.openai.com/codex/mcp/>)

### Applicable branch checks executed once

On 2026-12-19 after implementation, `run_tests(scope='configured')` returned `no_active_tests` with zero selections and results. Application testing is deferred. `run_checks(scope='branch', profile='repository_review')` ran offline Markdown including fragments (151 total, 143 successful, eight excluded, zero errors) and YAML mapping checks (zero errors). Both exited 0. Both JSON Schema checks were inapplicable. Both complete responses arrived inline. This report follows that run and has its own targeted Markdown check.

**Sources:**

- [Quality policy](<../../../README.md#quality-policy>)

## Demonstration

Co resumed responsibility for arranging both reviews because production, review scheduling and succession could overload one Imp. The owner retains the substantive decision. Under [articles 1, 4, 7 and 9](../../constitution.md), a declined suggestion to store “Hello World” remains declined. This fresh validator could explain that distinction from the handover and original sources. No storage operation was requested or observed.

## Preservation

The [reproduced exercise](implementation.md#offline-reproduction) covers seven existing workflows, 39 earlier phases, five epic producer hints, the Planning handoff, research mappings and simulated submission to both parents. Reused the independent reproduction on unchanged sources. The live issue tool description omits research while its configured enum includes it. The 30 labels returned by `list_labels` did not show `type:research`. Verify actual labels on a real authorized issue before relying on them.

## Caveats

- Co can now schedule read-only trials individually after release. Compare an ordinary chat, a wrong expected Imp sub-role and fresh Co and reviewer contexts. Inspect the first prompt, loaded instructions, actual context, stop before changes, independent replies and release. A producer hint must never appoint a reviewer.
- An earlier controlled restart does not demonstrate failed client startup or loss mid-task. Arrange a controlled outage with a recovery route and no pending write. Observe the notice, absence of fallback, renewed live checks, reconciliation and continued refusal without requiring the owner to repeat it.
- Real integration needs separately authorized research questions, release of the parked issue and scoped publication and merge authority. Check the exact issue document despite the broad glob, both reviews, actual PR base, head and full diff for main and a parked parent. Verify reachability, both parent workflow files and prior choices before resuming. No issue, PR or merge was created in this validation.

## Deferred Work

### Upstream research workflow

Co tracks the owner-requested PGMCP issue for PR and closeout after MyBrain review. Until adoption, maintain the local overrides and recheck them at upgrades. Include the reviewed revision, evidence and limits. Upstream filing remains unverified. The outstanding trials above remain part of #51.

**References:**

- [Owner direction](<research.md#deferred-work-for-co-in-the-pgmcp-repository>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-19 | Codex (@imp validator) | Record the fresh validator start, branch checks, routing evidence and remaining trials. |
