// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

export const MAX_ENVELOPE_BYTES = 4 * 1024 * 1024;

export interface FailureDetails {
    readonly reason?: string;
    readonly pointer?: string;
    readonly key_index?: number;
}
export interface Failure {
    readonly code: string;
    readonly operation_id: string | null;
    readonly retryable: boolean;
    readonly details: FailureDetails;
}
export interface Encoded {
    readonly canonical: Uint8Array;
    readonly sha256: string;
}
export type Result<T> = { readonly ok: true; readonly value: T }
    | { readonly ok: false; readonly error: Failure };

class WireFault extends Error {
    constructor(readonly failure: Failure) { super(failure.code); }
}

// The producer and decoder use the same closed diagnostic paths.
// Opaque attribute members cannot be named as contract fields.
const diagnosticShapes = `
schema_version incarnation owner_id job_id action destination_id offering_id item_id revision_id expected_revision expected_selection_publication
target/kind target/source_id target/parent_id target/name
origin/kind origin/device_id origin/root_id origin/entry_token origin/submission_id
code operation_id retryable details/reason details/pointer details/key_index
drafts/#/item_id drafts/#/role drafts/#/revision_id drafts/#/parent_revision drafts/#/contract_revision drafts/#/mode
drafts/#/body/attributes drafts/#/body/content/mode drafts/#/body/content/locator
drafts/#/body/content/payload/owner_item drafts/#/body/content/payload/payload_id
drafts/#/body/parts/@/position drafts/#/body/parts/@/role
drafts/#/body/parts/@/target/item_id drafts/#/body/parts/@/target/revision_id
head_changes/#/item_id head_changes/#/new_revision head_changes/#/expected/revision_id head_changes/#/expected/selection_publication
current_dependencies/#/item_id current_dependencies/#/expected/revision_id current_dependencies/#/expected/selection_publication
payload_plans/#/payload_id payload_plans/#/owner_item payload_plans/#/byte_length payload_plans/#/expected_sha256 payload_plans/#/media_type payload_plans/#/codec
deployment_id public_origin listener/host listener/port trust/kind trust/certificate_ref trust/private_key_ref trust/proxy_origin trust/proxy_identity_ref
owner_credential_ref postgres_ref archive_root staging_root working_root coverage_timer/interval_seconds
state_location management_origin credential_provider/kind credential_provider/provider_ref
enrollment/kind enrollment/nas_authority/incarnation enrollment/nas_authority/origin enrollment/trust/kind enrollment/trust/certificate_sha256 enrollment/device_credential_ref
mode origin_family actions/^ definition/item_id definition/revision_id minimum
`.trim().split(/\s+/).map(shape => shape.split("/"));

function matchesDiagnosticSegment(value: string, shape: string): boolean {
    if (shape === "^") return value.length === 1 && value >= "0" && value <= "8";
    if (shape !== "#" && shape !== "@") return value === shape;
    const limit = shape === "#" ? 3 : 4;
    return value.length > 0 && value.length <= limit
        && (value.length === 1 || value[0] !== "0")
        && !/\D/.test(value);
}

export function isContractDiagnosticPointer(pointer: string): boolean {
    if (pointer === "") return true;
    if (!pointer.startsWith("/")) return false;
    const parts = pointer.slice(1).split("/", 8);
    return diagnosticShapes.some(shape => parts.length <= shape.length
        && parts.every((part, index) => matchesDiagnosticSegment(part, shape[index])));
}

export function diagnosticAncestor(pointer: string): string {
    if (!pointer.startsWith("/")) return "";
    let accepted = "";
    for (const part of pointer.slice(1).split("/", 8)) {
        const candidate = accepted + "/" + part;
        if (!isContractDiagnosticPointer(candidate)) break;
        accepted = candidate;
    }
    return accepted;
}

export function fail(code: string, details: FailureDetails = {}, operationID: string | null = null): never {
    if (code === "INVALID_ENVELOPE" && details.pointer !== undefined) {
        const pointer = diagnosticAncestor(details.pointer);
        if (pointer !== details.pointer) details = { reason: details.reason, pointer };
    }
    throw new WireFault({ code, operation_id: operationID, retryable: false, details });
}

export function invalid(reason: string, pointer = ""): never {
    return fail("INVALID_ENVELOPE", { reason, pointer });
}

export async function attempt<T>(step: () => T | Promise<T>, operationID: string | null = null): Promise<Result<T>> {
    try {
        return { ok: true, value: await step() };
    } catch (error) {
        if (error instanceof WireFault) {
            return { ok: false, error: { ...error.failure, operation_id: operationID ?? error.failure.operation_id } };
        }
        throw error;
    }
}

export class WireNumber {
    constructor(readonly value: number, readonly integer: boolean) {}
}
export interface JsonObject { [key: string]: Json }
export type Json = null | boolean | string | WireNumber | JsonObject | Json[];

export function isObject(value: unknown): value is JsonObject {
    return value !== null && typeof value === "object" && !Array.isArray(value) && !(value instanceof WireNumber);
}

interface Route { readonly parent?: Route; readonly part?: string; }
const publicMembers = new Set("schema_version incarnation owner_id job_id action destination_id target offering_id origin kind source_id parent_id name root_id device_id entry_token submission_id drafts head_changes current_dependencies payload_plans item_id revision_id parent_revision contract_revision role body mode content parts position attributes expected expected_revision expected_selection_publication selection_publication new_revision payload locator payload_id owner_item byte_length expected_sha256 media_type codec code operation_id retryable details reason pointer key_index actions archive_root certificate_ref certificate_sha256 coverage_timer credential_provider definition deployment_id device_credential_ref enrollment host interval_seconds listener management_origin minimum nas_authority origin_family owner_credential_ref port postgres_ref private_key_ref provider_ref proxy_identity_ref proxy_origin public_origin staging_root state_location trust working_root".split(" "));

function field(parent: Route | undefined, name: string): Route {
    return { parent, part: publicMembers.has(name) ? name : undefined };
}

function pointer(path: Route | undefined): string {
    const parts: (string | undefined)[] = [];
    for (let cursor = path; cursor; cursor = cursor.parent) parts.push(cursor.part);
    parts.reverse();
    const hidden = parts.indexOf(undefined);
    const safe = hidden < 0 ? parts : parts.slice(0, hidden);
    return safe.length ? "/" + safe.join("/") : "";
}

function completeRoute(path: Route | undefined): boolean {
    for (let cursor = path; cursor; cursor = cursor.parent) {
        if (cursor.part === undefined) return false;
    }
    return true;
}

function lexicalInteger(token: string): boolean {
    const [significand, exponent] = token.toLowerCase().split("e");
    const [whole, fraction = ""] = significand.replace(/^-/, "").split(".");
    const digits = whole + fraction;
    const significant = digits.replace(/0+$/, "");
    if (significant.length === 0) return true;
    return Number(exponent ?? "0") >= fraction.length - (digits.length - significant.length);
}

type Punctuator = "{" | "}" | "[" | "]" | ":" | ",";
type Token = { kind: "scalar"; value: null | string | boolean | WireNumber }
    | { kind: Punctuator | "end" };

class Lexer {
    private offset = 0;
    private readonly number = /-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/y;

    constructor(private readonly text: string) {}

    next(path?: Route): Token {
        while (this.offset < this.text.length && " \t\r\n".includes(this.text[this.offset])) this.offset++;
        if (this.offset === this.text.length) return { kind: "end" };
        const c = this.text[this.offset];
        if (c === '"') return { kind: "scalar", value: this.readString() };
        if (c === "{" || c === "}" || c === "[" || c === "]" || c === ":" || c === ",") {
            this.offset++;
            return { kind: c };
        }
        for (const [literal, value] of [["null", null], ["true", true], ["false", false]] as const) {
            if (this.text.startsWith(literal, this.offset)) {
                this.offset += literal.length;
                return { kind: "scalar", value };
            }
        }
        this.number.lastIndex = this.offset;
        const match = this.number.exec(this.text);
        if (!match) return invalid("INVALID_JSON");
        this.offset = this.number.lastIndex;
        const value = Number(match[0]);
        if (!Number.isFinite(value)) return invalid("INVALID_NUMBER", pointer(path));
        if (Number.isInteger(value) && !Number.isSafeInteger(value)) return invalid("UNSAFE_INTEGER", pointer(path));
        return { kind: "scalar", value: new WireNumber(value, lexicalInteger(match[0])) };
    }

    private readString(): string {
        const start = this.offset++;
        while (this.offset < this.text.length) {
            const c = this.text[this.offset++];
            if (c === "\\") {
                this.offset++;
            } else if (c === '"') {
                let value: string;
                try {
                    value = JSON.parse(this.text.slice(start, this.offset)) as string;
                } catch {
                    return invalid("INVALID_JSON");
                }
                for (const character of value) {
                    const point = character.codePointAt(0)!;
                    if (point >= 0xd800 && point <= 0xdfff) return invalid("INVALID_UNICODE");
                }
                return value;
            }
        }
        return invalid("INVALID_JSON");
    }
}

type ObjectFrame = { kind: "object"; value: JsonObject; path?: Route;
    state: "optional-key" | "key" | "colon" | "value" | "separator"; member: string; keyIndex: number };
type ArrayFrame = { kind: "array"; value: Json[]; path?: Route; state: "optional-value" | "value" | "separator" };
type Frame = ObjectFrame | ArrayFrame;

function startValue(token: Token, path: Route | undefined, frames: Frame[]): Json {
    switch (token.kind) {
        case "scalar":
            if (typeof token.value === "string" && token.value.includes("\0")) invalid("JSONB_TEXT_NUL", pointer(path));
            return token.value;
        case "{": {
            const value: JsonObject = Object.create(null) as JsonObject;
            frames.push({ kind: "object", value, path, state: "optional-key", member: "", keyIndex: 0 });
            return value;
        }
        case "[": {
            const value: Json[] = [];
            frames.push({ kind: "array", value, path, state: "optional-value" });
            return value;
        }
        default: return invalid("INVALID_JSON");
    }
}

function readObjectToken(lexer: Lexer, frame: ObjectFrame, frames: Frame[]): void {
    if (frame.state === "value") {
        const path = field(frame.path, frame.member);
        frame.state = "separator";
        frame.value[frame.member] = startValue(lexer.next(path), path, frames);
        return;
    }
    const token = lexer.next(frame.path);
    if (frame.state === "colon") {
        if (token.kind !== ":") invalid("INVALID_JSON");
        frame.state = "value";
        return;
    }
    if (frame.state === "separator") {
        if (token.kind === "}") frames.pop();
        else if (token.kind === ",") frame.state = "key";
        else invalid("INVALID_JSON");
        return;
    }
    if (token.kind === "}" && frame.state === "optional-key") {
        frames.pop();
        return;
    }
    if (token.kind !== "scalar" || typeof token.value !== "string") return invalid("INVALID_JSON");
    const name = token.value;
    if (name.includes("\0")) {
        const parent = pointer(frame.path);
        const details = { reason: "JSONB_TEXT_NUL", pointer: parent };
        // An ordinal belongs only to the actual object, never its ancestor.
        fail("INVALID_ENVELOPE", completeRoute(frame.path) ? { ...details, key_index: frame.keyIndex } : details);
    }
    if (Object.hasOwn(frame.value, name)) invalid("DUPLICATE_MEMBER", pointer(frame.path));
    frame.member = name;
    frame.keyIndex++;
    frame.state = "colon";
}

function readArrayToken(lexer: Lexer, frame: ArrayFrame, frames: Frame[]): void {
    const path = { parent: frame.path, part: String(frame.value.length) };
    const token = lexer.next(path);
    if (frame.state === "separator") {
        if (token.kind === "]") frames.pop();
        else if (token.kind === ",") frame.state = "value";
        else invalid("INVALID_JSON");
    } else if (frame.state === "optional-value" && token.kind === "]") {
        frames.pop();
    } else {
        frame.state = "separator";
        frame.value.push(startValue(token, path, frames));
    }
}

// Decode bytes before parsing, including duplicate-key and Unicode checks.
// Explicit frames keep valid nesting independent of the JavaScript call stack.
export function parse(raw: Uint8Array): Json {
    if (raw.byteLength > MAX_ENVELOPE_BYTES) fail("LIMIT_EXCEEDED");
    let text: string;
    try {
        text = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(raw);
    } catch {
        return invalid("INVALID_UNICODE");
    }
    const lexer = new Lexer(text);
    const frames: Frame[] = [];
    const result = startValue(lexer.next(), undefined, frames);
    while (frames.length) {
        const top = frames[frames.length - 1];
        if (top.kind === "object") readObjectToken(lexer, top, frames);
        else readArrayToken(lexer, top, frames);
    }
    if (lexer.next().kind !== "end") invalid("INVALID_JSON");
    return result;
}

type Part = { literal: string } | { value: Json };

export async function encode(value: Json): Promise<Encoded> {
    const output: string[] = [];
    const pending: Part[] = [{ value }];
    while (pending.length) {
        const part = pending.pop()!;
        if ("literal" in part) {
            output.push(part.literal);
            continue;
        }
        const item = part.value;
        if (Array.isArray(item)) {
            output.push("[");
            pending.push({ literal: "]" });
            for (let i = item.length - 1; i >= 0; i--) {
                pending.push({ value: item[i] });
                if (i > 0) pending.push({ literal: "," });
            }
        } else if (isObject(item)) {
            output.push("{");
            const names = Object.keys(item).sort();
            pending.push({ literal: "}" });
            for (let i = names.length - 1; i >= 0; i--) {
                pending.push({ value: item[names[i]] }, { literal: ":" }, { value: names[i] });
                if (i > 0) pending.push({ literal: "," });
            }
        } else {
            output.push(JSON.stringify(item instanceof WireNumber ? item.value : item));
        }
    }
    const canonical = new TextEncoder().encode(output.join(""));
    const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", canonical));
    const sha256 = Array.from(digest, byte => byte.toString(16).padStart(2, "0")).join("");
    return { canonical, sha256 };
}

export function canonicalize(raw: Uint8Array): Promise<Result<Encoded>> {
    return attempt(() => encode(parse(raw)));
}
