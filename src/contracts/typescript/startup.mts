// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { attempt, invalid, isObject, parse, WireNumber } from "./json-profile.mjs";
import type { Json, JsonObject, Result } from "./json-profile.mjs";
import { asUUID, nonempty, object } from "./shape.mjs";

const httpsURL = /^https:\/\/(?:[A-Za-z0-9._-]+|\[[A-Fa-f0-9:.]*:[A-Fa-f0-9:.]*\])(?::([0-9]+))?\/?$/;
const loopbackURL = /^http:\/\/(?:127\.0\.0\.1|\[::1\]|localhost):([0-9]+)\/?$/;

function validPort(text: string): boolean {
    const number = Number(text);
    return Number.isInteger(number) && number >= 1 && number <= 65535;
}

function httpsOrigin(value: unknown): value is string {
    if (typeof value !== "string") return false;
    const matched = httpsURL.exec(value);
    if (!matched || matched[0] !== value || matched[1] !== undefined && !validPort(matched[1])) return false;
    if (value.startsWith("https://[")) {
        try {
            // Validate IPv6 presentation without resolving the host.
            new URL(value);
        } catch {
            return false;
        }
    }
    return true;
}

function loopbackOrigin(value: unknown): value is string {
    if (typeof value !== "string") return false;
    const matched = loopbackURL.exec(value);
    return matched !== null && matched[0] === value && validPort(matched[1]);
}

function windowsAbsolute(value: unknown): value is string {
    if (typeof value !== "string") return false;
    const path = value.replaceAll("\\", "/");
    if (/^[A-Za-z]:\//.test(path)) return true;
    if (!path.startsWith("//")) return false;
    const [host, share] = path.slice(2).split("/", 2);
    return Boolean(host && host !== "." && host !== ".." && host !== "?"
        && share && share !== "." && share !== "..");
}

function startupRoot(raw: Uint8Array, version: string, required: readonly string[], optional: readonly string[] = []): JsonObject {
    const value = object(parse(raw), "", required, optional);
    if (value.schema_version !== version) invalid("INVALID_VALUE", "/schema_version");
    return value;
}

function startupInt(value: Json, min: number, max: number, path: string): number {
    if (!(value instanceof WireNumber) || !value.integer || value.value < min || value.value > max) {
        return invalid("INVALID_VALUE", path);
    }
    return value.value;
}

type Listener = Readonly<{ host: string; port: number }>;
type NasTrust = Readonly<{ kind: "tls"; certificate_ref: string; private_key_ref: string }>
    | Readonly<{ kind: "trusted_proxy"; proxy_origin: string; proxy_identity_ref: string }>;

export interface NasBoot {
    readonly schema_version: "NasBoot/1";
    readonly deployment_id: string;
    readonly public_origin: string;
    readonly listener: Listener;
    readonly trust: NasTrust;
    readonly owner_credential_ref: string;
    readonly postgres_ref: string;
    readonly archive_root: string;
    readonly staging_root: string;
    readonly working_root: string;
    readonly coverageIntervalSeconds: number;
}

function listener(value: Json): Listener {
    const fields = object(value, "/listener", ["host", "port"]);
    return Object.freeze({ host: nonempty(fields.host, "/listener/host"), port: startupInt(fields.port, 1, 65535, "/listener/port") });
}

function nasTrust(value: Json): NasTrust {
    if (!isObject(value)) return invalid("INVALID_VALUE", "/trust");
    if (value.kind === "tls") {
        object(value, "/trust", ["kind", "certificate_ref", "private_key_ref"]);
        return Object.freeze({ kind: "tls", certificate_ref: nonempty(value.certificate_ref, "/trust/certificate_ref"),
            private_key_ref: nonempty(value.private_key_ref, "/trust/private_key_ref") });
    }
    if (value.kind === "trusted_proxy") {
        object(value, "/trust", ["kind", "proxy_origin", "proxy_identity_ref"]);
        if (!httpsOrigin(value.proxy_origin)) return invalid("INVALID_VALUE", "/trust/proxy_origin");
        return Object.freeze({ kind: "trusted_proxy", proxy_origin: value.proxy_origin,
            proxy_identity_ref: nonempty(value.proxy_identity_ref, "/trust/proxy_identity_ref") });
    }
    return invalid("INVALID_VALUE", "/trust/kind");
}

function coverageInterval(m: JsonObject): number {
    if (!Object.hasOwn(m, "coverage_timer")) return 1;
    const timer = object(m.coverage_timer, "/coverage_timer", [], ["interval_seconds"]);
    if (!Object.hasOwn(timer, "interval_seconds")) return 1;
    return startupInt(timer.interval_seconds, 1, 10, "/coverage_timer/interval_seconds");
}

function posixRoot(value: unknown, path: string): string {
    return typeof value === "string" && value.startsWith("/") ? value : invalid("INVALID_VALUE", path);
}

export function decodeNasBoot(raw: Uint8Array): Promise<Result<NasBoot>> {
    return attempt(() => {
        const version = "NasBoot/1";
        const m = startupRoot(raw, version, ["schema_version", "deployment_id", "public_origin", "listener", "trust",
            "owner_credential_ref", "postgres_ref", "archive_root", "staging_root", "working_root"], ["coverage_timer"]);
        const deployment_id = asUUID(m.deployment_id, "/deployment_id");
        if (!httpsOrigin(m.public_origin)) return invalid("INVALID_VALUE", "/public_origin");
        return Object.freeze({
            schema_version: version, deployment_id, public_origin: m.public_origin, listener: listener(m.listener),
            trust: nasTrust(m.trust), owner_credential_ref: nonempty(m.owner_credential_ref, "/owner_credential_ref"),
            postgres_ref: nonempty(m.postgres_ref, "/postgres_ref"), archive_root: posixRoot(m.archive_root, "/archive_root"),
            staging_root: posixRoot(m.staging_root, "/staging_root"), working_root: posixRoot(m.working_root, "/working_root"),
            coverageIntervalSeconds: coverageInterval(m),
        });
    });
}

type Authority = Readonly<{ incarnation: string; origin: string }>;
type AgentTrust = Readonly<{ kind: "pin"; certificate_sha256: string }>;
type Enrollment = Readonly<{ kind: "unpaired" }>
    | Readonly<{ kind: "paired"; nas_authority: Authority; trust: AgentTrust; device_credential_ref: string }>;
type Provider = Readonly<{ kind: "user_bound"; provider_ref: string }>;
export interface AgentBoot {
    readonly schema_version: "AgentBoot/1";
    readonly state_location: string;
    readonly management_origin: string;
    readonly credential_provider: Provider;
    readonly enrollment: Enrollment;
}

function readEnrollment(value: Json): Enrollment {
    const path = "/enrollment";
    if (!isObject(value)) return invalid("INVALID_VALUE", path);
    if (value.kind === "unpaired") {
        object(value, path, ["kind"]);
        return Object.freeze({ kind: "unpaired" });
    }
    if (value.kind !== "paired") return invalid("INVALID_VALUE", path + "/kind");
    object(value, path, ["kind", "nas_authority", "trust", "device_credential_ref"]);
    const authority = object(value.nas_authority, path + "/nas_authority", ["incarnation", "origin"]);
    const incarnation = asUUID(authority.incarnation, path + "/nas_authority/incarnation");
    if (!httpsOrigin(authority.origin)) return invalid("INVALID_VALUE", path + "/nas_authority/origin");
    const trust = object(value.trust, path + "/trust", ["kind", "certificate_sha256"]);
    if (trust.kind !== "pin") return invalid("INVALID_VALUE", path + "/trust/kind");
    const pin = trust.certificate_sha256;
    if (typeof pin !== "string" || pin.length !== 64 || !/^[0-9a-f]{64}$/.test(pin)) {
        return invalid("INVALID_VALUE", path + "/trust/certificate_sha256");
    }
    return Object.freeze({ kind: "paired", nas_authority: Object.freeze({ incarnation, origin: authority.origin }),
        trust: Object.freeze({ kind: "pin", certificate_sha256: pin }),
        device_credential_ref: nonempty(value.device_credential_ref, path + "/device_credential_ref") });
}

export function decodeAgentBoot(raw: Uint8Array): Promise<Result<AgentBoot>> {
    return attempt(() => {
        const version = "AgentBoot/1";
        const m = startupRoot(raw, version, ["schema_version", "state_location", "management_origin", "credential_provider", "enrollment"]);
        if (!windowsAbsolute(m.state_location)) return invalid("INVALID_VALUE", "/state_location");
        if (!loopbackOrigin(m.management_origin)) return invalid("INVALID_VALUE", "/management_origin");
        const provider = object(m.credential_provider, "/credential_provider", ["kind", "provider_ref"]);
        if (provider.kind !== "user_bound") return invalid("INVALID_VALUE", "/credential_provider/kind");
        const credential_provider: Provider = Object.freeze({ kind: "user_bound",
            provider_ref: nonempty(provider.provider_ref, "/credential_provider/provider_ref") });
        return Object.freeze({ schema_version: version, state_location: m.state_location, management_origin: m.management_origin,
            credential_provider, enrollment: readEnrollment(m.enrollment) });
    });
}

const onlineActions = new Set(["search", "folder_history", "list_versions", "read_version", "submit_file",
    "policy_preview", "policy_confirm", "register_reference", "resolve_conflict"]);
const localActions = new Set(["onboarding", "local_preview", "local_draft", "local_control"]);

export interface WebCapabilities {
    readonly schema_version: "WebCapabilities/1";
    readonly mode: "nas_online" | "local_agent";
    readonly origin_family: "https_same_origin" | "loopback_same_origin";
    readonly actions: readonly string[];
}

function readActions(value: Json, allowed: ReadonlySet<string>): readonly string[] {
    if (!Array.isArray(value) || value.length > allowed.size) return invalid("INVALID_VALUE", "/actions");
    const selected = new Set<string>();
    for (const [i, action] of value.entries()) {
        if (typeof action !== "string" || !allowed.has(action) || selected.has(action)) {
            return invalid("INVALID_VALUE", "/actions/" + i);
        }
        selected.add(action);
    }
    return Object.freeze(Array.from(selected));
}

// The composition root supplies the authenticated delivery origin. Valid
// capability values do not grant any of the advertised actions.
export function decodeWebCapabilities(raw: Uint8Array, authenticatedOrigin: string): Promise<Result<WebCapabilities>> {
    return attempt(() => {
        const version = "WebCapabilities/1";
        const m = startupRoot(raw, version, ["schema_version", "mode", "origin_family", "actions"]);
        const mode = m.mode;
        if (mode !== "nas_online" && mode !== "local_agent") return invalid("INVALID_VALUE", "/mode");
        const online = mode === "nas_online";
        const family = online ? "https_same_origin" : "loopback_same_origin";
        if (m.origin_family !== family || !(online ? httpsOrigin(authenticatedOrigin) : loopbackOrigin(authenticatedOrigin))) {
            return invalid("INVALID_VALUE", "/origin_family");
        }
        return Object.freeze({ schema_version: version, mode, origin_family: family, actions: readActions(m.actions, online ? onlineActions : localActions) });
    });
}
