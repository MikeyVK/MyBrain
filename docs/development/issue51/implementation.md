<!-- pgmcp:v1 id=generic_doc pv=1.0.0 pf=WfqMtGpITDXzqFVQ sf=WI5iXHBKVOU91bYE -->

# Role activation and standalone research verification

**Status:** Implementation for independent review

**Version:** 1.1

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
- The [offline reproduction](#offline-reproduction) exercised the deployed schemas, branch and submission rules and both research destinations. Technical QA still needs to check the actual issue path. The required glob can find an older answer.
- Imp parsed local TOML separately with tomllib and compared each profile with codex-roles.yaml and its skill name. All four matched. The registration required and enabled the project binding and resolved to the expected roots. Shared agent Markdown matched its local deployment. TOML has no native pre-write check.

## Independent review of e3222b2

Technical QA returned NOGO because the earlier account omitted runnable inputs and durable output. The reproduction below records a new run against the same implementation. It also checks the restore arguments behind the neutralization request. This correction changes evidence only.

Under constitution 1.0, articles 1, 4, 7 and 9, the independent reader found no new value conflict. The owner should be able to resume without repeating a refusal. Before resumption, explain what happened, what remains uncertain, what can still be stopped and whether a previous refusal still holds. How the owner learns of a connection failure before a chat can start remains unobserved.

## Remaining evidence and transfer

Co schedules independent reviews of the exact implementation revision. Before acceptance, verify fresh role and plain chat behavior, wrong sub-role handling, client startup during unavailability, recovery and direct reporting. Each participating connection must read back the current instructions. Validate actual PR contents and preserved parent state on both routes when authorized. Mock calls cannot prove integration.

Carry the [deferred PGMCP issue](research.md#deferred-work-for-co-in-the-pgmcp-repository) into the PR and closeout. Co owns that separate follow-up after review. Keep MyBrain scheduling and constitutional policy local.

## Offline reproduction

From the repository root at the review revision, use the [deployed configuration](../../../setup/pgmcp/README.md#authoritative-source-and-consumer-map) with the pinned Python environment and local Git history containing Research commit `94b5d94`. Run the following PowerShell block as a unit after verifying the role and connection. The only Git process reads the old contract with `git show`. No credentials or network calls are needed.

- The comparison composes the prior contract with the installed 4.0.0 defaults. It allows five changed epic role hints and the Planning handoff to Co. It compares all other fields, including exit requirements and merge policy. For each of the four other overrides, removing the research entry in memory must recover the full default model.
- Branch policy examples use a synthetic current issue, no open PR and loaded context except for the explicit missing-context case. Submission is checked first in Research, then in Ready. Phase changes take place only in memory. An allowed base pattern alone cannot prove the identity of a parked issue.
- For each parent, the tool receives a synthetic registered state and a clean, tracked branch. Both workflow files are reported changed. The real submission and Git preparation methods call the adapter's diff and restore logic with a simulated Git command interface. Assertions check the merge base, exact restore paths and flags, and the draft PR destination. Commits, pushes, state and GitHub are doubles. No real branch contents, merge or owner choices are tested here.

### Command

```powershell
@'
import asyncio
import subprocess
from importlib.metadata import version
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock

import yaml
from mcp_server.adapters.git_adapter import GitAdapter
from mcp_server.config.composition import compose_configuration
from mcp_server.config.loader import ConfigLoader
from mcp_server.core.exceptions import ValidationError
from mcp_server.managers.enforcement_runner import (
    EnforcementContext, EnforcementRunner,
)
from mcp_server.managers.git_manager import GitManager
from mcp_server.tools.git_tools import CreateBranchInput, CreateBranchTool
from mcp_server.tools.issue_tools import CreateIssueTool
from mcp_server.tools.pr_tools import SubmitPRInput, SubmitPRTool
from mcp_server.tools.project_tools import InitializeProjectTool

root = Path.cwd()
cfg = root / ".pgmcp/config"
source = Path("setup/pgmcp")
baseline = "94b5d94ab9533d62955761675ffe5e7174aee17a"
if not __debug__:
    raise RuntimeError("Run without Python optimization")
assert version("phase-gate-mcp") == "4.0.0"
loader = ConfigLoader(cfg)
for name in ("contracts", "issues", "git", "workflows", "enforcement"):
    file = name + ".yaml"
    assert (source / file).read_bytes() == (cfg / file).read_bytes(), file

contracts = loader.load_contracts_config()
issues = loader.load_issue_config()
git = loader.load_git_config()
rules = loader.load_enforcement_config()
workflows = loader.load_workflow_config()
defaults = cfg / "defaults"
old = yaml.safe_load(subprocess.check_output(
    ["git", "show", baseline + ":setup/pgmcp/contracts.yaml"]
))
basis = yaml.safe_load((defaults / "contracts.yaml").read_bytes())
prior = type(contracts).model_validate(compose_configuration(basis, old))
assert contracts.merge_policy == prior.merge_policy
assert set(contracts.workflows) == set(prior.workflows) | {"research"}
assert len(prior.workflows) == 7
role_changes = dict(research="researcher", planning="planner", design="designer",
                    documentation="documenter", ready="implementer")
count = 0
for name, workflow in prior.workflows.items():
    expected = workflow.model_dump()
    if name == "epic":
        for phase, role in role_changes.items():
            expected["phases"][phase]["instructions"]["sub_role"] = role
        planning = expected["phases"]["planning"]["instructions"]
        planning["phase_instructions"] = planning["phase_instructions"].replace(
            "After explicit confirmation, create the child issues with create_issue\n    and keep",
            "After explicit confirmation, release to Co for create_issue.\n    On reassignment keep",
        )
    assert contracts.workflows[name].model_dump() == expected, name
    count += len(workflow.phases)
assert count == 39
for name, model, load, field in (
    ("issues", issues, loader.load_issue_config, "issue_types"),
    ("git", git, loader.load_git_config, "branch_types"),
    ("workflows", workflows, loader.load_workflow_config, "workflows"),
    ("enforcement", rules, loader.load_enforcement_config, "enforcement"),
):
    data = model.model_dump()
    entries = data[field]
    if name == "enforcement":
        entries = entries["rule_1"]["actions"]["action_1"]["rules"]
    assert "research" in entries
    if isinstance(entries, list):
        entries.remove("research")
    else:
        del entries["research"]
    assert data == load(defaults / (name + ".yaml")).model_dump(), name
print("4.0.0 | 5 identical deployments | 7 workflows, 39 phases | only expected differences")

adapter = Mock(spec=GitAdapter)
manager = GitManager(git, adapter, workphases_config=loader.load_workphases_config(),
                     scope_encoder=Mock(), scope_decoder=Mock())
manager.commit_with_scope = Mock()
branch_tool = CreateBranchTool(manager)
for tool, field in (
    (CreateIssueTool(Mock(), issues, loader.load_milestone_config(), contracts), "issue_type"),
    (branch_tool, "branch_type"),
    (InitializeProjectTool(root, Mock(), manager, Mock(), contracts), "workflow_name"),
):
    names = tool.input_schema["properties"][field]["enum"]
    assert set(names) == set(contracts.workflows)
    print(field, *sorted(names))
route = issues.get_workflow("research")
label = issues.get_label("research")
assert (route, label) == ("research", "type:research")
assert label in {item.name for item in loader.load_label_config().labels.values()}
phases = contracts.workflows[route].phases
steps = [(key, phase.instructions.sub_role) for key, phase in phases.items()]
assert steps == [("research", "researcher"), ("ready", "implementer")]
doc = phases["research"].exit_requires["research-doc"]
assert doc.required and doc.type == "file_glob"
print(label, steps, doc.dir, doc.pattern)

head = "research/123-synthetic"
state = SimpleNamespace(branch=head, issue_number=123, current_phase="research")
reader, prs, context = Mock(), Mock(), Mock()
reader.load.return_value = state
prs.get_pr_status.return_value = None
context.is_context_loaded.return_value = True
runner = EnforcementRunner(root, rules, git, reader, server_root=cfg.parent,
                           pr_status_reader=prs, context_loaded_reader=context)

def check(event: str, expected: str, **params: str) -> None:
    request = EnforcementContext(root, event, dict(current_branch=head, **params))
    result = "allowed"
    try:
        runner.run(event, "pre", request, Mock())
    except ValidationError as error:
        result = error.code
    assert result == expected, (event, params, result)
    print(event, *params.values(), result)

for base in ("main", "chore/123-synthetic", "chore/456-synthetic", "epic/42-test"):
    check("create_branch", "allowed", branch_type="research", base_branch=base)
for kind, base in (("research", "develop"), ("research", "chore/unregistered"),
                   ("chore", "feature/45-example")):
    check("create_branch", "invalid_base_branch", branch_type=kind, base_branch=base)
context.is_context_loaded.return_value = False
check("create_branch", "context_not_loaded", branch_type="research", base_branch="main")
context.is_context_loaded.return_value = True
check("submit_pr", "phase_readiness_mismatch")
state.current_phase = "ready"
check("submit_pr", "allowed")

policy = contracts.merge_policy
paths = {".pgmcp/state.json", ".pgmcp/deliverables.json"}
assert policy.pr_allowed_phase == "ready"
merge = SimpleNamespace(branch_local_artifacts=list(policy.branch_local_artifacts.values()))
adapter.is_clean.return_value = adapter.has_upstream.return_value = True

class OfflineGit(GitAdapter):
    def __init__(self) -> None:
        super().__init__(str(root))
        self.fake_repo = Mock()

    @property
    def repo(self) -> Mock:
        return self.fake_repo


for base in ("main", "chore/456-synthetic"):
    offline = OfflineGit()
    adapter.has_net_diff_for_path.side_effect = offline.has_net_diff_for_path
    adapter.neutralize_to_base.side_effect = offline.neutralize_to_base
    commands = offline.repo.git
    commands.merge_base.return_value = "synthetic-base"
    commands.diff.side_effect = lambda *args: args[-1]
    adapter.reset_mock()
    adapter.get_current_branch.return_value = base
    params = CreateBranchInput(issue_number=123, name="synthetic",
                               branch_type="research", base_branch=base)
    created = asyncio.run(branch_tool.execute(params, Mock()))
    assert created.branch_name == head and git.extract_issue_number(head) == 123
    adapter.create_branch.assert_called_once_with(head, base=base)
    adapter.get_current_branch.return_value = head
    state.parent_branch = base
    host = Mock()
    host.create_pr.return_value = {"number": 1}
    host.get_pr.return_value = SimpleNamespace(
        pr_number=1, title="Synthetic", html_url="https://example.invalid/pr",
        state="open", base_branch=base, head_branch=head,
        merged_at=None, merge_sha=None, body="",
    )
    submit = SubmitPRTool(manager, host, Mock(), merge, reader, git)
    asyncio.run(submit.execute(SubmitPRInput(title="Synthetic", draft=True), Mock()))
    adapter.neutralize_to_base.assert_called_once_with(frozenset(paths), base)
    host.create_pr.assert_called_once_with(title="Synthetic", body="", head=head,
                                           base=base, draft=True)
    assert {item.args for item in commands.merge_base.call_args_list} == {("HEAD", base)}
    assert sorted(item.args for item in commands.restore.call_args_list) == [
        ("--source=synthetic-base", "--staged", "--worktree", "--", path)
        for path in sorted(paths)
    ]
    print(created.branch_name, "->", host.create_pr.call_args.kwargs["base"],
          "restore from synthetic-base", *sorted(paths))
'@ | & .venv/Scripts/python.exe -B -X utf8 -
if ($LASTEXITCODE -ne 0) { throw 'Research reproduction failed' }
```

### Observed output

The command exited with code 0 on 2026-12-19. For each rejected input the value in the last column is the native exception code. The missing-context case follows the three invalid-base cases.

```text
4.0.0 | 5 identical deployments | 7 workflows, 39 phases | only expected differences
issue_type bug chore docs epic feature hotfix refactor research
branch_type bug chore docs epic feature hotfix refactor research
workflow_name bug chore docs epic feature hotfix refactor research
type:research [('research', 'researcher'), ('ready', 'implementer')] docs/development issue*/research.md
create_branch research main allowed
create_branch research chore/123-synthetic allowed
create_branch research chore/456-synthetic allowed
create_branch research epic/42-test allowed
create_branch research develop invalid_base_branch
create_branch research chore/unregistered invalid_base_branch
create_branch chore feature/45-example invalid_base_branch
create_branch research main context_not_loaded
submit_pr phase_readiness_mismatch
submit_pr allowed
research/123-synthetic -> main restore from synthetic-base .pgmcp/deliverables.json .pgmcp/state.json
research/123-synthetic -> chore/456-synthetic restore from synthetic-base .pgmcp/deliverables.json .pgmcp/state.json
```

### Inspecting the full change

To keep review output bounded, list the paths with `git diff --name-only 94b5d94 HEAD` and inspect each with `git diff 94b5d94 HEAD -- <path>`. For this evidence correction alone use `git diff e3222b2 HEAD -- docs/development/issue51/implementation.md`. A partial display cannot establish scope.

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-19 | Codex (@imp implementer) | Record focused implementation checks and outstanding observations for issue 51. |
| 1.1 | 2026-12-19 | Codex (@imp implementer) | Supply runnable offline inputs and observed output after technical NOGO. Record the limits identified by constitutional review. |
