// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRegisteredDiagnosticBoundary(t *testing.T) {
	tests := []struct {
		label, reason, pointer string
		accepted               bool
	}{
		{"root", "INVALID_JSON", "", true},
		{"exact-reference", "REQUIRED_MEMBER", "/drafts/0/body/parts/0/target/revision_id", true},
		{"position", "UNSAFE_INTEGER", "/drafts/0/body/parts/0/position", true},
		{"highest-indices", "UNSAFE_INTEGER", "/drafts/999/body/parts/9999/position", true},
		{"opaque-object", "JSONB_TEXT_NUL", "/drafts/0/body/attributes", true},
		{"unknown-root", "INVALID_VALUE", "/private-customer-12345", false},
		{"opaque-value", "INVALID_VALUE", "/drafts/0/body/attributes/private-customer-12345", false},
		{"opaque-reserved-name", "INVALID_VALUE", "/drafts/0/body/attributes/owner_id", false},
		{"escaped-value", "INVALID_VALUE", "/target/private~1customer", false},
		{"numeric-root", "INVALID_VALUE", "/123456", false},
		{"leading-zero", "INVALID_VALUE", "/drafts/01/body", false},
		{"oversized-index", "INVALID_VALUE", "/drafts/1000/body", false},
		{"wrong-context", "INVALID_VALUE", "/origin/42", false},
		{"line-break", "INVALID_VALUE", "/incarnation\n", false},
		{"unknown-reason", "PRIVATE_CUSTOMER_12345", "/origin", false},
		{"status-is-not-reason", "LIMIT_EXCEEDED", "", false},
	}
	for _, test := range tests {
		t.Run(test.label, func(t *testing.T) {
			details := map[string]any{"reason": test.reason, "pointer": test.pointer}
			if test.label == "opaque-object" {
				details["key_index"] = 0
			}
			raw, err := json.Marshal(map[string]any{"code": "INVALID_ENVELOPE", "operation_id": nil, "retryable": false, "details": details})
			if err != nil {
				t.Fatal(err)
			}
			value, encoded, failure := DecodeRegisteredError(raw)
			if test.accepted {
				if failure != nil || value.Details.Reason != test.reason || value.Details.Pointer != test.pointer {
					t.Fatal("approved diagnostic did not round-trip")
				}
				if test.label == "opaque-object" && (value.Details.KeyIndex == nil || *value.Details.KeyIndex != 0) {
					t.Fatal("safe key index was not preserved")
				}
				return
			}
			if failure == nil {
				t.Fatal("untrusted diagnostic was accepted")
			}
			diagnostic, err := json.Marshal(failure)
			if err != nil || value.Code != "" || len(encoded.Canonical) != 0 || failure.Code != "INVALID_ENVELOPE" ||
				failure.Details.Reason != "INVALID_VALUE" ||
				(failure.Details.Pointer != "/details/pointer" && failure.Details.Pointer != "/details/reason") ||
				bytes.Contains(diagnostic, []byte("CUSTOMER")) || bytes.Contains(diagnostic, []byte("customer")) {
				t.Fatal("rejected value was exposed instead of a fixed diagnostic")
			}
		})
	}
}
