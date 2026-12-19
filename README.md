# MyBrain

MyBrain is a project for a sovereign digital brain. Its long-term aim is to connect
original sources, knowledge, current obligations and authorized execution across
personal and business contexts.

The [MyBrain constitution](docs/constitution.md) governs further development.
Start with a small useful experience and a concrete human outcome, chosen with
the owner. Work proceeds one issue at a time under the
[sequential working agreement](#agent-collaboration).

The previous development period is closed. Its owner-hosted storage, registration
and synchronization [v1 design](docs/development/issue17/design.md) and
[delivery plan](docs/development/issue17/planning.md) are historical records.
Consult retained research, plans, code and evidence when a current issue needs
them. Their original status describes that period. Future work requires a fresh
owner-approved scope.

## Start here

The issue and research links below retain earlier findings for consultation.
The constitution and current repository agreements guide new work.

| Read | Purpose |
| --- | --- |
| [Development issue index](docs/development/README.md) | Historical issue documents and their original status. |
| [MyBrain constitution](docs/constitution.md) | What people must be free to keep, understand, change and take with them. Start here before development. |
| [Independent constitutional review](#independent-constitutional-review) | Standing independent human-impact role and review moments. |
| [Foundational principles](docs/architecture/decisions/0001-digital-brain-foundational-principles.md) | Owner-accepted conceptual principles and open design details. |
| [Discussion map](docs/architecture/digital-brain-discussion-map.md) | Functions and shared aspects for conceptual brainstorming, with discussion coverage. |
| [Open-source platform candidates](docs/development/issue6/open-source-platform-candidates.md) | Evidence-based platform comparison and proposed synthetic validation. |
| [Open-source knowledge-core candidates](docs/development/issue6/open-source-knowledge-core-candidates.md) | Application-focused comparison of claim registration, context, history and reusable knowledge components. |
| [OpenCloud–Wikibase gap assessment](docs/development/issue6/opencloud-wikibase-gap-analysis.md) | Reuse boundaries and proposed falsification tests. |
| [OpenCloud–Wikibase trial design](docs/development/issue6/opencloud-wikibase-trial-design.md) | Proposed synthetic architecture and trial oracles. |
| [Issue 9 synchronization research](docs/development/issue9/research.md#evidence-guide) | Owner policy, measured Windows behavior, open-source alternatives, safety questions and outstanding tests. |
| [Portable deployment](setup/deployment/README.md) | Screened Windows x64 package build, target setup and verification. |
| [Public research baseline](docs/research/public/research-baseline.pdf) | Privacy-screened concepts, open questions and synthetic evaluation cases. |
| [Registration and replaceable capabilities](docs/research/public/registration-and-replaceable-capabilities.md) | Owner discussion on minimal registration, connector metadata, self-knowledge and continuity across software generations. |
| [Related systems and prior art](docs/research/public/related-systems-and-prior-art.md) | Evidence for existing approaches, limits of novelty claims and candidate tests for preserving personal knowledge through change. |
| [Processing coordination research](docs/research/public/processing-orchestration-responsibilities.md) | Reusable capabilities and MyBrain responsibilities, with a sourced Dagster example and technology selection deferred. |
| [OpenCloud sovereignty research](docs/research/public/opencloud-sovereignty-and-dependency-audit.md) | Source and dependency boundaries, independent routes and evidence needed before acceptance. |
| [Repository structure](#repository-structure) | Locations for maintained documents and development tooling. |
| [Working agreements](#working-agreements) | Naming, source handling and publication boundaries. |
| [Git conventions](#git-conventions) | Issues, branches, commits and reviews. |
| [Agent instructions](AGENTS.md) | Shared PGMCP protocol, roles and workflow entrypoints. |
| [Agent collaboration](#agent-collaboration) | One active issue and sequential owner, Imp, Co and independent review interaction. |
| [Quality policy](#quality-policy) | Required documentation/configuration evidence and explicit deferrals. |
| [Workspace setup](#workspace-setup) | The development harness and local environment. |

## Research baseline

The [public research edition](docs/research/public/research-baseline.pdf) is a
conceptual synthesis with synthetic evaluation cases. It omits names, operational
identifiers, account-specific observations, private links, exact administrative
counts and personal infrastructure details. It is not a complete copy of the
private inputs, an approved architecture or evidence of tested product behavior.

Original source PDFs must not be stored in this workspace or distributed through
Git. Private source material must not be copied into a public issue, pull request,
workflow-state file or attachment. Publication permission applies to the
screened edition only. Review each future edition independently.

## Repository structure

| Location | Contents and ownership |
| --- | --- |
| `README.md` | Project entrypoint, documentation index and repository agreements. |
| `AGENTS.md` | Entry to the workspace's maintained shared agent instructions. |
| `docs/research/public/` | Deliberately prepared and screened research editions. |
| Other paths under `docs/research/` | Ignored as a precaution; original private PDFs are excluded from the workspace. |
| `docs/development/issue<number>/` | Public-safe phase deliverables for real issues. |
| `docs/architecture/decisions/` | Architectural decision records when decisions are made. |
| `.agents/skills/` | Versioned references to shared PGMCP roles and procedures. |
| `setup/` | Portable quality and PGMCP collaboration sources; machine-specific records are ignored. |
| `requirements-pgmcp.lock.txt` | Development-harness dependencies, not application dependencies. |
| `.pgmcp/`, `.codex/`, `.runtime/`, `.venv/` | Local server data, machine configuration, Python runtime and environment. |

Create future directories with their first real artifact. Documentation locations
above are conventions, not claims that each future artifact already exists.
Introduce source, test and deployment directories after the relevant decisions;
the development harness does not choose an application stack.

## Working agreements

### Names and links

- Use lowercase directories and lowercase `kebab-case` names for new authored documents.
- Retain conventional filenames such as `README.md`, `AGENTS.md` and `SKILL.md`.
- Keep original private source PDFs outside this workspace; publish only screened derivatives.
- Use repository-relative Markdown links for published repository documents.
- Write maintained code, documentation and commit messages in English. Conversation
  follows the owner's language; private original sources retain their own language.
- Use UTF-8, LF line endings, one final newline and no trailing whitespace in authored text.

### Research, status and decisions

- Separate observations, source claims, interpretations, proposals and accepted decisions.
  Report what the person actually experienced, the precise evidence and what remains uncertain.
- Correct misleading certainty promptly and directly with everyone who received it,
  including the owner when affected. Preserve the earlier claim, correction and grounds
  in relevant issue evidence within the chosen privacy boundary.
- Record document status and revision history with truthful authorship and dates.
- Keep cross-project public research in `docs/research/public/` and public-safe formal
  phase deliverables in the relevant real issue directory.
- Record accepted architectural decisions as ADRs under `docs/architecture/decisions/`,
  with alternatives and consequences. Do not publish private supporting evidence.
- Keep project-specific agreements here. [AGENTS.md](AGENTS.md) references the maintained
  shared PGMCP protocol rather than duplicating it.

### What belongs in Git

| Include | Exclude from Git |
| --- | --- |
| Maintained project documentation and accepted public-safe decisions. | Original research PDFs (also excluded from the workspace) and private source mappings. |
| Screened research editions under `docs/research/public/`. | Other content under `docs/research/`, including `private/`. |
| Portable `.agents/skills/` entrypoints and reviewed configuration examples. | Machine-specific `.codex/` registration and role deployment. |
| `.gitignore`, `.gitattributes`, `.python-version` and dependency lockfiles. | `.venv/`, `.runtime/`, downloaded packages and installation reports. |
| Future application source, meaningful tests and deployment scripts. | Credentials, real `.env` values, raw mailboxes, customer records, live databases, logs and backups. |

The research directory uses an explicit publication allowlist: only `public/` is
eligible for tracking. This is a storage boundary, not a claim that everything
placed there has been reviewed. Examine content, metadata, links and identifiers
before staging. New public examples must be synthetic and clearly identified.

`.gitattributes` normalizes authored text to LF and treats PDFs as binary evidence.
`.gitignore` neither removes already tracked content nor erases earlier commits.
Before any visibility change, review every published ref and its complete history,
including binary documents, attachments and commit metadata.

`.pgmcp/state.json` and `.pgmcp/deliverables.json` remain versioned branch-local
artifacts. Their contents must be public-safe too: retain public plans and lifecycle
facts, not private evidence, customer details or private source locations. PGMCP
neutralizes both files before PR submission. Bootstrap has no issue state.

Keep actual local configuration outside Git. Share reviewed portable templates
without credentials when needed. Use `.env.example` only for placeholders.
Local private-history backups must never be pushed, attached or mirrored.

## Git conventions

- `main` is the integration base. Do real issue work on registered issue branches.
- Coordination selects a real issue, creates and checks out its branch, and calls
  `initialize_project` with the explicit parent. Use the returned branch identity.
- Use configured branch types: `feature`, `bug`, `refactor`, `docs`, `hotfix`, `chore`,
  `epic` and `research`, according to actual issue scope.
- Use concise English commit messages with a configured type and clear outcome.
  PGMCP owns workflow-specific formatting for governed issue work.
- Keep commits focused and review their full content before publication.
- Keep one active issue in the single workspace. Use sequential, separate role
  contexts as defined in [AGENTS.md](AGENTS.md) and the [working model](#agent-collaboration).
- Do not force-push or merge as a setup shortcut. A privacy-driven history replacement
  requires explicit owner approval and a guarded remote update. Preserve the screened
  replacement until verified; do not retain copies of source material the owner asked to remove.
- Remote branch protection must be verified after repository visibility or plan changes.
  These written agreements do not themselves configure GitHub protection.

## Independent constitutional review

The [MyBrain constitution](docs/constitution.md) governs development from the first proposal.
Its [research basis and recorded UX questions](docs/development/issue47/research.md)
distinguish commitments from hypotheses and observations. Consult that historical
research when decisions could change what a person can keep, understand, refuse or carry away.

### A standing human perspective

The constitutional reviewer (constitutional QA) is a standing, owner-appointed
independent fourth role alongside Co, Imp and technical QA. Co keeps the same
reviewer involved across handovers and schedules their work sequentially in the
single-issue workflow.

Arrange constitutional review at issue start (or resumption when relevant), at a
material change in intended or actual human consequences, and before acceptance
of the affected outcome. Include changes to the charter itself. Co supplies the
proposed human outcome before a solution is fixed, and brings changed intentions,
material trade-offs, counterexamples and observed results back for review. These
are constitutional review moments within the existing work and handovers. Co
obtains the missing judgement when coverage lapses.

Give this reader the applicable charter edition, relevant owner statements, a plain-language account of the proposed and observed experience, a failure case, affected people and an opaque reference to the exact version. State what remains unobserved. Keep private information out of public evidence. Never require source code, design knowledge, test output or a technical verdict to judge a human consequence. The reader may challenge the account and request a direct example or the owner's explanation. Co must not select evidence to hide disagreement.

**Example brief.** I wrote “Hello World”, recorded its origin, then corrected my description. The product disappeared before I could prepare. What can I still recognise, use, correct and continue with a tool I choose? What if only a reference survived? Record separately what the person actually experienced and what remains a promise.

The reviewer returns the version, relevant article, person and consequence,
evidence or missing observation, and any decision for the owner. Distinguish
alignment, unresolved uncertainty and conflict. The reviewer sends the original
finding directly to the owner, Co and the responsible contributor. When a claim
has created misleading certainty, promptly correct it with every recipient.
Preserve material findings and their resolution in the relevant issue evidence.
Refer an unresolved conflict to the owner before adopting the disputed choice.
Silence, an earlier judgement on different consequences or a successful build
cannot resolve it.

### Separate judgements

| Responsibility | Its own question |
| --- | --- |
| Constitutional review | What becomes possible or impossible for people, and can they still choose and leave? |
| Software quality | Does the delivered behaviour meet its specified requirements, including failure cases? |
| Safety and security | Are people and resources protected against harm, abuse and unauthorised actions? |
| Integrity | Can loss, corruption and unintended change be detected and accounted for, including after recovery? |
| Independent PGMCP phase review | Is the exact revision supported by the required evidence for this workflow boundary? |

Keep these assignments and findings separate. Constitutional QA holds a distinct
role context and provides human-impact judgements. Technical QA retains authority
for technical and PGMCP GO/NOGO at the existing review boundaries. The technical
responsibilities need their own accountable reviewers and evidence. Co
coordinates the work and preserves disagreements. No favourable result in one
area cancels a failure or an unknown in another.

The owner authorizes role routing. Repository instructions cannot start a
background process, grant chat permissions or keep a session alive. Keep
host-specific routing outside Git.

## Agent collaboration

MyBrain uses PGMCP's [shared collaboration policy](setup/pgmcp/agents/collaboration.md)
with a stricter project-specific working agreement. PGMCP supports several
admitted worktrees and coordinated parallel execution. MyBrain uses one worktree,
one active issue and one executing agent role at a time. Schedule role tasks
sequentially, including independent reviews, and finish or pause the current
assignment before starting another. This applies to delegated work and issue
handling as well.

| Role | Responsibility |
| --- | --- |
| Owner | Works directly with Imp on the active issue, decides the desired outcome, scope and consequential choices, and accepts or declines results. |
| Co | Checks the mandate, scope, dependencies, release and completeness. Coordinates the authorized Git and issue lifecycle and schedules both reviews. Pauses affected work and refers discrepancies to the owner and Imp. |
| Imp | Challenges assumptions with the owner, produces substantive work including on epics, provisions the local environment and reports evidence and limits directly to the owner and Co. |
| Technical QA | Independently verifies the exact revision and evidence and returns original findings and GO/NOGO directly to the owner and involved roles at required PGMCP boundaries. |
| Constitutional QA | Independently assesses the human consequences at the [constitutional review moments](#independent-constitutional-review) and reports directly to the owner and involved roles. |

Keep a separate context for each agent role. The owner appoints the independent
constitutional reviewer and appoints technical QA directly or delegates that appointment explicitly.
Producer preflight provides findings only. Co checks that the current role has
finished its active task and released any mutation authority before the next
role starts. Use the existing PGMCP entrypoints and evidence for the active issue.

Use the single workspace's verified PGMCP connection and its bound server data.
Co derives progress from Git and existing workflow/planning evidence, with live
agent/tool status for safe handover. The original independent QA verdict on the
exact revision suffices for the existing technical review boundary. The
constitutional findings and owner decisions belong in the relevant issue evidence.
Keep host-specific routing outside Git.

The [portable deployment map](setup/pgmcp/README.md) identifies reviewed generic
sources, the PGMCP 4.0.0 phase-instruction override and local Codex role consumers.
Version generic sources under setup/pgmcp and reconcile their deployment in the
workspace's .pgmcp. Keep actual host paths, chat IDs and credentials local.
Preserve these project-specific agreements across upgrades.

Owner-mandated autonomous local work remains subject to this sequential agreement.
Public deployment, spending, push/PR publication, merge and closure need explicit
scoped authority. Host permissions and tool-specific authorization remain in force.

### Starting and resuming a role

Every authorized launcher starts the first prompt with the exact skill and applicable
sub-role. Include the original authority, assignment, binding, issue, parent,
branch, revision, phase, cycle, evidence, limits, release and reply route.
A plain chat has no role. A title, profile, suggestion or silence grants no appointment
or consent. Prefer a fresh Imp for a substantial phase or large implementation cycle.
Reuse a suitable context for a small correction. Keep one substantive conversation
with the owner at a time.

1. In this established project require the live `pgmcp` connection. Read the selected
   instructions and call `get_work_context` first, before even Git status. Only the
   explicit start-issue and end-issue sequences retain their ordered exceptions,
   through the live binding. Initial provisioning is separate.
2. Check the actual role, assignment, workspace and server roots, branch, issue,
   parent, phase and cycle. Compare Imp's expected sub-role with `sub_role_hint`.
   Reviewers check the subject and keep their independent role. Verify revision,
   `git_status`, plan, original decisions and verdicts before acting.
3. On mismatch, missing evidence or connection loss, stop and notify Co and the
   owner. Use no fallback or forced transition. After recovery repeat the checks,
   identify the last confirmed action and establish the effect of any interrupted
   operation before retrying it. Explain what happened, what remains uncertain,
   what can still be stopped and which choices still hold. Resume only under
   a verified assignment.
   The acting role must stop even if the owner never sees the prompt.

If the owner declined a suggestion to store “Hello World”, that refusal still
stands after a handover or interruption. Recover the decision from its source.
If the record is unavailable, storage remains unauthorized. The owner need
not repeat the refusal. Safe stopping and recovery remain unverified. Collect
[evidence at the next real interruption](docs/development/issue51/validation.md#evidence-at-the-next-actual-interruption-during-work).

### Who acts next

These limits narrow every generic role, workflow and autonomous profile here.
Co has mechanical coordination duties even on epics. Co cannot choose strategy,
resolve substance, produce or repair deliverables, or approve its own instructions.
Imp handles epic Research, Planning, Design, Documentation and Ready as researcher,
planner, designer, documenter and implementer respectively. Co handles epic
coordination and authorized lifecycle steps. For example, Imp proposes child scopes.
After owner confirmation and Imp release, Co creates the issues and returns the
identities to Imp. Keep native checks, order and stop conditions.

Imp records results, owner choices, reasons, alternatives, consequences and limits
in the relevant issue artifacts. Flag changed human consequences immediately.
Commit the review snapshot, hand over the example, uncertainty, evidence and
original references, then confirm no tool is running and release. Co checks release,
passes references intact and schedules the independent reviews sequentially.
Return blocking findings to Imp and unresolved value choices to the owner.
Only the authorized branch holder may transition after the required judgements
on the exact revision. Record the resulting start state separately in the handover.
The recipient explains settled and open choices and why earlier proposals changed.
Recover gaps from original sources before asking the owner to repeat them.

### Standalone research

Co can check a dependency's status. Investigating why it failed or choosing among
alternatives needs a separately authorized `research` issue for Imp as researcher,
including questions from epic coordination. Leave existing assigned Research in place.
Use the normal issue template and non-epic start sequence. A reviewed answer may
explain why evidence is insufficient. Acting on it needs separate authority.

1. Preserve the active issue's committed handover and verify release and a clean
   checkout before switching. Confirm the exact approved parent. Choose `main`
   for independent work or the parked issue or epic branch for dependent work.
   Check the [intended labels](docs/development/issue51/validation.md#live-label-route)
   on GitHub before issue creation and read back the issue with `get_issue`.
   Confirm `type:research` and the intended parent. For a numbered parent,
   [start-issue](setup/pgmcp/agents/workflows/start-issue.md#common-sequence)
   requires exactly one matching remote branch. Verify the base revision and
   actual branch returned at creation. Register that same parent at initialization.
   Stop on ambiguity or drift.
2. Require the active issue's own `docs/development/issueN/research.md`,
   checked links, sources, reasoning, alternatives, consequences, limits and
   strategy. The native glob can match another issue. Technical QA must check
   the exact path and content before Research → Ready. Preserve constitutional review.
3. In Ready, Imp as implementer follows the [research workflow contract](setup/pgmcp/contracts.yaml).
   With publication authority, compare the submitted PR base, head, full diff
   and both branch-local artifacts against the intended parent. Obtain independent
   review of the submitted revision before merge. Return only reviewed content
   to the registered parent. Never expose parked work through a shortcut to main.
   Verify reachability and unchanged parent workflow state before cleanup.
   Resume the parked issue only after checking branch, revision, phase, scope,
   relevant constitutional review and any verdict invalidated by the change.

Only the [offline exercise](docs/development/issue51/implementation.md#offline-reproduction)
has covered both destinations. Verify each [real integration](docs/development/issue51/validation.md#integration-reserved-for-real-research)
during the next authorized investigation using that route.

## Quality policy

The owner approved the documentation/configuration quality policy in issue #2 on
2026-10-21. [Quality setup](setup/quality/README.md) documents the reviewed native
bindings, pins, deployment and verification. Local .pgmcp/config overrides deploy
those sources; packaged defaults remain unchanged.

| Surface | Required evidence |
| --- | --- |
| Maintained Markdown | Native offline local-link and heading-fragment validation. External URLs are excluded. |
| Changed YAML configuration | Native mapping-root validation plus actual consumer admission after configuration reload. |
| Changed JSON Schema | Separate native Draft 2020-12 envelope and metaschema validation. |
| Application checks and tests | Deferred until the application stack, source/test roots and quality rules are approved. |
| Isolated e-Boekhouden research toolkit | Owner-approved Python syntax and strictly offline synthetic tests only under `tools/eboekhouden/`, with its own pinned environment and scoped native adapter. This does not choose the application stack or activate unrelated Python checks. |
| Automated fixes and native Commitlint | Deferred until a specific policy is approved; retain PGMCP commit conventions. |

Use explicit file-family targets during implementation. Normal scaffolding and
guarded editing use enforce; report is a diagnostic/setup exception and can persist
failed or unvalidated content. In Validation, run the repository_review profile on
the branch once after final implementation changes, plus the workflow-required
configured-scope test request. Application tests remain inactive. The isolated
e-Boekhouden toolkit uses explicit test targets; its configured empty selection is
unavailable, not passing test evidence. Required applicable checks must execute and pass before
acceptance. An unavailable or unexecuted required check remains a blocker.

Only branch scope applies the per-check target include/exclude policies; other scopes
must select appropriate file families explicitly. Exclusions cover server data,
machine settings, environments, dependencies, downloads, local records and generated
or disposable output. They do not prevent link resolution to referenced files.

Native checks, tests and fixes have separate evidence. An acknowledged binding,
successful tool envelope, empty selection, clean Git status or healthy MCP startup
does not establish quality readiness. Future policy changes require an explicit
owner decision, reviewed portable sources and fresh evidence for affected boundaries.

### Reviewing content independence

Apply [P40](docs/architecture/decisions/0001-digital-brain-foundational-principles.md#p40-content-independent-core-behavior) to work that changes how MyBrain represents, transports or applies content meaning or owner policy. Use the existing issue acceptance criteria, evidence and independent review for the affected phase.

| Role | Responsibility and evidence |
| --- | --- |
| Co | Name the affected public behavior and its boundary in the acceptance criteria. Specify a neutral synthetic input, two definition or contract versions, the expected outcomes and how an earlier result can be traced. If the work proposes a new technical operation, request its domain-independent justification. |
| Imp | For a design, walk the example through the proposed interfaces and identify the implementation evidence still due. For executable behavior, exercise the normal public entry point with the same implementation revision and pinned input under both versions. Record expected and observed outcomes, the versions used and how the earlier record remains independently retrievable. For storage or transport, show that both versions and their references survive the operation while the contract consumer applies the interpretation. |
| Independent QA | Inspect the affected design or code and schema, including defaults, allowed values and adapter boundaries. Independently check the design walkthrough or reproduce the behavior for the exact revision and verify its historical references. At an existing applicable review boundary, return NOGO if domain knowledge has leaked into the core or required evidence is missing. Import lists and keyword checks alone cannot establish behavior. |

A small example is a fixed record containing the number 5. A contract using “at least 4” matches it. A second version using “at least 6” does not. An earlier recorded match still identifies the first version. Choose an equivalent example appropriate to the actual public operation.

## Workspace setup

The repository is [MikeyVK/MyBrain](https://github.com/MikeyVK/MyBrain).
PGMCP **4.0.0** is the development harness. Its workspace environment uses CPython
**3.15.0**; these versions do not prescribe the application's runtime.

```powershell
& '.\.venv\Scripts\python.exe' -m pip check
& '.\.venv\Scripts\pgmcp.exe' --version
```

The initialized server root is `.pgmcp`. Codex reads workspace registration from
`.codex/config.toml`; `GITHUB_TOKEN` comes from the host environment. Machine paths,
installation narratives, verification logs and private recovery bundles stay local.

Use separate role contexts with `$pgmcp-co`, `$pgmcp-imp`, `$pgmcp-qa`
and `$mybrain-constitutional-qa` for the owner-appointed constitutional reviewer. Follow the
[sequential working agreement](#agent-collaboration) and read the complete shared
source protocols through [AGENTS.md](AGENTS.md) before governed issue work.
A fresh workspace must provision the pinned harness and deploy its shared instruction
sources; copied configuration filenames alone do not establish an active connection.

## Isolated research tooling

The [e-Boekhouden research toolkit](tools/eboekhouden/README.md) preserves screened
helpers and synthetic verification in an isolated environment. Its scoped quality
policy is separate from the deferred MyBrain application checks. A checkout grants
no authority to access an administration or replay previous operations.
