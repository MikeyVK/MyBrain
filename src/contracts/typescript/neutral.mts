// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { diagnosticAncestor } from "./json-profile.mjs";
import type { Failure, Result } from "./json-profile.mjs";
import { isUUID } from "./shape.mjs";
import type { ExactRef } from "./shape.mjs";

const definitionVersion = "NeutralFixtureDefinition/1";
const outcomeVersion = "NeutralFixtureOutcome/1";

export interface NeutralDefinition {
    readonly schema_version: typeof definitionVersion;
    readonly ref: ExactRef;
    readonly minimum: number;
}
export interface NeutralOutcome {
    readonly schema_version: typeof outcomeVersion;
    readonly definition: ExactRef;
    readonly matched: boolean;
    inputBytes(): Uint8Array;
}
export interface NeutralDefinitionReader {
    readDefinition(ref: ExactRef): NeutralDefinition | undefined;
}
export interface NeutralOutcomeReader {
    readOutcome(ref: ExactRef): NeutralOutcome | undefined;
}

function rejected(code: string, reason?: string, pointer = ""): Result<never> {
    const details: Failure["details"] = reason ? { reason, pointer: diagnosticAncestor(pointer) } : {};
    return { ok: false, error: { code, operation_id: null, retryable: false, details } };
}
function invalid(pointer = ""): Result<never> {
    return rejected("INVALID_ENVELOPE", "INVALID_VALUE", pointer);
}
function equalRef(left: ExactRef, right: ExactRef): boolean {
    return left.item_id === right.item_id && left.revision_id === right.revision_id;
}
function snapshotRef(ref: ExactRef): Result<ExactRef> {
    if (!ref || typeof ref !== "object") return invalid("/definition");
    const { item_id, revision_id } = ref;
    if (!isUUID(item_id)) return invalid("/definition/item_id");
    if (!isUUID(revision_id)) return invalid("/definition/revision_id");
    return { ok: true, value: Object.freeze({ item_id, revision_id }) };
}
function outcome(ref: ExactRef, matched: boolean): NeutralOutcome {
    return Object.freeze({ schema_version: outcomeVersion, definition: ref,
        matched, inputBytes: () => Uint8Array.of(53) });
}

// Evaluate the single synthetic fixture with an exact definition read. The
// narrow port supplies neither authority to issue work nor a record writer.
export function readNeutralFixture(input: Uint8Array, ref: ExactRef, reader: NeutralDefinitionReader): Result<NeutralOutcome> {
    if (input.length !== 1 || input[0] !== 53) return invalid();
    const snapshot = snapshotRef(ref);
    if (!snapshot.ok) return snapshot;
    const requested = snapshot.value;
    const definition = reader.readDefinition(requested);
    if (!definition) return rejected("ITEM_NOT_FOUND");
    if (!equalRef(definition.ref, requested)) return invalid("/definition");
    if (definition.schema_version !== definitionVersion) return invalid("/schema_version");
    if (definition.minimum !== 4 && definition.minimum !== 6) return invalid("/minimum");
    return { ok: true, value: outcome(requested, 5 >= definition.minimum) };
}

// Retrieve an existing exact result. Do not query or rerun a definition.
export function readNeutralOutcome(ref: ExactRef, reader: NeutralOutcomeReader): Result<NeutralOutcome> {
    const snapshot = snapshotRef(ref);
    if (!snapshot.ok) return snapshot;
    const requested = snapshot.value;
    const prior = reader.readOutcome(requested);
    if (!prior) return rejected("ITEM_NOT_FOUND");
    if (!equalRef(prior.definition, requested)) return invalid("/definition");
    if (prior.schema_version !== outcomeVersion) return invalid("/schema_version");
    const input = prior.inputBytes();
    if (input.length !== 1 || input[0] !== 53 || typeof prior.matched !== "boolean") return invalid();
    return { ok: true, value: outcome(requested, prior.matched) };
}
