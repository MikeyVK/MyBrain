// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package endpoint_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"github.com/mikeyvk/mybrain/policy/app/endpoint"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	_ "modernc.org/sqlite"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEndpointPrivateOfflineRestartAndConflict(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("MYBRAIN_TEST_SQLITE_DIR")
	if dir == "" {
		t.Fatal("synthetic SQLite scratch missing")
	}
	if os.Getenv("MYBRAIN_TEST_PG_DSN") != "" {
		t.Fatal("PostgreSQL environment reached SQLite")
	}
	bootstrap := func(id string) []byte {
		return []byte(fmt.Sprintf(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"%s"}}`, id))
	}
	open := func(device, path string) (*sql.DB, *endpoint.Driver) {
		t.Helper()
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal("SQLite open failed")
		}
		driver, err := endpoint.Open(ctx, db, device, bootstrap("device-"+device))
		if err != nil {
			t.Fatalf("endpoint initialization failed: %v", err)
		}
		return db, driver
	}
	pathA := filepath.Join(dir, "endpoint-a.sqlite")
	pathB := filepath.Join(dir, "endpoint-b.sqlite")
	dbA, a := open("A", pathA)
	bootA := a.Bootstrap()
	dbB, b := open("B", pathB)
	defer dbB.Close()
	base := endpoint.Entry{OriginDevice: "A", Disclosure: "private", Reach: "device-only", Root: "root", BaseRevision: "R1", BaseEpoch: 1, RoundChoice: "frozen", FrozenMembers: []string{"m1"}, Kind: "local-confirmed", Rule: preview.Rule{Root: "root", Action: "metadata-index", Origin: "private-A", Allowed: true}}
	private := base
	private.OperationID = "private-A"
	if err := a.Put(ctx, private); err != nil {
		t.Fatal(err)
	}
	draft := base
	draft.OperationID = "draft-A"
	draft.Disclosure = "shared"
	draft.Kind = "draft"
	draft.Rule.Origin = "draft-A"
	if err := a.Put(ctx, draft); err != nil {
		t.Fatal(err)
	}
	choice := base
	choice.OperationID = "choice-A"
	choice.Disclosure = "shared"
	choice.Rule.Origin = "choice-A"
	if err := a.Put(ctx, choice); err != nil {
		t.Fatal(err)
	}
	if err := a.Put(ctx, choice); err != nil {
		t.Fatal("identical retry failed")
	}
	changed := choice
	changed.Rule.Origin = "different"
	if err := a.Put(ctx, changed); !errors.Is(err, endpoint.ErrOperationReused) {
		t.Fatal("changed retry accepted")
	}
	out, err := a.Outbox(ctx)
	if err != nil || len(out) != 1 || out[0].OperationID != "choice-A" {
		t.Fatalf("private or unconfirmed record disclosed: %+v %v", out, err)
	}
	if err = dbA.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestEndpointReloadSubprocess$")
	cmd.Env = append(os.Environ(), "MYBRAIN_ENDPOINT_RELOAD=A")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("separate process reload failed: %s", output)
	}
	dbA, a = open("A", pathA)
	defer dbA.Close()
	saved, err := a.Get(ctx, "private-A")
	if err != nil || saved.Rule.Origin != "private-A" || saved.BaseRevision != "R1" || saved.BaseEpoch != 1 || len(saved.FrozenMembers) != 1 || saved.FrozenMembers[0] != "m1" {
		t.Fatal("private record did not survive restart")
	}
	retained, err := a.Get(ctx, "draft-A")
	if err != nil || retained.Kind != "draft" {
		t.Fatal("unconfirmed draft was changed across restart")
	}
	if a.Bootstrap() != bootA {
		t.Fatal("bootstrap changed during local decisions")
	}
	if err = b.AcceptShared(ctx, private); !errors.Is(err, endpoint.ErrPrivate) {
		t.Fatal("private record accepted for synchronization")
	}
	if err = b.AcceptShared(ctx, choice); err != nil {
		t.Fatal(err)
	}
	visible, err := b.Get(ctx, "choice-A")
	if err != nil || endpoint.Applies(visible, "B") || !endpoint.Applies(visible, "A") {
		t.Fatal("shareable device-only description widened execution reach")
	}
	sharedAll := choice
	sharedAll.OperationID = "shared-all-A"
	sharedAll.Reach = "all"
	if err = a.Put(ctx, sharedAll); err != nil {
		t.Fatal(err)
	}
	if err = b.AcceptShared(ctx, sharedAll); err != nil {
		t.Fatal(err)
	}
	beforeNAS, err := b.Get(ctx, sharedAll.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if !endpoint.Applies(beforeNAS, "A") || endpoint.Applies(beforeNAS, "B") {
		t.Fatal("offline all choice escaped origin before NAS confirmation")
	}
	remote := choice
	remote.OperationID = "choice-B"
	remote.OriginDevice = "B"
	remote.Rule.Origin = "choice-B"
	if err = b.Put(ctx, remote); err != nil {
		t.Fatal(err)
	}
	if err = a.AcceptShared(ctx, remote); err != nil {
		t.Fatal(err)
	}
	storedA, err := a.Get(ctx, "choice-A")
	if err != nil {
		t.Fatal(err)
	}
	storedB, err := a.Get(ctx, "choice-B")
	if err != nil {
		t.Fatal(err)
	}
	if endpoint.Reconcile(storedA, storedB) != "hold" {
		t.Fatal("overlapping alternatives did not hold")
	}
	if _, err = a.Get(ctx, "draft-A"); err != nil {
		t.Fatal("local draft lost during conflict")
	}
	if err = dbB.Close(); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(os.Args[0], "-test.run=^TestEndpointReloadSubprocess$")
	cmd.Env = append(os.Environ(), "MYBRAIN_ENDPOINT_RELOAD=B")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("second endpoint process reload failed: %s", output)
	}
	dbB, b = open("B", pathB)
	defer dbB.Close()
	afterRestart, err := b.Get(ctx, sharedAll.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if endpoint.Applies(afterRestart, "B") {
		t.Fatal("offline all choice escaped origin after restart")
	}
}

func TestEndpointReloadSubprocess(t *testing.T) {
	device := os.Getenv("MYBRAIN_ENDPOINT_RELOAD")
	if device == "" {
		t.Skip("executed by endpoint restart test")
	}
	if device != "A" && device != "B" {
		t.Fatal("unknown synthetic endpoint")
	}
	dir := os.Getenv("MYBRAIN_TEST_SQLITE_DIR")
	path := filepath.Join(dir, "endpoint-"+string(device[0]+32)+".sqlite")
	raw := []byte(fmt.Sprintf(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"device-%s"}}`, device))
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	d, err := endpoint.Open(context.Background(), db, device, raw)
	if err != nil {
		t.Fatal(err)
	}
	if device == "A" {
		e, err := d.Get(context.Background(), "private-A")
		if err != nil || e.BaseRevision != "R1" || e.BaseEpoch != 1 || len(e.FrozenMembers) != 1 || e.FrozenMembers[0] != "m1" {
			t.Fatal("private choice missing after process restart")
		}
		draft, err := d.Get(context.Background(), "draft-A")
		if err != nil || draft.Kind != "draft" {
			t.Fatal("draft missing after process restart")
		}
	} else {
		shared, err := d.Get(context.Background(), "choice-A")
		if err != nil || endpoint.Applies(shared, "B") {
			t.Fatal("shared description expanded scope after restart")
		}
		if _, err = d.Get(context.Background(), "choice-B"); err != nil {
			t.Fatal("second endpoint local choice missing after restart")
		}
	}
}

func TestInstallationRequiresManagedComposition(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("MYBRAIN_TEST_SQLITE_DIR")
	if dir == "" {
		t.Fatal("synthetic SQLite scratch missing")
	}
	raw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"device-A"}}`)
	db, err := sql.Open("sqlite", filepath.Join(dir, "forged-verifier.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	d, err := endpoint.Open(ctx, db, "A", raw)
	if err != nil {
		t.Fatal(err)
	}
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "forged", Allowed: true}
	if err = d.Install(ctx, "unconfirmed", "R-fake", rule); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("unmanaged endpoint accepted installation")
	}
}

func TestDelayedOlderInstallationCannotReplaceNewer(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("MYBRAIN_TEST_SQLITE_DIR")
	if dir == "" {
		t.Fatal("synthetic SQLite scratch missing")
	}
	raw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"device-A"}}`)
	db, err := sql.Open("sqlite", filepath.Join(dir, "delayed-installs.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	entered := make(chan struct{})
	release := make(chan struct{})
	verify := func(ctx context.Context, device, id, revision string, rule preview.Rule) ([]string, error) {
		if revision == "R2" {
			close(entered)
			<-release
			return []string{"R1"}, nil
		}
		return []string{"R2", "R1"}, nil
	}
	d, err := endpoint.OpenManaged(ctx, db, "A", raw, verify)
	if err != nil {
		t.Fatal(err)
	}
	old := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R2", Allowed: true}
	newer := old
	newer.Origin = "R3"
	oldResult := make(chan error, 1)
	go func() { oldResult <- d.Install(ctx, "decision-R2", "R2", old) }()
	<-entered
	if err = d.Install(ctx, "decision-R3", "R3", newer); err != nil {
		close(release)
		t.Fatal(err)
	}
	close(release)
	if err = <-oldResult; err == nil {
		t.Error("delayed older installation was accepted")
	}
	rev, rule, err := d.Effective(ctx)
	if err != nil || rev != "R3" || rule.Origin != "R3" {
		t.Error("older installation replaced newer effective revision")
	}
	if _, err = d.Acknowledgment(ctx, "decision-R2"); !errors.Is(err, sql.ErrNoRows) {
		t.Error("stale install created receipt")
	}
	if ack, err := d.Acknowledgment(ctx, "decision-R3"); err != nil || ack != "R3" {
		t.Error("newer receipt lost")
	}
}

func TestResumeValidatedSQLite(t *testing.T) {
	ctx := context.Background()
	raw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"not-a-device-id"}}`)
	original := append([]byte(nil), raw...)
	boot, failure := endpoint.DecodeBootstrap(raw)
	if failure != nil || boot.Digest() != sha256.Sum256(original) || boot.View().Enrollment.DeviceCredentialRef != "not-a-device-id" {
		t.Fatal("typed bootstrap did not bind original bytes and view")
	}
	raw[0] = 'x'
	if boot.Digest() != sha256.Sum256(original) || boot.View().Enrollment.DeviceCredentialRef != "not-a-device-id" {
		t.Fatal("caller mutation changed validated bootstrap")
	}
	if _, failure = endpoint.DecodeBootstrap(raw); failure == nil {
		t.Fatal("invalid bootstrap accepted")
	}
	path := filepath.Join(t.TempDir(), "resume.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	created, err := endpoint.Open(ctx, db, "stored-device", original)
	if err != nil || created.Device() != "stored-device" {
		t.Fatalf("raw open: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	resumed, err := endpoint.ResumeValidated(ctx, db, boot)
	if err != nil || resumed.Device() != "stored-device" || resumed.Bootstrap() != boot.View() {
		t.Fatalf("paired existing endpoint did not resume: %v", err)
	}
	if _, err := endpoint.ResumeValidated(ctx, db, endpoint.ValidatedBootstrap{}); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("zero bootstrap accepted")
	}
	other := append(append([]byte(nil), original...), ' ')
	otherBoot, failure := endpoint.DecodeBootstrap(other)
	if failure != nil {
		t.Fatal("valid alternate encoding rejected")
	}
	if _, err := endpoint.ResumeValidated(ctx, db, otherBoot); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("different bootstrap hash accepted")
	}
	if _, err := db.ExecContext(ctx, `UPDATE endpoint_meta SET version=2 WHERE singleton=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := endpoint.ResumeValidated(ctx, db, boot); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("wrong version accepted")
	}
	if _, err := db.ExecContext(ctx, `UPDATE endpoint_meta SET version=1,device='' WHERE singleton=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := endpoint.ResumeValidated(ctx, db, boot); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("empty stored device accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM endpoint_meta`); err != nil {
		t.Fatal(err)
	}
	if _, err := endpoint.ResumeValidated(ctx, db, boot); err == nil {
		t.Fatal("missing metadata accepted")
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM endpoint_meta`).Scan(&count); err != nil || count != 0 {
		t.Fatal("resume created endpoint metadata")
	}
	empty, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "empty.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	if _, err := endpoint.ResumeValidated(ctx, empty, boot); err == nil {
		t.Fatal("empty database accepted")
	}
	if err := empty.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('endpoint_meta','endpoint_entries')`).Scan(&count); err != nil || count != 0 {
		t.Fatal("resume created endpoint tables")
	}
	if _, err := endpoint.ResumeValidated(ctx, nil, boot); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("nil database accepted")
	}
}

func TestResumeValidatedUnpairedAndPartial(t *testing.T) {
	ctx := context.Background()
	raw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"unpaired"}}`)
	unpaired, failure := endpoint.DecodeBootstrap(raw)
	if failure != nil {
		t.Fatalf("unpaired bootstrap decode: %v", failure)
	}
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "unpaired.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := endpoint.ResumeValidated(ctx, db, unpaired); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("unpaired bootstrap accepted")
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('endpoint_meta','endpoint_entries')`).Scan(&count); err != nil || count != 0 {
		t.Fatal("unpaired resume created tables")
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE endpoint_meta (singleton INTEGER PRIMARY KEY, version INTEGER NOT NULL, device TEXT NOT NULL, bootstrap_hash TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	pairedRaw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"synthetic-ref"}}`)
	paired, failure := endpoint.DecodeBootstrap(pairedRaw)
	if failure != nil {
		t.Fatal("paired bootstrap rejected")
	}
	if _, err := endpoint.ResumeValidated(ctx, db, paired); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("partial database accepted")
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('endpoint_meta','endpoint_entries')`).Scan(&count); err != nil || count != 1 {
		t.Fatal("partial resume altered schema")
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM endpoint_meta`).Scan(&count); err != nil || count != 0 {
		t.Fatal("partial resume inserted metadata")
	}
}

func TestResumeValidatedRejectsIncompleteEntriesSchema(t *testing.T) {
	ctx := context.Background()
	raw := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"synthetic-ref"}}`)
	boot, failure := endpoint.DecodeBootstrap(raw)
	if failure != nil {
		t.Fatal("bootstrap rejected")
	}
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "incomplete.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		`CREATE TABLE endpoint_meta (singleton INTEGER PRIMARY KEY CHECK(singleton=1), version INTEGER NOT NULL, device TEXT NOT NULL, bootstrap_hash TEXT NOT NULL)`,
		`CREATE TABLE endpoint_entries (operation_id TEXT PRIMARY KEY, version INTEGER NOT NULL, origin TEXT NOT NULL, disclosure TEXT NOT NULL, kind TEXT NOT NULL, inbound INTEGER NOT NULL CHECK(inbound IN (0,1)))`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	digest := boot.Digest()
	if _, err := db.ExecContext(ctx, `INSERT INTO endpoint_meta VALUES (1,1,?,?)`, "stored-device", fmt.Sprintf("%x", digest)); err != nil {
		t.Fatal(err)
	}
	var before string
	if err := db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name='endpoint_entries'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := endpoint.ResumeValidated(ctx, db, boot); err == nil {
		t.Fatal("incomplete endpoint_entries accepted")
	}
	var after, device, storedHash string
	var version, rows int
	if err := db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name='endpoint_entries'`).Scan(&after); err != nil || after != before {
		t.Fatal("resume changed entries schema")
	}
	if err := db.QueryRowContext(ctx, `SELECT version,device,bootstrap_hash FROM endpoint_meta WHERE singleton=1`).Scan(&version, &device, &storedHash); err != nil || version != 1 || device != "stored-device" || storedHash != fmt.Sprintf("%x", digest) {
		t.Fatal("resume changed metadata")
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM endpoint_entries`).Scan(&rows); err != nil || rows != 0 {
		t.Fatal("resume changed entries")
	}
}
