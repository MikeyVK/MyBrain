// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { invalid, isObject } from "./json-profile.mjs";
import type { Encoded, JsonObject } from "./json-profile.mjs";

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

export function isUUID(value: unknown): value is string {
    return typeof value === "string" && value.length === 36 && UUID.test(value);
}

export function asUUID(value: unknown, path: string): string {
    return isUUID(value) ? value : invalid("INVALID_VALUE", path);
}

export function nonempty(value: unknown, path: string): string {
    return typeof value === "string" && value.length > 0 ? value : invalid("INVALID_VALUE", path);
}

export function object(value: unknown, path: string, required: readonly string[], optional: readonly string[] = []): JsonObject {
    if (!isObject(value)) return invalid("INVALID_VALUE", path);
    for (const name of required) {
        if (!Object.hasOwn(value, name)) invalid("REQUIRED_MEMBER", path + "/" + name);
    }
    for (const name of Object.keys(value)) {
        if (!required.includes(name) && !optional.includes(name)) invalid("UNKNOWN_MEMBER", path);
    }
    return value;
}


export function sameBytes(left: Encoded, right: Encoded): boolean {
    return left.sha256 === right.sha256 && left.canonical.length === right.canonical.length
        && left.canonical.every((byte, position) => byte === right.canonical[position]);
}


export interface ExactRef { readonly item_id: string; readonly revision_id: string }
export interface HeadCAS { readonly expected_revision: string | null; readonly expected_selection_publication: string | null }

export function readExactRef(value: unknown, path: string): ExactRef {
    const pair = object(value, path, ["item_id", "revision_id"]);
    return Object.freeze({ item_id: asUUID(pair.item_id, path + "/item_id"), revision_id: asUUID(pair.revision_id, path + "/revision_id") });
}

export function readHeadPair(value: unknown, path: string, revision: string, publication: string,
    allowAbsent: boolean): HeadCAS {
    const pair = object(value, path, [revision, publication]);
    if (allowAbsent && pair[revision] === null && pair[publication] === null) {
        return Object.freeze({ expected_revision: null, expected_selection_publication: null });
    }
    return Object.freeze({ expected_revision: asUUID(pair[revision], path + "/" + revision),
        expected_selection_publication: asUUID(pair[publication], path + "/" + publication) });
}
