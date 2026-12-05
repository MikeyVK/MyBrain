// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { attempt, encode, fail, invalid, isObject, parse, WireNumber } from "./json-profile.mjs";
import type { Encoded, Json, Result } from "./json-profile.mjs";
import { asUUID, isUUID, nonempty, object, readExactRef, readHeadPair, sameBytes } from "./shape.mjs";
import type { HeadCAS } from "./shape.mjs";

export interface StorageOperation {
    readonly operation_id: string;
    readonly incarnation: string;
    readonly sha256: string;
    canonicalBytes(): Uint8Array;
}

const decimal = /^[0-9]+$/;
const digest = /^[0-9a-f]{64}$/;

function array(value: Json, path: string, limit: number): Json[] {
    return Array.isArray(value) && value.length <= limit ? value : invalid("INVALID_VALUE", path);
}

function sourceContent(value: Json, path: string): void {
    if (value === null) return;
    if (!isObject(value)) return invalid("INVALID_VALUE", path);
    switch (value.mode) {
        case "retained": {
            object(value, path, ["mode", "payload"]);
            const payload = object(value.payload, path + "/payload", ["owner_item", "payload_id"]);
            asUUID(payload.owner_item, path + "/payload/owner_item");
            asUUID(payload.payload_id, path + "/payload/payload_id");
            return;
        }
        case "reference":
            object(value, path, ["mode", "locator"]);
            nonempty(value.locator, path + "/locator");
            return;
        default: invalid("INVALID_VALUE", path + "/mode");
    }
}

function sourceBody(value: Json, path: string): void {
    const body = object(value, path, ["content", "parts"], ["attributes"]);
    sourceContent(body.content, path + "/content");
    if (Object.hasOwn(body, "attributes") && !isObject(body.attributes)) invalid("INVALID_VALUE", path + "/attributes");
    const seen = new Set<number>();
    for (const [i, value] of array(body.parts, path + "/parts", 10000).entries()) {
        const partPath = path + "/parts/" + i;
        const part = object(value, partPath, ["position", "role", "target"]);
        const position = part.position;
        if (!(position instanceof WireNumber) || !position.integer || position.value < 0 || seen.has(position.value)) {
            return invalid("INVALID_VALUE", partPath + "/position");
        }
        seen.add(position.value);
        nonempty(part.role, partPath + "/role");
        readExactRef(part.target, partPath + "/target");
    }
}

interface Draft { item: string; revision: string; mode: "new_item" | "linear" | "branch"; parent: Json }
interface Head { revision: string; expected: HeadCAS }

function readSourceDraft(value: Json, path: string): Draft {
    const m = object(value, path, ["item_id", "role", "revision_id", "parent_revision", "contract_revision", "body", "mode"]);
    const item = asUUID(m.item_id, path + "/item_id");
    const revision = asUUID(m.revision_id, path + "/revision_id");
    const role = nonempty(m.role, path + "/role");
    if (role !== "source") fail("CONTRACT_NOT_ADMITTED");
    asUUID(m.contract_revision, path + "/contract_revision");
    if (m.mode !== "new_item" && m.mode !== "linear" && m.mode !== "branch") return invalid("INVALID_VALUE", path + "/mode");
    if (m.mode === "new_item" ? m.parent_revision !== null : !isUUID(m.parent_revision)) fail("INVALID_PARENT");
    sourceBody(m.body, path + "/body");
    return { item, revision, mode: m.mode, parent: m.parent_revision };
}

function checkSourceDrafts(drafts: Json[], heads: Json[]): void {
    const selections = new Map<string, Head>();
    for (const [i, head] of heads.entries()) {
        const path = "/head_changes/" + i;
        const m = object(head, path, ["item_id", "new_revision", "expected"]);
        const item = asUUID(m.item_id, path + "/item_id");
        const revision = asUUID(m.new_revision, path + "/new_revision");
        const expected = readHeadPair(m.expected, path + "/expected", "revision_id", "selection_publication", true);
        if (selections.has(item)) invalid("INVALID_VALUE", path + "/item_id");
        selections.set(item, { revision, expected });
    }
    const known = new Map<string, Draft>();
    for (const [i, value] of drafts.entries()) {
        const path = "/drafts/" + i;
        const draft = readSourceDraft(value, path);
        if (known.has(draft.item)) invalid("INVALID_VALUE", path + "/item_id");
        known.set(draft.item, draft);
        const head = selections.get(draft.item);
        if (draft.mode === "new_item" && (!head || head.revision !== draft.revision || head.expected.expected_revision !== null)) {
            invalid("INVALID_VALUE", path + "/mode");
        }
        if (draft.mode === "linear" && (!head || head.revision !== draft.revision
            || head.expected.expected_revision === null || head.expected.expected_revision !== draft.parent)) {
            fail("INVALID_PARENT");
        }
    }
    for (const [item, head] of selections) {
        if (head.expected.expected_revision === null && known.get(item)?.mode !== "new_item") invalid("INVALID_VALUE", "/head_changes");
    }
}

function checkDependencies(values: Json[]): void {
    for (const [i, value] of values.entries()) {
        const path = "/current_dependencies/" + i;
        const m = object(value, path, ["item_id", "expected"]);
        asUUID(m.item_id, path + "/item_id");
        readHeadPair(m.expected, path + "/expected", "revision_id", "selection_publication", false);
    }
}

function checkPayloadPlans(values: Json[]): void {
    for (const [i, value] of values.entries()) {
        const path = "/payload_plans/" + i;
        const m = object(value, path, ["payload_id", "owner_item", "byte_length", "expected_sha256", "media_type", "codec"]);
        asUUID(m.payload_id, path + "/payload_id");
        asUUID(m.owner_item, path + "/owner_item");
        if (typeof m.byte_length !== "string" || !decimal.test(m.byte_length) || /\s/.test(m.byte_length)) {
            invalid("INVALID_VALUE", path + "/byte_length");
        }
        if (m.expected_sha256 !== null && (typeof m.expected_sha256 !== "string"
            || m.expected_sha256.length !== 64 || !digest.test(m.expected_sha256))) invalid("INVALID_VALUE", path + "/expected_sha256");
        if (typeof m.media_type !== "string") invalid("INVALID_VALUE", path + "/media_type");
        if (m.codec !== null && typeof m.codec !== "string") invalid("INVALID_VALUE", path + "/codec");
    }
}

function storageValue(raw: Uint8Array, incarnation: string): Json {
    const m = object(parse(raw), "", ["schema_version", "incarnation", "drafts", "head_changes", "current_dependencies", "payload_plans"]);
    if (m.schema_version !== "mybrain-storage/1") invalid("INVALID_VALUE", "/schema_version");
    if (asUUID(m.incarnation, "/incarnation") !== incarnation) fail("STALE_RESTORE_CONTEXT");
    const drafts = array(m.drafts, "/drafts", 1000);
    const heads = array(m.head_changes, "/head_changes", 1000);
    const dependencies = array(m.current_dependencies, "/current_dependencies", 1000);
    const payloads = array(m.payload_plans, "/payload_plans", 1000);
    if (!drafts.length && !heads.length && !payloads.length) invalid("INVALID_VALUE");
    checkSourceDrafts(drafts, heads);
    checkDependencies(dependencies);
    checkPayloadPlans(payloads);
    return m;
}

// The source-draft consumer preserves the original public storage envelope.
// Its preparation port owns authority, referenced-record admission and effects.
export async function putStorageOperation(raw: Uint8Array, incarnation: string, operationID: string,
    prepare: (command: StorageOperation) => void): Promise<Result<Encoded>> {
    const result = await attempt(() => {
        asUUID(operationID, "");
        return encode(storageValue(raw, incarnation));
    }, isUUID(operationID) ? operationID : null);
    if (!result.ok) return result;
    if (typeof prepare !== "function") return attempt(() => fail("INTERNAL_ERROR"), operationID);
    const privateBytes = result.value.canonical.slice();
    prepare(Object.freeze({
        operation_id: operationID,
        incarnation,
        sha256: result.value.sha256,
        canonicalBytes: () => privateBytes.slice(),
    }));
    return result;
}

export function compareRecordedStorage(current: StorageOperation, recorded: StorageOperation): Promise<Result<boolean>> {
    return attempt(() => {
        if (current.operation_id !== recorded.operation_id || current.incarnation !== recorded.incarnation) return false;
        if (!sameBytes({ canonical: current.canonicalBytes(), sha256: current.sha256 },
            { canonical: recorded.canonicalBytes(), sha256: recorded.sha256 })) fail("IDEMPOTENCY_CONFLICT");
        return true;
    }, current.operation_id);
}
