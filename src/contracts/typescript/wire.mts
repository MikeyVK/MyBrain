// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { attempt, canonicalize, encode, fail, invalid, isContractDiagnosticPointer, isObject, MAX_ENVELOPE_BYTES, parse, WireNumber } from "./json-profile.mjs";
import type { Encoded, Failure, FailureDetails, Json, JsonObject, Result } from "./json-profile.mjs";

import { asUUID, isUUID, nonempty, object, readExactRef, readHeadPair, sameBytes } from "./shape.mjs";
import type { ExactRef, HeadCAS } from "./shape.mjs";

export { canonicalize };
export type { ExactRef, HeadCAS } from "./shape.mjs";
export type { StorageOperation } from "./storage.mjs";
export { putStorageOperation, compareRecordedStorage } from "./storage.mjs";

const errorCodes = new Set("AUTH_REQUIRED SESSION_REVOKED OPERATION_NOT_AUTHORIZED ITEM_NOT_FOUND PAYLOAD_NOT_FOUND HISTORICAL_BASIS_NOT_RESTORED STALE_RELEASE_CONTEXT HEAD_CONFLICT IDEMPOTENCY_CONFLICT STALE_RESTORE_CONTEXT GRAPH_CONFLICT DESTROYED_DEPENDENCY PAYLOAD_ALREADY_READY CURSOR_INVALID SHARED_DEPENDENCY STALE_DESTRUCTION_PLAN HISTORICAL_DATA_DESTROYED LIMIT_EXCEEDED RANGE_NOT_SUPPORTED INVALID_ENVELOPE INVALID_PARENT CONTRACT_NOT_ADMITTED HASH_MISMATCH LENGTH_MISMATCH UNSUPPORTED_ERASURE_GUARANTEE UNSUPPORTED_DESTRUCTION_SCOPE INTERNAL_ERROR INSUFFICIENT_STORAGE DURABILITY_UNAVAILABLE RECONCILIATION_REQUIRED IntentMismatch".split(" "));

type Target = Readonly<{ kind: "existing"; source_id: string }>
    | Readonly<{ kind: "new_child"; parent_id: string; name: string }>;
type Origin = Readonly<{ kind: "managed"; device_id: string; root_id: string; entry_token: string }>
    | Readonly<{ kind: "manual"; submission_id: string }>;
export interface JobIntent {
    readonly schema_version: "JobIntent/1";
    readonly incarnation: string;
    readonly owner_id: string;
    readonly job_id: string;
    readonly action: "upload_file";
    readonly destination_id: string;
    readonly offering_id: string;
    readonly target: Target;
    readonly origin: Origin;
}

function readTarget(value: unknown): Target {
    if (!isObject(value)) return invalid("INVALID_VALUE", "/target");
    switch (value.kind) {
        case "existing":
            object(value, "/target", ["kind", "source_id"]);
            return Object.freeze({ kind: "existing", source_id: asUUID(value.source_id, "/target/source_id") });
        case "new_child":
            object(value, "/target", ["kind", "parent_id", "name"]);
            return Object.freeze({ kind: "new_child", parent_id: asUUID(value.parent_id, "/target/parent_id"),
                name: nonempty(value.name, "/target/name") });
        default: return invalid("INVALID_VALUE", "/target/kind");
    }
}

function readOrigin(value: unknown): Origin {
    if (!isObject(value)) return invalid("INVALID_VALUE", "/origin");
    switch (value.kind) {
        case "managed":
            object(value, "/origin", ["kind", "device_id", "root_id", "entry_token"]);
            return Object.freeze({ kind: "managed", device_id: asUUID(value.device_id, "/origin/device_id"),
                root_id: asUUID(value.root_id, "/origin/root_id"), entry_token: nonempty(value.entry_token, "/origin/entry_token") });
        case "manual":
            object(value, "/origin", ["kind", "submission_id"]);
            return Object.freeze({ kind: "manual", submission_id: asUUID(value.submission_id, "/origin/submission_id") });
        default: return invalid("INVALID_VALUE", "/origin/kind");
    }
}

function jobValue(raw: Uint8Array): { intent: JobIntent; wire: JsonObject } {
    const wire = object(parse(raw), "", ["schema_version", "incarnation", "owner_id", "job_id", "action",
        "destination_id", "target", "offering_id", "origin"]);
    if (wire.schema_version !== "JobIntent/1") invalid("INVALID_VALUE", "/schema_version");
    if (wire.action !== "upload_file") invalid("INVALID_VALUE", "/action");
    const intent = Object.freeze({
        schema_version: "JobIntent/1" as const,
        incarnation: asUUID(wire.incarnation, "/incarnation"),
        owner_id: asUUID(wire.owner_id, "/owner_id"),
        job_id: asUUID(wire.job_id, "/job_id"),
        action: "upload_file" as const,
        destination_id: asUUID(wire.destination_id, "/destination_id"),
        offering_id: asUUID(wire.offering_id, "/offering_id"),
        target: readTarget(wire.target),
        origin: readOrigin(wire.origin),
    });
    return { intent, wire };
}

// The codec admits only shape and immutable intent. The caller's command
// port owns fresh authority and the effect of issuing the request.
export async function decodeAndAdmit(raw: Uint8Array, incarnation: string, fingerprint: string | undefined,
    dispatch: (intent: JobIntent) => void): Promise<Result<Encoded>> {
    const validated = await attempt(async () => {
        const { intent, wire } = jobValue(raw);
        if (intent.incarnation !== incarnation) fail("STALE_RESTORE_CONTEXT");
        const encoded = await encode(wire);
        if (fingerprint !== undefined && fingerprint !== "sha256:" + encoded.sha256) fail("IntentMismatch");
        return { intent, encoded };
    });
    if (!validated.ok) return validated;
    if (typeof dispatch !== "function") return attempt(() => fail("INTERNAL_ERROR"));
    dispatch(validated.value.intent);
    return { ok: true, value: validated.value.encoded };
}

export function compareRecordedIntent(raw: Uint8Array, incarnation: string, recorded: Uint8Array): Promise<Result<boolean>> {
    return attempt(async () => {
        const current = jobValue(raw);
        if (current.intent.incarnation !== incarnation) fail("STALE_RESTORE_CONTEXT");
        const before = jobValue(recorded);
        const a = current.intent;
        const b = before.intent;
        if (a.incarnation !== b.incarnation || a.owner_id !== b.owner_id || a.job_id !== b.job_id) return false;
        const [left, right] = await Promise.all([encode(current.wire), encode(before.wire)]);
        if (!sameBytes(left, right)) fail("IntentMismatch");
        return true;
    });
}

type Decoded<T> = Encoded & { readonly contract: T };

export function decodeExactRef(raw: Uint8Array): Promise<Result<Decoded<ExactRef>>> {
    return attempt(async () => {
        const value = parse(raw);
        const contract = readExactRef(value, "");
        return { ...await encode(value), contract };
    });
}

export function decodeHeadCAS(raw: Uint8Array): Promise<Result<Decoded<HeadCAS>>> {
    return attempt(async () => {
        const value = parse(raw);
        const contract = readHeadPair(value, "", "expected_revision", "expected_selection_publication", true);
        return { ...await encode(value), contract };
    });
}

export function matchHead(expected: HeadCAS, current: HeadCAS): Failure | null {
    if (expected.expected_revision !== current.expected_revision
        || expected.expected_selection_publication !== current.expected_selection_publication) {
        return { code: "HEAD_CONFLICT", operation_id: null, retryable: false, details: {} };
    }
    return null;
}

// Received reasons must be issued by the admitted wire contracts.
const diagnosticReasons = new Set("DUPLICATE_MEMBER INVALID_JSON INVALID_NUMBER INVALID_UNICODE INVALID_VALUE JSONB_TEXT_NUL REQUIRED_MEMBER UNKNOWN_MEMBER UNSAFE_INTEGER".split(" "));
function registeredDetails(code: string, value: Json): FailureDetails {
    if (!isObject(value)) return invalid("INVALID_VALUE", "/details");
    if (Object.keys(value).length === 0) return {};
    if (code !== "INVALID_ENVELOPE") return invalid("UNKNOWN_MEMBER", "/details");
    const m = object(value, "/details", ["reason", "pointer"], ["key_index"]);
    const reason = m.reason;
    const pointer = m.pointer;
    if (typeof reason !== "string" || !diagnosticReasons.has(reason)) return invalid("INVALID_VALUE", "/details/reason");
    if (typeof pointer !== "string" || !isContractDiagnosticPointer(pointer)) return invalid("INVALID_VALUE", "/details/pointer");
    if (!Object.hasOwn(m, "key_index")) return { reason, pointer };
    const position = m.key_index;
    if (reason !== "JSONB_TEXT_NUL" || !(position instanceof WireNumber) || !position.integer
        || position.value < 0 || position.value > MAX_ENVELOPE_BYTES) return invalid("INVALID_VALUE", "/details/key_index");
    return { reason, pointer, key_index: position.value };
}

export function decodeRegisteredError(raw: Uint8Array): Promise<Result<Decoded<Failure>>> {
    return attempt(async () => {
        const m = object(parse(raw), "", ["code", "operation_id", "retryable", "details"]);
        if (typeof m.code !== "string" || !errorCodes.has(m.code)) return invalid("INVALID_VALUE", "/code");
        if (typeof m.retryable !== "boolean") return invalid("INVALID_VALUE", "/retryable");
        const contract: Failure = Object.freeze({
            code: m.code, operation_id: m.operation_id === null ? null : asUUID(m.operation_id, "/operation_id"),
            retryable: m.retryable, details: Object.freeze(registeredDetails(m.code, m.details)),
        });
        return { ...await encode(m), contract };
    });
}
