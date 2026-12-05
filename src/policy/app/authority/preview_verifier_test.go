// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

type sqlEvidence struct{}

func (sqlEvidence) ReadPreviewInputs(ctx context.Context, tx *sql.Tx, revision, seal string) (preview.Rule, preview.Offering, error) {
	var r, o string
	err := tx.QueryRowContext(ctx, `SELECT rule_json, offering_json FROM policy_verified_fixture WHERE revision=$1 AND seal=$2`, revision, seal).Scan(&r, &o)
	if err != nil {
		return preview.Rule{}, preview.Offering{}, err
	}
	var rule preview.Rule
	var offer preview.Offering
	if err = json.Unmarshal([]byte(r), &rule); err != nil {
		return rule, offer, err
	}
	err = json.Unmarshal([]byte(o), &offer)
	return rule, offer, err
}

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
	if _, err = db.ExecContext(ctx, `CREATE TABLE policy_verified_fixture (revision TEXT, seal TEXT, rule_json TEXT, offering_json TEXT)`); err != nil {
		t.Fatal(err)
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R2", Allowed: true, Budget: budget}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	rb, _ := json.Marshal(rule)
	ob, _ := json.Marshal(offer)
	if _, err = db.ExecContext(ctx, `INSERT INTO policy_verified_fixture VALUES($1,$2,$3,$4)`, "R2", "sealed-12", string(rb), string(ob)); err != nil {
		t.Fatal(err)
	}
	auth := func(ctx context.Context, actor authority.Actor) error {
		if ctx.Value(principalKey{}) != actor {
			return authority.ErrUnauthorized
		}
		return nil
	}
	a, err := authority.Open(ctx, db, "owner", "B", "R2", authority.NewPreviewVerifier(sqlEvidence{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "B"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	current, err := a.Snapshot(authenticated, actor)
	if err != nil || current.Revision != "R2" || current.Epoch != 1 {
		t.Fatalf("unexpected authority basis: %+v %v", current, err)
	}
	input := authority.PreviewInput{Revision: current.Revision, Epoch: current.Epoch, Seal: "sealed-12", Effects: "metadata-index", Rule: rule, Offering: offer}
	result, err := authority.EvaluatePreview(input)
	if err != nil || result.Decision != "permit" || result.Origin != "R2" {
		t.Fatalf("preview failed: %+v %v", result, err)
	}
	req := authority.ConfirmRequest{Actor: actor, OperationID: "real-preview", ExpectedRevision: current.Revision, NewRevision: "R3", ExpectedEpoch: current.Epoch, OfferingSeal: input.Seal, PreviewFingerprint: result.Fingerprint, Effects: input.Effects, OwnerConfirmed: true}
	changed := offer
	changed.ObservedAt = "2026-01-02T00:00:00Z"
	cb, _ := json.Marshal(changed)
	if _, err = db.ExecContext(ctx, `UPDATE policy_verified_fixture SET offering_json=$1`, string(cb)); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Confirm(authenticated, req); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatalf("changed sealed input accepted: %v", err)
	}
	after, err := a.Snapshot(authenticated, actor)
	if err != nil || after != current {
		t.Fatal("failed revalidation changed authority state")
	}
	if _, err = db.ExecContext(ctx, `UPDATE policy_verified_fixture SET offering_json=$1`, string(ob)); err != nil {
		t.Fatal(err)
	}
	decision, err := a.Confirm(authenticated, req)
	if err != nil || decision.BasisRevision != "R2" || decision.PreviewFingerprint != result.Fingerprint {
		t.Fatalf("matching preview not confirmed: %+v %v", decision, err)
	}
}
