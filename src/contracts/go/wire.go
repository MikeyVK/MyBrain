// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
)

var uuidV4 = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var errorCodes = strings.Fields("AUTH_REQUIRED SESSION_REVOKED OPERATION_NOT_AUTHORIZED ITEM_NOT_FOUND PAYLOAD_NOT_FOUND HISTORICAL_BASIS_NOT_RESTORED STALE_RELEASE_CONTEXT HEAD_CONFLICT IDEMPOTENCY_CONFLICT STALE_RESTORE_CONTEXT GRAPH_CONFLICT DESTROYED_DEPENDENCY PAYLOAD_ALREADY_READY CURSOR_INVALID SHARED_DEPENDENCY STALE_DESTRUCTION_PLAN HISTORICAL_DATA_DESTROYED LIMIT_EXCEEDED RANGE_NOT_SUPPORTED INVALID_ENVELOPE INVALID_PARENT CONTRACT_NOT_ADMITTED HASH_MISMATCH LENGTH_MISMATCH UNSUPPORTED_ERASURE_GUARANTEE UNSUPPORTED_DESTRUCTION_SCOPE INTERNAL_ERROR INSUFFICIENT_STORAGE DURABILITY_UNAVAILABLE RECONCILIATION_REQUIRED IntentMismatch")

func isUUID(v any) bool {
	s, ok := v.(string)
	return ok && uuidV4.MatchString(s)
}

func nonempty(v any) bool {
	s, ok := v.(string)
	return ok && s != ""
}

func readObject(v any, path string, required, optional []string) (object, *Failure) {
	m, ok := v.(object)
	if !ok {
		return nil, invalid("INVALID_VALUE", path)
	}
	for _, key := range required {
		if _, ok = m[key]; !ok {
			return nil, invalid("REQUIRED_MEMBER", path+"/"+key)
		}
	}
	for key := range m {
		found := false
		for _, k := range required {
			if k == key {
				found = true
				break
			}
		}
		if !found {
			for _, k := range optional {
				if k == key {
					found = true
					break
				}
			}
		}
		if !found {
			return nil, invalid("UNKNOWN_MEMBER", path)
		}
	}
	return m, nil
}

func closed(v any, path string, fields ...string) (object, *Failure) {
	return readObject(v, path, fields, nil)
}

func requireUUIDs(m object, path string, keys ...string) *Failure {
	for _, key := range keys {
		if !isUUID(m[key]) {
			return invalid("INVALID_VALUE", path+"/"+key)
		}
	}
	return nil
}

// JobIntent is the admitted immutable value. Target and Origin contain only
// the fields corresponding to their discriminant.
type JobIntent struct {
	SchemaVersion string
	Incarnation   string
	OwnerID       string
	JobID         string
	Action        string
	DestinationID string
	OfferingID    string
	Target        JobTarget
	Origin        JobOrigin
}

type JobTarget struct {
	Kind, SourceID, ParentID, Name string
}

type JobOrigin struct {
	Kind, DeviceID, RootID, EntryToken, SubmissionID string
}

type OperationKey struct{ Incarnation, OwnerID, JobID string }

func (j JobIntent) Key() OperationKey { return OperationKey{j.Incarnation, j.OwnerID, j.JobID} }

func decodeTarget(v any) (JobTarget, *Failure) {
	obj, ok := v.(object)
	if !ok {
		return JobTarget{}, invalid("INVALID_VALUE", "/target")
	}
	switch obj["kind"] {
	case "existing":
		if _, p := closed(v, "/target", "kind", "source_id"); p != nil {
			return JobTarget{}, p
		}
		if p := requireUUIDs(obj, "/target", "source_id"); p != nil {
			return JobTarget{}, p
		}
		return JobTarget{Kind: "existing", SourceID: obj["source_id"].(string)}, nil
	case "new_child":
		if _, p := closed(v, "/target", "kind", "parent_id", "name"); p != nil {
			return JobTarget{}, p
		}
		if p := requireUUIDs(obj, "/target", "parent_id"); p != nil {
			return JobTarget{}, p
		}
		if !nonempty(obj["name"]) {
			return JobTarget{}, invalid("INVALID_VALUE", "/target/name")
		}
		return JobTarget{Kind: "new_child", ParentID: obj["parent_id"].(string), Name: obj["name"].(string)}, nil
	default:
		return JobTarget{}, invalid("INVALID_VALUE", "/target/kind")
	}
}

func decodeOrigin(v any) (JobOrigin, *Failure) {
	obj, ok := v.(object)
	if !ok {
		return JobOrigin{}, invalid("INVALID_VALUE", "/origin")
	}
	switch obj["kind"] {
	case "managed":
		if _, p := closed(v, "/origin", "kind", "device_id", "root_id", "entry_token"); p != nil {
			return JobOrigin{}, p
		}
		if p := requireUUIDs(obj, "/origin", "device_id", "root_id"); p != nil {
			return JobOrigin{}, p
		}
		if !nonempty(obj["entry_token"]) {
			return JobOrigin{}, invalid("INVALID_VALUE", "/origin/entry_token")
		}
		return JobOrigin{Kind: "managed", DeviceID: obj["device_id"].(string), RootID: obj["root_id"].(string), EntryToken: obj["entry_token"].(string)}, nil
	case "manual":
		if _, p := closed(v, "/origin", "kind", "submission_id"); p != nil {
			return JobOrigin{}, p
		}
		if p := requireUUIDs(obj, "/origin", "submission_id"); p != nil {
			return JobOrigin{}, p
		}
		return JobOrigin{Kind: "manual", SubmissionID: obj["submission_id"].(string)}, nil
	default:
		return JobOrigin{}, invalid("INVALID_VALUE", "/origin/kind")
	}
}

func decodeJob(raw []byte) (JobIntent, Encoded, *Failure) {
	v, p := parse(raw)
	if p != nil {
		return JobIntent{}, Encoded{}, p
	}
	m, p := closed(v, "", "schema_version", "incarnation", "owner_id", "job_id", "action", "destination_id", "target", "offering_id", "origin")
	if p != nil {
		return JobIntent{}, Encoded{}, p
	}
	if m["schema_version"] != "JobIntent/1" {
		return JobIntent{}, Encoded{}, invalid("INVALID_VALUE", "/schema_version")
	}
	if m["action"] != "upload_file" {
		return JobIntent{}, Encoded{}, invalid("INVALID_VALUE", "/action")
	}
	if p = requireUUIDs(m, "", "incarnation", "owner_id", "job_id", "destination_id", "offering_id"); p != nil {
		return JobIntent{}, Encoded{}, p
	}
	target, p := decodeTarget(m["target"])
	if p != nil {
		return JobIntent{}, Encoded{}, p
	}
	origin, p := decodeOrigin(m["origin"])
	if p != nil {
		return JobIntent{}, Encoded{}, p
	}
	return JobIntent{SchemaVersion: m["schema_version"].(string), Incarnation: m["incarnation"].(string),
		OwnerID: m["owner_id"].(string), JobID: m["job_id"].(string), Action: m["action"].(string),
		DestinationID: m["destination_id"].(string), OfferingID: m["offering_id"].(string), Target: target, Origin: origin}, encode(v), nil
}

// DecodeAndAdmit checks the closed wire shape and restore context before
// calling the supplied command port. The port owns current authorization.
func DecodeAndAdmit(raw []byte, incarnation string, fingerprint *string, dispatch func(JobIntent)) (Encoded, *Failure) {
	job, data, p := decodeJob(raw)
	if p != nil {
		return Encoded{}, p
	}
	if job.Incarnation != incarnation {
		return Encoded{}, &Failure{Code: "STALE_RESTORE_CONTEXT"}
	}
	if fingerprint != nil && *fingerprint != "sha256:"+data.SHA256 {
		return Encoded{}, &Failure{Code: "IntentMismatch"}
	}
	if dispatch == nil {
		return Encoded{}, &Failure{Code: "INTERNAL_ERROR"}
	}
	dispatch(job)
	return data, nil
}

// CompareRecordedIntent only compares immutable intent at the same operation
// key. The owning boundary decides whether to replay after fresh authority.
func CompareRecordedIntent(raw []byte, incarnation string, recorded []byte) (bool, *Failure) {
	job, data, p := decodeJob(raw)
	if p != nil {
		return false, p
	}
	if job.Incarnation != incarnation {
		return false, &Failure{Code: "STALE_RESTORE_CONTEXT"}
	}
	old, before, p := decodeJob(recorded)
	if p != nil {
		return false, p
	}
	if old.Key() != job.Key() {
		return false, nil
	}
	if data.SHA256 != before.SHA256 || !bytes.Equal(data.Canonical, before.Canonical) {
		return false, &Failure{Code: "IntentMismatch"}
	}
	return true, nil
}

type ExactRef struct{ ItemID, RevisionID string }
type HeadCAS struct{ RevisionID, SelectionPublication *string }

func exactRef(v any, path string) (ExactRef, *Failure) {
	m, p := closed(v, path, "item_id", "revision_id")
	if p != nil {
		return ExactRef{}, p
	}
	if p = requireUUIDs(m, path, "item_id", "revision_id"); p != nil {
		return ExactRef{}, p
	}
	return ExactRef{m["item_id"].(string), m["revision_id"].(string)}, nil
}

func headPair(v any, path, revision, publication string, allowAbsent bool) (HeadCAS, *Failure) {
	m, p := closed(v, path, revision, publication)
	if p != nil {
		return HeadCAS{}, p
	}
	if m[revision] == nil && m[publication] == nil && allowAbsent {
		return HeadCAS{}, nil
	}
	if p = requireUUIDs(m, path, revision, publication); p != nil {
		return HeadCAS{}, p
	}
	r, h := m[revision].(string), m[publication].(string)
	return HeadCAS{&r, &h}, nil
}

func DecodeExactRef(raw []byte) (ExactRef, Encoded, *Failure) {
	v, p := parse(raw)
	if p != nil {
		return ExactRef{}, Encoded{}, p
	}
	ref, p := exactRef(v, "")
	if p != nil {
		return ExactRef{}, Encoded{}, p
	}
	return ref, encode(v), nil
}

func DecodeHeadCAS(raw []byte) (HeadCAS, Encoded, *Failure) {
	v, p := parse(raw)
	if p != nil {
		return HeadCAS{}, Encoded{}, p
	}
	pair, p := headPair(v, "", "expected_revision", "expected_selection_publication", true)
	if p != nil {
		return HeadCAS{}, Encoded{}, p
	}
	return pair, encode(v), nil
}

// MatchHead compares both coordinates, including the publication after an ABA
// selection of the same revision. It has no write port.
func MatchHead(expected, current HeadCAS) *Failure {
	equal := func(a, b *string) bool {
		if a == nil || b == nil {
			return a == nil && b == nil
		}
		return *a == *b
	}
	if !equal(expected.RevisionID, current.RevisionID) || !equal(expected.SelectionPublication, current.SelectionPublication) {
		return &Failure{Code: "HEAD_CONFLICT"}
	}
	return nil
}

// Only contract-owned members can appear in received diagnostics. Array
// positions are canonical decimal indices within the declared cardinalities,
// and an opaque attributes object is a terminal segment.
var diagnosticReasons = strings.Fields("DUPLICATE_MEMBER INVALID_JSON INVALID_NUMBER INVALID_UNICODE INVALID_VALUE JSONB_TEXT_NUL REQUIRED_MEMBER UNKNOWN_MEMBER UNSAFE_INTEGER")
var diagnosticShapes = strings.Fields(`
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
`)

func matchesDiagnosticSegment(value, shape string) bool {
	limit := 0
	switch shape {
	case "^":
		return len(value) == 1 && value[0] >= '0' && value[0] <= '8'
	case "#":
		limit = 3
	case "@":
		limit = 4
	default:
		return value == shape
	}
	if len(value) == 0 || len(value) > limit || len(value) > 1 && value[0] == '0' {
		return false
	}
	return strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) == -1
}

func isContractDiagnosticPointer(pointer string) bool {
	if pointer == "" {
		return true
	}
	if pointer[0] != '/' {
		return false
	}
	parts := strings.SplitN(pointer[1:], "/", 8)
	for _, shape := range diagnosticShapes {
		expected := strings.Split(shape, "/")
		if len(parts) > len(expected) {
			continue
		}
		matches := true
		for i, part := range parts {
			if !matchesDiagnosticSegment(part, expected[i]) {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}
	return false
}

func DecodeRegisteredError(raw []byte) (Failure, Encoded, *Failure) {
	v, p := parse(raw)
	if p != nil {
		return Failure{}, Encoded{}, p
	}
	m, p := closed(v, "", "code", "operation_id", "retryable", "details")
	if p != nil {
		return Failure{}, Encoded{}, p
	}
	code, ok := m["code"].(string)
	found := false
	for _, valid := range errorCodes {
		if valid == code {
			found = true
			break
		}
	}
	if !ok || !found {
		return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/code")
	}
	retryable, ok := m["retryable"].(bool)
	if !ok {
		return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/retryable")
	}
	result := Failure{Code: code, Retryable: retryable}
	if m["operation_id"] != nil {
		if !isUUID(m["operation_id"]) {
			return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/operation_id")
		}
		id := m["operation_id"].(string)
		result.OperationID = &id
	}
	details, ok := m["details"].(object)
	if !ok {
		return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/details")
	}
	if code == "INVALID_ENVELOPE" && len(details) > 0 {
		if _, p := readObject(details, "/details", []string{"reason", "pointer"}, []string{"key_index"}); p != nil {
			return Failure{}, Encoded{}, p
		}
		reason, validReason := details["reason"].(string)
		ptr, validPointer := details["pointer"].(string)
		if !validReason || !slices.Contains(diagnosticReasons, reason) {
			return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/details/reason")
		}
		if !validPointer || !isContractDiagnosticPointer(ptr) {
			return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/details/pointer")
		}
		result.Details = FailureDetails{Reason: reason, Pointer: ptr}
		if index, present := details["key_index"]; present {
			n, ok := index.(wireNumber)
			if reason != "JSONB_TEXT_NUL" || !ok || !n.integer || n.value < 0 || n.value > maxEnvelopeBytes {
				return Failure{}, Encoded{}, invalid("INVALID_VALUE", "/details/key_index")
			}
			converted := int(n.value)
			result.Details.KeyIndex = &converted
		}
	} else if len(details) != 0 {
		return Failure{}, Encoded{}, invalid("UNKNOWN_MEMBER", "/details")
	}
	return result, encode(v), nil
}
