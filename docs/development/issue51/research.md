<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# Research — agent roles, activation and ownership

**Status:** Final research document — independent technical and constitutional reviews pending

**Version:** 1.0

**Last Updated:** 2026-12-19

## Purpose

Define how the owner can work directly with one specialist at a time, see who is acting and challenge a decision without having to relay information between chats. Co coordinates the work. Imp implements the changes within MyBrain. Technical QA and constitutional QA return separate judgements.

For review, start with the [agreed responsibilities](#current-division-of-work), the [observed handover](#fresh-imp-handover-trial-on-2026-12-19) and the [strategy for each boundary](#approved-strategy). The [expected results](#expected-results) identify the evidence still due after implementation.

## Scope In

[Issue #51](https://github.com/MikeyVK/MyBrain/issues/51) opened for discussion. The owner subsequently selected the scope below in the Co and Imp conversations on 2026-12-19. The version history records the sequence of changes. Original messages and routing references remain in the authorized conversations.

- Retain one worktree, one active issue and one executing role. Define the four roles, their direct contact with the owner and the limits of Co's authority, including on epics.
- Start each role chat with explicit role activation. Require a live PGMCP connection for work in an established project. Provide a separate MyBrain entrypoint for constitutional QA.
- Deliver standalone research issues within MyBrain as part of #51. The new workflow is Research → Ready. Issue #51 itself follows the existing `chore` workflow on `chore/51-review-agent-roles` from `main` at `fe7523165cd6dbf077f86971e1e504ebf63b52b0`.

## Scope Out

This revision records the research and owner decisions. Imp has yet to change and verify the instructions, configuration and deployment. Product code, parallel execution, a Decision register, model selection and changes in the PGMCP repository are outside this delivery. Co has a [deferred upstream task](#deferred-work-for-co-in-the-pgmcp-repository).

## Problem Statement

The MyBrain agreement requires sequential work and independent review. Generic PGMCP instructions allow broader epic ownership and parallel worktrees. A chat title alone gives the owner no reliable way to tell which instructions were requested. The handover trial also exposed a startup gap before PGMCP tools appeared.

## Goals

- Record the owner's confirmed position on Co, its initiative and intervention limits, information transfers and responsibility for coherent project documentation.
- Distinguish confirmed working agreements from proposals, independent constitutional findings and unresolved questions.
- Identify the current authoritative instruction sources, their consumers and the boundary of observed Codex activation.

## Background

The owner approved sequential work in #49. During the initial Co discussion, the owner requested a registered issue branch before permanent research edits. Co reported no direct commit to main. The owner then moved the substantive conversation to Imp, asked for an inventory of actual gaps and chose to retain working mechanisms. This narrowed the original role-by-role discussion to changes that needed a decision.

## Findings

### Current division of work

The owner decides scope, substantive choices and acceptance. The following assignments apply to the selected model. The [earlier alternatives](#earlier-owner-confirmed-co-preferences) explain the changes of direction. Existing deployed instructions remain in force until the applicable changes are authorized, reviewed and activated.

| Role | Initiative, limits and handover |
| --- | --- |
| Co | Coordinates the authorized issue and Git lifecycle. Checks assignment, release, completeness and prior decisions. May pause affected work and refer a discrepancy to the owner and Imp. Schedules each independent review and the next authorized action. Co neither settles the substance nor approves its own instructions. |
| Imp | Works directly with the owner, challenges assumptions and records the result, reasoning, alternatives, consequences and limits. The relevant specialist produces the work, including on epics. Imp flags material changes, supplies the exact revision and evidence, then releases the worktree. Only the authorized branch holder performs a transition after the required judgements. |
| Independent technical QA | Checks the exact revision against scope, applicable contracts and evidence. Returns the original GO or NOGO and findings to the owner and involved roles. Leaves corrections to Imp. |
| Independent constitutional QA | Follows the human consequences from the outset. Can ask the owner for a direct example and challenge the account. Reports the original finding, uncertainty and unresolved choices directly to the owner, Co and contributor. Holds no technical verdict authority. |

### Owner-confirmed orchestration and research boundary

This agreement supersedes the earlier proposals to route routine reviews through Imp and leave Co outside phase progression. Those positions are preserved below to explain the change. The owner wants one substantive conversation at a time. Asking the same Imp to produce the result, remember all previous decisions, arrange both reviews and manage its own succession risks overlooking consequential work on long issues.

- Co remains the mechanical coordinator across phases. Co checks scope, assignment, handover completeness and required original judgements, and schedules the next authorized action. Co does not determine the substance or grant approval. A handover, silence or a successful tool call cannot authorize progression.
- Imp works directly with the owner in the relevant sub-role. Imp supplies evidence and flags changed human consequences as soon as they arise. Co arranges constitutional review at start or relevant resumption, on material change and before acceptance. The reviewer has direct access to the authorized original context and reports independently. Co also arranges technical QA on the exact revision at the applicable boundaries.
- Keep one active issue, worktree and executing role. A fresh Imp chat is preferred when moving between substantial phases or starting a large implementation cycle. A small correction or closely related step can retain its current context. A fresh chat should avoid carrying forward assumptions while preserving the reasoning the next phase needs.

**Research always belongs to Imp as Researcher.** When coordination, triage or an epic raises a research question that Co would previously have investigated, isolate that question in a small, separately authorized research issue. Co can identify the question, apply the issue template and route it. Imp as Researcher examines sources, weighs alternatives and records the findings and limits. Neither an epic nor an apparently small question gives Co a research exception.

Checking an existing mandate, issue state, dependency, revision or original verdict is mechanical. Investigating why a dependency fails or which alternative to choose is research. If another issue is active, preserve its handover and suspend or complete it before starting the research issue. Resume from the original scope and the reviewed findings. This prevents gradual expansion of Co's role. The direction concerns research arising from Co's work. It leaves research already assigned to Imp in its authorized Research phase in place, including #51.

### Fresh Imp activation in the current Codex desktop project

**Observed on 2026-12-19.** The desktop project inventory returned one local MyBrain project matching this checkout. The live `create_thread` interface accepts a project, local environment, initial prompt and optional title. It has no field for a custom agent type, skill or PGMCP sub-role. A separate local project chat can be requested with an explicit instruction to use `$pgmcp-imp`. A title alone cannot select the role. The separate subagent interface offers the custom `pgmcp-imp` type and a choice to omit parent history. Its delegated execution model does not establish a standalone owner conversation.

The desktop tool requires an explicit user request for sidebar chat creation. Sending messages to existing chats also needs explicit user permission for the relevant directions. Co can act within such authority when available. A project rule or another agent's message cannot supply it. The initial inspection in version 0.6 covered the available interfaces. The owner subsequently authorized one fresh Imp chat for the trial below.

**Where the sub-role comes from.** PGMCP returned `chore / research / researcher` for #51. The configured phase decides the operational sub-role. A prompt gives an expected value to check. For example, feature Design returns `designer` and chore Ready selects `implementer`. The workspace override adds a common coordination preamble and handover context to all 39 phases across seven workflows. Comparison with the PGMCP 4.0.0 defaults found no remaining differences in the 78 instruction and handover bodies after removing those additions and blank-line differences. The workspace introduced Co scheduling in issue #1. The defaults already provide sub-roles and handovers.

**Proposed sequence for Co and the receiving Imp**

1. Obtain the outgoing Imp's committed handover and verify that the role has stopped and released the worktree. Arrange each required review separately. On a blocking finding return to the producer. After the applicable GO, have the authorized branch holder perform the native transition, then release the worktree. Keep the reviewed revision distinct from the resulting start revision if workflow state changed.
2. Resolve the local project with `list_projects`. Use `create_thread` with that project and `environment.type = local`. Avoid a new worktree or a fork of the old dialogue. Always include `$pgmcp-imp` and the expected sub-role from the live workflow in the opening prompt. Supply the original authority reference, expected binding and assignment. End Co's scheduling step at dispatch. Give the new role a read-only startup task first.
3. The receiving Imp reads the skill and required instructions, calls `get_work_context` first on the assigned connection, then verifies Git status, revision, issue and plan. It compares the actual phase, cycle and `sub_role_hint` with the assignment. A mismatch or missing original evidence stops the affected action. Imp cannot repair a mismatch by relabelling itself or forcing a transition.
4. Use the actual returned chat identity to inspect the startup response. Co checks the assignment and release before authorizing work in the same chat. A bounded `wait_threads` and targeted `read_thread` can verify a response. Creation, delivery or inactivity alone proves neither readiness nor release. If delivery is uncertain, check the existing task before creating another.

Example initial prompt for the read-only step, with private routing supplied only at runtime:

```text
Use $pgmcp-imp in this local MyBrain project. Use sub-role <expected sub-role>.
Read the Imp skill and protocols. Expect <issue, branch, revision, phase, cycle>.
Call get_work_context on <verified binding> as the first operational action.
Stop if unavailable or if issue, branch, phase, cycle or sub_role_hint differs.
Verify the revision and git_status. Read <original mandate, handover, reviewed sources>.
Report the actual role, sub-role, scope, decisions, reasons, risks and next authorized action.
Flag missing or conflicting evidence. Stop before any write or transition.
```

**Information continuity.** The outgoing Imp commits the result, rationale, rejected alternatives, owner choices, human consequences and material uncertainty in the appropriate issue artifacts. Use the existing handover to point to those sources, checks, remaining work and the original review outcomes. Keep private references local. Co passes the references without rewriting the substance. The incoming Imp restates what is settled, what remains open and why, with source references. Resolve gaps from the original material or previous role before asking the owner to repeat anything. For example, a new Imp must be able to explain why the earlier Imp-led review route was superseded and why brainstorming still cannot authorize a Decision.

### Standalone research issues in MyBrain #51

**Owner decision.** Deliver the reusable `research` issue type, matching branch type and **Research → Ready** workflow in MyBrain within #51. An investigation can end with a reviewed answer, including a finding that evidence is insufficient. The research document records sources, reasoning, alternatives, consequences and limits. Acting on a recommendation requires separate authority. The earlier options of using a `chore` or overriding its phases per issue are superseded.

**Observed baseline.** In PGMCP 4.0.0, the packaged `labels.yaml` defines `type:research`. The corresponding entries are absent from `issues.yaml`, `git.yaml`, `workflows.yaml` and the active [workflow contracts](<../../../setup/pgmcp/contracts.yaml>). Research already exists as a phase and document template. The epic workflow still assigns its own research to Co. Under the agreed MyBrain model Co routes that question to Imp as Researcher on the separate research issue.

**Integration and resumption.** Co preserves the current handover and verifies release before starting a research issue. The [start procedure](<../../../setup/pgmcp/agents/workflows/start-issue.md>) uses the chosen base as the registered parent. The installed `SubmitPRTool` uses `state.parent_branch` as the PR base. Co checks the destination and actual changes before merge, then verifies integration under the [end procedure](<../../../setup/pgmcp/agents/workflows/end-issue.md>).

| Research depends on | Intended route |
| --- | --- |
| The integrated project alone | Branch from `main` and return the reviewed result to `main`. |
| Work on a parked issue or epic | Branch from that issue or epic and return the reviewed result there. A direct merge into `main` could expose unfinished parent work. |

Before resuming, verify the parked issue's branch, phase, revision and remaining scope. Reassess any review affected by changes. This keeps one issue active and lets the owner use the result without repeating the discussion or implicitly approving further work.

**Evidence still required.** Use reviewed portable MyBrain sources and workspace overrides while preserving packaged defaults and the seven existing workflows. Verify native configuration admission after reload, the issue and branch mappings, Researcher activation, document checks and independent review before Ready. Check PR contents and parent workflow state for both routes. The source inspection establishes the routing rule. No new workflow was activated or merged in this investigation.

### Deferred work for Co in the PGMCP repository

Carry this item into the #51 PR and closeout. Once the MyBrain implementation is available, Co is to open a separate issue in the PGMCP repository for later adoption of **standalone research issues with Research → Ready**. Reference the reviewed MyBrain revision and identify the portable configuration changes, validation evidence, parent-branch behaviour and any remaining limits. Keep MyBrain-specific scheduling and constitutional policy local. The upstream issue and subsequent adoption are separate from delivering the capability in #51.

### Fresh Imp handover trial on 2026-12-19

The owner wanted to judge what a new Researcher could recover without a substantive briefing from Co. The outgoing Imp released the assignment. Co used `list_projects` and `create_thread` to open a separate local project chat in the same worktree. The prompt named `$pgmcp-imp`, Researcher, the expected context and the original sources. The trial stayed within Research on #51. It involved no phase transition, project edit or new worktree.

| Question | Observation |
| --- | --- |
| Could the recipient establish the assignment? | Imp read the skill and protocols. Once available, `get_work_context` returned #51, `chore/51-review-agent-roles`, parent `main`, Research and `sub_role_hint = researcher`. The revision matched `d4bbd6f0196528738014e7d1396f4dfbaf2aa086`. PGMCP `git_status` reported a clean worktree before and after reconstruction. |
| What did the recipient recover? | Imp compared `get_issue(51)`, this document at version 0.6 and the original owner statements in the Imp and Co conversations via `read_thread`. Imp explained why concern about overloading the producer led the owner to restore Co's responsibility for arranging both reviews. Imp also recovered the epic research boundary and the requirement for explicit confirmation of a Decision. |
| What difference did the conversations make? | The owner could continue directly with the new Researcher. The conversations clarified the burden of repeating discussions, why even small research exceptions could expand Co's role and the preference to revisit only real gaps. The recipient identified no specific lost decision. One handover with access to both conversations cannot establish completeness across phases or when a source is missing. |
| Did startup follow the protocol? | PGMCP tools were absent from the initial tool inventory. Imp queried Git status directly before the connection became available. That departed from the required startup sequence. The later matching PGMCP result confirmed the state. The cause of the delay remains unknown. |

**Owner decisions after the trial**

- The owner's active participation as a developer in successive Imp conversations provides sufficient substantive continuity. Keep the existing evidence and handovers. No additional role is needed to maintain that continuity.
- Co must explicitly include the Imp skill and the applicable sub-role in every new Imp chat's opening instruction. Co obtains the expected value from the active workflow. Imp independently checks it against `sub_role_hint` before proceeding. A discrepancy goes back to Co.
- For work in an established MyBrain project, require a live PGMCP connection at startup. The owner accepts that project work will be blocked during an outage to prevent agents from following inconsistent procedures. Imp calls `get_work_context` first and stops affected work if the connection is unavailable or lost. A timed pause, cached tool list or direct Git inspection cannot establish the required context.

**Configuration evidence and limits.** The inspected local Codex registration enabled PGMCP with a 75-second startup timeout and no explicit requirement for a connection. The [Codex MCP startup documentation](https://developers.openai.com/codex/mcp/) describes how optional servers can start on first use and how required servers establish readiness. The owner selected `required = true` and `startup_readiness = "connection"` for this project's enabled PGMCP registration, retaining the existing timeout. This choice supersedes the proposed wait and retry procedure. Startup enforcement and the agent's response to a later disconnect are separate responsibilities. Neither was exercised under the proposed settings. This record changes no configuration or role instructions.

**Verification still due after authorization.** Compare an ordinary project chat and an explicitly assigned Imp chat in sequence. Check which instructions each loads, including whether the assigned chat calls `get_work_context` first. Test an incorrect expected sub-role and an unavailable connection separately. Verify that each stops before project changes and that work can resume after the correct connection and assignment are verified. Check independent constitutional reporting in its own context. The trial did not cover those cases or automatic profile selection.

### Earlier owner-confirmed Co preferences

The letters below refer to distinct questions from the initial discussion, before the owner narrowed the Co role. They carry meaning only within their respective options. The later clarification governs where an earlier preference would imply substantive work or dialogue by Co.

| Question and alternatives discussed | Owner's confirmed direction |
| --- | --- |
| Position relative to the owner. A: process facilitator with owner-led initiative; B: director with shared initiative, advisory priorities and direct owner–Imp cooperation; C: project manager with initiative and decisions delegated within the mandate. | B is closest. Co is a critical sounding board who sees the whole, maintains the coherence of decisions and directs the development process. The owner retains substantive direction and works directly with Imp. Co advises and challenges; the owner decides. |
| When Co is informed. A: on request; B: at fixed process moments; C: on relevant events. | C supplemented by B. Relevant substantive changes, decisions, new findings and deviations need active transfer; handovers and phase boundaries supply fixed cross-checks. The owner expects agents to take responsibility for informing one another. |
| A deviation from an existing decision. A: register the new choice; B: discuss its consequences before processing it; C: temporarily pause affected work when there are material consequences. | C. Co identifies the implications of the deviating decision and can temporarily stop execution when necessary. The final substantive choice remains with the owner. |
| Responsibility for project documentation. A: Imp updates the relevant material, Co checks consistency; B: Co maintains overarching documents itself; C: Co ensures completeness and coherence, with the responsible role maintaining the actual material. | C. Co ensures completeness and coherence of project documentation and sees that the responsible role records the reasoning leading to decisions. |
| Identity and location of decisions. A: decisions within issue/phase documents; B: a register for every decision; C: one authoritative record and central retrieval. | The owner sharpened C: a Decision is an independent information object, with its own identity, history and relations to multiple issues and documents; record it once centrally where it deserves independent existence. |
| When a potential Decision becomes valid. A: only the owner initiates registration; B: Co identifies and formulates a potential decision and asks the owner to confirm it; C: Co registers clear choices independently and asks only about doubtful cases. | B. Co recognises and formulates the proposal for explicit owner confirmation before it becomes valid. |

The owner subsequently withdrew substantive discussion and formulation from Co. The owner and the relevant Imp specialist examine the substance. Co checks that the responsible author records the outcome. A durable Decision still requires explicit owner confirmation.

### Owner-confirmed clarification on 2026-12-19

The owner can sustain one substantive conversation at a time. Co had suggested discussing the research with Co and asking Imp to document it. The owner chose to discuss the question directly with the specialist who would do the work.

| Boundary | Latest owner direction |
| --- | --- |
| Co's work | Co performs exclusively mechanical coordination, including for epics. Substantive conversations with the owner take place in the relevant working role. |
| Research | Imp, in the Researcher sub-role, conducts the research and the substantive conversation with the owner for every issue type, including epics. |
| Other substantive production | The responsible Imp sub-role performs the substantive work. The research, design or other substantive production responsibility stays with the relevant role context across issue types. Epic coordination continues to belong to Co. |
| Human and review authority | The owner continues to decide substantive matters. Existing independent technical and constitutional judgement responsibilities remain as agreed. The role and task sequence continue to respect the single-issue agreement. |

The decisive reason was the exception in the existing generic epic workflow. Co's authority to perform epic research historically permitted coordination work to expand into substantive production, including the current role conversation. The owner wants the specialist sub-role to remain stable across issue types and wants a single substantive dialogue rather than transferring the same conversation between roles. This replaces the earlier conception of substantive conversation with Co. It also removes the need to repeat the findings already recorded in this note.

The initial alternatives ranged from a process director to an architect or epic owner. The owner chose mechanical coordination across issue types and retained existing handovers.

The owner mentioned Terra as a potentially fast and effective model for Co's mechanical tasks. This is a model suggestion; no model selection, deployment or configuration change was authorized or performed.

The intended benefit is less work for the owner. For example, the owner can discuss independent continued use of “Hello World” with the researcher while Co arranges the review in sequence. One handover gives limited evidence about the burden over a long issue.

### Earlier position on direct activation by Imp (superseded)

The owner first accepted direct activation of constitutional QA by Imp. The aim was to avoid an extra handover and give the reviewer direct access to the original dialogue.

The later arrangement preserves access to the original context and direct reporting. Co schedules the review so that production does not crowd out the responsibility to arrange it.

### Earlier position on phase progression without Co (superseded)

The owner briefly chose to leave Co outside ordinary phase transitions. The intention was to reduce repeated administrative work and preserve one conversation during a phase.

That arrangement would have made Imp responsible for production, both review requests, checking original findings and arranging succession. The owner reconsidered the load on longer issues and restored Co's scheduling role.

PGMCP evaluates configured transition conditions. Independent judgement remains a separate procedural requirement. Missing reviews and unresolved blocking findings prevent progression.

### Existing issue creation procedure retained

The owner confirmed that option B is already the practice and remains in force. Co takes a short request, uses the current PGMCP issue schema to prepare the body and reviews the exact text for publication within the owner's authority. The owner need not supply a fully drafted issue. The template gives Co no discretion to enlarge the scope or settle substantive questions.

The scaffold is a local working copy. The owner accepts a Git-ignored temporary directory such as `.pgmcp/.tmp/` or an equivalent project-local untracked location. Git ignore checks cover both `.pgmcp/.tmp/` and `tmp/` here. The selected location must also be supported by the scaffold operation. No issue was created to test a directory.

The current procedures already describe branch admission and workflow initialization by Co, PR submission by Imp in Ready for this chore, and authorized integration, verification and cleanup by Co. These are existing mechanics. The generic exception for substantive epic work is the relevant discrepancy with the owner's direction.

### Advice on communication and intervention

Co proposed an event-driven handover at meaningful events rather than reporting every technical action, coupled with checks at existing handovers and phase boundaries. The examples distinguish information (a relevant result or blocker), consultation (a new approach, potential inconsistency or scope pressure) and decision-required events (a material scope, design or constitutional conflict or an irreversible consequence). The categories and exact event threshold are proposed procedural detail. The owner confirmed the event-and-fixed-moment principle and asked for direct role-to-role coordination so the owner can concentrate on the work.

Co advised that an intervention should identify the earlier decision, the proposed departure and its consequences, distinguish a deliberate change from an unintended departure, pause only the affected work, and return the substantive choice to the owner before resumption through the agreed workflow. Co routes substantive concerns to the owner and the responsible role under the existing working agreement. The existing independent technical review and constitutional review retain their own authority. This does not imply a technical runtime stop mechanism or permission to interrupt someone else's work outside the project agreement.

For project memory, Co proposed keeping current documents coherent, traceable and up to date, including alternatives and the reasons for rejected or superseded choices. The responsible author maintains the appropriate source. This avoids collecting repeated copies of one decision or treating historical research as current scope.

### Working instructions and durable Decisions

The discussion distinguishes three sources of authority.

| Source | Owner-confirmed boundary |
| --- | --- |
| Constitution | The highest substantive standard for MyBrain. A Decision must be compatible with it. If the owner nevertheless wants a conflicting Decision, the constitution must first be explicitly revised in accordance with its own terms. |
| Working instructions | Put operational and procedural agreements in their authoritative active instructions where they can be expressed unambiguously, including agent responsibilities, communication and PGMCP practices. Their Git history remains available. |
| Decisions | Independent, MyBrain-specific, durable and overarching project choices with standalone value outside the originating issue or tool instructions. One authoritative record carries identity, history and relationships. Assess constitutional compatibility independently before the owner's explicit confirmation and durable registration. |

An earlier Co suggestion to build generic decision management in PGMCP was declined for now. The owner prefers a project-specific procedural arrangement with a decision template and versioned folder if needed; no generic PGMCP development issues are requested. The detailed template, exact location, mandatory fields and registration workflow still need examination. Co proposed a possible `docs/decisions/` location, one file per Decision and links to the relevant sources; those are proposals. Existing architecture decisions need to be considered when settling the source boundary. The proposed `docs/decisions/` directory was absent at this checkpoint, and the discovered native scaffold schema does not expose a dedicated Decision template. This note creates neither.

The seven labels D-0001 through D-0007 were brainstorming identifiers introduced by Co. Under the owner's later distinction, all seven belong to possible working instructions: Co's position, communication, temporary intervention, documentation responsibility, decision identity and confirmation procedure, and decision-log handling. They are retained here only as the history of the discussion, with no Decision registration or numbering commitment.

### Current instructions and activation evidence

The existing generic Co role protocol is version 1.3. Its owned-branch epic mode permits epic research, planning, design, coordination, documentation and release work within approved non-production surfaces. Background coordination covers issue and backlog handling, assignment, QA routing and lifecycle coordination, with child production code and tests assigned to Imp. Its startup requires a native context check and restores progress from Git and actual role/task state. It supports concurrent distinct worktrees under the generic policy.

The current MyBrain agreement introduced by #49 requires one worktree, one active issue and one executing agent role including sequential reviews. The project already specifies direct owner–Imp interaction and standing independent constitutional QA. Those rules apply here even though the generic sources and local Co activation metadata still describe per-worktree assignment and parallel capacity. Neither edits to a shared source nor an upstream change are necessary for this research checkpoint.

| Layer | Current authority and consumer | Research finding |
| --- | --- | --- |
| Project charter and agreements | Constitution, AGENTS.md and README | Establish the human principles and stricter MyBrain working model. The handbook links the existing PGMCP procedures. |
| Reusable PGMCP role and workflow | Versioned Co role, collaboration policy and contracts under setup/pgmcp; local .pgmcp consumers | Portable and deployed Co and collaboration files were byte-identical on readback. Generic role capabilities are broader than current project scheduling. The generic permission to produce epic artifacts is incompatible with the latest desired MyBrain role boundary. Apply MyBrain's narrower authority in the project and reconcile the deployed instructions with the reviewed sources. |
| Skill selection | Versioned pgmcp-co skill | Selects a Co role and directs it to read the complete effective protocol. A plain chat or its display name supplies no role-specific appointment or activation evidence. |
| Codex role metadata and host binding | Versioned codex-roles.yaml, locally deployed TOML and configured single-workspace PGMCP connection | Readback found the three generic role profiles and matching Co instruction text. Physical launch configuration and routing are local-only. The Co profile still describes a mutating Imp slot per worktree. No separate constitutional skill or custom role profile was present in the inspected project entrypoints. Its standing reviewer already exists under the owner's agreement. |
| Chat transfer and live execution | Existing authorized Codex role contexts and tool state | Co previously inspected host affordances for reading, targeted retrieval, sending, activating and bounded waiting on other chats. Communication remains subject to consent and sequential scheduling. Availability, delivery and role activation are distinct; event recognition and permanent background listening were not established. |

Co reported a previous temporary plain-session observation in which AGENTS.md appeared as a loaded instruction source, the eight PGMCP skills were discovered, and multi-agent mode required an explicit request. That report has a limited evidence scope. It establishes neither full activation of each custom role nor the effectiveness of the proposed communication procedure. The initial inspection of Co sources and role registration preceded the fresh Imp trial. The active native get_work_context confirmed issue #51, branch chore/51-review-agent-roles, Research, parent main; the initial Git status contained only the two new native issue-state artifacts.

### Owner decisions on orchestration and role activation

**Keep the existing handovers.** The fresh Imp trial recovered the reason for the change in review routing. The recipient found no specific missed handover. The premature Git status check is covered by the decision to require PGMCP at startup. The owner wants further coordination problems addressed when an actual case arises. Keep the existing event notifications, fixed handovers and sequential release checks.

**Make the role visible in the first prompt.** Every project role chat starts with an explicit instruction to activate the intended skill and, where applicable, the sub-role. Each role authorized to start another chat must include that instruction at the beginning of the initial prompt. This lets the owner inspect the assignment immediately without reconstructing the exchange. It grants no additional authority to create chats or appoint reviewers.

In the trial, Co's opening instruction explicitly named `$pgmcp-imp` and Researcher. The recipient independently verified `researcher` through `get_work_context`. The owner can inspect the requested role in the prompt. The recipient checks the actual assignment under the relevant protocol. For example, when technical QA reviews a Research revision, the opening instruction activates `$pgmcp-qa`. The phase's `researcher` hint describes the producer. The reviewer keeps the independent QA role.

**Imp implements within MyBrain.** Retain the component boundaries in the [deployment map](<../../../setup/pgmcp/README.md>). Imp updates the applicable portable sources, MyBrain agreements and local Codex consumers in this project, including changes to Co's instructions. Keep reusable workflow rules separate from project policy and local activation settings. The deferred PGMCP issue remains with Co. Technical QA independently checks the exact revision. The standing constitutional reviewer judges human consequences separately, including whether the owner can recognize and challenge an incorrect assignment.

### Independent constitutional QA in a fresh chat

**Existing agreement.** MyBrain already has four independent role contexts under a single sequential schedule. The owner appoints the constitutional reviewer alongside Co, Imp and technical QA. Review occurs at the start or relevant resumption, on material changes to human consequences and before acceptance. The reviewer can ask the owner for a direct example and reports the original finding directly to the owner, Co and the contributor. Misleading certainty must be corrected promptly with everyone who received it.

**Owner request.** Provide a dedicated MyBrain constitutional QA skill so a fresh chat can take up the role on its own. The current project has three PGMCP role skills and three matching agent profiles. The constitutional assignment exists in the project agreement, but has no corresponding entrypoint yet.

**Owner-confirmed structure.** Give the reviewer a separate MyBrain skill and matching agent profile. The skill should point to the authoritative constitution and review agreement. The profile should make that same role selectable without duplicating its instructions. A fresh chat must establish the assignment, review subject and applicable version. Skill selection alone confers no appointment or technical verdict authority.

Routing every constitutional review through technical QA would add a handover and could delay an early challenge until a technical review exists. For example, the owner can ask what would remain of “Hello World” if the product disappeared before a design has been chosen. Technical QA may flag that concern too. The constitutional reviewer needs direct access to the question and a direct reply route regardless of who notices it. A technical launch relationship alone need not compromise independence, but making technical QA the sole dispatcher or editor of findings would conflict with that access.

The owner confirmed a fourth, standalone MyBrain agent role with its own skill, role protocol and profile. Co arranges its activation independently of technical QA. Deployment and verification in a fresh chat are still outstanding.

### Constitutional start review

The standing independent constitutional reviewer assessed baseline fe75231 under constitution 1.0, articles 1, 4 and 9. The owner must be free to brainstorm. An expressed thought, silence or recorded suggestion is not consent or an execution assignment. A temporary Co pause preserves the owner's power to choose. The record must keep proposals, open questions and explicit decisions recognisable as distinct categories.

The human consequence is that the owner can explore ideas safely, see where a proposed change affects their earlier choices, and challenge the advice without losing control. For example, an informal suggestion to store the text “Hello World” in a database can trigger consultation about the consequence for independent continued use; it authorizes neither a storage change nor a claim that the original text would survive. This example was discussed hypothetically. No product behaviour was exercised. The relevance of this example is the ability to decline the suggestion while the original choice and uncertainty remain visible.

The start finding covers the baseline. The next constitutional review concerns the revised arrangement under constitution 1.0, especially articles 1, 4, 7 and 9. Consider whether the owner can notice an incorrect assignment, refuse a recommendation and continue without reconstructing the conversation. A visible first prompt alone cannot guarantee time to intervene. The effect of blocking startup during an outage on the owner's ability to resume is unobserved.

## Questions

No further owner choice was identified for the present Research scope. The remaining uncertainties concern actual behaviour after deployment and the two independent judgements on this revision. A material conflict returns to the owner before the disputed choice is used.

The proposed Decision register remains deferred. Address further coordination gaps when a concrete case arises.

## Approved Strategy

The owner selected the following boundaries. Imp implements them in MyBrain, including edits to Co's instructions. Co coordinates the separate assessments of those edits. This section records direction for later work. Both independent reviews of this Research revision are pending.

| Boundary and consumer | Strategy and trade-off |
| --- | --- |
| [Project agreements](<../../../README.md#agent-collaboration>) and [agent entrypoint](<../../../AGENTS.md>) | Keep one active issue and sequential release, including reviews. Apply the mechanical Co boundary across issue types. Preserve direct owner–Imp work and existing handovers. A question arising from Co can require parking an issue and starting a separate investigation. |
| [Portable protocols and deployed consumers](<../../../setup/pgmcp/README.md>) | Preserve reusable behaviour and apply MyBrain authority in this project. Reconcile conflicting epic responsibilities and role metadata before activation. Preserve the existing seven workflow identities and native conditions. If a necessary change requires modifying the installed PGMCP engine or weakening a gate, stop and refer the scope change to Co and the owner. |
| [Workflow contracts](<../../../setup/pgmcp/contracts.yaml>) and issue lifecycle | Add the research type, branch and Research → Ready contract using project configuration. Keep existing issue histories and branch parents. Require document evidence and independent review despite the shorter sequence. The cost is maintaining local overrides pending possible upstream adoption. |
| Codex project startup and role prompts | Replace optional startup with required live PGMCP readiness. Blocking during an outage is an accepted cost. Require the opening skill and applicable sub-role, with independent context checks. Prefer fresh Imp contexts at meaningful boundaries. Reuse a suitable existing context for small corrections. |
| [Independent review](<../../../README.md#independent-constitutional-review>) | Keep technical QA independent and give the standing constitutional reviewer a dedicated MyBrain skill, protocol and profile. Preserve direct access to the owner. Co schedules both in sequence. Each judgement retains its own meaning and evidence. |

## Expected Results

| Later verification | Evidence needed |
| --- | --- |
| Role activation | Inspect the first prompt and actual role instructions for each assigned role in a fresh chat. Compare with a plain project chat. Confirm that a wrong expected sub-role stops work and that QA retains its independent assignment when the phase describes a producer. |
| Connection and recovery | Verify a live connection at startup, the first operational context check and safe handling of unavailable or lost connectivity. Check that the correct assignment can resume after recovery without changes made through a fallback. |
| Continuity and owner control | Have the recipient explain a superseded choice and its grounds. Distinguish an idea from an authorized action. Check that both reviewers can report their own findings directly and the owner can challenge or decline a proposal. |
| Workflow and integration | Verify that existing workflows remain usable. Check the standalone research path, independent review and the intended parent for both integration routes. Verify that unrelated parent work and branch-local state stay where intended. |
| Deployment quality | Follow the [quality policy](<../../../README.md#quality-policy>). Check local Markdown links and fragments, changed YAML mappings and actual consumer admission after reload. Verify each affected role connection. Keep private routing and machine settings local. |

These are acceptance checks for later work. The observed handover and initial constitutional finding are the evidence available for the earlier arrangement.

## Risks

### A brainstorm or an agent's summary could be mistaken for a binding Decision.

Preserve the explicit confirmation boundary and distinguish proposals, evidence and open questions; arrange independent constitutional review before Decision acceptance.

**Consequence:** The owner could lose the ability to reconsider a suggestion before action.

### Generic parallel/epic capabilities or a stale chat profile could be interpreted as current project authority.

Check the intended role against the reviewed sources and actual loaded instructions. Preserve sequential scheduling, explicit assignment and the independent review boundaries.

**Consequence:** Unwanted work, role overlap or reduced owner control.

### A centralized decision record could duplicate authoritative procedural instructions or turn incomplete historical work into a new agenda.

Register only Decisions meeting the owner's durable-value criterion, with future work authorized independently.

### A correct-looking prompt can conceal a wrong assignment or unavailable connection.

Check the live context before work. If it differs, stop before changes and report the discrepancy. A stalled start delays the owner. Continuing on an assumed branch could change the wrong issue.

## Related Documents

- [Constitution](<../../constitution.md>)
- [Current project working agreement](<../../../README.md#agent-collaboration>)
- [Independent constitutional review](<../../../README.md#independent-constitutional-review>)
- [Workspace instructions](<../../../AGENTS.md>)
- [PGMCP Co role (portable source)](<../../../setup/pgmcp/agents/roles/co.md>)
- [PGMCP issue creation procedure](<../../../setup/pgmcp/agents/workflows/create-issue.md>)
- [PGMCP collaboration policy](<../../../setup/pgmcp/agents/collaboration.md>)
- [Portable source and deployment map](<../../../setup/pgmcp/README.md>)
- [Portable role configuration](<../../../setup/pgmcp/codex-roles.yaml>)
- [Co role skill](<../../../.agents/skills/pgmcp-co/SKILL.md>)
- [Imp role skill](<../../../.agents/skills/pgmcp-imp/SKILL.md>)
- [Imp role protocol](<../../../setup/pgmcp/agents/roles/imp.md>)
- [Workspace phase instructions](<../../../setup/pgmcp/contracts.yaml>)
- [Original coordination baseline](<../issue1/research-notes.md#baseline-model-decisive-evidence>)
- [OpenAI guidance on selecting skills](<https://learn.chatgpt.com/docs/build-skills>)
- [OpenAI guidance on custom subagents](<https://learn.chatgpt.com/docs/agent-configuration/subagents>)
- [Issue #51](<https://github.com/MikeyVK/MyBrain/issues/51>)
- [Technical QA protocol](<../../../setup/pgmcp/agents/roles/qa.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 0.1 | 2026-12-19 | Codex (@imp researcher) | Record the owner-confirmed Co discussion, current instruction sources, constitutional start review and open questions for issue #51. |
| 0.2 | 2026-12-19 | Codex (@imp researcher) | Retain the earlier discussion and record the owner's mechanical-only Co boundary, stable Imp sub-role responsibility including epic Research, and single-conversation constraint. |
| 0.3 | 2026-12-19 | Codex (@imp researcher) | Record the owner's agreement that the active Imp can activate the standing independent constitutional reviewer directly, and keep the remaining coordination and review oversight questions open. |
| 0.4 | 2026-12-19 | Codex (@imp researcher) | Record the owner's agreement that Imp handles required reviews and ordinary PGMCP phase transitions, with Co coordinating at issue level. |
| 0.5 | 2026-12-19 | Codex (@imp researcher) | Consolidate the Co discussion, retain the established issue creation procedure and separate the requested constitutional skill from the proposed agent structure. |
| 0.6 | 2026-12-19 | Codex (@imp researcher) | Record renewed Co orchestration, separate constitutional QA, fresh phase contexts and the small research issue boundary for Co. Compare the current Codex and PGMCP interfaces and propose a verifiable handover. |
| 0.7 | 2026-12-19 | Codex (@imp researcher) | Record the fresh Imp trial, startup deviation, owner-led continuity, mandatory sub-role instruction and required live PGMCP connection. Separate outstanding research from verification. |
| 0.8 | 2026-12-19 | Codex (@imp researcher) | Include standalone research issues in MyBrain #51, identify integration checks and assign Co the deferred PGMCP issue. |
| 0.9 | 2026-12-19 | Codex (@imp researcher) | Retain existing handovers and component boundaries, assign implementation to Imp in MyBrain and require explicit role activation at the start of every role chat. |
| 1.0 | 2026-12-19 | Codex (@imp researcher) | Consolidate the owner's decisions, compatibility choices, human consequences and verification limits for separate independent reviews of Research. |
