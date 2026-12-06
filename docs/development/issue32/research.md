<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# WIN-01 Windows root enrollment and scoped metadata research

**Status:** REVIEW REQUESTED
**Version:** 1.0
**Last Updated:** 2026-12-06

## Purpose

Investigate the Windows root enrollment and metadata observation boundary in WIN-01. For the initial outcome, an ordinary Windows user chooses a local test folder and sees the names and logical byte sizes of its in-scope files.

## Scope In

The issue-owned Windows resolver and observer, local SQLite state and observation outbox, truthful coverage, and the AgentBoot/1 composition seam. The first example focuses on explicit local enrollment and a metadata-only listing.

## Scope Out

File-content capture, hydration and release, NAS source registration, policy authoring, cloud/provider expansion, and raw path access through remote management. The remaining acceptance of WIN-01 stays open after the first example.

## Prerequisites

- WIN epic #20 is the workflow parent.
- REG-01 #24 and POL-01 #28 are the integration dependencies.

## Problem Statement

Browsing or watching a Windows filesystem can miss changes, disclose names beyond authority or fetch content during indexing. A user needs a reliable local view of the chosen folder.

## Goals

- Recover the approved v1 authority and privacy boundaries from the exact published source.
- Identify reusable native and contract capabilities and the open evidence gaps for the first ordinary-user outcome.

## Background

WIN-01 is the first Windows filesystem issue of epic #20. Issue #32 names REG-01 (#24) and POL-01 (#28) as prerequisites. The pinned #17 planning still governs the full issue. The selected-folder example exercises the initial user path within that scope.

The #32 branch starts from epic #20 at `008770a1fd69fad06a9f41e423dce836cf3afc26`. `git ls-tree -r --name-only HEAD -- src` reports no Windows product source. The named PGMCP worktree has the reviewed documentation profile from `setup/quality/`. Its native Markdown, YAML, JSON shape and metaschema checks were qualified at workspace setup. A Windows product target and applicable Go test binding remain to be admitted.

REG-01 `DecodeAgentBoot` defines the closed startup shape and rejects non-loopback management and malformed pairing. POL-01 already provides endpoint-side local policy, an application-facing composition boundary and a distinct outbox for shared policy operations. WIN-01 owns filesystem observations and its local persistence. Existing policy storage and approval contracts retain their own ownership.

## Findings

| Boundary | Observed evidence and alternatives |
| --- | --- |
| Positive scope | Observe the selected ordinary subtree recursively, including new ordinary descendants. A broad scan followed by filtering would encounter names beyond enrollment and is incompatible with the privacy boundary. An alias, unsupported provider or ambiguous identity remains held. |
| Native metadata | Microsoft documents directory-handle enumeration with names, logical sizes, attributes and file IDs. Pathname enumeration is also available, but a prior path check alone does not establish that the object scanned was the approved object. Directory metadata is evidence about the enumerated view. It is not proof of available file bytes or of stable identity across replacement. |
| Coverage and authority | A complete enumeration of the selected scope and a partial or stale scan have distinct meanings. Unplug, overflow, interrupted enumeration, replacement and provider uncertainty cannot imply deletion or grant broader access. Record only positive scoped evidence. Source registration and policy approval remain with their published authorities. |
| Host and verification | The public Windows APIs give a candidate metadata route. The real ordinary-user behavior, supported volume/provider checks, replacement handling and no-content evidence still require representative Windows probes. No Windows filesystem behavior has been exercised during this Research phase. |

## Questions

- Design must define which ordinary local volumes and providers are admitted, how to preserve root identity during enumeration, and how to represent incomplete scans without exposing rejected names. Cloud placeholder residency/hydration control, coherent file capture and NAS publication are owned by later boundaries.
- The first invocation, durable enrollment contract and the precise proof of metadata-only behavior remain Design work. Planning must name the actual product-adapter admission and qualification for Windows and the required checks for the local SQLite store.

## References

- [WIN-01 issue #32](<https://github.com/MikeyVK/MyBrain/issues/32>)
- [Approved v1 design](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md#configuration-and-startup>)
- [Approved endpoint boundary](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/endpoint-policy.md#endpoint-records-and-messages>)
- [Approved WIN-01 planning](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#win-01--enroll-windows-roots-and-observe-scoped-metadata>)
- [REG-01 Go startup contract](<https://github.com/MikeyVK/MyBrain/blob/f685d4f0614f20dd5116026549c9dd9e1c116a7e/src/contracts/go/startup.go>)
- [POL-01 endpoint policy component](<https://github.com/MikeyVK/MyBrain/blob/d9e4ecb5194ff71996824711eccbe7f4fe761c06/src/policy/app/endpoint/endpoint.go>)
- [Win32 handle information](<https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getfileinformationbyhandleex>)
- [Windows directory information](<https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_both_dir_info>)

## Approved Strategy

The following decisions are inherited from the owner-approved v1 design and planning. WIN-01 reuses their public meaning and introduces no compatibility or migration policy of its own.

| Boundary | Approved v1 strategy and rationale |
| --- | --- |
| Enrollment and persisted state | Fresh v1 state with deliberate positive root enrollment, as approved in #17's Transition and Cleanup. Leave previous service history separate. No import, bridge, dual writer or automatic discovery of pre-existing roots. Import or a parallel legacy engine would introduce unreviewed identity mapping and conflicting writers, with no v1 consumer that requires them. |
| Observation and compatibility | Preserve the published observation-versus-registration distinction and current REG-01/POL-01 contracts. Degraded or stale observations remain scoped facts and cause a hold when safety is unresolved. A wider scan would weaken privacy and cannot be an implicit fallback. Ignoring coverage gaps would simplify the UI at the cost of falsely implying completeness or deletion. |
| Startup and local policy | Use the public AgentBoot/1 meaning and protected local onboarding/offline rules. Keep credential resolution and durable owner policy under their existing owners. No startup or test default grants ambient file access or substitutes a fresh store after invalid configuration. Per-component configuration reads would spread secrets and make it unclear which defaults or grants each consumer actually sees. |

## Expected Results

- With synthetic input, a normal Windows user can deliberately enroll one supported ordinary folder and list exact in-scope relative filenames and logical byte sizes. The route reads metadata only and neither enumerates nor reports names from outside the root.
- The full issue still requires the 12-in-scope and 40,000-outside case, metadata observation of a 4 GB file, known coverage after successful scans, held or partial coverage after interrupted or ambiguous observations, and restart reconciliation without a fabricated deletion.
- Invalid AgentBoot/1 fails before any privileged listener or transfer. A valid paired agent retains its protected offline policy route when the NAS is unreachable. The observer uses injected immutable state after composition.

## Evidence

### The current branch is a fresh Windows implementation boundary.

The named context is issue 32 in Research with parent epic/20-windows-filesystem-integration. At Research entry, the branch tip equaled its parent and the checkout had no product tree.

- [WIN-01 issue #32](<https://github.com/MikeyVK/MyBrain/issues/32>)
- [Approved WIN-01 planning](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#win-01--enroll-windows-roots-and-observe-scoped-metadata>)

**Invocation:** PGMCP get_work_context and git ls-tree -r --name-only HEAD -- src.

**Observed Result:** Research returned for #32. No paths returned under src.

### Windows documents directory-handle metadata.

The Windows API exposes directory-handle information with file attributes, names, IDs and logical length. Provider-specific behavior and the no-content claim still need a Windows acceptance probe.

- [Win32 handle information](<https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getfileinformationbyhandleex>)
- [Windows directory information](<https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_both_dir_info>)

### The required REG and POL contracts already exist.

REG-01 exports the Go AgentBoot/1 decoder. POL-01 owns its endpoint-policy store and policy outbox. The two exact published revisions are inputs. Research made no product integration changes.

- [REG-01 Go startup contract](<https://github.com/MikeyVK/MyBrain/blob/f685d4f0614f20dd5116026549c9dd9e1c116a7e/src/contracts/go/startup.go>)
- [POL-01 endpoint policy component](<https://github.com/MikeyVK/MyBrain/blob/d9e4ecb5194ff71996824711eccbe7f4fe761c06/src/policy/app/endpoint/endpoint.go>)

### Documentation and product evidence have distinct scopes.

The local setup ran the four existing documentation and configuration checks. That profile leaves application tests and automatic fixes deferred.

- [Approved local quality profile](<../../../setup/quality/README.md>)

**Invocation:** The named setup ran run_checks on a worktree-only Markdown fixture and the existing YAML and JSON schema inputs.

**Observed Result:** Four native checks passed on their explicit targets. No product test was executed.

## Consumers

### Ordinary Windows user and local management

Select and inspect a supported folder through the local authority boundary.

**Impact:** Displays admitted relative names and logical byte sizes with coverage when relevant.

### REG-01 and NAS registrar

Own public vocabulary and distinct source or membership confirmation.

**Impact:** An observation does not grant registration or imply deletion.

### POL-01 and downstream WIN-02/WIN-03

Consume typed evidence and effective policy while preserving access and storage boundaries.

**Impact:** Availability, synchronization and Explorer placement use their own qualified flows.

## Related Documents

- [Approved local quality profile](<../../../setup/quality/README.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-06 | @imp researcher | Record the approved v1 boundaries and evidence needed for WIN-01. |
