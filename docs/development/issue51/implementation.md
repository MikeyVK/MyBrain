<!-- pgmcp:v1 id=generic_doc pv=1.0.0 pf=WfqMtGpITDXzqFVQ sf=WI5iXHBKVOU91bYE -->

# Role activation and standalone research verification

**Status:** Implementation for independent review

**Version:** 1.0

**Last Updated:** 2026-12-19

## Purpose

Let reviewers reproduce the checks on the [Research decisions](research.md#approved-strategy) without creating another issue or publishing anything.

## Summary

The [project agreement](../../../README.md#agent-collaboration) assigns the substantive work to Imp and keeps Co responsible for scheduling both reviews. This supersedes Imp-led scheduling because combining production, review routing and succession could leave a necessary review unnoticed. The [deployment map](../../../setup/pgmcp/README.md) identifies the affected consumers.

## What the owner can check

The independent Research assessment under constitution 1.0, articles 1, 4, 7 and 9, found no open value conflict on 94b5d94. The acting role must stop on a wrong assignment even if the owner misses the first prompt. A suggestion to store “Hello World” that the owner declines must remain distinguishable from permission to act. A visible prompt alone cannot guarantee an opportunity to intervene.

The implementation chat began with the Imp skill and implementer assignment. During initial reading Imp also requested local Git status before the first native context check. No change was made then. This repeated the ordering problem identified in Research. The updated entrypoint explicitly covers status. A correct start in a fresh chat still needs observation.

## Focused evidence

- On the assigned Imp connection, get_work_context and get_project_plan identified chore, Implementation, implementer, parent main and no active cycle. After restart_server the first context request reported restarting. The next returned the same context and handover. Imp checked git_status, plan and revision before continuing. No fallback operation intervened.
- Native run_checks with scope targets and yaml_configuration on the six changed portable YAML files reported zero errors. PGMCP 4.0.0 ConfigLoader read the five deployed overrides. All five matched their portable sources byte for byte. The original seven workflows retained their phases and native requirements. Comparison with 94b5d94 across 39 existing phase entries isolated the epic producer hints and the confirmed child creation handoff.
- Inspect the public input schemas of CreateIssueTool, CreateBranchTool and InitializeProjectTool with the loaded configuration. All three admitted the same eight identities. The research label resolved to type:research. The contract returned research then ready, with researcher then implementer. Technical QA must independently check the current issue path because the native file glob can also find an older answer.
- Exercise EnforcementRunner.run on create_branch preconditions with synthetic inputs, a loaded context and no open PR. Research admitted main, chore/123-synthetic and epic/42-test. It rejected develop and chore/unregistered. Chore still rejected feature/45-example. A pattern cannot establish the registered parent.
- Run SubmitPRTool.execute with GitManager.prepare_submission, synthetic state and mocked Git adapter, commit, GitHub and status boundaries. For main and chore/456-synthetic the requested PR base matched the parent and neutralization targeted both state.json and deliverables.json under .pgmcp. This observed calls only. No branch, PR, push or merge was performed by this exercise.
- Parse local TOML separately with tomllib and compare each profile with codex-roles.yaml and its skill name. All four matched. The registration required and enabled the project binding and resolved to the expected roots. Shared agent Markdown matched its local deployment. TOML has no native pre-write check.

## Remaining evidence and transfer

Co schedules independent reviews of the exact implementation revision. Before acceptance, verify fresh role and plain chat behavior, wrong sub-role handling, client startup during unavailability, recovery and direct reporting. Each participating connection must read back the current instructions. Validate actual PR contents and preserved parent state on both routes when authorized. Mock calls cannot prove integration.

Carry the [deferred PGMCP issue](research.md#deferred-work-for-co-in-the-pgmcp-repository) into the PR and closeout. Co owns that separate follow-up after review. Keep MyBrain scheduling and constitutional policy local.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-19 | Codex (@imp implementer) | Record focused implementation checks and outstanding observations for issue 51. |
