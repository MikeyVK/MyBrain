<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# OPS-01 research — Windows build inputs and offline startup

**Status:** Research evidence for independent review  
**Version:** 1.0  
**Last Updated:** 2026-12-05

## Purpose

Determine what a small owner-controlled package can prove on the available Windows development PC and identify the remaining release and host evidence.

## Scope In

The Windows x64 build and test host, a small synthetic startup package, declared bootstrap defaults, license and dependency evidence, signing/update admission, and the boundaries inherited from REG-01.

## Scope Out

Production state, real secrets, integrated releases, NAS and Android host qualification, new machines and changes to machine-wide policy.

## Prerequisites

- Later acceptance requires two fresh matching builds, reviewed SBOM/notices, authentic installation, and negative cases for disallowed dependencies, mandatory remote accounts and unexpected outbound traffic. Invalid startup must leave privilege and durable state unchanged.

## Problem Statement

A hash alone cannot identify who approved a package. A successful launch on a connected build machine cannot show that installation and startup work without an external account or service.

## Goals

- Identify a reproducible build and signing boundary and an independently observable offline installation on the available Windows host.

## Background

REG-01 owns NasBoot/1, AgentBoot/1 and WebCapabilities/1, their defaults and public diagnostics. Composition roots own runtime privileges and secret lookup.

## Findings

### Reviewed inputs

The local Git object database contains the screened REG-01 snapshot `08656f171d893591ae5e8937928cbf8d3029fdd1`. Its two fixture catalogs, three startup schemas and complete tracked Go and TypeScript contract directories total 26 files. The SHA-256 of their UTF-8 manifest is `867baed7c82f752641cd3513b729a2b92f1aa305bb062574280b4f0ded8f42b3`. Each LF-terminated row consists of a lowercase SHA-256, two spaces and the Git path, sorted by path. The startup catalog has 44 cases and SHA-256 `cab61df2a48bf0d98dded8dd0ec5fbad2890f49d40eacb34cfa22da87cf02be2`. This branch consumed those blobs without importing REG-01 history or workflow state.

The Go module declares Go 1.27.4 and no external modules. The official source tarball has SHA-256 `73cfb8571aec0c01177687db87163d46aa20e9779672772891aa17654d9a6099` and the Windows amd64 ZIP has `178ab98950ac69ab25069307dc6ade79f3816e414cce95b4da166a115cde1e7e`. These pins identify the proposed inputs. No build was performed in Research. An SBOM must distinguish build tools, linked standard-library and bundled third-party components, delivered runtime files and OS prerequisites. A zero-entry module dependency list cannot replace notices review. The approved stack also includes TypeScript, PostgreSQL 18 and SQLite. A Go-only sample cannot qualify those final distributions.

### Observed local results

Draft 2020-12 validation with jsonschema 4.26.0 accepted `agent-unpaired` and rejected `agent-missing-device-ref` at `$.enrollment` under `oneOf`. The latter reports the structural branch. A separate call to the existing public `decodeAgentBoot` gave field-level evidence. Node 24.14.0 used its stock experimental type stripping on copies of `json-profile.mts`, `shape.mts` and `startup.mts`. The valid input returned an unpaired value. The invalid input returned `INVALID_ENVELOPE`, `REQUIRED_MEMBER` and `/enrollment/device_credential_ref` without the supplied input values. All temporary modules were removed. This observation covers direct Research consumption only.

Windows OpenSSH 9.5p1 signed the 26-file manifest with a disposable Ed25519 key and a separate allowed-signers file. Verification in namespace `mybrain-ops38` returned exit 0. Appending one byte produced a nonzero exit and an incorrect-signature diagnostic. The key, manifest and signature were removed. An initial environment containing only system root and temp paths failed during key generation. Supplying ordinary Windows system and profile locations worked. An independently trusted release public key, update admission and reproducibility remain future evidence.

Issue 7 supplies working inventory, extraction, conflict rejection and recovery patterns. Its full developer ZIP would bring unrelated tooling, history and activation requirements into the sample. Issue 2 supplies four native documentation and configuration checks. Research changes no adapter, template, existing product test or runtime.

### Limits of the available host

Windows Firewall is running and all three profiles are enabled. Windows has Packet Monitor and WFP inspection. Reading WFP diagnostic options requires elevation. Ordinary audit policy inspection returned privilege error 1314. No rule, packet capture, connection trial, audit change or service installation was performed.

Only the ordinary user's standalone reviewed fixture may run during the proposed observation. With data-only installation, scope one temporary outbound block to the installed executable, all profiles, protocols and destinations. If installation runs a second executable, present both paths for separate review. Before requesting approval, supply the final full path and SHA-256, unique rule name, maximum two-minute window and fixed target. No qualifying packaging executable or digest exists in this revision.

The proposed control is a TCP handshake without DNS or application data to `1.1.1.1:443`. Before the block, the reviewed image's control must connect and be visible on a filtered external-interface capture. Under the block require an independently attributed WFP denial, failed connection and no outgoing SYN for the control's own socket tuple. Observe normal startup and invalid startup separately. Test each approved, usable address family or state the limit. A path rule covers the measured executable. External helpers or shared services require separate attribution.

Use an idle Packet Monitor with no filters and an exclusive observation window. Counters-only mode collects no packet payload. Windows 10's installed filter-removal command clears all filters. Only remove them if the current list equals the trial's owned set. In a finally path stop only the owned capture, wait for the fixture to exit, remove only its named rule, read back its absence and repeat the connectivity control. Preserve unexpected state and report it to the owner. Missing WFP events, ambiguous observations or incomplete cleanup stop qualification. Do not enable global auditing or widen the block.

No ordinary rule is placed on Go, Node, PowerShell, Git, the browser or the Codex agent. The temporary rule should remain in place if an owned fixture process cannot be confirmed stopped. Record the remaining rule by name and let the owner resolve it without modifying unrelated state.

## Questions

- Can existing WFP events and the narrow packet count independently demonstrate the later approved fixture's denied connection without changing global audit policy?

## References

- [REG-01 ownership and acceptance](<https://github.com/MikeyVK/MyBrain/issues/24>)
- [Official Go release hashes](<https://go.dev/dl/>)
- [Windows Filtering Platform inspection](<https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netsh-wfp>)
- [Microsoft Packet Monitor](<https://learn.microsoft.com/en-us/windows-server/networking/technologies/pktmon/pktmon>)

## Approved Strategy

Under the continuing v1 mandate Co confirmed preservation of the REG-01 schema, defaults and field diagnostics with an additive offline Windows sample and no product migration. The available Windows PC is the sole representative host for this sample. Preserve current host access and defer the exact temporary egress action to separate owner approval. Require declared open-source build/runtime inputs and an independently trusted offline manifest. Reusing the whole development ZIP would expand the dependency and privacy surface. Qualifying another OS or an integrated product here would require evidence the present host and fixture cannot supply.

## Consumers

### REG-01 and application composition roots

Define schema versions, defaults and runtime semantics.

**Impact:** Keep all three original schemas and their dependent fixtures intact. Do not copy secret fields or invent a new default.

### OPS-03 and Android package owners

Qualify integrated artifacts on their representative targets.

**Impact:** Receive a reproducible procedure and the limited Windows evidence. The sample gives no NAS, Android, device signing or production release verdict.

## Related Documents

- [Owner-controlled build issue](<https://github.com/MikeyVK/MyBrain/issues/38>)
- [Reviewed v1 issue plan](<https://github.com/MikeyVK/MyBrain/blob/4e58c8570f00ba64c97050e9a16da09ecb080954/docs/development/issue17/planning.md#ops-01--admit-reproducible-owner-controlled-builds-and-runtime>)
- [Approved stack and runtime boundaries](<https://github.com/MikeyVK/MyBrain/blob/b2c32849686542aa46de7409fa6ffe9b19214e6b/docs/development/issue17/design.md#chosen-stack-and-alternatives>)
- [Workspace packaging evidence](<../../../setup/deployment/README.md>)
- [Native documentation and configuration checks](<../../../setup/quality/README.md>)

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 1.0 | 2026-12-05 | Implementation role | Record the inspected contract inputs, fixture consumption and limits of the Windows test host. |
