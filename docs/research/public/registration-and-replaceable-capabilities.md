<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# MyBrain from first registration to a replaceable framework

**Status:** Exploratory research, owner dialogue open

**Version:** 0.1

**Last Updated:** 2026-12-19

## Purpose

Preserve the reasoning behind an owner discussion about recognising information across sources, devices and generations of software. Use the questions to resume the discussion.

## Scope In

Owner intentions, earlier research, working hypotheses and synthetic examples. This is the screened English edition of the Dutch discussion note, version 0.1.

## Scope Out

Architecture approval, a fixed metadata schema, changes to synchronisation policy, product implementation and authority to run or replace software.

## Problem Statement

A person can know a book exists without having read it, owning it or knowing where it is. What would let MyBrain remember that little and learn more later? A question about which files deserve synchronisation became a question about how memory survives changes in knowledge and in the tools that maintain it.

## Goals

- Distinguish knowing about something from having its content, understanding it and having permission to act.
- Preserve what a connector supplied, including information whose value becomes clear later.
- Investigate whether even the mechanisms that maintain this memory can change without losing its meaning.

## Background

The owner wants a minimal registration (the “nucleus”) for every deliberately connected item, including information outside file synchronisation. Policy determines what deserves further attention, when and under what conditions. The owner wants controlled, versioned ways to learn. Independent development of new methods was initially set aside and subsequently reopened for investigation. The examples below explore consequences. The working terms and proposed tests remain open.

Earlier [registration principles](../../architecture/decisions/0001-digital-brain-foundational-principles.md) distinguish source, observation, supplied claim and interpretation. [Synchronisation research](../../development/issue9/research.md) separates inventories, distribution and intake. An inventory may encounter items outside what the owner meant to connect. Where a deliberate connection ends remains a live question. No earlier decision is changed here.

## Findings

### 1. Knowing something exists

A mail connector offers a message about a book purchase. At first MyBrain can register the message. Recognising a book and a transaction requires someone to supply that knowledge or a permitted method to interpret the contents. Even then the order might have been cancelled. A receipt that hardly matters today could support a warranty claim in two years.

| Owner question | Evidence to distinguish |
| --- | --- |
| What exists? | What came to our attention, through which route and on whose account? |
| Can I use it here? | A reference, reachable content, a local copy and preservation of the intended version are different states. |
| What does it mean? | Source statements, deductions and uncertainty may disagree. |
| What can happen next? | Permission to fetch, copy, inspect or disclose has its own scope. |

### 2. Who decides what counts as one thing?

A file system and a ZIP archive can both expose folders and files. The owner wants to connect a folder once. Policy can then allow a suitable connector to act on an archive without requiring a new manual connection per ZIP.

1. The first receipt concerns a message and its supplied metadata.
2. The provider may already report an attachment. Recording that report requires no independent inspection of the attachment.
3. An authorised operation can expose the attachment as an archive and retain the path back to the message.
4. A ZIP reader may list entries without establishing that each entry can be opened or is locally available.
5. Extracting words, inferring a purchase and linking it to a statement require further grounds.

What makes recognising entries in a ZIP more basic than recognising words in a message? Each depends on knowledge of a format. Cost, reliability, authority and significance can differ. The working hypothesis is that the offering under the applicable contract sets the first boundary. Further decomposition needs a reason. There may be no useful universal smallest part.

A microphone can offer one recording. Later methods distinguish voices or a melody. A calendar may already provide attendees. A sensor may deliver a single reading or a daily series. Each result can become a source for another operation.

### 3. What to keep at first registration

The owner expects distinguishing metadata and preservation of all additional metadata supplied within the authorised scope, per registration. Basic use should remain possible while those additional fields are opaque. P04 and P20–P23 identify recognition questions and leave the exact fields open.

| Possible grouping | Synthetic example | Purpose |
| --- | --- | --- |
| MyBrain observation | Receipt time, connection and what was actually retained | Refer to this registration and reconstruct the observation. |
| Source identity evidence | Message number, issuer, mailbox scope, possible version | Assess whether a later offering refers to the same item. |
| Additional supplied information | Subject, folder labels, unknown vendor property | Preserve the original claim for later use or reinterpretation. |

Two mailboxes each supply message 42. Matching the number alone would merge unrelated messages. The first mailbox offers 42 again tomorrow, now marked read. This can be another observation with different metadata and unchanged source content. A registration ID identifies the record. Recognition across receipts also depends on the external identifier's meaning, validity and potential reuse. Equal bytes alone do not prove shared origin.

If evidence is insufficient, preserving an unresolved receipt risks duplicates. Waiting for better evidence risks losing the observation. Which outcome is recoverable and understandable to the owner?

### 4. Learning under owner control

Consider a recording transcribed a year after capture. A person corrects a name. A subsequent method separates speakers and revises the transcript. To assess one sentence we need the recording version, method and rules used, the earlier correction and grounds for deciding whether it still applies. A new method can improve one passage while degrading another.

One hypothesis is to retain the actual basis, execution, outcome and corrections together with the history of which result was in use. Reassessment produces a distinguishable result. Releasing a method raises a separate question about which earlier results to reconsider. Acquiring knowledge and increasing the range of methods available to acquire it can evolve independently.

### 5. From connector to replaceable capability

| Working term | Question |
| --- | --- |
| Plugin | What technical package supplies functionality? |
| Capability | What operation can be performed? |
| Connector | Which capability can expose a particular source? |
| Connection | Which specific source and scope have been made available? |
| Contract | What input, results, errors and limits can a caller rely on? |
| Policy | When, under what conditions and on whose behalf is use permitted? |
| Execution | Which version actually acted on which input with what outcome? |

One plugin might supply several capabilities and several plugins might offer the same capability. Connecting a mailbox need not involve choosing a package. A reader invoked on an attachment has no inherent claim to the mailbox's permissions.

The owner wants even the five initially “inborn” responsibilities to be replaceable. These are areas of inquiry. Each contains several independent reasons for change.

| Responsibility | Changes to consider separately |
| --- | --- |
| Register | Improve recognition or change how information is retained. |
| Retrieve | Move stored material or change a search method. |
| Connect | Propose links or revise a previously accepted relationship. |
| Enable | Add a provider or change how a task runs. |
| Govern | Revise owner policy or change how compliance is checked. |

Apply SOLID as questions. Does improving recognition require changing unrelated storage logic? Can a second ZIP reader be added independently of the mail connector? Does it preserve the promised results and failure behaviour? Can a list-only caller depend on a small read contract? Can the caller remain independent of a particular ZIP library?

### 6. Self-knowledge and the first working generation

Music, policy and software may share registration properties such as identity, origin, versions and relationships. Playing a recording, applying a rule and loading code each require specific mechanisms and permission. A plugin's declaration, its installed version on a device, the result of a successful trial and present authority to run it are four claims with different evidence and lifetimes.

An empty register cannot perform its first registration. Something concrete must already be able to receive, bound, check and record the first offering. Its own description can enter memory later. The [issue 6 candidate](../../development/issue6/storage-model.md#contracts-definitions-and-attachments) illustrates this for contracts. A built-in check understands the first contract envelope, terminating the chain of prior contracts. Storing a contract grants no authority to execute it. Generalisation to the framework remains open.

Suppose registrar 2 recognises more duplicates but sometimes merges namesakes. A possible trial compares both generations on the same bounded cases, including errors and human corrections. Check what remains retrievable, which identities survive, which differences have explanations and whether recovery still works after the successor writes new records. Even the mechanism that checks a transfer may eventually need replacing.

### 7. Three ways to go in circles

| Risk | Example | Possible break |
| --- | --- | --- |
| Endless dependency | Each contract requires an earlier contract. | Start with a working first generation whose description may follow. |
| Endless execution | Each registration triggers a new registration about itself. | Specify the conditions that start and end follow-up work. |
| Circular evidence | A summary confirms a conclusion drawn from the same message. | Trace origins and count independent evidence separately. |

A may refer to B while B refers to A. Those links alone need trigger no work. Deduplicating retries helps with a repeated request. It cannot stop a chain of distinct summaries of summaries. One possible bound is a request to process one recording with one method once. See [processing coordination](processing-orchestration-responsibilities.md).

### 8. Could MyBrain develop another way to learn?

The owner reopened this question. Consider repeated transcription errors in names. A method could detect this pattern in corrections, propose checking a permitted vocabulary or suggest a new recogniser. Each of the following acts raises a separate authority question.

- Identify a shortcoming and show the evidence.
- Suggest or compose existing capabilities.
- Develop an implementation and compare it on bounded examples.
- Check the assessment for regressions as well as improvements.
- Admit, use, observe and possibly withdraw a successor.

A method allowed to redefine its own success criteria may appear to improve without helping its owner. An independent prior assessment can expose this. A proposal cannot grant itself permission. The same tools used to improve other software might also work on MyBrain if the appropriate parts of its own configuration can be treated as sources.

### 9. This note as a first case

The conversation supplied claims, examples and hypotheses. An editor selected and related them to previous research. The Dutch note had Markdown and HTML representations of the same text. This English research edition is a further editorial derivative. Counting those documents as independent witnesses would manufacture corroboration.

Reading only “deferred” would miss the later reopening of autonomous development. Reading only “reopened” could conceal the original restraint. A question, a preference and an authorised change have different consequences. A revision of this note cannot retroactively change the conversation.

### 10. Provenance and reading order

This is a screened account of the owner's reasoning and the researcher's hypotheses in [issue 47 research](../../development/issue47/research.md), with earlier sources as guidance. Examples are synthetic. The source baseline for this edition is repository revision `162279ea59e29aa41695400e5ca4f7f6124e7df8`. Read the [public baseline](research-baseline.pdf), pages 1–2, alongside ADR 0001 P04–P05, P09–P11, P20–P23, P26, P34–P35 and P40. The earlier prototypes and proposals preserve their original status.

## Questions

- What must be known on receipt of a conversation and two renderings of its summary to reconstruct their relationship later?
- Where does an intentional connection end when one folder contains a ZIP with a thousand entries?
- How should an owner see a receipt that cannot reliably be recognised again?
- What must remain stable when a future recogniser contradicts a correction?
- At what point does responding to a recurring error require a new grant of authority?

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 0.1 | 2026-12-19 | Codex (@imp researcher) | Preserve the owner discussion, examples, changes of view and open questions in a screened English research edition. |
