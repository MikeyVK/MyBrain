// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { test } from "node:test";
import { strictEqual, ok } from "node:assert/strict";
import { decodeRegisteredError } from "./wire.mjs";

const cases = [
    ["root", "INVALID_JSON", "", true],
    ["exact-reference", "REQUIRED_MEMBER", "/drafts/0/body/parts/0/target/revision_id", true],
    ["position", "UNSAFE_INTEGER", "/drafts/0/body/parts/0/position", true],
    ["highest-indices", "UNSAFE_INTEGER", "/drafts/999/body/parts/9999/position", true],
    ["opaque-object", "JSONB_TEXT_NUL", "/drafts/0/body/attributes", true],
    ["unknown-root", "INVALID_VALUE", "/private-customer-12345", false],
    ["opaque-value", "INVALID_VALUE", "/drafts/0/body/attributes/private-customer-12345", false],
    ["opaque-reserved-name", "INVALID_VALUE", "/drafts/0/body/attributes/owner_id", false],
    ["escaped-value", "INVALID_VALUE", "/target/private~1customer", false],
    ["numeric-root", "INVALID_VALUE", "/123456", false],
    ["leading-zero", "INVALID_VALUE", "/drafts/01/body", false],
    ["oversized-index", "INVALID_VALUE", "/drafts/1000/body", false],
    ["wrong-context", "INVALID_VALUE", "/origin/42", false],
    ["line-break", "INVALID_VALUE", "/incarnation\n", false],
    ["unknown-reason", "PRIVATE_CUSTOMER_12345", "/origin", false],
    ["status-is-not-reason", "LIMIT_EXCEEDED", "", false],
];

for (const [label, reason, pointer, accepted] of cases) {
    test("registered diagnostic boundary: " + label, async () => {
        const details = label === "opaque-object" ? { reason, pointer, key_index: 0 } : { reason, pointer };
        const raw = new TextEncoder().encode(JSON.stringify({
            code: "INVALID_ENVELOPE", operation_id: null, retryable: false, details,
        }));
        const result = await decodeRegisteredError(raw);
        strictEqual(result.ok, accepted, accepted
            ? "approved diagnostic did not round-trip" : "untrusted diagnostic was accepted");
        if (result.ok) {
            strictEqual(result.value.contract.details.reason, reason);
            strictEqual(result.value.contract.details.pointer, pointer);
            if (label === "opaque-object") strictEqual(result.value.contract.details.key_index, 0);
        } else {
            strictEqual(result.value, undefined);
            strictEqual(result.error.code, "INVALID_ENVELOPE");
            strictEqual(result.error.details.reason, "INVALID_VALUE");
            ok(["/details/pointer", "/details/reason"].includes(result.error.details.pointer));
            ok(!/customer/i.test(JSON.stringify(result)));
        }
    });
}
