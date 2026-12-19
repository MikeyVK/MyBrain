<!-- pgmcp:v1 id=research pv=1.0.0 pf=MBj0BrCWRmEii6mk sf=WI5iXHBKVOU91bYE -->

# How much of MyBrain already exists?

**Status:** Comparative research, no technology selected

**Version:** 0.1

**Last Updated:** 2026-12-19

## Purpose

Test the originality of the [registration and capability discussion](registration-and-replaceable-capabilities.md) against documented systems. Identify what is known, where it breaks down and what would be worth testing.

## Scope In

Personal archives, nested sources, identity, provenance, executable policy, self-description, replacement and the development of new capabilities. All MyBrain test cases are synthetic.

## Scope Out

No package selection, licence or security assessment, implementation, patent search, assurance of novelty or permission for autonomous operation.

## Problem Statement

A lifetime of personal information may outlast its original sources, the rules that interpreted it and the software that registered it. Which existing systems already address that problem, and what would be convincing evidence that the owner's knowledge survives a change of generation?

## Goals

- Seek counterexamples to originality, including working systems beyond personal knowledge management.
- Distinguish a documented mechanism from the guarantees needed when several mechanisms are combined.
- Leave a short set of reproducible challenges for future investigation.

## Background

Desk research on 19 December 2026. Searches followed mechanisms rather than product labels, including personal information management, persistent identifier metadata, recursive extraction, description-driven systems, reflective bootstrap, service replacement and self-modifying agents. We consulted primary papers, standards, project documentation and source code. A paper demonstrates what its authors report. A standard specifies behaviour. A repository documents a particular development state. No system was installed or benchmarked and live documentation can change.

[Earlier platform research](../../development/issue6/open-source-platform-candidates.md) already identified Perkeep. [Knowledge-core research](../../development/issue6/open-source-knowledge-core-candidates.md) already assessed Graphiti, Wikibase and other candidates. This comparison asks a different question about continuity across the whole chain. It does not reopen those engineering choices.

## Findings

### Assessment

There are strong precedents for the individual ideas and for several combinations. The closest architectural comparison is CRISTAL. TiddlyWiki supplies a surprisingly literal example of a small starting mechanism and a core represented as an extension. In personal information management, Haystack, Thymeflow and Timelinize show why integrating sources alone is a weak originality claim.

The reviewed sources do not establish one complete journey from an opaque, possibly reference-only receipt through owner-controlled enrichment and correction to replacement of the registrar itself after new writes. This is a gap in the evidence reviewed. It cannot establish that no such system exists. A useful contribution could be a demonstrable continuity guarantee across that journey.

### 1. Does a common personal memory already exist?

| Precedent and source | What it demonstrates | Remaining question for MyBrain |
| --- | --- | --- |
| [Microsoft MyLifeBits, 2006 report](https://www.microsoft.com/en-us/research/wp-content/uploads/2006/01/tr-2006-23.pdf) | The project began in 2001 and extended personal capture from documents, mail and media to conversations and sensors. | What should remain knowable when the owner deliberately retains only a reference? |
| [MIT Haystack demonstration](https://haystack.lcs.mit.edu/papers/iui2003-demo.pdf) | Background agents collect heterogeneous material. A shared model relates it and independent views present it. | Can a person distinguish a source claim, a local observation and an inference across devices? |
| [Thymeflow research system](https://thymeflow.com/about/) | Mail, contacts, calendar and location contribute to an RDF knowledge base that derives additional knowledge. | Which step requires separate permission and how can the owner correct an inferred link? |
| [Timelinize project and development warning](https://github.com/timelinize/timelinize) | A local timeline combines sources. Conversations emerge across services from relationships. Its development notes warn that changing schemas may require rebuilding from originals. | If the original is gone, where do corrections and otherwise unrecoverable history survive a rebuild? |

The Timelinize warning is material counterevidence to a common assumption. Successful import today says little about continuity during an upgrade. It describes the development state consulted, not a permanent limitation.

### 2. A small registration, rich receipts and nested connectors

| Precedent and source | What it demonstrates | Boundary to investigate |
| --- | --- | --- |
| [RDA recommendation on PID Kernel Information](https://www.rd-alliance.org/system/files/RDA%20Recommendation%20on%20PID%20Kernel%20Information_0.pdf) | A persistent identifier can expose a small set of carefully selected metadata for services. | The kernel alone cannot preserve every extra claim supplied at each receipt. Which claims can be retained without being prerequisites for identification? |
| [Perkeep permanodes](https://perkeep.org/doc/schema/permanode) | Ordered claims can maintain the changing state of a stable node over immutable storage. | Issuing an internal identity still leaves the problem of matching reused identifiers in disconnected sources. |
| [Aperture release history, 2008](https://aperture.sourceforge.net/index.html) | A subcrawler could process objects supplied by another crawler. The release history covers mail and compressed archives. | The owner should be able to permit listing a ZIP while deferring extraction and content analysis. |
| [Apache Tika 3.3.2 recursive handler](https://tika.apache.org/3.3.2/api/org/apache/tika/sax/RecursiveParserWrapperHandler.html) | Separate metadata for container and embedded resources, with an explicit limit on embedded resources. | A parser limit can bound one operation. It cannot decide which parts count as durable sources or bound a series of future jobs. |
| [iRODS training, policy enforcement points](https://irods.org/uploads/2016/06/irods_beginner_training_2016.pdf) | A rule can fire after registration and initiate work such as metadata extraction. | What records exactly why the owner allowed this action, including when policy changes before execution? |

The mail-to-ZIP idea already has a close mechanical precedent. A sharper investigation would ask whether an owner can grant permission at one level, withhold it at the next and later resume from exactly what was known at that boundary. The Aperture comparison relies on the indexed project release notes. The page could not be independently reopened in this session.

### 3. Can the system describe itself and still start?

**CRISTAL is the strongest counterexample to treating self-description as new.** The [CRISTAL production study, sections on Items and evolution](https://cds.cern.ch/record/2112007/files/arXiv%3A1402.5753.pdf) describes the CERN detector construction setting. Data, definitions, workflows, descriptions of workflows and scripts share an Item representation. Versioning covers descriptions as well as instances. Earlier and improved items can coexist. The paper also discusses the work of migrating existing instances. This is substantial overlap with the proposed framework.

What remains uncertain is how replacing the registration mechanism itself would preserve personal identity decisions, corrections, access and new writes. Changing a workflow description is a narrower test.

**TiddlyWiki supplies a practical starting point.** Its [module system](https://tiddlywiki.com/dev/static/Module%2520System.html) describes a boot kernel able to load tiddlers. JavaScript modules use the same basic unit and the core itself ships as a plugin. Its [plugin documentation](https://tiddlywiki.com/static/PluginMechanism.html) describes packaging and the reload required by JavaScript plugins. Sharing a representation with ordinary content is technically feasible. MyBrain still needs to distinguish preserving a software description, installing a specific implementation and authorising it to act.

**Reflection has a known stopping problem.** The [Pharo teaching text on a reflective kernel](https://books.pharo.org/booklet-ReflectiveCore/html/) shows how the ObjVlisp model stops an infinite chain of metaclasses. This is a conceptual analogy. The [MyBrain contract storage proposal](../../development/issue6/storage-model.md#contracts-definitions-and-attachments) tackles an analogous dependency with a built-in envelope check. Neither case by itself prevents a queue of fresh summaries of summaries or a conclusion citing its own derivative as independent evidence.

### 4. Can a version change preserve meaning and authority?

| Precedent and source | Documented mechanism | What to check separately |
| --- | --- | --- |
| [W3C PROV-O](https://www.w3.org/TR/prov-o/) and [PREMIS 3.0](https://loc.gov/standards/premis/v3/) | PROV distinguishes derivation, quotation, revision and primary sources. PREMIS relates objects, events, rights and agents for preservation. | Can someone distinguish two renderings from two independent witnesses and follow the correction history? Recording a right and enforcing it are distinct. |
| [Graphiti](https://github.com/getzep/graphiti) and [contradiction handling](https://github.com/getzep/graphiti/blob/main/graphiti_core/utils/maintenance/edge_operations.py) | Temporal facts refer back to source evidence. Contradiction processing can expire competing edges. | A later contradictory assertion may warrant review while both interpretations remain relevant. Compare the earlier pinned analysis in issue 6 before relying on a particular version. |
| [Solid Web Access Control](https://solidproject.org/TR/wac) | Read, write, append and control of access apply to distinct operations. | What additional permission governs analysing a readable message or publishing an inference from it? |
| [OSGi Core 8 services](https://docs.osgi.org/specification/osgi.core/8.0.0/framework.service.html) and [bundle lifecycle](https://docs.osgi.org/specification/osgi.core/8.0.0/framework.lifecycle.html) | Bundles publish and discover services by interface. Bundle identity can survive an update. | Can two providers be substituted without changing identity decisions or the meaning of older records? |
| [NixOS configuration generations](https://nixos.org/guides/how-nix-works/) and [database migration guidance](https://nixos.org/manual/nixos/stable/) | Earlier configurations can be restored. PostgreSQL upgrades have separate migration requirements. | Starting older software again does not prove that records written by the successor are still readable or recoverable. |

### 5. Can the system develop a successor?

The [Darwin Gödel Machine research](https://arxiv.org/abs/2505.22954) reports a coding agent that modifies its code, evaluates candidates on programming tasks and maintains an archive of alternatives. The authors describe sandboxing and human oversight. This covers actual generation and evaluation of changed implementations. It provides no evidence that an agent should choose its own permissions or safely migrate a person's irreplaceable archive.

For MyBrain, separate identifying a recurring failure, proposing a composition, producing a candidate, assessing it against independent criteria, authorising use and withdrawing it. The owner reopened research into these possibilities. No autonomous release decision follows.

### What would change the conclusion?

A single system demonstrating the following connected sequence would be stronger counterevidence than another catalogue of similar features. Test the same evidence throughout. The observations below are candidate research criteria.

| Synthetic challenge | Evidence worth collecting | A misleading apparent success |
| --- | --- | --- |
| Receive message 42 in two mailboxes. One connector later resets its identifier range. | Preserve the received fields, provenance and uncertainty even without fetching content. Inspect the records with the original connector offline. | A single clean search result hides a mistaken merge. |
| List a ZIP without opening its entries, then permit one document and stop. | Show what was offered, listed, retained and actually read at each step. A retry should leave completed effects intact. | The UI hides entries after extracting everything. |
| Correct a name, then rerun a changed recogniser and view the result from a second device. | Trace the disputed name to its precise source, method, policy and correction. Show what changed and when. | The latest value looks right but the earlier reasoning disappeared. |
| Change registrar, accept a fresh record, then discover a false merge. | Demonstrate a repair or recovery that preserves new writes, old references, corrections and permissions. | The previous binary starts while newer records are lost. |
| Register a proposed replacement checker as information. | Show that it can be inspected without gaining the right to assess or activate itself. | A successful self-test silently changes live authority. |

Start with the registrar experiment. Use the same two mailbox records, the same denied ZIP entry and the same human correction before and after the change. Compare future-only replacement, parallel evaluation and migration of historical decisions. Future-only use preserves the past but can leave inconsistent answers. Parallel evaluation exposes disagreement at the cost of duplicate computation and potentially additional access. Migration may simplify future lookup while risking lost evidence. The owner has not chosen an approach.

## Questions

- Which historical facts and rights must remain demonstrably intact even if the original provider disappears?
- When two recognisers disagree, what does the owner need to see before accepting a revised relationship?
- Which independent evidence would justify allowing a successor to process new information?

## Version History

| Version | Date | Author | Changes |
| --- | --- | --- | --- |
| 0.1 | 2026-12-19 | Codex (@imp researcher) | Compare mechanisms and integrated precedents and identify tests for continuity across generations. |
