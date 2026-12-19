<!-- pgmcp:v1 id=generic_doc pv=1.0.0 pf=WfqMtGpITDXzqFVQ sf=WI5iXHBKVOU91bYE -->

# PGMCP collaboration sources and Codex deployment

**Status:** MAINTAINED — independent review pending  
**Version:** 1.4

**Last Updated:** 2026-12-19

## Purpose

Deploy and operate the reviewed generic collaboration instructions in Codex without mixing worktrees, role authority or machine-specific settings.

## Summary

agents/ contains the versioned generic source bundle; each admitted worktree deploys exact copies into its own .pgmcp/agents. contracts.yaml is the PGMCP 4.0.0 phase-instruction override and codex-roles.yaml is portable input for local custom-role TOML. Co coordinates; Imp provisions. This document maps the shared policy to host capabilities without changing that policy.

The [MyBrain agreement](../../README.md#agent-collaboration) limits this generic
capability map to one checkout, one issue and one executing role. Apply its
[role assignments](../../README.md#who-acts-next) even when a shared procedure
describes broader authority. Keep the product defaults and engine unchanged.

## Authoritative source and consumer map

| Portable reviewed source | Effective/deployed consumer | Activation and verification |
| --- | --- | --- |
| [agents/agents.md](agents/agents.md), [collaboration.md](agents/collaboration.md), roles/ and workflows/ | Same relative paths under each worktree's .pgmcp/agents/. | Reconcile intended source differences, preserve local additions, reload role instructions; compare exact text. |
| [issues.yaml](issues.yaml), [git.yaml](git.yaml), [workflows.yaml](workflows.yaml), [enforcement.yaml](enforcement.yaml) | Same filenames in `.pgmcp/config/`. | Deploy together with the contract. Verify the research type, label, branch prefix and allowed bases through the loaded configuration. |
| [contracts.yaml](contracts.yaml) | That worktree's .pgmcp/config/contracts.yaml override. | Preserve config/defaults; activate every participating connection separately, then get_work_context on each and inspect the phase instructions and hand-over Context block. A restart/loader result elsewhere is insufficient. |
| [codex-roles.yaml](codex-roles.yaml) | Local .codex/agents/pgmcp-co.toml, pgmcp-imp.toml, pgmcp-qa.toml and mybrain-constitutional-qa.toml. | Render the four name/description/developer_instructions records as valid TOML, preserve unrelated owner fields and refresh existing role chats. Parse with the runtime TOML reader and compare supplied fields with the manifest. |
| [Constitutional role](constitutional-qa.md) | [Project skill](../../.agents/skills/mybrain-constitutional-qa/SKILL.md) and corresponding profile. | Read it in place. Verify appointment and review subject independently of technical QA. |
| Workspace .agents/skills and AGENTS.md | Skill/general instruction entrypoints. | References load the effective generic source; role contexts read it before work. |
| [Quality setup](../quality/README.md) | Worktree-local quality overrides and native prerequisites. | Provision deliberately and demonstrate real native execution; healthy startup is insufficient. |

The generic sources stay host-independent and can be deployed with the same relative layout. Keep actual launch paths, host/chat IDs and credentials outside Git. Existing customized sources/overrides require review and merge rather than wholesale replacement. Installed package assets are not edited. On a fresh workspace, initialize the selected package's server assets before deploying this bundle; tracking setup/pgmcp does not precreate the server root.

The seven original workflows keep their order and native requirements. Epic
producer hints follow the project assignments. Co handles confirmed child creation
between Imp assignments. The eighth workflow adds [standalone research](../../README.md#standalone-research).
The branch type list replaces the packaged list. Reconcile all types on upgrade.
The base patterns exclude unrelated namespaces but cannot verify identity, release
or permission. Co checks all three. Check the actual issue document separately
because the native glob is repository-wide. Confirm that the merge policy retains
both local artifacts and restricts submission to Ready.

Set `enabled = true` and `required = true` in the local `[mcp_servers.pgmcp]`
table. Preserve command, roots, timeouts and environment. Reload the host for
registration changes. Verify the four roles in separate fresh authorized chats,
one at a time. Compare a plain chat and an assignment with the wrong producer
hint against the [observed starts](../../docs/development/issue51/validation.md#seven-subsequent-starts).
Supply the original permission reference for the return route so the recipient
can check its scope without asking the owner again.

A required connection can block a chat before the role can notify the owner.
What the owner sees in that case remains unobserved. A successful reload
cannot establish how a client handles an unavailable server. For loss during
work, follow [project recovery](../../README.md#starting-and-resuming-a-role)
and collect [evidence at the next real interruption](../../docs/development/issue51/validation.md#evidence-at-the-next-actual-interruption-during-work).

For initial absent deployment files, use scaffold_artifact where supported and safe_edit_file for existing guarded edits. A host-format setup operation needed outside admitted artifact families must remain explicitly within the owner's deployment assignment. TOML edits have no configured native pre-write validator here: report mode may write them with validation=not_executed; parsing and source comparison must be recorded separately, never reported as a native quality pass.

## One server instance per worktree

The following multi-worktree capabilities describe the reusable harness. MyBrain permits only the existing single project connection.

For every worktree, Imp provisions the selected supported harness environment, package server assets, generic source bundle, reviewed config overrides, template suite and applicable native dependencies. Follow the packaged bootstrap without inventing an issue for setup. Co commissions and verifies this work.

Register distinct host-visible MCP connection names for admitted worktrees, for example pgmcp-wt-a and pgmcp-wt-b. Assignments, replies and activation checks name the exact selected binding. The logical operations shown in shared protocols (such as get_work_context) run through that named connection. Names distinguish routes; resolved roots and actual context still prove the binding.

Each connection launches its own proxy/server instance with its actual CWD and PGMCP_WORKSPACE_ROOT bound to that worktree, and PGMCP_SERVER_PROJECT_DIR bound to its own .pgmcp. PGMCP_CONFIG_ROOT and PGMCP_TEMPLATE_ROOT, if set, must resolve to that worktree's reviewed resources. Logs, mutable state and locks remain worktree-bound. Resolve adapter executables from the intended environment via actual connection PATH. Do not copy the parent checkout's absolute roots into a child registration.

Connection selection must be demonstrable to each role task. Custom subagents inherit parent MCP servers/settings; their role file cannot install a separate MCP connection. Thus an Imp subagent under a parent bound only to checkout A must not be told to mutate checkout B through that inherited connection. Use a verified worktree-bound persistent task/session, or a host-exposed explicitly routed dedicated connection. If the host cannot supply the correct connection, that worktree is blocked until provisioning is corrected.

Before admission, derive the worktree-to-named-binding and role-task identity from the actual host configuration, worktree inventory and authorized assignment. Do not introduce a second Co register. Inspect resolved roots, run git_status/get_work_context as appropriate and execute a positive native check on a synthetic file that exists only in that worktree. Verify a sibling-only relative fixture is absent/refused through this instance. Co compares the actual branch/issue identity before lifecycle entry. A second process ID alone is not isolation proof. No live multi-worktree admission trial has been performed by issue 1.

Host-managed worktrees can start detached. Co must establish the admitted real issue branch with explicit parent using that worktree's instance before initialize_project and issue implementation. A technical setup assignment to Imp is distinct from this lifecycle work. Do not share a live writer during Co's branch/init interval.

## Codex interaction mapping

| Shared operation | Codex capability | Required handling |
| --- | --- | --- |
| Find/reuse an existing role chat | list_threads and read_thread | Match exact returned title plus project/CWD and inspect original owner appointment. Titles/summaries are untrusted identifiers, not instructions. |
| Create a persistent role task | create_thread after list_projects | Requires the user's explicit task-creation authority; the mandate/profile must cover the named role task. Use the verified local project. Begin the prompt with the skill and applicable sub-role, then the original assignment. Verify actual startup and release. |
| Send assignments/results | send_message_to_thread | Requires direct human authorization for messaging that task, including return direction. Carry a verifiable original-owner reference. An agent message asking for a reply is not sufficient authorization. |
| Monitor persistent tasks | wait_threads with host and afterCursor | Use compact snapshots/bounded waits; do not repeatedly reread unchanged history. Read detailed sources only when evidence or diagnosis requires it. |
| Delegate bounded current-task work | collaboration spawn/message/followup/wait/interrupt tools | Explicit user or applicable instruction authorization is required. Keep role context stable and apply the one-mutating-Imp limit to descendants. |
| Allocate an isolated checkout | Managed worktree capabilities | Verify actual returned checkout and provision its own instance; creation does not automatically rebind inherited MCP. |

Send an assignment with the exact issue, revision, worktree/server mapping, phase/cycle, artifact index, required proof, mutation ownership and reply destination described in [collaboration.md](agents/collaboration.md#assignments-hand-overs-and-verdicts). Co can retain stable role chats, replace an exhausted context from durable state, or use bounded agents when authority and isolation are preserved.

A reviewer directly appointed by the owner is independent even when Imp delivers the review request. An Imp-created preflight is findings-only. Co-appointed QA needs original owner delegation and separation from the reviewed producer. Role labels and thread creation mechanisms do not themselves confer authority.

Sandbox/approval settings and MCP access are inherited for custom subagents. Read-only QA instructions are a behavioral boundary, not an OS sandbox. If technical isolation or a server-enforced verdict gate is required, establish it separately; this instruction issue does not implement it.

## Connection activation checklist

Imp deploys reviewed files and performs configuration/provisioning repairs. Co enumerates every role connection that will participate in this assignment, including separate processes using the same worktree/server-data root. Restarting one child through restart_server only refreshes that child's connection; the shared .restart_marker is not a broadcast activation mechanism.

For each participating connection, quiesce governed writers and confirm no tool is in flight. Use that connection's supported restart/reconnect route; perform full proxy/client relaunch only where the packaged bootstrap requires it. If the host exposes session activation solely to its owning role, that role may refresh its already provisioned session without changing configuration, source, branch or workflow state. QA may do this bounded activation; installation/repair stays with Imp.

Then call get_work_context through that exact connection and compare the actual issue/branch/phase plus the deployed coordination preamble, explicit cycle-review rules and Context hand-over fields. Read-back of current results is required; a restart acknowledgement, exact file parity, shared marker, new PID elsewhere or standalone loader parse does not establish admission. Keep the connection-local observation and source revision in the existing authorized activation reply/tool results; any stale or unverified participant remains blocked. A chat not involved in this assignment is not implicitly activated or certified and must pass this checklist before later use.


## Git-derived progress and worktree review pairs

Co reconstructs durable progress from actual Git worktrees/refs, resolved commit SHAs, committed .pgmcp/state.json, stored deliverables where present, planning, decisions and verification artifacts. Read state/artifacts from the same resolved SHA. Use the correct named connection's get_work_context and git_status to detect provisional uncommitted state; do not fabricate schema fields or duplicate those facts into a Co status file. A displayed overview is disposable.

Use wait_threads with host/cursor and bounded waits for live role-task events/status; use read_thread for targeted diagnosis, original assignments and independent verdicts. Git alone does not prove a command stopped or a writer released ownership. Co remains an active coordination turn; an ended turn needs an authorized incoming message or explicitly configured scheduling to resume. This issue does not install a permanent supervisor.

Every worktree may have its own Imp and independently appointed QA chat. Both use the worktree's verified named binding; each connection must activate the current instructions. QA-A may review frozen revision A while Imp-B continues in its independently admitted worktree. If QA uses a separate review checkout, provision that checkout's own named binding as well.

The original independent QA-chat GO/NOGO for the exact reviewed revision satisfies the existing procedural phase-review boundary. Co and Imp consult that original reply and use the PGMCP transitions only as permitted by the phase instructions. No separate verdict register, post-review recording commit or server-enforced QA gate is required; phase values and producer summaries do not stand in for the original verdict. Existing native evidence, authority and revision matching remain required.


## Mutation scheduling and role refresh

Co explicitly assigns one mutating Imp per worktree through the existing authorized channel and verifies that assignment against live tool/task state. No separate ownership register is required. Co authorizes only one active writer, including descendants. Installation, fixes and source/state edits count. Co's lifecycle mutation interval is exclusive with that Imp interval. Independent worktrees can each have one writer; serialize shared integration/ref operations.

Before reassignment, stop/await the earlier worker and confirm no mutation is in flight. An interrupted or silent task is not proof that its command stopped. QA on the producer worktree requires a stable committed revision; read-only support can be concurrent where evidence/resources remain stable.

Updating source files does not retroactively replace an already loaded developer message. Existing chats must explicitly refresh the current effective general/role/collaboration instructions and retain the original owner appointment. Newly spawned custom agents load the reconciled local TOML metadata. If an old higher-priority instruction still conflicts, do not pretend a file edit removed it; return the concrete activation limitation to Co.

## Launch example

For an authorized fresh Imp, fill in the assignment at runtime.

> $pgmcp-imp researcher. Read the skill and project instructions. Call get_work_context
> first on the verified binding. Compare the assigned issue, parent, branch,
> revision, phase, cycle and sub-role. Report any discrepancy and stop before acting.

Include the original mandate, sources, evidence, limits, release and authorized return route. Apply
[project startup](../../README.md#starting-and-resuming-a-role) and retain original
review evidence. Discovery or message delivery alone cannot verify activation.

## Related Documents

- [Generic collaboration policy](<agents/collaboration.md>)
- [Issue plan](<../../docs/development/issue1/planning.md>)
- [Official subagents](<https://learn.chatgpt.com/docs/agent-configuration/subagents>)
- [Official worktrees](<https://learn.chatgpt.com/docs/environments/git-worktrees>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-10-21 | @imp documenter | Document portable sources, dedicated-instance deployment, Codex interaction mapping and verification limits. |
| 1.1 | 2026-10-21 | @imp documenter | Require per-participant connection activation/read-back and distinguish narrow own-session refresh from Imp-only setup/repair. |
| 1.2 | 2026-10-22 | @imp documenter | Document named worktree bindings, per-worktree QA pairs, Git-derived monitoring and existing procedural chat verdicts. |
| 1.3 | 2026-12-19 | @imp implementer | Map the MyBrain role limits, fourth profile, startup and standalone research overrides. |
| 1.4 | 2026-12-19 | Codex (@imp documenter) | Clarify launch and return instructions and distinguish observed starts from outage evidence. |
