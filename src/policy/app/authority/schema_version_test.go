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
	"strconv"
	"testing"
	"time"
)

func TestAuthorityRejectsUnknownSchemaVersion(t *testing.T) {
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
	schema := "policy_version_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true}
	verify := func(context.Context, *sql.Tx, authority.ConfirmRequest) error { return nil }
	auth := func(context.Context, authority.Actor) error { return nil }
	a, err := authority.Open(ctx, db, "owner", "A", "R1", rule, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	if _, err = db.ExecContext(ctx, `UPDATE pol_authority_schema SET version=999 WHERE singleton=1`); err != nil {
		t.Fatalf("schema version metadata missing: %v", err)
	}
	if _, err = authority.Open(ctx, db, "owner", "A", "R1", rule, verify, auth); !errors.Is(err, authority.ErrSchemaVersion) {
		t.Fatalf("unknown schema accepted on restart: %v", err)
	}
	if _, err = a.Snapshot(ctx, actor); !errors.Is(err, authority.ErrSchemaVersion) {
		t.Fatalf("unknown schema accepted for read: %v", err)
	}
	req := authority.ConfirmRequest{Actor: actor, OperationID: "unknown-schema", ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 1, OfferingSeal: "sealed", PreviewFingerprint: "synthetic", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: rule}
	if _, err = a.Confirm(ctx, req); !errors.Is(err, authority.ErrSchemaVersion) {
		t.Fatalf("unknown schema accepted for decision: %v", err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE pol_authority_schema SET version=1 WHERE singleton=1`); err != nil {
		t.Fatal(err)
	}
	state, err := a.Snapshot(ctx, actor)
	if err != nil || state.Revision != "R1" || state.Epoch != 1 {
		t.Fatalf("schema refusal changed authority state: %+v %v", state, err)
	}
}
