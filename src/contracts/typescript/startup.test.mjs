// pgmcp:v1 id=typescript_source pv=1.0.0 pf=2zqNTFKs9CYI1WkD sf=-oVZuNta7_OKMiw4

import { test } from "node:test";
import { strictEqual, deepStrictEqual, ok } from "node:assert/strict";
import * as startup from "./startup.mjs";
import * as neutral from "./neutral.mjs";
import { decodeRegisteredError } from "./wire.mjs";

const fixtures = {"design_revision":"317dfd5e3f6013c0b4316ef6efa7c15bf2a12f74","fixture_version":"REG-01-startup/1","neutral":{"earlier":{"matched":true,"minimum":4,"ref":{"item_id":"00000000-0000-4000-8000-000000000025","revision_id":"00000000-0000-4000-8000-000000000026"}},"expected_command_count":0,"expected_schedule_count":0,"input_utf8_base64":"NQ==","later":{"matched":false,"minimum":6,"ref":{"item_id":"00000000-0000-4000-8000-000000000025","revision_id":"00000000-0000-4000-8000-000000000027"}}},"private_marker":"SYNTHETIC_DO_NOT_EMIT_24","vectors":[{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-default-omitted","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-default-empty","input":{"archive_root":"/archive","coverage_timer":{},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-min-interval","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":1},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":10},"id":"nas-max-interval","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":10},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-trusted-proxy","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"kind":"trusted_proxy","proxy_identity_ref":"opaque-proxy","proxy_origin":"https://proxy.example.invalid"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-zero","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":0},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-too-large","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":11},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer","reason":"INVALID_VALUE"},"id":"nas-timer-null","input":{"archive_root":"/archive","coverage_timer":null,"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-null-interval","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":null},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-fractional","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":1.5},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer","reason":"UNKNOWN_MEMBER"},"id":"nas-timer-unknown-field","input":{"archive_root":"/archive","coverage_timer":{"SYNTHETIC_DO_NOT_EMIT_24":"opaque","interval_seconds":2},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/trust/private_key_ref","reason":"REQUIRED_MEMBER"},"id":"nas-tls-missing-key","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-cert","kind":"tls"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/trust/proxy_identity_ref","reason":"REQUIRED_MEMBER"},"id":"nas-proxy-missing-identity","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"kind":"trusted_proxy","proxy_origin":"https://proxy.example.invalid"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/trust","reason":"UNKNOWN_MEMBER"},"id":"nas-mixed-trust","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key","proxy_origin":"https://proxy.example.invalid"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/archive_root","reason":"INVALID_VALUE"},"id":"nas-relative-root","input":{"archive_root":"relative","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/listener/port","reason":"INVALID_VALUE"},"id":"nas-invalid-port","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"localhost","port":65536},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/owner_credential_ref","reason":"INVALID_VALUE"},"id":"nas-secret-object","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":{"value":"SYNTHETIC_DO_NOT_EMIT_24"},"postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-userinfo","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://SYNTHETIC_DO_NOT_EMIT_24@nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-path","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid/private-pass","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-query","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid?","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-fragment","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid#","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/schema_version","reason":"INVALID_VALUE"},"id":"nas-wrong-version","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/2","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"AgentBoot/1","expected":{"accepted":true},"id":"agent-unpaired","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":true},"id":"agent-paired-offline","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"device_credential_ref":"opaque-device","kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000022","origin":"https://unreachable.example.invalid"},"trust":{"certificate_sha256":"5555555555555555555555555555555555555555555555555555555555555555","kind":"pin"}},"management_origin":"http://[::1]:65535","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":true},"id":"agent-absolute-unc","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"\\\\test-host\\private-share\\state"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/enrollment/device_credential_ref","reason":"REQUIRED_MEMBER"},"id":"agent-missing-device-ref","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000022","origin":"https://unreachable.example.invalid"},"trust":{"certificate_sha256":"5555555555555555555555555555555555555555555555555555555555555555","kind":"pin"}},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/enrollment","reason":"UNKNOWN_MEMBER"},"id":"agent-mixed-enrollment","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"device_credential_ref":"SYNTHETIC_DO_NOT_EMIT_24","kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/management_origin","reason":"INVALID_VALUE"},"id":"agent-remote-management","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://nas.example.invalid:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/management_origin","reason":"INVALID_VALUE"},"id":"agent-implicit-port","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://localhost","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/management_origin","reason":"INVALID_VALUE"},"id":"agent-zero-port","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:0","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/state_location","reason":"INVALID_VALUE"},"id":"agent-relative-state","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:private-state"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/enrollment/trust/certificate_sha256","reason":"INVALID_VALUE"},"id":"agent-invalid-pin","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"device_credential_ref":"opaque-device","kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000022","origin":"https://unreachable.example.invalid"},"trust":{"certificate_sha256":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","kind":"pin"}},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/credential_provider/kind","reason":"INVALID_VALUE"},"id":"agent-provider-kind","input":{"credential_provider":{"kind":"machine_bound","provider_ref":"SYNTHETIC_DO_NOT_EMIT_24"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/schema_version","reason":"INVALID_VALUE"},"id":"agent-wrong-version","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/2","state_location":"C:\\Neutral\\State"}},{"contract":"WebCapabilities/1","expected":{"accepted":true,"authenticated_origin":"https://nas.example.invalid"},"id":"web-nas-online","input":{"actions":["search","list_versions"],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":true,"authenticated_origin":"https://nas.example.invalid"},"id":"web-nas-empty","input":{"actions":[],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":true,"authenticated_origin":"http://localhost:65535"},"id":"web-local","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/actions/1","reason":"INVALID_VALUE"},"id":"web-local-nas-control","input":{"actions":["local_preview","policy_confirm"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/actions/1","reason":"INVALID_VALUE"},"id":"web-duplicate-actions","input":{"actions":["local_preview","local_preview"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"https://nas.example.invalid","pointer":"/actions/0","reason":"INVALID_VALUE"},"id":"web-unknown-action","input":{"actions":["SYNTHETIC_DO_NOT_EMIT_24"],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/origin_family","reason":"INVALID_VALUE"},"id":"web-wrong-family","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"local_agent","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"https://nas.example.invalid","external_origin_check":true,"pointer":"/origin_family","reason":"INVALID_VALUE"},"id":"web-wrong-authenticated-origin","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/mode","reason":"INVALID_VALUE"},"id":"web-bad-mode","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"SYNTHETIC_DO_NOT_EMIT_24","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"https://nas.example.invalid","pointer":"/schema_version","reason":"INVALID_VALUE"},"id":"web-wrong-version","input":{"actions":["search","list_versions"],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/2"}}]};
const encoder = new TextEncoder();
const encode = value => encoder.encode(JSON.stringify(value));

for (const { id, contract, input, expected } of fixtures.vectors) {
    test("startup value contract: " + id, async () => {
        let result;
        switch (contract) {
            case "NasBoot/1":
                result = await startup.decodeNasBoot(encode(input));
                if (result.ok) strictEqual(result.value.coverageIntervalSeconds, expected.interval_seconds);
                break;
            case "AgentBoot/1":
                result = await startup.decodeAgentBoot(encode(input));
                if (result.ok && id === "agent-paired-offline") strictEqual(result.value.enrollment.kind, "paired");
                break;
            case "WebCapabilities/1":
                result = await startup.decodeWebCapabilities(encode(input), expected.authenticated_origin);
                if (result.ok && id === "web-local") {
                    deepStrictEqual(result.value.actions, ["onboarding", "local_preview", "local_draft", "local_control"]);
                    ok(Object.isFrozen(result.value.actions));
                }
                break;
            default: throw new Error("unrecognized startup fixture");
        }
        strictEqual(result.ok, expected.accepted);
        if (!result.ok) {
            strictEqual(result.error.code, "INVALID_ENVELOPE");
            strictEqual(result.error.details.pointer, expected.pointer);
            strictEqual(result.error.details.reason, expected.reason);
            ok(!JSON.stringify(result).includes(fixtures.private_marker));
            const checked = await decodeRegisteredError(encode(result.error));
            strictEqual(checked.ok, true);
            deepStrictEqual(checked.value.contract, result.error);
        } else {
            ok(Object.isFrozen(result.value));
            if (result.value.trust) ok(Object.isFrozen(result.value.trust));
            if (result.value.enrollment) ok(Object.isFrozen(result.value.enrollment));
        }
    });
}

test("neutral fixture reads preserve both exact results without command or scheduling", () => {
    const { input_utf8_base64, earlier, later, expected_command_count, expected_schedule_count } = fixtures.neutral;
    const raw = Uint8Array.from(atob(input_utf8_base64), character => character.charCodeAt(0));
    const key = ref => ref.item_id + "/" + ref.revision_id;
    const records = new Map();
    const definitions = new Map([earlier, later].map(value => [key(value.ref), {
        schema_version: "NeutralFixtureDefinition/1", ref: value.ref, minimum: value.minimum,
    }]));
    const definitionReads = [];
    const historyReads = [];
    let commands = 0;
    let schedules = 0;
    const reader = {
        readDefinition(ref) { definitionReads.push(key(ref)); return definitions.get(key(ref)); },
        readOutcome(ref) { historyReads.push(key(ref)); return records.get(key(ref)); },
        dispatch() { commands++; },
        schedule() { schedules++; },
    };
    const first = neutral.readNeutralFixture(raw, earlier.ref, reader);
    const second = neutral.readNeutralFixture(raw, later.ref, reader);
    strictEqual(first.ok, true);
    strictEqual(second.ok, true);
    for (const [result, expected] of [[first, earlier], [second, later]]) {
        strictEqual(result.value.schema_version, "NeutralFixtureOutcome/1");
        deepStrictEqual(result.value.definition, expected.ref);
        strictEqual(result.value.matched, expected.matched);
        deepStrictEqual(result.value.inputBytes(), raw);
        ok(Object.isFrozen(result.value.definition));
        // Supply prior results through the injected read-only test double.
        records.set(key(expected.ref), result.value);
    }
    raw[0] = 54;
    const historical = neutral.readNeutralOutcome(earlier.ref, reader);
    strictEqual(historical.ok, true);
    strictEqual(historical.value.matched, true);
    deepStrictEqual(historical.value.definition, earlier.ref);
    historical.value.inputBytes()[0] = 57;
    deepStrictEqual(historical.value.inputBytes(), Uint8Array.of(53));
    const latest = neutral.readNeutralOutcome(later.ref, reader);
    strictEqual(latest.ok, true);
    strictEqual(latest.value.matched, false);
    deepStrictEqual(latest.value.definition, later.ref);
    strictEqual(neutral.readNeutralFixture(encoder.encode("5\n"), earlier.ref, reader).error.code, "INVALID_ENVELOPE");
    const missing = { ...earlier.ref, revision_id: "00000000-0000-4000-8000-000000000028" };
    strictEqual(neutral.readNeutralOutcome(missing, reader).error.code, "ITEM_NOT_FOUND");
    deepStrictEqual(definitionReads, [key(earlier.ref), key(later.ref)]);
    deepStrictEqual(historyReads, [key(earlier.ref), key(later.ref), key(missing)]);
    strictEqual(commands, expected_command_count);
    strictEqual(schedules, expected_schedule_count);
});

const neutralReads = [
    ["definition", (ref, select) => neutral.readNeutralFixture(Uint8Array.of(53), ref, {
        readDefinition(query) {
            const chosen = select(query);
            return { schema_version: "NeutralFixtureDefinition/1", ref: chosen.ref, minimum: chosen.minimum };
        },
    })],
    ["history", (ref, select) => neutral.readNeutralOutcome(ref, {
        readOutcome(query) {
            const chosen = select(query);
            return { schema_version: "NeutralFixtureOutcome/1", definition: chosen.ref, matched: chosen.matched,
                inputBytes: () => Uint8Array.of(53) };
        },
    })],
];

for (const [kind, read] of neutralReads) {
    test("neutral exact reference resists mutation: " + kind, () => {
        const { earlier, later } = fixtures.neutral;
        for (const chosen of [later, earlier]) {
            const caller = { ...earlier.ref };
            let query;
            let changed;
            const result = read(caller, value => {
                query = value;
                changed = Reflect.set(value, "revision_id", later.ref.revision_id);
                return chosen;
            });
            strictEqual(result.ok, chosen === earlier, "the reader must return the exact requested revision");
            deepStrictEqual(caller, earlier.ref, "the caller still holds its original reference");
            ok(query !== caller && Object.isFrozen(query), "the reader receives a separate frozen reference");
            strictEqual(changed, false, "the reader cannot replace the revision");
            deepStrictEqual(query, earlier.ref);
            if (result.ok) {
                deepStrictEqual(result.value.definition, earlier.ref);
                strictEqual(result.value.matched, earlier.matched);
            } else {
                strictEqual(result.error.code, "INVALID_ENVELOPE");
                deepStrictEqual(result.error.details, { reason: "INVALID_VALUE", pointer: "/definition" });
            }
        }
    });
}
