// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

const startupFixture = `{"design_revision":"317dfd5e3f6013c0b4316ef6efa7c15bf2a12f74","fixture_version":"REG-01-startup/1","neutral":{"earlier":{"matched":true,"minimum":4,"ref":{"item_id":"00000000-0000-4000-8000-000000000025","revision_id":"00000000-0000-4000-8000-000000000026"}},"expected_command_count":0,"expected_schedule_count":0,"input_utf8_base64":"NQ==","later":{"matched":false,"minimum":6,"ref":{"item_id":"00000000-0000-4000-8000-000000000025","revision_id":"00000000-0000-4000-8000-000000000027"}}},"private_marker":"SYNTHETIC_DO_NOT_EMIT_24","vectors":[{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-default-omitted","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-default-empty","input":{"archive_root":"/archive","coverage_timer":{},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-min-interval","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":1},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":10},"id":"nas-max-interval","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":10},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":true,"interval_seconds":1},"id":"nas-trusted-proxy","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"kind":"trusted_proxy","proxy_identity_ref":"opaque-proxy","proxy_origin":"https://proxy.example.invalid"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-zero","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":0},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-too-large","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":11},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer","reason":"INVALID_VALUE"},"id":"nas-timer-null","input":{"archive_root":"/archive","coverage_timer":null,"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-null-interval","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":null},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer/interval_seconds","reason":"INVALID_VALUE"},"id":"nas-timer-fractional","input":{"archive_root":"/archive","coverage_timer":{"interval_seconds":1.5},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/coverage_timer","reason":"UNKNOWN_MEMBER"},"id":"nas-timer-unknown-field","input":{"archive_root":"/archive","coverage_timer":{"SYNTHETIC_DO_NOT_EMIT_24":"opaque","interval_seconds":2},"deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/trust/private_key_ref","reason":"REQUIRED_MEMBER"},"id":"nas-tls-missing-key","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-cert","kind":"tls"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/trust/proxy_identity_ref","reason":"REQUIRED_MEMBER"},"id":"nas-proxy-missing-identity","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"kind":"trusted_proxy","proxy_origin":"https://proxy.example.invalid"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/trust","reason":"UNKNOWN_MEMBER"},"id":"nas-mixed-trust","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key","proxy_origin":"https://proxy.example.invalid"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/archive_root","reason":"INVALID_VALUE"},"id":"nas-relative-root","input":{"archive_root":"relative","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/listener/port","reason":"INVALID_VALUE"},"id":"nas-invalid-port","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"localhost","port":65536},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/owner_credential_ref","reason":"INVALID_VALUE"},"id":"nas-secret-object","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":{"value":"SYNTHETIC_DO_NOT_EMIT_24"},"postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-userinfo","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://SYNTHETIC_DO_NOT_EMIT_24@nas.example.invalid","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-path","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid/private-pass","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-query","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid?","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/public_origin","reason":"INVALID_VALUE"},"id":"nas-origin-fragment","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid#","schema_version":"NasBoot/1","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"NasBoot/1","expected":{"accepted":false,"pointer":"/schema_version","reason":"INVALID_VALUE"},"id":"nas-wrong-version","input":{"archive_root":"/archive","deployment_id":"00000000-0000-4000-8000-000000000021","listener":{"host":"127.0.0.1","port":443},"owner_credential_ref":"opaque-owner","postgres_ref":"opaque-db","public_origin":"https://nas.example.invalid","schema_version":"NasBoot/2","staging_root":"/stage","trust":{"certificate_ref":"opaque-nas-cert","kind":"tls","private_key_ref":"opaque-nas-key"},"working_root":"/work"}},{"contract":"AgentBoot/1","expected":{"accepted":true},"id":"agent-unpaired","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":true},"id":"agent-paired-offline","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"device_credential_ref":"opaque-device","kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000022","origin":"https://unreachable.example.invalid"},"trust":{"certificate_sha256":"5555555555555555555555555555555555555555555555555555555555555555","kind":"pin"}},"management_origin":"http://[::1]:65535","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":true},"id":"agent-absolute-unc","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"\\\\test-host\\private-share\\state"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/enrollment/device_credential_ref","reason":"REQUIRED_MEMBER"},"id":"agent-missing-device-ref","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000022","origin":"https://unreachable.example.invalid"},"trust":{"certificate_sha256":"5555555555555555555555555555555555555555555555555555555555555555","kind":"pin"}},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/enrollment","reason":"UNKNOWN_MEMBER"},"id":"agent-mixed-enrollment","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"device_credential_ref":"SYNTHETIC_DO_NOT_EMIT_24","kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/management_origin","reason":"INVALID_VALUE"},"id":"agent-remote-management","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://nas.example.invalid:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/management_origin","reason":"INVALID_VALUE"},"id":"agent-implicit-port","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://localhost","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/management_origin","reason":"INVALID_VALUE"},"id":"agent-zero-port","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:0","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/state_location","reason":"INVALID_VALUE"},"id":"agent-relative-state","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:private-state"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/enrollment/trust/certificate_sha256","reason":"INVALID_VALUE"},"id":"agent-invalid-pin","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"device_credential_ref":"opaque-device","kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000022","origin":"https://unreachable.example.invalid"},"trust":{"certificate_sha256":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","kind":"pin"}},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/credential_provider/kind","reason":"INVALID_VALUE"},"id":"agent-provider-kind","input":{"credential_provider":{"kind":"machine_bound","provider_ref":"SYNTHETIC_DO_NOT_EMIT_24"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State"}},{"contract":"AgentBoot/1","expected":{"accepted":false,"pointer":"/schema_version","reason":"INVALID_VALUE"},"id":"agent-wrong-version","input":{"credential_provider":{"kind":"user_bound","provider_ref":"opaque-provider"},"enrollment":{"kind":"unpaired"},"management_origin":"http://127.0.0.1:5137","schema_version":"AgentBoot/2","state_location":"C:\\Neutral\\State"}},{"contract":"WebCapabilities/1","expected":{"accepted":true,"authenticated_origin":"https://nas.example.invalid"},"id":"web-nas-online","input":{"actions":["search","list_versions"],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":true,"authenticated_origin":"https://nas.example.invalid"},"id":"web-nas-empty","input":{"actions":[],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":true,"authenticated_origin":"http://localhost:65535"},"id":"web-local","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/actions/1","reason":"INVALID_VALUE"},"id":"web-local-nas-control","input":{"actions":["local_preview","policy_confirm"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/actions/1","reason":"INVALID_VALUE"},"id":"web-duplicate-actions","input":{"actions":["local_preview","local_preview"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"https://nas.example.invalid","pointer":"/actions/0","reason":"INVALID_VALUE"},"id":"web-unknown-action","input":{"actions":["SYNTHETIC_DO_NOT_EMIT_24"],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/origin_family","reason":"INVALID_VALUE"},"id":"web-wrong-family","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"local_agent","origin_family":"https_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"https://nas.example.invalid","external_origin_check":true,"pointer":"/origin_family","reason":"INVALID_VALUE"},"id":"web-wrong-authenticated-origin","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"local_agent","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"http://localhost:65535","pointer":"/mode","reason":"INVALID_VALUE"},"id":"web-bad-mode","input":{"actions":["onboarding","local_preview","local_draft","local_control"],"mode":"SYNTHETIC_DO_NOT_EMIT_24","origin_family":"loopback_same_origin","schema_version":"WebCapabilities/1"}},{"contract":"WebCapabilities/1","expected":{"accepted":false,"authenticated_origin":"https://nas.example.invalid","pointer":"/schema_version","reason":"INVALID_VALUE"},"id":"web-wrong-version","input":{"actions":["search","list_versions"],"mode":"nas_online","origin_family":"https_same_origin","schema_version":"WebCapabilities/2"}}]}`

type startupCases struct {
	PrivateMarker string `json:"private_marker"`
	Vectors       []struct {
		ID, Contract string
		Input        json.RawMessage
		Expected     struct {
			Accepted        bool
			Pointer, Reason string
			Interval        int    `json:"interval_seconds"`
			Origin          string `json:"authenticated_origin"`
		}
	}
	Neutral struct {
		Payload       string `json:"input_utf8_base64"`
		Earlier       neutralFixtureDefinition
		Later         neutralFixtureDefinition
		CommandCount  int `json:"expected_command_count"`
		ScheduleCount int `json:"expected_schedule_count"`
	}
}

type neutralFixtureDefinition struct {
	Ref struct {
		Item     string `json:"item_id"`
		Revision string `json:"revision_id"`
	}
	Minimum int
	Matched bool
}

func readStartupCases(t *testing.T) startupCases {
	t.Helper()
	var fixtures startupCases
	if err := json.Unmarshal([]byte(startupFixture), &fixtures); err != nil || len(fixtures.Vectors) != 44 {
		t.Fatal("invalid startup fixture projection")
	}
	return fixtures
}

func TestStartupValueContracts(t *testing.T) {
	fixtures := readStartupCases(t)
	for _, sample := range fixtures.Vectors {
		t.Run(sample.ID, func(t *testing.T) {
			var issue *Failure
			switch sample.Contract {
			case "NasBoot/1":
				view, failure := DecodeNasBoot(sample.Input)
				issue = failure
				if issue == nil && view.CoverageIntervalSeconds != sample.Expected.Interval {
					t.Fatalf("coverage interval = %d, want %d", view.CoverageIntervalSeconds, sample.Expected.Interval)
				}
			case "AgentBoot/1":
				view, failure := DecodeAgentBoot(sample.Input)
				issue = failure
				if issue == nil && sample.ID == "agent-paired-offline" && view.Enrollment.Kind != "paired" {
					t.Fatal("paired offline view lost its enrollment")
				}
			case "WebCapabilities/1":
				view, failure := DecodeWebCapabilities(sample.Input, sample.Expected.Origin)
				issue = failure
				if issue == nil && sample.ID == "web-local" {
					actions := view.Actions()
					if len(actions) != 4 || actions[0] != "onboarding" {
						t.Fatal("unexpected local actions")
					}
					actions[0] = "policy_confirm"
					if view.Actions()[0] != "onboarding" {
						t.Fatal("caller mutated the capability view")
					}
				}
			default:
				t.Fatal("unrecognized startup fixture contract")
			}
			if sample.Expected.Accepted {
				if issue != nil {
					t.Fatalf("startup rejected: %#v", issue)
				}
				return
			}
			if issue == nil || issue.Code != "INVALID_ENVELOPE" || issue.Details.Pointer != sample.Expected.Pointer ||
				issue.Details.Reason != sample.Expected.Reason {
				t.Fatalf("unexpected startup diagnostic: %#v", issue)
			}
			raw, err := json.Marshal(issue)
			if err != nil || strings.Contains(string(raw), fixtures.PrivateMarker) {
				t.Fatal("startup diagnostic leaked input")
			}
			received, _, failure := DecodeRegisteredError(raw)
			if failure != nil || received.Details.Pointer != sample.Expected.Pointer {
				t.Fatal("startup diagnostic did not round-trip")
			}
		})
	}
}

type recordingNeutralReader struct {
	definitions         map[ExactRef]NeutralDefinition
	history             map[ExactRef]NeutralOutcome
	definitionsRead     []ExactRef
	historyRead         []ExactRef
	commands, schedules int
}

func (r *recordingNeutralReader) ReadDefinition(ref ExactRef) (NeutralDefinition, bool) {
	r.definitionsRead = append(r.definitionsRead, ref)
	value, found := r.definitions[ref]
	return value, found
}
func (r *recordingNeutralReader) ReadOutcome(ref ExactRef) (NeutralOutcome, bool) {
	r.historyRead = append(r.historyRead, ref)
	value, found := r.history[ref]
	return value, found
}
func (r *recordingNeutralReader) Dispatch() { r.commands++ }
func (r *recordingNeutralReader) Schedule() { r.schedules++ }

func TestNeutralFixtureReadBoundary(t *testing.T) {
	f := readStartupCases(t).Neutral
	raw, err := base64.StdEncoding.DecodeString(f.Payload)
	if err != nil || !bytes.Equal(raw, []byte("5")) {
		t.Fatal("invalid pinned neutral bytes")
	}
	first := ExactRef{ItemID: f.Earlier.Ref.Item, RevisionID: f.Earlier.Ref.Revision}
	later := ExactRef{ItemID: f.Later.Ref.Item, RevisionID: f.Later.Ref.Revision}
	store := &recordingNeutralReader{definitions: map[ExactRef]NeutralDefinition{
		first: {SchemaVersion: "NeutralFixtureDefinition/1", Ref: first, Minimum: f.Earlier.Minimum},
		later: {SchemaVersion: "NeutralFixtureDefinition/1", Ref: later, Minimum: f.Later.Minimum},
	}, history: make(map[ExactRef]NeutralOutcome)}
	earlier, issue := ReadNeutralFixture(raw, first, store)
	if issue != nil || earlier.Matched != f.Earlier.Matched || earlier.Definition != first {
		t.Fatalf("earlier fixture: %#v", issue)
	}
	newer, issue := ReadNeutralFixture(raw, later, store)
	if issue != nil || newer.Matched != f.Later.Matched || newer.Definition != later {
		t.Fatalf("later fixture: %#v", issue)
	}
	if earlier.SchemaVersion != "NeutralFixtureOutcome/1" || newer.SchemaVersion != "NeutralFixtureOutcome/1" ||
		!bytes.Equal(earlier.InputBytes(), raw) || !bytes.Equal(newer.InputBytes(), raw) {
		t.Fatal("fixture changed the version or source bytes")
	}
	// Supply two existing recorded results through a read-only test double.
	store.history[first], store.history[later] = earlier, newer
	raw[0] = '6'
	replay, issue := ReadNeutralOutcome(first, store)
	if issue != nil || replay.Definition != first || !replay.Matched || !bytes.Equal(replay.InputBytes(), []byte("5")) {
		t.Fatal("earlier pinned result was not independently retrievable")
	}
	replay.InputBytes()[0] = '9'
	latest, issue := ReadNeutralOutcome(later, store)
	if issue != nil || latest.Definition != later || latest.Matched || !bytes.Equal(latest.InputBytes(), []byte("5")) {
		t.Fatal("later result was not independently retrievable")
	}
	if _, issue = ReadNeutralFixture([]byte("5\n"), first, store); issue == nil || issue.Code != "INVALID_ENVELOPE" {
		t.Fatal("fixture consumer accepted unpinned bytes")
	}
	missing := ExactRef{ItemID: first.ItemID, RevisionID: "00000000-0000-4000-8000-000000000028"}
	if _, issue = ReadNeutralOutcome(missing, store); issue == nil || issue.Code != "ITEM_NOT_FOUND" {
		t.Fatal("missing history silently substituted")
	}
	if len(store.definitionsRead) != 2 || store.definitionsRead[0] != first || store.definitionsRead[1] != later ||
		len(store.historyRead) != 3 || store.historyRead[0] != first || store.historyRead[1] != later || store.historyRead[2] != missing ||
		store.commands != f.CommandCount || store.schedules != f.ScheduleCount {
		t.Fatal("unexpected read or privileged call")
	}
}
