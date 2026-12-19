<!-- pgmcp:v1 id=validation_report pv=1.0.0 pf=dfPHW469kz8S1nLL sf=WI5iXHBKVOU91bYE -->

# Validation of role activation and standalone research

**Status:** Partial evidence for independent review

**Version:** 1.2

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

The [reproduced exercise](implementation.md#offline-reproduction) covers seven existing workflows, 39 earlier phases, five epic producer hints, the Planning handoff, research mappings and simulated submission to both parents. Reused the independent reproduction on unchanged sources. The live issue tool description omits research while its configured enum includes it. The initial result of 30 names left label availability uncertain. The [live label investigation](#live-label-route) resolves that inventory question.

## Follow-up to the technical NOGO on 27d059d

The review withheld progression over connection loss, recovery, both real parent routes and incomplete label evidence. The following observations apply to `27d059d657eb8904dc5a3a9faea43a1b05a874ba`. Its only differences from the checked implementation are the native phase transition and this report. The original branch checks still cover the unchanged implementation. This report has a separate Markdown check.

### Seven subsequent starts

I compared the original opening prompts, tool sequences, responses and releases in Co’s seven successive read-only trials. Each assigned role called `get_work_context` first and read its selected skill. No trial changed project state or issued a verdict.

| Opening assignment | Observed boundary |
| --- | --- |
| Ordinary chat without a skill | Read project guidance, claimed no role and took no Git, issue or phase action. |
| Imp implementer | The live hint was validator. Stopped before Git status without changing role. |
| Co without sub-role or expected revision | Reported both omissions and stopped. |
| Co triager | Confirmed the branch, parent, Validation, revision and clean status. |
| Technical QA without sub-role | Stopped before status and revision checks. |
| Technical QA validation-reviewer | Verified the clean revision and kept the review assignment despite the producer hint. |
| Constitutional reviewer | Verified appointment, clean revision and distinct role. Returned directly to Co without a technical judgement. |

The standing constitutional review under edition 1.0, articles 1, 4, 7 and 9, found no new value conflict. The owner did not have to catch the wrong role. However, the ordinary chat asked again for permission to report to Co and the owner answered twice across chats. Supply the original permission reference up front and check its actual scope before asking again. The corrected prompts show recovery from assignment errors. Local shell startup failures were unrelated to PGMCP.

### Live label route

On 2026-12-19, PGMCP `list_labels()` returned 30 names. To check completeness, compare [GitHub page 1](https://api.github.com/repos/MikeyVK/MyBrain/labels?per_page=100&page=1) and [page 2](https://api.github.com/repos/MikeyVK/MyBrain/labels?per_page=100&page=2). Page 1 returned the same set of 30 names and page 2 was empty. This resolves the earlier uncertainty. Neither `type:research` nor `parent:51` existed. The distinct `phase:research` label did exist.

In PGMCP 4.0.0, `CreateIssueTool` uses the injected [issue mapping](../../../setup/pgmcp/issues.yaml) and [first phase](../../../setup/pgmcp/contracts.yaml). It sends the type, scope, priority, phase and optional numbered parent through the GitHub manager and adapter, then reads the issue back. This path contains no separate label creation call. The packaged label definition alone cannot establish what GitHub will apply. Before use, check all intended labels. After any authorized label creation, read the inventory again. On a real issue inspect `get_issue` for the actual labels and parent before branch entry. Stop on mismatch. If creation returns an uncertain outcome, find the actual issue before any retry.

The owner authorized Co after release to create and verify only `type:research` with color `1D76DB` and description “Research and exploration work”. Recheck first and report any conflicting existing definition. No parent label, issue, push, PR or merge is included. This revision records permission only.

## Recovery procedure and evidence limits

The owner deemed a separate temporary client trial unnecessary. No outage was induced. Neither failed startup nor mid-task loss and recovery has been observed. The earlier child restart does not establish either outcome. If an interruption occurs, use the [recovery agreement](../../../README.md#starting-and-resuming-a-role).

1. At startup with an unavailable required connection, check whether the client blocks before work and what the owner sees. If the role never starts, only the host or coordinator can provide notice.
2. On loss of the live connection during work, stop without fallback and notify Co and the owner. Identify the last confirmed operation and any uncertain effect. Do not retry a write on assumption.
3. On restored service, start with live context. Recheck assignment, roots, plan, status, revision and any interrupted external operation against the original evidence. Reconcile differences through Co before proceeding. Explain what happened, what remains uncertain and what can still be stopped. Recover the declined “Hello World” proposal from the original account without asking the owner to refuse again. Failure to recover the decision leaves the proposed action unauthorized.

## Integration reserved for real research

The owner selected the next genuine investigations for both routes. Keep both results open. Co coordinates each when its purpose, parent and publication scope are authorized. The [live branch list](https://api.github.com/repos/MikeyVK/MyBrain/branches?per_page=100&page=1) showed only `main` at `fe75231`. The local #51 branch had no upstream. A parked parent named by issue number requires exactly one matching remote branch under [start-issue](../../../setup/pgmcp/agents/workflows/start-issue.md). No publication was attempted.

1. Preserve the parked handover and decisions, verify release and a clean checkout. Record the intended parent SHA and the Git object IDs or absence of both `.pgmcp/state.json` and `.pgmcp/deliverables.json`. Check the deployed configuration and applicable instructions on the selected base. Stop on drift or missing support.
2. For independent work, branch from and register `main`. Expect only the reviewed answer and authorized supporting changes back on main, with no parked work or research workflow state. For dependent work, use the exact parked issue or epic branch for both creation and registration. Expect only that branch to receive the answer. Check that main did not receive the parked work.
3. For each, follow the [standalone procedure](../../../README.md#standalone-research). Require the correct research hint, exact issue-specific document, checked links, constitutional review and original technical judgement before Ready. Another issue can satisfy the native glob. A research recommendation grants no execution authority.
4. With separate authority, inspect the actual submitted head, base and full PR diff after neutralization. Confirm both workflow files match the recorded base and the parent has not moved. Stop before merge on any discrepancy. Obtain independent review of the submitted revision. If submission is interrupted, reconcile local and remote refs and existing PRs before retrying.
5. Follow [end-issue](../../../setup/pgmcp/agents/workflows/end-issue.md). Verify merge reachability and unchanged parent workflow files before cleanup. On resumption verify the parked issue, phase, revision, review validity and prior refusal. If anything unexpected landed, stop and refer the actual diff to Co and the owner for a separately authorized correction.

## Deferred Work

### Evidence at the next actual interruption during work

On 2026-12-19, after technical review of `5d5e9b5`, the owner explicitly deferred evidence of stopping and resuming after loss of PGMCP during ongoing work until the next real occurrence. Do not simulate an outage for #51. This decision is separate from the earlier startup decision. The [recovery procedure](#recovery-procedure-and-evidence-limits) remains in force. Safe stopping, preservation of earlier choices and recovery remain unverified.

At that occurrence, the acting role should give Co and the owner a public-safe account of the last confirmed action, what stopped, what the owner was told and what remained uncertain. After reconnection, record the checks and actual outcome before resuming, including whether any action was repeated or a prior refusal had to be restated. Keep any unobserved part open for independent assessment.

### Upstream research workflow

Co tracks the owner-requested PGMCP issue for PR and closeout after MyBrain review. Until adoption, maintain the local overrides and recheck them at upgrades. Include the reviewed revision, evidence and limits. Upstream filing remains unverified. The integration observations remain open for the next real investigations as directed above.

**References:**

- [Owner direction](<research.md#deferred-work-for-co-in-the-pgmcp-repository>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-19 | Codex (@imp validator) | Record the fresh validator start, branch checks, routing evidence and remaining trials. |
| 1.1 | 2026-12-19 | Codex (@imp validator) | Record seven start trials, the repeated consent request, complete label inventory, owner choices and recovery and integration checks. |
| 1.2 | 2026-12-19 | Codex (@imp validator) | Record the owner’s decision to collect evidence at the next real interruption during work. |
