// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const maxEnvelopeBytes = 4 * 1024 * 1024

// Encoded holds canonical UTF-8 bytes and their lowercase SHA-256 digest.
type Encoded struct {
	Canonical []byte
	SHA256    string
}

// Failure is the typed external wire error. Details carry no input text.
type Failure struct {
	Code        string         `json:"code"`
	OperationID *string        `json:"operation_id"`
	Retryable   bool           `json:"retryable"`
	Details     FailureDetails `json:"details"`
}

type FailureDetails struct {
	Reason   string
	Pointer  string
	KeyIndex *int
}

func (d FailureDetails) MarshalJSON() ([]byte, error) {
	fields := make(map[string]any)
	if d.Reason != "" {
		fields["reason"] = d.Reason
		fields["pointer"] = d.Pointer
	}
	if d.KeyIndex != nil {
		fields["key_index"] = *d.KeyIndex
	}
	return json.Marshal(fields)
}

type object = map[string]any
type list []any
type wireNumber struct {
	value   float64
	integer bool
}
type route struct {
	parent *route
	part   string
}
type frame struct {
	value         any
	path          *route
	member        string
	awaitingValue bool
	keys          int
}

var publicMembers = strings.Fields("schema_version incarnation owner_id job_id action destination_id target offering_id origin kind source_id parent_id name root_id device_id entry_token submission_id drafts head_changes current_dependencies payload_plans item_id revision_id parent_revision contract_revision role body mode content parts position attributes expected expected_revision expected_selection_publication selection_publication new_revision payload locator payload_id owner_item byte_length expected_sha256 media_type codec code operation_id retryable details reason pointer key_index actions archive_root certificate_ref certificate_sha256 coverage_timer credential_provider definition deployment_id device_credential_ref enrollment host interval_seconds listener management_origin minimum nas_authority origin_family owner_credential_ref port postgres_ref private_key_ref provider_ref proxy_identity_ref proxy_origin public_origin staging_root state_location trust working_root")

func memberRoute(parent *route, member string) *route {
	for _, known := range publicMembers {
		if member == known {
			return &route{parent, member}
		}
	}
	return &route{parent, ""}
}

func candidatePointer(r *route) string {
	var parts []string
	for ; r != nil; r = r.parent {
		parts = append(parts, r.part)
	}
	var out strings.Builder
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == "" {
			break
		}
		out.WriteByte('/')
		out.WriteString(parts[i])
	}
	return out.String()
}

// Preserve the longest nameable contract ancestor of a parser pointer.
func diagnosticAncestor(pointer string) string {
	if !strings.HasPrefix(pointer, "/") {
		return ""
	}
	accepted := ""
	for _, part := range strings.SplitN(pointer[1:], "/", 8) {
		candidate := accepted + "/" + part
		if !isContractDiagnosticPointer(candidate) {
			break
		}
		accepted = candidate
	}
	return accepted
}

func completeRoute(path *route) bool {
	for ; path != nil; path = path.parent {
		if path.part == "" {
			return false
		}
	}
	return true
}

func invalid(reason, pointer string) *Failure {
	return &Failure{Code: "INVALID_ENVELOPE", Details: FailureDetails{Reason: reason, Pointer: diagnosticAncestor(pointer)}}
}

// encoding/json can replace unpaired escapes with U+FFFD. Validate their
// pairing before handing the input to it.
func validUnicodeEscapes(raw []byte) bool {
	quoted := false
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '"':
			quoted = !quoted
		case '\\':
			if !quoted || i+1 == len(raw) {
				continue
			}
			i++
			if raw[i] != 'u' || i+4 >= len(raw) {
				continue
			}
			value, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
			if err != nil {
				continue
			}
			i += 4
			if value >= 0xdc00 && value <= 0xdfff {
				return false
			}
			if value >= 0xd800 && value <= 0xdbff {
				if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
					return false
				}
				low, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
				if err != nil || low < 0xdc00 || low > 0xdfff {
					return false
				}
				i += 6
			}
		}
	}
	return true
}

func parse(raw []byte) (any, *Failure) {
	if len(raw) > maxEnvelopeBytes {
		return nil, &Failure{Code: "LIMIT_EXCEEDED"}
	}
	if !utf8.Valid(raw) || !validUnicodeEscapes(raw) {
		return nil, invalid("INVALID_UNICODE", "")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root any
	var stack []frame
	started := false
	for {
		tok, err := dec.Token()
		if err == io.EOF && started && len(stack) == 0 {
			return root, nil
		}
		if err != nil {
			return nil, invalid("INVALID_JSON", "")
		}
		if end, ok := tok.(json.Delim); ok && (end == '}' || end == ']') {
			if len(stack) == 0 {
				return nil, invalid("INVALID_JSON", "")
			}
			stack = stack[:len(stack)-1]
			continue
		}
		var path *route
		if len(stack) > 0 {
			top := &stack[len(stack)-1]
			switch parent := top.value.(type) {
			case object:
				if !top.awaitingValue {
					key, ok := tok.(string)
					if !ok {
						return nil, invalid("INVALID_JSON", candidatePointer(top.path))
					}
					if strings.ContainsRune(key, 0) {
						parent := candidatePointer(top.path)
						f := invalid("JSONB_TEXT_NUL", parent)
						if completeRoute(top.path) && f.Details.Pointer == parent {
							index := top.keys
							f.Details.KeyIndex = &index
						}
						return nil, f
					}
					if _, exists := parent[key]; exists {
						return nil, invalid("DUPLICATE_MEMBER", candidatePointer(top.path))
					}
					top.member = key
					top.awaitingValue = true
					top.keys++
					continue
				}
				path = memberRoute(top.path, top.member)
			case *list:
				path = &route{top.path, strconv.Itoa(len(*parent))}
			}
		} else if started {
			return nil, invalid("INVALID_JSON", "")
		}

		var value any
		switch v := tok.(type) {
		case json.Delim:
			if v == '{' {
				value = make(object)
			} else {
				value = new(list)
			}
		case string:
			if strings.ContainsRune(v, 0) {
				return nil, invalid("JSONB_TEXT_NUL", candidatePointer(path))
			}
			value = v
		case json.Number:
			number, err := strconv.ParseFloat(string(v), 64)
			if math.IsInf(number, 0) || math.IsNaN(number) {
				return nil, invalid("INVALID_NUMBER", candidatePointer(path))
			}
			if err != nil {
				return nil, invalid("INVALID_NUMBER", candidatePointer(path))
			}
			if math.Trunc(number) == number && math.Abs(number) > 9007199254740991 {
				return nil, invalid("UNSAFE_INTEGER", candidatePointer(path))
			}
			value = wireNumber{value: number, integer: lexicalInteger(string(v))}
		default:
			value = v
		}
		if len(stack) == 0 {
			root = value
			started = true
		} else {
			top := &stack[len(stack)-1]
			switch parent := top.value.(type) {
			case object:
				parent[top.member] = value
				top.awaitingValue = false
			case *list:
				*parent = append(*parent, value)
			}
		}
		if _, ok := tok.(json.Delim); ok {
			stack = append(stack, frame{value: value, path: path})
		}
	}
}

// Count decimal places without converting the original token to binary.
func lexicalInteger(token string) bool {
	coefficient, exponent := token, ""
	if n := strings.IndexAny(token, "eE"); n >= 0 {
		coefficient, exponent = token[:n], token[n+1:]
	}
	fraction := 0
	if dot := strings.IndexByte(coefficient, '.'); dot >= 0 {
		fraction = len(coefficient) - dot - 1
		coefficient = coefficient[:dot] + coefficient[dot+1:]
	}
	coefficient = strings.TrimPrefix(coefficient, "-")
	if strings.Trim(coefficient, "0") == "" {
		return true
	}
	trailing := len(coefficient) - len(strings.TrimRight(coefficient, "0"))
	shift := 0
	if exponent != "" {
		parsed, err := strconv.Atoi(exponent)
		if err != nil {
			return exponent[0] != '-'
		}
		shift = parsed
	}
	return shift >= fraction-trailing
}

func utf16Less(left, right string) bool {
	a, b := utf16.Encode([]rune(left)), utf16.Encode([]rune(right))
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return len(a) < len(b)
}

func quote(out *bytes.Buffer, value string) {
	out.WriteByte('"')
	for _, c := range value {
		switch c {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteRune(c)
		case '\b':
			out.WriteString("\\b")
		case '\t':
			out.WriteString("\\t")
		case '\n':
			out.WriteString("\\n")
		case '\f':
			out.WriteString("\\f")
		case '\r':
			out.WriteString("\\r")
		default:
			if c < 0x20 {
				out.WriteString("\\u00")
				out.WriteByte("0123456789abcdef"[c>>4])
				out.WriteByte("0123456789abcdef"[c&15])
			} else {
				out.WriteRune(c)
			}
		}
	}
	out.WriteByte('"')
}

type outputPart struct {
	value   any
	literal string
}

func encode(value any) Encoded {
	var out bytes.Buffer
	parts := []outputPart{{value: value}}
	for len(parts) > 0 {
		part := parts[len(parts)-1]
		parts = parts[:len(parts)-1]
		if part.literal != "" {
			out.WriteString(part.literal)
			continue
		}
		switch v := part.value.(type) {
		case object:
			out.WriteByte('{')
			keys := make([]string, 0, len(v))
			for key := range v {
				keys = append(keys, key)
			}
			sort.Slice(keys, func(i, j int) bool { return utf16Less(keys[i], keys[j]) })
			parts = append(parts, outputPart{literal: "}"})
			for i := len(keys) - 1; i >= 0; i-- {
				parts = append(parts, outputPart{value: v[keys[i]]}, outputPart{literal: ":"}, outputPart{value: keys[i]})
				if i > 0 {
					parts = append(parts, outputPart{literal: ","})
				}
			}
		case *list:
			out.WriteByte('[')
			parts = append(parts, outputPart{literal: "]"})
			for i := len(*v) - 1; i >= 0; i-- {
				parts = append(parts, outputPart{value: (*v)[i]})
				if i > 0 {
					parts = append(parts, outputPart{literal: ","})
				}
			}
		case string:
			quote(&out, v)
		case wireNumber:
			if v.value == 0 {
				out.WriteByte('0')
				break
			}
			decimal, _ := json.Marshal(v.value)
			out.Write(decimal)
		case bool:
			out.WriteString(strconv.FormatBool(v))
		case nil:
			out.WriteString("null")
		}
	}
	canonical := out.Bytes()
	hash := sha256.Sum256(canonical)
	return Encoded{Canonical: canonical, SHA256: hex.EncodeToString(hash[:])}
}

// Canonicalize decodes MyBrain's restricted JCS profile and reserializes it.
func Canonicalize(raw []byte) (Encoded, *Failure) {
	v, err := parse(raw)
	if err != nil {
		return Encoded{}, err
	}
	return encode(v), nil
}
