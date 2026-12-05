// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package endpoint_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/mikeyvk/mybrain/policy/app/endpoint"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	_ "modernc.org/sqlite"
	"os"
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
}
