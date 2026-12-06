// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

func TestAuthorityConcurrentCAS(t *testing.T) {
	ctx := context.Background()
	dsn := os.Getenv("MYBRAIN_TEST_PG_DSN")
	if dsn == "" {
		t.Fatal("synthetic PostgreSQL configuration missing")
	}
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("database open failed")
	}
	defer admin.Close()
	schema := "policy_race_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	db, err := sql.Open("pgx", dsn+"&search_path="+schema)
	if err != nil {
		t.Fatal("scoped database open failed")
	}
	defer db.Close()
	entered := make(chan struct{})
	release := make(chan struct{})
	verify := func(_ context.Context, _ *sql.Tx, req authority.ConfirmRequest) error {
		if req.OperationID == "race-a" {
			close(entered)
			<-release
		}
		return nil
	}
	auth := func(_ context.Context, actor authority.Actor) error {
		if actor.Owner != "owner" || actor.Endpoint != "A" {
			return authority.ErrUnauthorized
		}
		return nil
	}
	initialRule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true}
	a, err := authority.Open(ctx, db, "owner", "A", "R1", initialRule, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	makeReq := func(id, revision string) authority.ConfirmRequest {
		return authority.ConfirmRequest{Actor: actor, OperationID: id, ExpectedRevision: "R1", NewRevision: revision, ExpectedEpoch: 1, OfferingSeal: "sealed-12", PreviewFingerprint: "synthetic", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: initialRule}
	}
	results := make(chan error, 2)
	go func() { _, err := a.Confirm(ctx, makeReq("race-a", "R2")); results <- err }()
	select {
	case <-entered:
	case <-time.After(15 * time.Second):
		close(release)
		t.Fatal("first transaction did not acquire the authority lock")
	}
	go func() { _, err := a.Confirm(ctx, makeReq("race-b", "R3")); results <- err }()
	deadline := time.Now().Add(15 * time.Second)
	waiting := false
	for time.Now().Before(deadline) {
		var n int
		err = admin.QueryRowContext(ctx, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() AND wait_event_type='Lock' AND query LIKE '%pol_authority_state%FOR UPDATE%'`).Scan(&n)
		if err != nil {
			close(release)
			t.Fatal(err)
		}
		if n > 0 {
			waiting = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	close(release)
	if !waiting {
		t.Fatal("second transaction did not reach the locked CAS")
	}
	first, second := <-results, <-results
	success, stale := 0, 0
	for _, err := range []error{first, second} {
		if err == nil {
			success++
		} else if errors.Is(err, authority.ErrStale) {
			stale++
		} else {
			t.Errorf("unclassified concurrent outcome: %v", err)
		}
	}
	if success != 1 || stale != 1 {
		t.Fatalf("concurrent outcomes success=%d stale=%d", success, stale)
	}
	state, err := a.Snapshot(ctx, actor)
	if err != nil || state.Revision != "R2" || state.Epoch != 1 {
		t.Fatalf("incorrect committed CAS state: %+v %v", state, err)
	}
}
