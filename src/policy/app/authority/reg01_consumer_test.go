// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority_test

import (
	"bytes"
	"testing"

	contracts "github.com/mikeyvk/mybrain/contracts/go"
	"github.com/mikeyvk/mybrain/policy/app/authority"
)

type reg01Reader struct {
	definitions                  map[contracts.ExactRef]contracts.NeutralDefinition
	history                      map[contracts.ExactRef]contracts.NeutralOutcome
	definitionsRead, historyRead []contracts.ExactRef
}

func (r *reg01Reader) ReadDefinition(ref contracts.ExactRef) (contracts.NeutralDefinition, bool) {
	r.definitionsRead = append(r.definitionsRead, ref)
	value, ok := r.definitions[ref]
	return value, ok
}
func (r *reg01Reader) ReadOutcome(ref contracts.ExactRef) (contracts.NeutralOutcome, bool) {
	r.historyRead = append(r.historyRead, ref)
	value, ok := r.history[ref]
	return value, ok
}

func TestPolicyConsumesREG01PublicContracts(t *testing.T) {
	raw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"synthetic-device"}}`)
	original := bytes.Clone(raw)
	consumer, issue := authority.OpenREG01(raw)
	if issue != nil {
		t.Fatalf("valid paired startup rejected: %v", issue.Code)
	}
	boot := consumer.Bootstrap()
	if boot.Enrollment.Kind != "paired" || boot.Enrollment.DeviceCredentialRef != "synthetic-device" {
		t.Fatal("paired startup identity was not retained")
	}
	missing := bytes.Replace(raw, []byte(`,"device_credential_ref":"synthetic-device"`), nil, 1)
	if _, issue = authority.OpenREG01(missing); issue == nil || issue.Code != "INVALID_ENVELOPE" {
		t.Fatal("paired startup without device credential was accepted")
	}
	first := contracts.ExactRef{ItemID: "00000000-0000-4000-8000-000000000025", RevisionID: "00000000-0000-4000-8000-000000000026"}
	second := contracts.ExactRef{ItemID: first.ItemID, RevisionID: "00000000-0000-4000-8000-000000000027"}
	source := &reg01Reader{definitions: map[contracts.ExactRef]contracts.NeutralDefinition{first: {SchemaVersion: "NeutralFixtureDefinition/1", Ref: first, Minimum: 4}, second: {SchemaVersion: "NeutralFixtureDefinition/1", Ref: second, Minimum: 6}}, history: map[contracts.ExactRef]contracts.NeutralOutcome{}}
	input := []byte("5")
	earlier, issue := consumer.ReadNeutral(input, first, source)
	if issue != nil || !earlier.Matched || earlier.Definition != first {
		t.Fatal("earlier exact definition was not consumed")
	}
	later, issue := consumer.ReadNeutral(input, second, source)
	if issue != nil || later.Matched || later.Definition != second {
		t.Fatal("later exact definition was not consumed")
	}
	source.history[first] = earlier
	source.history[second] = later
	previous, issue := consumer.ReadPrevious(first, source)
	if issue != nil || previous.Definition != first || !previous.Matched || !bytes.Equal(previous.InputBytes(), input) {
		t.Fatal("historical outcome lost its original basis")
	}
	missingRef := first
	missingRef.RevisionID = "00000000-0000-4000-8000-000000000028"
	if _, issue = consumer.ReadPrevious(missingRef, source); issue == nil || issue.Code != "ITEM_NOT_FOUND" {
		t.Fatal("missing historical reference was substituted")
	}
	if len(source.definitionsRead) != 2 || len(source.historyRead) != 2 || !bytes.Equal(raw, original) || consumer.Bootstrap() != boot {
		t.Fatal("read-only contract use changed bootstrap or read boundaries")
	}
}
