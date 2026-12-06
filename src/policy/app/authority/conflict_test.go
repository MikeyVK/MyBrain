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

func TestAuthorityPreservesStaleConflict(t *testing.T) {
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
	schema := "policy_conflict_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	initial := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true}
	auth := func(ctx context.Context, actor authority.Actor) error {
		if ctx.Value(principalKey{}) != actor {
			return authority.ErrUnauthorized
		}
		return nil
	}
	verify := func(context.Context, *sql.Tx, authority.ConfirmRequest) error { return nil }
	a, err := authority.Open(ctx, db, "owner", "A", "R1", initial, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	actorA := authority.Actor{Owner: "owner", Endpoint: "A"}
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxA := context.WithValue(ctx, principalKey{}, actorA)
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	takeover, err := a.Takeover(ctxB, authority.TakeoverRequest{Actor: actorB, OperationID: "takeover", TargetEndpoint: "B", ExpectedEpoch: 1, OwnerConfirmed: true})
	if err != nil || takeover.Epoch != 2 {
		t.Fatal("takeover failed")
	}
	ruleB := initial
	ruleB.Origin = "B-choice"
	accepted := authority.ConfirmRequest{Actor: actorB, OperationID: "accepted-B", ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 2, OfferingSeal: "sealed", PreviewFingerprint: "synthetic", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: ruleB}
	decision, err := a.Confirm(ctxB, accepted)
	if err != nil || decision.Status != "confirmed-pending" {
		t.Fatal("current decision failed")
	}
	ruleA := initial
	ruleA.Origin = "A-offline"
	stale := authority.ConfirmRequest{Actor: actorA, OperationID: "offline-A", ExpectedRevision: "R1", NewRevision: "A-choice", ExpectedEpoch: 1, OfferingSeal: "sealed", PreviewFingerprint: "synthetic", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "pause", NewRule: ruleA}
	if _, err = a.Confirm(ctxA, stale); !errors.Is(err, authority.ErrStale) {
		t.Fatalf("stale offline proposal was not retained: %v", err)
	}
	conflict, err := a.Conflict(ctxA, actorA, "offline-A")
	if err != nil || conflict.BasisRevision != "R1" || conflict.BasisEpoch != 1 || conflict.CurrentRevision != "R2" || conflict.CurrentEpoch != 2 || conflict.ProposedRule.Origin != "A-offline" || conflict.RoundChoice != "pause" {
		t.Fatalf("offline alternative lost: %+v %v", conflict, err)
	}
	current, err := a.Rule(ctxA, actorA, "R2")
	if err != nil || current.Origin != "B-choice" {
		t.Fatal("accepted alternative lost")
	}
	if _, err = a.Confirm(ctxA, stale); !errors.Is(err, authority.ErrStale) {
		t.Fatal("identical stale retry was not stable")
	}
	changed := stale
	changed.NewRule.Origin = "different"
	if _, err = a.Confirm(ctxA, changed); !errors.Is(err, authority.ErrOperationReused) {
		t.Fatal("changed stale retry reused operation identity")
	}
	state, err := a.Snapshot(ctxA, actorA)
	if err != nil || state.Revision != "R2" || state.Epoch != 2 {
		t.Fatal("stale submission changed effective authority")
	}
}
