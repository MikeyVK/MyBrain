// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"bytes"
	"regexp"
	"strconv"
)

var decimalString = regexp.MustCompile("^[0-9]+$")
var lowerSHA256 = regexp.MustCompile("^[0-9a-f]{64}$")

// StorageOperation preserves the public envelope. The injected preparation
// port owns authority, referenced-record admission and all storage effects.
type StorageOperation struct {
	OperationID string
	Incarnation string
	encoded     Encoded
}

func (op StorageOperation) CanonicalBytes() []byte { return bytes.Clone(op.encoded.Canonical) }
func (op StorageOperation) SHA256() string         { return op.encoded.SHA256 }

func nullableUUID(v any) bool { return v == nil || isUUID(v) }

func array(v any, path string, limit int) (list, *Failure) {
	a, ok := v.(*list)
	if !ok {
		return nil, invalid("INVALID_VALUE", path)
	}
	if len(*a) > limit {
		return nil, invalid("INVALID_VALUE", path)
	}
	return *a, nil
}

func at(path string, index int) string { return path + "/" + strconv.Itoa(index) }

func sourceContent(v any, path string) *Failure {
	if v == nil {
		return nil
	}
	m, ok := v.(object)
	if !ok {
		return invalid("INVALID_VALUE", path)
	}
	switch m["mode"] {
	case "retained":
		if _, p := closed(v, path, "mode", "payload"); p != nil {
			return p
		}
		payload, p := closed(m["payload"], path+"/payload", "owner_item", "payload_id")
		if p != nil {
			return p
		}
		return requireUUIDs(payload, path+"/payload", "owner_item", "payload_id")
	case "reference":
		if _, p := closed(v, path, "mode", "locator"); p != nil {
			return p
		}
		if !nonempty(m["locator"]) {
			return invalid("INVALID_VALUE", path+"/locator")
		}
	default:
		return invalid("INVALID_VALUE", path+"/mode")
	}
	return nil
}

func sourceBody(v any, path string) *Failure {
	m, p := readObject(v, path, []string{"content", "parts"}, []string{"attributes"})
	if p != nil {
		return p
	}
	if p = sourceContent(m["content"], path+"/content"); p != nil {
		return p
	}
	if attribute, present := m["attributes"]; present {
		if _, ok := attribute.(object); !ok {
			return invalid("INVALID_VALUE", path+"/attributes")
		}
	}
	parts, p := array(m["parts"], path+"/parts", 10000)
	if p != nil {
		return p
	}
	positions := make(map[float64]struct{}, len(parts))
	for i, value := range parts {
		partPath := at(path+"/parts", i)
		part, p := closed(value, partPath, "position", "role", "target")
		if p != nil {
			return p
		}
		number, ok := part["position"].(wireNumber)
		if !ok || !number.integer || number.value < 0 {
			return invalid("INVALID_VALUE", partPath+"/position")
		}
		if _, duplicate := positions[number.value]; duplicate {
			return invalid("INVALID_VALUE", partPath+"/position")
		}
		positions[number.value] = struct{}{}
		if !nonempty(part["role"]) {
			return invalid("INVALID_VALUE", partPath+"/role")
		}
		if _, p = exactRef(part["target"], partPath+"/target"); p != nil {
			return p
		}
	}
	return nil
}

type sourceDraft struct{ item, revision, mode, parent string }
type selectedHead struct {
	revision string
	expected HeadCAS
}

func decodeSourceDraft(v any, path string) (sourceDraft, *Failure) {
	m, p := closed(v, path, "item_id", "role", "revision_id", "parent_revision", "contract_revision", "body", "mode")
	if p != nil {
		return sourceDraft{}, p
	}
	if p = requireUUIDs(m, path, "item_id", "revision_id"); p != nil {
		return sourceDraft{}, p
	}
	role, ok := m["role"].(string)
	if !ok || role == "" {
		return sourceDraft{}, invalid("INVALID_VALUE", path+"/role")
	}
	if role != "source" {
		return sourceDraft{}, &Failure{Code: "CONTRACT_NOT_ADMITTED"}
	}
	if p = requireUUIDs(m, path, "contract_revision"); p != nil {
		return sourceDraft{}, p
	}
	mode, ok := m["mode"].(string)
	if !ok || mode != "new_item" && mode != "linear" && mode != "branch" {
		return sourceDraft{}, invalid("INVALID_VALUE", path+"/mode")
	}
	if mode == "new_item" && m["parent_revision"] != nil || mode != "new_item" && !isUUID(m["parent_revision"]) {
		return sourceDraft{}, &Failure{Code: "INVALID_PARENT"}
	}
	if p = sourceBody(m["body"], path+"/body"); p != nil {
		return sourceDraft{}, p
	}
	parent, _ := m["parent_revision"].(string)
	return sourceDraft{m["item_id"].(string), m["revision_id"].(string), mode, parent}, nil
}

func validateSourceDrafts(drafts, heads list) *Failure {
	selections := make(map[string]selectedHead, len(heads))
	for i, head := range heads {
		path := at("/head_changes", i)
		m, p := closed(head, path, "item_id", "new_revision", "expected")
		if p != nil {
			return p
		}
		if p = requireUUIDs(m, path, "item_id", "new_revision"); p != nil {
			return p
		}
		pair, p := headPair(m["expected"], path+"/expected", "revision_id", "selection_publication", true)
		if p != nil {
			return p
		}
		item := m["item_id"].(string)
		if _, exists := selections[item]; exists {
			return invalid("INVALID_VALUE", path+"/item_id")
		}
		selections[item] = selectedHead{m["new_revision"].(string), pair}
	}
	known := make(map[string]sourceDraft, len(drafts))
	for i, draft := range drafts {
		path := at("/drafts", i)
		item, p := decodeSourceDraft(draft, path)
		if p != nil {
			return p
		}
		if _, exists := known[item.item]; exists {
			return invalid("INVALID_VALUE", path+"/item_id")
		}
		known[item.item] = item
		head, hasHead := selections[item.item]
		if item.mode == "new_item" && (!hasHead || head.revision != item.revision || head.expected.RevisionID != nil) {
			return invalid("INVALID_VALUE", path+"/mode")
		}
		if item.mode == "linear" && (!hasHead || head.revision != item.revision ||
			head.expected.RevisionID == nil || *head.expected.RevisionID != item.parent) {
			return &Failure{Code: "INVALID_PARENT"}
		}
	}
	for item, head := range selections {
		if head.expected.RevisionID == nil && known[item].mode != "new_item" {
			return invalid("INVALID_VALUE", "/head_changes")
		}
	}
	return nil
}

func validateDependencies(items list) *Failure {
	for i, value := range items {
		path := at("/current_dependencies", i)
		m, p := closed(value, path, "item_id", "expected")
		if p != nil {
			return p
		}
		if p = requireUUIDs(m, path, "item_id"); p != nil {
			return p
		}
		if _, p = headPair(m["expected"], path+"/expected", "revision_id", "selection_publication", false); p != nil {
			return p
		}
	}
	return nil
}

func validatePayloadPlans(items list) *Failure {
	for i, value := range items {
		path := at("/payload_plans", i)
		m, p := closed(value, path, "payload_id", "owner_item", "byte_length", "expected_sha256", "media_type", "codec")
		if p != nil {
			return p
		}
		if p = requireUUIDs(m, path, "payload_id", "owner_item"); p != nil {
			return p
		}
		size, ok := m["byte_length"].(string)
		if !ok || !decimalString.MatchString(size) {
			return invalid("INVALID_VALUE", path+"/byte_length")
		}
		if digest := m["expected_sha256"]; digest != nil {
			text, ok := digest.(string)
			if !ok || !lowerSHA256.MatchString(text) {
				return invalid("INVALID_VALUE", path+"/expected_sha256")
			}
		}
		if _, ok := m["media_type"].(string); !ok {
			return invalid("INVALID_VALUE", path+"/media_type")
		}
		if codec := m["codec"]; codec != nil {
			if _, ok := codec.(string); !ok {
				return invalid("INVALID_VALUE", path+"/codec")
			}
		}
	}
	return nil
}

func decodeStorage(raw []byte, incarnation, operationID string) (StorageOperation, *Failure) {
	if !isUUID(operationID) {
		return StorageOperation{}, invalid("INVALID_VALUE", "")
	}
	v, p := parse(raw)
	if p != nil {
		return StorageOperation{}, p
	}
	m, p := closed(v, "", "schema_version", "incarnation", "drafts", "head_changes", "current_dependencies", "payload_plans")
	if p != nil {
		return StorageOperation{}, p
	}
	if m["schema_version"] != "mybrain-storage/1" {
		return StorageOperation{}, invalid("INVALID_VALUE", "/schema_version")
	}
	if !isUUID(m["incarnation"]) {
		return StorageOperation{}, invalid("INVALID_VALUE", "/incarnation")
	}
	if m["incarnation"] != incarnation {
		return StorageOperation{}, &Failure{Code: "STALE_RESTORE_CONTEXT"}
	}
	var groups [4]list
	for i, key := range []string{"drafts", "head_changes", "current_dependencies", "payload_plans"} {
		groups[i], p = array(m[key], "/"+key, 1000)
		if p != nil {
			return StorageOperation{}, p
		}
	}
	if len(groups[0])+len(groups[1])+len(groups[3]) == 0 {
		return StorageOperation{}, invalid("INVALID_VALUE", "")
	}
	if p = validateSourceDrafts(groups[0], groups[1]); p != nil {
		return StorageOperation{}, p
	}
	if p = validateDependencies(groups[2]); p != nil {
		return StorageOperation{}, p
	}
	if p = validatePayloadPlans(groups[3]); p != nil {
		return StorageOperation{}, p
	}
	return StorageOperation{OperationID: operationID, Incarnation: incarnation, encoded: encode(v)}, nil
}

// PutStorageOperation is the source-draft consumer of the inherited PUT
// envelope. Other role body contracts are owned by their respective consumers.
func PutStorageOperation(raw []byte, incarnation, operationID string, prepare func(StorageOperation)) (Encoded, *Failure) {
	op, p := decodeStorage(raw, incarnation, operationID)
	if p != nil {
		if isUUID(operationID) {
			p.OperationID = &operationID
		}
		return Encoded{}, p
	}
	if prepare == nil {
		return Encoded{}, &Failure{Code: "INTERNAL_ERROR", OperationID: &operationID}
	}
	data := op.encoded
	op.encoded.Canonical = bytes.Clone(data.Canonical)
	prepare(op)
	return data, nil
}

func CompareRecordedStorage(current, recorded StorageOperation) (bool, *Failure) {
	if current.OperationID != recorded.OperationID || current.Incarnation != recorded.Incarnation {
		return false, nil
	}
	if current.SHA256() != recorded.SHA256() || !bytes.Equal(current.encoded.Canonical, recorded.encoded.Canonical) {
		id := current.OperationID
		return false, &Failure{Code: "IDEMPOTENCY_CONFLICT", OperationID: &id}
	}
	return true, nil
}
