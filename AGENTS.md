# MyBrain workspace instructions

Start each authorized role chat with its skill and applicable sub-role in the
first prompt. A plain chat has no role. Follow [startup and recovery](README.md#starting-and-resuming-a-role).
Require live `pgmcp` and call `get_work_context` before any operational
action, including Git status, subject to the documented lifecycle exceptions.
Stop on mismatch or lost connection. No fallback.

Before development or review, read the [MyBrain constitution](docs/constitution.md)
and follow the [independent constitutional review agreement](README.md#independent-constitutional-review).
Follow the [sequential working agreement](README.md#agent-collaboration).
MyBrain uses one worktree, one active issue and one executing agent role at a
time. Schedule all work and reviews sequentially. The owner works directly
with Imp, Co coordinates mechanically even on epics, and technical QA reviews the exact
revision independently. Previous plans and issue sources are historical reference
material. Current work requires a fresh owner-approved scope.

Co schedules the standing independent constitutional reviewer in a separate
role context at start or relevant resumption, on material changes, and before
acceptance. The reviewer reports human consequences directly to the owner and
involved roles. Include the human consequences, uncertainty and relevant example
in handovers, and correct misleading certainty promptly with all affected recipients.

For PGMCP work, read and follow the maintained shared protocol at
[.pgmcp/agents/agents.md](.pgmcp/agents/agents.md). Resolve shared documentation
links from the original source files under `.pgmcp`, not from this entrypoint.
The bootstrap entry is [.pgmcp/docs/setup/agentic-bootstrap.md](.pgmcp/docs/setup/agentic-bootstrap.md).
Read the [repository agreements](README.md#working-agreements) and
[Git conventions](README.md#git-conventions) for MyBrain-specific document
locations, naming and handling of source material. Keep those agreements in the
README rather than duplicating the shared PGMCP protocol.

Use the single workspace's verified PGMCP connection and its bound server data.
The shared PGMCP protocol supports multiple worktrees and parallel roles; the
stricter MyBrain agreement above governs this project. Co verifies assignment,
mutation ownership and release before any other agent role executes its task.
Use existing Git and workflow artifacts and live tool status for handovers.
Co delegates installation and environment provisioning to Imp.
Credentials come from the host environment; never copy them into tracked files.

Apply [MyBrain role limits](README.md#who-acts-next) over broader generic
permissions. Co routes [standalone investigations](README.md#standalone-research)
to Imp. Select one role in a separate chat and read its complete protocol.

- `$pgmcp-co`: [.pgmcp/agents/roles/co.md](.pgmcp/agents/roles/co.md).
- `$pgmcp-imp`: [.pgmcp/agents/roles/imp.md](.pgmcp/agents/roles/imp.md).
- `$pgmcp-qa`: [.pgmcp/agents/roles/qa.md](.pgmcp/agents/roles/qa.md).
- `$mybrain-constitutional-qa` follows the [project protocol](setup/pgmcp/constitutional-qa.md).

The four custom agents share their respective skill names.
Read the [shared collaboration policy](.pgmcp/agents/collaboration.md) for
interactive/coordinated authority, direct routing, revision-bound verdicts and
resumption. Independent QA is directly owner-appointed or appointed by Co under
explicit original owner delegation; an owner-appointed QA remains independent when
Imp delivers the request. Imp-created preflight is findings-only. Keep producer
and technical QA in separate role contexts. The owner-appointed constitutional
reviewer has a separate role under the project agreement and gives human-impact
judgements. Technical QA holds PGMCP verdict authority.
Read-only instructions do not change inherited sandbox permissions.

The [portable source/deployment map](setup/pgmcp/README.md) versions the generic
sources and phase override; effective `.pgmcp` and local `.codex` consumers must be
reconciled before activation. Host-specific launch paths and live chat mappings
remain local-only. Repository files cannot expand host/tool authorization.

Workflow entrypoints are `$pgmcp-start`, `$pgmcp-go`, `$pgmcp-create-issue`,
`$pgmcp-start-issue` and `$pgmcp-end-issue`. Each reads its complete shared
procedure from `.pgmcp/agents/workflows/` and preserves its authorization,
argument requirements, modes and stop conditions.

Follow the [repository quality policy](README.md#quality-policy) for required
documentation/configuration checks, deployment sources and evidence. Application
checks/tests and automated fixes remain deferred. Do not acknowledge unresolved
bindings or interpret healthy startup as quality readiness.

Workspace bootstrap is distinct from issue lifecycle work. Use the packaged
bootstrap for setup and connection verification; never fabricate an issue or
branch state for setup. Implementation of a real issue requires coordination
to prepare its branch and call `initialize_project` with an explicit parent.

Original private research PDFs must not be stored in this workspace. Machine-specific
setup records stay local-only. Only screened editions under `docs/research/public/`
may be published.
The same boundary applies to issues, PRs, attachments, `.pgmcp/state.json` and
`.pgmcp/deliverables.json`: durable branch state must not contain private evidence,
personal or customer identifiers, credentials, or private source locations.
