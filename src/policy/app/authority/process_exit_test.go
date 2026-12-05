// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority_test

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"
)

func TestAuthorityProcessExitBoundary(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "policy_exit_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	initial := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true}
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	verify := func(context.Context, *sql.Tx, authority.ConfirmRequest) error { return nil }
	a, err := authority.Open(ctx, db, "owner", "A", "R1", initial, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `CREATE TABLE exit_probe (value INTEGER)`); err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	child := func(stage string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestAuthorityProcessExitChild$")
		cmd.Env = append(os.Environ(), "MYBRAIN_C5_EXIT_STAGE="+stage, "MYBRAIN_C5_EXIT_SCHEMA="+schema)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("authority child failed: %s", out)
		}
	}
	child("before")
	snap, err := a.Snapshot(authenticated, actor)
	if err != nil || snap.Revision != "R1" {
		t.Fatal("uncommitted revision survived process exit")
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM exit_probe`).Scan(&count); err != nil || count != 0 {
		t.Fatal("transactional write survived process exit")
	}
	if _, err = a.Decision(authenticated, actor, "exit-before"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("uncommitted decision survived process exit")
	}
	child("after")
	a, err = authority.Open(ctx, db, "owner", "A", "R1", initial, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	d, err := a.Decision(authenticated, actor, "exit-after")
	if err != nil || d.Revision != "R2" || d.BasisRevision != "R1" {
		t.Fatal("committed decision lost after process exit")
	}
}
func TestAuthorityProcessExitChild(t *testing.T) {
	stage := os.Getenv("MYBRAIN_C5_EXIT_STAGE")
	if stage == "" {
		t.Skip("executed by process exit test")
	}
	schema := os.Getenv("MYBRAIN_C5_EXIT_SCHEMA")
	if stage != "before" && stage != "after" {
		t.Fatal("unknown synthetic stage")
	}
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	initial := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true}
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	verify := func(ctx context.Context, tx *sql.Tx, req authority.ConfirmRequest) error {
		if stage == "before" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO exit_probe VALUES(1)`); err != nil {
				return err
			}
			os.Exit(0)
		}
		return nil
	}
	service, err := authority.Open(ctx, db, "owner", "A", "R1", initial, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	req := authority.ConfirmRequest{Actor: actor, OperationID: "exit-" + stage, ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 1, OfferingSeal: "synthetic-seal", PreviewFingerprint: "synthetic-preview", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "pause", NewRule: initial}
	if _, err = service.Confirm(authenticated, req); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}
