// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

const neutralDefinitionVersion = "NeutralFixtureDefinition/1"
const neutralOutcomeVersion = "NeutralFixtureOutcome/1"
const neutralInput = "5"

// NeutralDefinition is the pinned threshold fixture, not a general rule.
type NeutralDefinition struct {
	SchemaVersion string
	Ref           ExactRef
	Minimum       int
}

type NeutralOutcome struct {
	SchemaVersion string
	Definition    ExactRef
	Matched       bool
	input         string
}

func (v NeutralOutcome) InputBytes() []byte { return []byte(v.input) }

// Only the named read is available at each consumer boundary.
type NeutralDefinitionReader interface {
	ReadDefinition(ExactRef) (NeutralDefinition, bool)
}
type NeutralOutcomeReader interface {
	ReadOutcome(ExactRef) (NeutralOutcome, bool)
}

func neutralReference(ref ExactRef) *Failure {
	if !isUUID(ref.ItemID) {
		return invalid("INVALID_VALUE", "/definition/item_id")
	}
	if !isUUID(ref.RevisionID) {
		return invalid("INVALID_VALUE", "/definition/revision_id")
	}
	return nil
}

// ReadNeutralFixture compares the one synthetic input against its selected
// pinned definition. Issuing or recording the result is outside this port.
func ReadNeutralFixture(input []byte, ref ExactRef, definitions NeutralDefinitionReader) (NeutralOutcome, *Failure) {
	if len(input) != 1 || input[0] != '5' {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "")
	}
	if p := neutralReference(ref); p != nil {
		return NeutralOutcome{}, p
	}
	if definitions == nil {
		return NeutralOutcome{}, &Failure{Code: "INTERNAL_ERROR"}
	}
	definition, found := definitions.ReadDefinition(ref)
	if !found {
		return NeutralOutcome{}, &Failure{Code: "ITEM_NOT_FOUND"}
	}
	if definition.Ref != ref {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "/definition")
	}
	if definition.SchemaVersion != neutralDefinitionVersion {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "/schema_version")
	}
	if definition.Minimum != 4 && definition.Minimum != 6 {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "/minimum")
	}
	return NeutralOutcome{SchemaVersion: neutralOutcomeVersion, Definition: ref, Matched: 5 >= definition.Minimum, input: neutralInput}, nil
}

// ReadNeutralOutcome retrieves an already recorded result by its exact
// definition. It does not evaluate that result against any newer definition.
func ReadNeutralOutcome(ref ExactRef, history NeutralOutcomeReader) (NeutralOutcome, *Failure) {
	if p := neutralReference(ref); p != nil {
		return NeutralOutcome{}, p
	}
	if history == nil {
		return NeutralOutcome{}, &Failure{Code: "INTERNAL_ERROR"}
	}
	prior, found := history.ReadOutcome(ref)
	if !found {
		return NeutralOutcome{}, &Failure{Code: "ITEM_NOT_FOUND"}
	}
	if prior.Definition != ref {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "/definition")
	}
	if prior.SchemaVersion != neutralOutcomeVersion {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "/schema_version")
	}
	if prior.input != neutralInput {
		return NeutralOutcome{}, invalid("INVALID_VALUE", "")
	}
	return prior, nil
}
