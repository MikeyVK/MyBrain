// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/app/endpoint"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"
)

func TestTwoEndpointsDurableReconciliation(t *testing.T) {
	ctx := context.Background()
	pg, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	pg.SetMaxOpenConns(1)
	schema := "policy_c5_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = pg.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer pg.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = pg.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	initial := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: budget}
	chosen := preview.Rule{Root: "root", Action: "metadata-index", Origin: "B-choice", Allowed: false, Budget: budget}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	seal, err := authority.OfferingSeal(offer)
	if err != nil {
		t.Fatal(err)
	}
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	service, err := authority.Open(ctx, pg, "owner", "A", "R1", initial, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(offer)
	if _, err = pg.ExecContext(ctx, `INSERT INTO pol_preview_offerings VALUES($1,$2,$3)`, seal, "Offering/1", string(raw)); err != nil {
		t.Fatal(err)
	}
	actorA := authority.Actor{Owner: "owner", Endpoint: "A"}
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxA := context.WithValue(ctx, principalKey{}, actorA)
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	boot := func(id string) []byte {
		return []byte(fmt.Sprintf(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"device-%s"}}`, id))
	}
	dir := t.TempDir()
	open := func(id string) (*sql.DB, *endpoint.Driver) {
		t.Helper()
		db, err := sql.Open("sqlite", filepath.Join(dir, id+".sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		d, err := endpoint.Open(ctx, db, id, boot(id))
		if err != nil {
			t.Fatal(err)
		}
		return db, d
	}
	dbA, a := open("A")
	dbB, b := open("B")
	defer dbB.Close()
	draft := endpoint.Entry{OperationID: "draft-A", OriginDevice: "A", Disclosure: "shared", Reach: "device-only", Root: "root", BaseRevision: "R1", BaseEpoch: 1, RoundChoice: "frozen", FrozenMembers: []string{"m1"}, Kind: "draft", Rule: initial}
	if err = a.Put(ctx, draft); err != nil {
		t.Fatal(err)
	}
	if err = dbA.Close(); err != nil {
		t.Fatal(err)
	}
	dbA, a = open("A")
	defer dbA.Close()
	if got, err := a.Get(ctx, "draft-A"); err != nil || got.Kind != "draft" {
		t.Fatal("offline draft lost")
	}
	takeover, err := service.Takeover(ctxB, authority.TakeoverRequest{Actor: actorB, OperationID: "takeover", TargetEndpoint: "B", ExpectedEpoch: 1, OwnerConfirmed: true})
	if err != nil || takeover.Epoch != 2 {
		t.Fatal("takeover failed")
	}
	input := authority.PreviewInput{Actor: actorB, Revision: "R1", Epoch: 2, Seal: seal, Effects: "metadata-index", RoundChoice: "frozen", Rule: initial, ProposedRule: chosen, Offering: offer}
	result, err := authority.EvaluatePreview(input)
	if err != nil {
		t.Fatal(err)
	}
	req := authority.ConfirmRequest{Actor: actorB, OperationID: "decision-B", ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 2, OfferingSeal: seal, PreviewFingerprint: result.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: chosen}
	decision, err := service.Confirm(ctxB, req)
	if err != nil || decision.Status != "confirmed-pending" {
		t.Fatal("confirmation failed")
	}
	old := req
	old.Actor = actorA
	old.OperationID = "old-A"
	old.ExpectedEpoch = 1
	old.NewRule = draft.Rule
	if _, err = service.Confirm(ctxA, old); !errors.Is(err, authority.ErrStale) {
		t.Fatalf("stale A request was not retained: %v", err)
	}
	former := old
	former.OperationID = "former-A-current"
	former.ExpectedRevision = "R2"
	former.NewRevision = "R3"
	former.ExpectedEpoch = 2
	if _, err = service.Confirm(ctxA, former); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatal("former active endpoint with current basis could confirm")
	}
	if _, err = service.Conflict(ctxA, actorA, old.OperationID); err != nil {
		t.Fatal("original A conflict missing")
	}

	stale := req
	stale.OperationID = "stale-A-draft"
	stale.NewRule = draft.Rule
	stale.ExpectedEpoch = 1
	if _, err = service.Confirm(ctxB, stale); !errors.Is(err, authority.ErrStale) {
		t.Fatal("stale draft accepted")
	}
	if _, err = service.Conflict(ctxB, actorB, stale.OperationID); err != nil {
		t.Fatal("conflict missing")
	}
	current, err := service.Rule(ctxB, actorB, "R2")
	if err != nil || !reflect.DeepEqual(current, chosen) {
		t.Fatal("current alternative missing")
	}
	if saved, err := a.Get(ctx, "draft-A"); err != nil || saved.Rule.Origin != "R1" || saved.RoundChoice != "frozen" {
		t.Fatal("original draft lost")
	}
	if _, err = a.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("spurious A acknowledgment")
	}
	if _, err = b.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("spurious B acknowledgment")
	}
	verifier := func(ctx context.Context, id, revision string, rule preview.Rule) error {
		d, err := service.Decision(ctxB, actorB, id)
		if err != nil || d.Revision != revision {
			return endpoint.ErrInvalid
		}
		r, err := service.Rule(ctxB, actorB, revision)
		if err != nil || !reflect.DeepEqual(r, rule) {
			return endpoint.ErrInvalid
		}
		return nil
	}
	bad := chosen
	bad.Origin = "tampered"
	if err = b.Install(ctx, decision.OperationID, decision.Revision, bad, verifier); err == nil {
		t.Fatal("invalid install accepted")
	}
	if _, err = b.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("partial install acknowledged")
	}
	if err = b.Install(ctx, decision.OperationID, decision.Revision, chosen, verifier); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Acknowledgment(ctx, decision.OperationID); err != nil || got != "R2" {
		t.Fatal("B installation not acknowledged")
	}
	if _, err = a.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("B install acknowledged A")
	}
	if err = dbB.Close(); err != nil {
		t.Fatal(err)
	}
	dbB, b = open("B")
	defer dbB.Close()
	if got, err := b.Acknowledgment(ctx, decision.OperationID); err != nil || got != "R2" {
		t.Fatal("acknowledgment not durable")
	}
	history, err := service.Decision(ctxB, actorB, decision.OperationID)
	if err != nil || history.BasisRevision != "R1" || history.OfferingSeal != seal {
		t.Fatal("historical basis lost")
	}
}
