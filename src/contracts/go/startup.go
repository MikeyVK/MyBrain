// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=-oVZuNta7_OKMiw4

package contracts

import (
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var httpsURL = regexp.MustCompile("^https://(?:[A-Za-z0-9._-]+|\\[[A-Fa-f0-9:.]+\\])(?::([0-9]+))?/?$")
var loopbackURL = regexp.MustCompile("^http://(?:127\\.0\\.0\\.1|\\[::1\\]|localhost):([0-9]+)/?$")

func portNumber(text string) bool {
	number, err := strconv.ParseUint(text, 10, 16)
	return err == nil && number > 0
}

func httpsOrigin(value any) bool {
	t, ok := value.(string)
	if !ok {
		return false
	}
	parts := httpsURL.FindStringSubmatch(t)
	if parts == nil || parts[1] != "" && !portNumber(parts[1]) {
		return false
	}
	address, err := url.Parse(t)
	if err != nil {
		return false
	}
	return !strings.HasPrefix(address.Host, "[") || strings.Contains(address.Hostname(), ":") && net.ParseIP(address.Hostname()) != nil
}

func loopbackOrigin(value any) bool {
	t, ok := value.(string)
	if !ok {
		return false
	}
	parts := loopbackURL.FindStringSubmatch(t)
	return parts != nil && portNumber(parts[1])
}

func windowsAbsolute(value any) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}
	path := strings.ReplaceAll(text, "\\", "/")
	if len(path) >= 3 && path[1] == ':' && path[2] == '/' &&
		(path[0] >= 'A' && path[0] <= 'Z' || path[0] >= 'a' && path[0] <= 'z') {
		return true
	}
	if !strings.HasPrefix(path, "//") {
		return false
	}
	host, rest, found := strings.Cut(path[2:], "/")
	share, _, _ := strings.Cut(rest, "/")
	return found && host != "" && host != "." && host != ".." && host != "?" &&
		share != "" && share != "." && share != ".."
}

func requireText(m object, path string, fields ...string) *Failure {
	for _, name := range fields {
		if !nonempty(m[name]) {
			return invalid("INVALID_VALUE", path+"/"+name)
		}
	}
	return nil
}

func startupRoot(raw []byte, version string, required, optional []string) (object, *Failure) {
	value, p := parse(raw)
	if p != nil {
		return nil, p
	}
	m, p := readObject(value, "", required, optional)
	if p != nil {
		return nil, p
	}
	if m["schema_version"] != version {
		return nil, invalid("INVALID_VALUE", "/schema_version")
	}
	return m, nil
}

func startupInt(value any, min, max int, path string) (int, *Failure) {
	n, ok := value.(wireNumber)
	if !ok || !n.integer || n.value < float64(min) || n.value > float64(max) {
		return 0, invalid("INVALID_VALUE", path)
	}
	return int(n.value), nil
}

type Listener struct {
	Host string
	Port int
}
type NasTrust struct {
	Kind             string
	CertificateRef   string
	PrivateKeyRef    string
	ProxyOrigin      string
	ProxyIdentityRef string
}

// NasBoot is a value-only view. Filesystem, database, credential and trust
// resolution belong to the process composition root.
type NasBoot struct {
	SchemaVersion           string
	DeploymentID            string
	PublicOrigin            string
	Listener                Listener
	Trust                   NasTrust
	OwnerCredentialRef      string
	PostgresRef             string
	ArchiveRoot             string
	StagingRoot             string
	WorkingRoot             string
	CoverageIntervalSeconds int
}

func readListener(value any) (Listener, *Failure) {
	m, p := closed(value, "/listener", "host", "port")
	if p != nil {
		return Listener{}, p
	}
	if p = requireText(m, "/listener", "host"); p != nil {
		return Listener{}, p
	}
	port, p := startupInt(m["port"], 1, 65535, "/listener/port")
	if p != nil {
		return Listener{}, p
	}
	return Listener{m["host"].(string), port}, nil
}

func readNasTrust(value any) (NasTrust, *Failure) {
	m, ok := value.(object)
	if !ok {
		return NasTrust{}, invalid("INVALID_VALUE", "/trust")
	}
	switch m["kind"] {
	case "tls":
		if _, p := closed(m, "/trust", "kind", "certificate_ref", "private_key_ref"); p != nil {
			return NasTrust{}, p
		}
		if p := requireText(m, "/trust", "certificate_ref", "private_key_ref"); p != nil {
			return NasTrust{}, p
		}
		return NasTrust{Kind: "tls", CertificateRef: m["certificate_ref"].(string), PrivateKeyRef: m["private_key_ref"].(string)}, nil
	case "trusted_proxy":
		if _, p := closed(m, "/trust", "kind", "proxy_origin", "proxy_identity_ref"); p != nil {
			return NasTrust{}, p
		}
		if !httpsOrigin(m["proxy_origin"]) {
			return NasTrust{}, invalid("INVALID_VALUE", "/trust/proxy_origin")
		}
		if p := requireText(m, "/trust", "proxy_identity_ref"); p != nil {
			return NasTrust{}, p
		}
		return NasTrust{Kind: "trusted_proxy", ProxyOrigin: m["proxy_origin"].(string), ProxyIdentityRef: m["proxy_identity_ref"].(string)}, nil
	default:
		return NasTrust{}, invalid("INVALID_VALUE", "/trust/kind")
	}
}

func readCoverage(m object) (int, *Failure) {
	v, provided := m["coverage_timer"]
	if !provided {
		return 1, nil
	}
	timer, p := readObject(v, "/coverage_timer", nil, []string{"interval_seconds"})
	if p != nil {
		return 0, p
	}
	interval, present := timer["interval_seconds"]
	if !present {
		return 1, nil
	}
	return startupInt(interval, 1, 10, "/coverage_timer/interval_seconds")
}

func DecodeNasBoot(raw []byte) (NasBoot, *Failure) {
	const version = "NasBoot/1"
	m, p := startupRoot(raw, version, []string{"schema_version", "deployment_id", "public_origin", "listener",
		"trust", "owner_credential_ref", "postgres_ref", "archive_root", "staging_root", "working_root"}, []string{"coverage_timer"})
	if p != nil {
		return NasBoot{}, p
	}
	if p = requireUUIDs(m, "", "deployment_id"); p != nil {
		return NasBoot{}, p
	}
	if !httpsOrigin(m["public_origin"]) {
		return NasBoot{}, invalid("INVALID_VALUE", "/public_origin")
	}
	listener, p := readListener(m["listener"])
	if p != nil {
		return NasBoot{}, p
	}
	trust, p := readNasTrust(m["trust"])
	if p != nil {
		return NasBoot{}, p
	}
	if p = requireText(m, "", "owner_credential_ref", "postgres_ref", "archive_root", "staging_root", "working_root"); p != nil {
		return NasBoot{}, p
	}
	for _, name := range []string{"archive_root", "staging_root", "working_root"} {
		if !strings.HasPrefix(m[name].(string), "/") {
			return NasBoot{}, invalid("INVALID_VALUE", "/"+name)
		}
	}
	seconds, p := readCoverage(m)
	if p != nil {
		return NasBoot{}, p
	}
	return NasBoot{SchemaVersion: version, DeploymentID: m["deployment_id"].(string), PublicOrigin: m["public_origin"].(string),
		Listener: listener, Trust: trust, OwnerCredentialRef: m["owner_credential_ref"].(string), PostgresRef: m["postgres_ref"].(string),
		ArchiveRoot: m["archive_root"].(string), StagingRoot: m["staging_root"].(string), WorkingRoot: m["working_root"].(string),
		CoverageIntervalSeconds: seconds}, nil
}

type CredentialProvider struct{ Kind, ProviderRef string }
type NasAuthority struct{ Incarnation, Origin string }
type AgentTrust struct{ Kind, CertificateSHA256 string }
type Enrollment struct {
	Kind                string
	NasAuthority        NasAuthority
	Trust               AgentTrust
	DeviceCredentialRef string
}
type AgentBoot struct {
	SchemaVersion      string
	StateLocation      string
	ManagementOrigin   string
	CredentialProvider CredentialProvider
	Enrollment         Enrollment
}

func readEnrollment(value any) (Enrollment, *Failure) {
	const path = "/enrollment"
	m, ok := value.(object)
	if !ok {
		return Enrollment{}, invalid("INVALID_VALUE", path)
	}
	switch m["kind"] {
	case "unpaired":
		if _, p := closed(m, path, "kind"); p != nil {
			return Enrollment{}, p
		}
		return Enrollment{Kind: "unpaired"}, nil
	case "paired":
		if _, p := closed(m, path, "kind", "nas_authority", "trust", "device_credential_ref"); p != nil {
			return Enrollment{}, p
		}
	default:
		return Enrollment{}, invalid("INVALID_VALUE", path+"/kind")
	}
	authority, p := closed(m["nas_authority"], path+"/nas_authority", "incarnation", "origin")
	if p != nil {
		return Enrollment{}, p
	}
	if p = requireUUIDs(authority, path+"/nas_authority", "incarnation"); p != nil {
		return Enrollment{}, p
	}
	if !httpsOrigin(authority["origin"]) {
		return Enrollment{}, invalid("INVALID_VALUE", path+"/nas_authority/origin")
	}
	trust, p := closed(m["trust"], path+"/trust", "kind", "certificate_sha256")
	if p != nil {
		return Enrollment{}, p
	}
	if trust["kind"] != "pin" {
		return Enrollment{}, invalid("INVALID_VALUE", path+"/trust/kind")
	}
	pin, ok := trust["certificate_sha256"].(string)
	if !ok || !lowerSHA256.MatchString(pin) {
		return Enrollment{}, invalid("INVALID_VALUE", path+"/trust/certificate_sha256")
	}
	if p = requireText(m, path, "device_credential_ref"); p != nil {
		return Enrollment{}, p
	}
	return Enrollment{Kind: "paired", NasAuthority: NasAuthority{authority["incarnation"].(string), authority["origin"].(string)},
		Trust: AgentTrust{Kind: "pin", CertificateSHA256: pin}, DeviceCredentialRef: m["device_credential_ref"].(string)}, nil
}

func DecodeAgentBoot(raw []byte) (AgentBoot, *Failure) {
	const version = "AgentBoot/1"
	m, p := startupRoot(raw, version, []string{"schema_version", "state_location", "management_origin", "credential_provider", "enrollment"}, nil)
	if p != nil {
		return AgentBoot{}, p
	}
	if !windowsAbsolute(m["state_location"]) {
		return AgentBoot{}, invalid("INVALID_VALUE", "/state_location")
	}
	if !loopbackOrigin(m["management_origin"]) {
		return AgentBoot{}, invalid("INVALID_VALUE", "/management_origin")
	}
	provider, p := closed(m["credential_provider"], "/credential_provider", "kind", "provider_ref")
	if p != nil {
		return AgentBoot{}, p
	}
	if provider["kind"] != "user_bound" {
		return AgentBoot{}, invalid("INVALID_VALUE", "/credential_provider/kind")
	}
	if p = requireText(provider, "/credential_provider", "provider_ref"); p != nil {
		return AgentBoot{}, p
	}
	enrollment, p := readEnrollment(m["enrollment"])
	if p != nil {
		return AgentBoot{}, p
	}
	return AgentBoot{SchemaVersion: version, StateLocation: m["state_location"].(string), ManagementOrigin: m["management_origin"].(string),
		CredentialProvider: CredentialProvider{Kind: "user_bound", ProviderRef: provider["provider_ref"].(string)}, Enrollment: enrollment}, nil
}

type WebCapabilities struct {
	SchemaVersion string
	Mode          string
	OriginFamily  string
	actions       []string
}

// Actions returns an independent copy of the admitted capability subset.
func (v WebCapabilities) Actions() []string { return append([]string{}, v.actions...) }

var onlineActions = []string{"search", "folder_history", "list_versions", "read_version", "submit_file",
	"policy_preview", "policy_confirm", "register_reference", "resolve_conflict"}
var localActions = []string{"onboarding", "local_preview", "local_draft", "local_control"}

func webActions(value any, allowed []string) ([]string, *Failure) {
	input, p := array(value, "/actions", len(allowed))
	if p != nil {
		return nil, p
	}
	var actions []string
	seen := make(map[string]bool, len(input))
	for i, value := range input {
		s, ok := value.(string)
		contains := false
		for _, accepted := range allowed {
			if accepted == s {
				contains = true
				break
			}
		}
		if !ok || !contains || seen[s] {
			return nil, invalid("INVALID_VALUE", at("/actions", i))
		}
		seen[s] = true
		actions = append(actions, s)
	}
	return actions, nil
}

// The composition root supplies the authenticated delivery origin. This
// value check cannot establish a trusted origin or grant an action.
func DecodeWebCapabilities(raw []byte, authenticatedOrigin string) (WebCapabilities, *Failure) {
	const version = "WebCapabilities/1"
	m, p := startupRoot(raw, version, []string{"schema_version", "mode", "origin_family", "actions"}, nil)
	if p != nil {
		return WebCapabilities{}, p
	}
	mode, ok := m["mode"].(string)
	if !ok {
		return WebCapabilities{}, invalid("INVALID_VALUE", "/mode")
	}
	var allowed []string
	var family string
	var validOrigin bool
	switch mode {
	case "nas_online":
		allowed, family, validOrigin = onlineActions, "https_same_origin", httpsOrigin(authenticatedOrigin)
	case "local_agent":
		allowed, family, validOrigin = localActions, "loopback_same_origin", loopbackOrigin(authenticatedOrigin)
	default:
		return WebCapabilities{}, invalid("INVALID_VALUE", "/mode")
	}
	if m["origin_family"] != family || !validOrigin {
		return WebCapabilities{}, invalid("INVALID_VALUE", "/origin_family")
	}
	actions, p := webActions(m["actions"], allowed)
	if p != nil {
		return WebCapabilities{}, p
	}
	return WebCapabilities{SchemaVersion: version, Mode: mode, OriginFamily: family, actions: actions}, nil
}
