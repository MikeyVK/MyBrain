// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestProducedDiagnosticRoundtrip(t *testing.T) {
	const incarnation = "00000000-0000-4000-8000-000000000011"
	const operation = "00000000-0000-4000-8000-000000000010"
	tests := []struct {
		label, drafts, reason, pointer string
		hasKeyIndex                    bool
	}{
		{"draft-boundary", "[" + strings.Repeat("{},", 999) + "{\"item_id\":\"bad\\u0000value\"}]", "JSONB_TEXT_NUL", "/drafts/999/item_id", false},
		{"draft-overflow", "[" + strings.Repeat("{},", 1000) + "{\"item_id\":\"bad\\u0000value\"}]", "JSONB_TEXT_NUL", "/drafts", false},
		{"part-boundary", "[{\"body\":{\"parts\":[" + strings.Repeat("{},", 9999) + "{\"position\":9007199254740992}]}}]", "UNSAFE_INTEGER", "/drafts/0/body/parts/9999/position", false},
		{"part-overflow", "[{\"body\":{\"parts\":[" + strings.Repeat("{},", 10000) + "{\"position\":9007199254740992}]}}]", "UNSAFE_INTEGER", "/drafts/0/body/parts", false},
		{"known-nul-key-parent", "[{\"body\":{\"attributes\":{\"bad\\u0000key\":null}}}]", "JSONB_TEXT_NUL", "/drafts/0/body/attributes", true},
		{"unknown-nul-key-parent", "[{\"body\":{\"attributes\":{\"private-probe\":{\"bad\\u0000key\":null}}}}]", "JSONB_TEXT_NUL", "/drafts/0/body/attributes", false},
		{"overflow-nul-key-parent", "[" + strings.Repeat("{},", 1000) + "{\"bad\\u0000key\":null}]", "JSONB_TEXT_NUL", "/drafts", false},
	}
	for _, test := range tests {
		t.Run(test.label, func(t *testing.T) {
			raw := []byte("{\"schema_version\":\"mybrain-storage/1\",\"incarnation\":\"" + incarnation +
				"\",\"drafts\":" + test.drafts + ",\"head_changes\":[],\"current_dependencies\":[],\"payload_plans\":[]}")
			_, failure := PutStorageOperation(raw, incarnation, operation, func(StorageOperation) { t.Fatal("invalid input dispatched") })
			if failure == nil {
				t.Fatal("invalid input did not produce a diagnostic")
			}
			serialized, err := json.Marshal(failure)
			if err != nil {
				t.Fatal(err)
			}
			read, _, problem := DecodeRegisteredError(serialized)
			if problem != nil {
				t.Fatalf("codec rejected its own diagnostic: %s", failure.Details.Pointer)
			}
			if failure.Code != "INVALID_ENVELOPE" || failure.Details.Reason != test.reason ||
				failure.Details.Pointer != test.pointer || !reflect.DeepEqual(failure, &read) {
				t.Fatalf("incorrect diagnostic: %#v", failure)
			}
			if (failure.Details.KeyIndex != nil) != test.hasKeyIndex ||
				failure.Details.KeyIndex != nil && *failure.Details.KeyIndex != 0 {
				t.Fatal("wrong key ordinal for the reported object")
			}
		})
	}
}
