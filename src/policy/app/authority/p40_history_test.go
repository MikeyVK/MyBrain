// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

func TestAuthorityP40History(t *testing.T) {
	ctx := context.Background()
	dsn := os.Getenv("MYBRAIN_TEST_PG_DSN")
	if dsn == "" {
		t.Fatal("synthetic PostgreSQL configuration missing")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("database open failed")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "policy_p40_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	r1 := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: budget}
	r2 := preview.Rule{Root: "root", Action: "metadata-index", Budget: budget, Groups: []preview.GroupRule{{Origin: "R2-allow", Allowed: true}, {Origin: "R2-hold", Allowed: false}}}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	seal, err := authority.OfferingSeal(offer)
	if err != nil {
		t.Fatal(err)
	}
	auth := func(ctx context.Context, actor authority.Actor) error {
		if ctx.Value(principalKey{}) != actor {
			return authority.ErrUnauthorized
		}
		return nil
	}
	a, err := authority.Open(ctx, db, "owner", "A", "R1", r1, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(offer)
	if _, err = db.ExecContext(ctx, `INSERT INTO pol_preview_offerings VALUES($1,$2,$3)`, seal, "Offering/1", string(raw)); err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	before, err := a.Snapshot(authenticated, actor)
	if err != nil {
		t.Fatal(err)
	}
	one := authority.PreviewInput{Actor: actor, Revision: "R1", Epoch: 1, Seal: seal, Effects: "metadata-index", RoundChoice: "frozen", Rule: r1, ProposedRule: r2, Offering: offer}
	p1, err := authority.EvaluatePreview(one)
	if err != nil || p1.Decision != "permit" || p1.Origin != "R1" {
		t.Fatalf("R1 preview failed: %+v %v", p1, err)
	}
	other := one
	other.Actor = authority.Actor{Owner: "owner", Endpoint: "B"}
	otherPreview, err := authority.EvaluatePreview(other)
	if err != nil || otherPreview.Fingerprint == p1.Fingerprint {
		t.Fatal("preview fingerprint did not bind the authenticated endpoint")
	}
	unchanged, err := a.Snapshot(authenticated, actor)
	if err != nil || unchanged != before {
		t.Fatal("R1 preview changed authority state")
	}
	req := authority.ConfirmRequest{Actor: actor, OperationID: "P40-D1", ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 1, OfferingSeal: seal, PreviewFingerprint: p1.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: r2}
	d1, err := a.Confirm(authenticated, req)
	if err != nil || d1.BasisRevision != "R1" || d1.OfferingSeal != seal || d1.Status != "confirmed-pending" {
		t.Fatalf("D1 confirmation failed: %+v %v", d1, err)
	}
	current, err := a.Snapshot(authenticated, actor)
	if err != nil || current.Revision != "R2" {
		t.Fatal("R2 was not current")
	}
	two := authority.PreviewInput{Actor: actor, Revision: "R2", Epoch: 1, Seal: seal, Effects: "metadata-index", RoundChoice: "frozen", Rule: r2, ProposedRule: r2, Offering: offer}
	p2, err := authority.EvaluatePreview(two)
	if err != nil || p2.Decision != "require-owner" || len(p2.Origins) != 2 || p2.Origins[0] != "R2-allow" || p2.Origins[1] != "R2-hold" {
		t.Fatalf("R2 preview failed: %+v %v", p2, err)
	}
	after, err := a.Snapshot(authenticated, actor)
	if err != nil || after != current {
		t.Fatal("R2 preview changed authority state")
	}
	history, err := a.Decision(authenticated, actor, "P40-D1")
	if err != nil || history != d1 || history.BasisRevision != "R1" || history.OfferingSeal != seal || history.PreviewFingerprint != p1.Fingerprint {
		t.Fatalf("D1 original basis was not retained: %+v %v", history, err)
	}
}
