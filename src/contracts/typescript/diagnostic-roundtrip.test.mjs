// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { test } from "node:test";
import { strictEqual, deepStrictEqual } from "node:assert/strict";
import { decodeRegisteredError, putStorageOperation } from "./wire.mjs";

const incarnation = "00000000-0000-4000-8000-000000000011";
const operation = "00000000-0000-4000-8000-000000000010";
const draft = (count, value) => "[" + "{},".repeat(count) + value + "]";
const parts = (count) => '[{"body":{"parts":' + draft(count, '{"position":9007199254740992}') + "}}]";
const vectors = [
    ["draft-boundary", draft(999, '{"item_id":"bad\\u0000value"}'), "JSONB_TEXT_NUL", "/drafts/999/item_id", false],
    ["draft-overflow", draft(1000, '{"item_id":"bad\\u0000value"}'), "JSONB_TEXT_NUL", "/drafts", false],
    ["part-boundary", parts(9999), "UNSAFE_INTEGER", "/drafts/0/body/parts/9999/position", false],
    ["part-overflow", parts(10000), "UNSAFE_INTEGER", "/drafts/0/body/parts", false],
    ["known-nul-key-parent", '[{"body":{"attributes":{"bad\\u0000key":null}}}]', "JSONB_TEXT_NUL", "/drafts/0/body/attributes", true],
    ["unknown-nul-key-parent", '[{"body":{"attributes":{"private-probe":{"bad\\u0000key":null}}}}]', "JSONB_TEXT_NUL", "/drafts/0/body/attributes", false],
    ["overflow-nul-key-parent", draft(1000, '{"bad\\u0000key":null}'), "JSONB_TEXT_NUL", "/drafts", false],
];

for (const [label, drafts, reason, pointer, hasKeyIndex] of vectors) {
    test("produced diagnostic roundtrip: " + label, async () => {
        const text = '{"schema_version":"mybrain-storage/1","incarnation":"' + incarnation
            + '","drafts":' + drafts + ',"head_changes":[],"current_dependencies":[],"payload_plans":[]}';
        const raw = new TextEncoder().encode(text);
        const produced = await putStorageOperation(raw, incarnation, operation, () => {
            throw new Error("invalid input dispatched");
        });
        strictEqual(produced.ok, false);
        const roundtrip = await decodeRegisteredError(new TextEncoder().encode(JSON.stringify(produced.error)));
        strictEqual(roundtrip.ok, true, "codec rejected its own diagnostic: " + produced.error.details.pointer);
        const details = hasKeyIndex ? { reason, pointer, key_index: 0 } : { reason, pointer };
        deepStrictEqual(produced.error, {
            code: "INVALID_ENVELOPE", operation_id: operation, retryable: false, details,
        });
        deepStrictEqual(roundtrip.value.contract, produced.error);
    });
}
