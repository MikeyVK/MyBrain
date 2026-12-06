// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestAuthorityTrustedPreviewRevalidation(t *testing.T) {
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
	schema := "policy_verified_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	auth := func(ctx context.Context, actor authority.Actor) error {
		if ctx.Value(principalKey{}) != actor {
			return authority.ErrUnauthorized
		}
		return nil
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R2", Allowed: true, Budget: budget}
	a, err := authority.Open(ctx, db, "owner", "B", "R2", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	seal, err := authority.OfferingSeal(offer)
	if err != nil {
		t.Fatal(err)
	}
	ob, _ := json.Marshal(offer)
	if _, err = db.ExecContext(ctx, `INSERT INTO pol_preview_offerings VALUES($1,$2,$3)`, seal, "Offering/1", string(ob)); err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "B"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	current, err := a.Snapshot(authenticated, actor)
	if err != nil || current.Revision != "R2" || current.Epoch != 1 {
		t.Fatalf("unexpected authority basis: %+v %v", current, err)
	}
	newRule := rule
	newRule.Origin = "R3"
	input := authority.PreviewInput{Actor: actor, Revision: current.Revision, Epoch: current.Epoch, Seal: seal, Effects: "metadata-index", RoundChoice: "frozen", Rule: rule, ProposedRule: newRule, Offering: offer}
	result, err := authority.EvaluatePreview(input)
	if err != nil || result.Decision != "permit" || result.Origin != "R2" {
		t.Fatalf("preview failed: %+v %v", result, err)
	}
	req := authority.ConfirmRequest{Actor: actor, OperationID: "real-preview", ExpectedRevision: current.Revision, NewRevision: "R3", ExpectedEpoch: current.Epoch, OfferingSeal: input.Seal, PreviewFingerprint: result.Fingerprint, Effects: input.Effects, OwnerConfirmed: true, RoundChoice: "frozen", NewRule: newRule}
	forged := req
	forged.OperationID = "changed-proposed-rule"
	forged.NewRule.Origin = "tampered"
	if _, err = a.Confirm(authenticated, forged); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatalf("changed proposed rule accepted: %v", err)
	}
	forgedRound := req
	forgedRound.OperationID = "changed-round"
	forgedRound.RoundChoice = "pause"
	if _, err = a.Confirm(authenticated, forgedRound); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatalf("changed round choice accepted: %v", err)
	}
	changed := offer
	changed.ObservedAt = "2026-01-02T00:00:00Z"
	cb, _ := json.Marshal(changed)
	if _, err = db.ExecContext(ctx, `UPDATE pol_preview_offerings SET offering_json=$1 WHERE seal=$2`, string(cb), seal); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Confirm(authenticated, req); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatalf("changed sealed input accepted: %v", err)
	}
	after, err := a.Snapshot(authenticated, actor)
	if err != nil || after != current {
		t.Fatal("failed revalidation changed authority state")
	}
	if _, err = db.ExecContext(ctx, `UPDATE pol_preview_offerings SET offering_json=$1 WHERE seal=$2`, string(ob), seal); err != nil {
		t.Fatal(err)
	}
	decision, err := a.Confirm(authenticated, req)
	var storedRule string
	expectedRule, _ := json.Marshal(newRule)
	if readErr := db.QueryRowContext(ctx, `SELECT rule_json FROM pol_preview_rules WHERE revision=$1`, "R3").Scan(&storedRule); readErr != nil || storedRule != string(expectedRule) {
		t.Fatal("new immutable rule was not stored")
	}
	if err != nil || decision.BasisRevision != "R2" || decision.PreviewFingerprint != result.Fingerprint {
		t.Fatalf("matching preview not confirmed: %+v %v", decision, err)
	}
}
