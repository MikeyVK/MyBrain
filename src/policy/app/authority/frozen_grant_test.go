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
	"strconv"
	"testing"
	"time"
)

func TestFrozenMembersAndSharedBudget(t *testing.T) {
	ctx := context.Background()
	o := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 6, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 6}}}
	one := authority.FrozenOffering{Offering: o, Members: []authority.FrozenMember{{ID: "member-1", Bytes: 6}}}
	two := authority.FrozenOffering{Offering: o, Members: []authority.FrozenMember{{ID: "member-2", Bytes: 6}}}
	first, err := authority.FrozenSeal(one)
	if err != nil {
		t.Fatal(err)
	}
	second, err := authority.FrozenSeal(two)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("seal ignored equal-sized member substitution")
	}
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "grant_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	verify := func(context.Context, *sql.Tx, authority.ConfirmRequest) error { return nil }
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 2, MaxBytes: 12, RemainingCount: 2, RemainingBytes: 12}}
	a, err := authority.Open(ctx, db, "owner", "A", "R1", rule, verify, auth)
	if err != nil {
		t.Fatal(err)
	}
	s1, err := a.RegisterFrozen(authenticated, actor, one)
	if err != nil || s1 != first {
		t.Fatal("first offering registration")
	}
	s2, err := a.RegisterFrozen(authenticated, actor, two)
	if err != nil || s2 != second {
		t.Fatal("second offering registration")
	}
	req := authority.GrantRequest{Actor: actor, ID: "grant", Root: "root", Action: "metadata-index", Target: "all", Epoch: 1, MaxCount: 2, MaxBytes: 12, OwnerConfirmed: true}
	g, err := a.CreateGrant(authenticated, req)
	if err != nil || g.Status != "active" {
		t.Fatal("grant creation")
	}
	g, err = a.UseGrant(authenticated, actor, "grant", "use-1", s1)
	if err != nil || g.UsedCount != 1 || g.UsedBytes != 6 {
		t.Fatal("first offering budget")
	}
	g, err = a.UseGrant(authenticated, actor, "grant", "use-1", s1)
	if err != nil || g.UsedCount != 1 || g.UsedBytes != 6 {
		t.Fatal("retry charged twice")
	}
	if _, err = a.UseGrant(authenticated, actor, "grant", "use-1", s2); !errors.Is(err, authority.ErrOperationReused) {
		t.Fatal("changed retry accepted")
	}
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	g, err = a.UseGrant(ctxB, actorB, "grant", "use-2", s2)
	if err != nil || g.UsedCount != 2 || g.UsedBytes != 12 {
		t.Fatal("second offering budget")
	}
	g, err = a.UseGrant(authenticated, actor, "grant", "use-3", s1)
	if err != nil || g.UsedCount != 2 || g.UsedBytes != 12 {
		t.Fatal("existing member charged twice")
	}
	three := one
	three.Members = []authority.FrozenMember{{ID: "member-3", Bytes: 6}}
	s3, err := a.RegisterFrozen(authenticated, actor, three)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.UseGrant(authenticated, actor, "grant", "over-budget", s3); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatal("cumulative limit exceeded")
	}
	if err = a.SetGrantStatus(authenticated, actor, "grant", "paused", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = a.UseGrant(authenticated, actor, "grant", "paused-use", s1); err == nil {
		t.Fatal("paused grant applied")
	}
	if err = a.SetGrantStatus(authenticated, actor, "grant", "active", 1); err != nil {
		t.Fatal(err)
	}
	if err = a.SetGrantStatus(authenticated, actor, "grant", "revoked", 1); err != nil {
		t.Fatal(err)
	}
	if _, err = a.UseGrant(authenticated, actor, "grant", "revoked-use", s1); err == nil {
		t.Fatal("revoked grant applied")
	}
	if err = a.SetGrantStatus(authenticated, actor, "grant", "active", 1); err == nil {
		t.Fatal("revoked grant resumed")
	}
}

func TestSharedBudgetAcrossDifferentGrants(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "sharedbudget_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	actorA := authority.Actor{Owner: "owner", Endpoint: "A"}
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxA := context.WithValue(ctx, principalKey{}, actorA)
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 10, MaxBytes: 24, RemainingCount: 10, RemainingBytes: 12}}
	a, err := authority.Open(ctx, db, "owner", "A", "R1", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	offer := authority.FrozenOffering{Offering: preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 8, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 8}}}, Members: []authority.FrozenMember{{ID: "member-A", Bytes: 8}}}
	first, err := a.RegisterFrozen(ctxA, actorA, offer)
	if err != nil {
		t.Fatal(err)
	}
	offer.Members = []authority.FrozenMember{{ID: "member-B", Bytes: 8}}
	second, err := a.RegisterFrozen(ctxA, actorA, offer)
	if err != nil {
		t.Fatal(err)
	}
	grant := authority.GrantRequest{Actor: actorA, ID: "grant-A", Root: "root", Action: "metadata-index", Target: "all", Epoch: 1, MaxCount: 10, MaxBytes: 24, OwnerConfirmed: true}
	if _, err = a.CreateGrant(ctxA, grant); err != nil {
		t.Fatal(err)
	}
	grant.ID = "grant-B"
	if _, err = a.CreateGrant(ctxA, grant); err != nil {
		t.Fatal(err)
	}
	if _, err = a.UseGrant(ctxA, actorA, "grant-A", "first-use", first); err != nil {
		t.Fatal(err)
	}
	if _, err = a.UseGrant(ctxA, actorA, "grant-A", "first-use", first); err != nil {
		t.Fatal("identical retry failed")
	}
	if _, err = db.ExecContext(ctx, `DROP TABLE pol_shared_budget_members`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `ALTER TABLE pol_scoped_grants DROP COLUMN flow`); err != nil {
		t.Fatal(err)
	}
	a, err = authority.Open(ctx, db, "owner", "A", "R1", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal("legacy budget migration failed", err)
	}
	if g, err := a.UseGrant(ctxA, actorA, "grant-A", "first-use", first); err != nil || g.UsedCount != 1 || g.UsedBytes != 8 {
		t.Fatal("retry after migration changed usage")
	}

	if _, err = a.UseGrant(ctxB, actorB, "grant-B", "same-member-other-grant", first); err != nil {
		t.Fatal("same member was charged twice in shared ledger")
	}
	p, err := a.Preview(ctxA, actorA, authority.PublicPreviewRequest{Root: "root", Action: "metadata-index", TargetEndpoint: "B", Seal: second, RoundChoice: "pause", GrantID: "grant-B", ProposedRule: rule})
	if err != nil || p.Decision != "hold" {
		t.Fatal("shared ledger preview failed to hold")
	}
	confirm := authority.ConfirmRequest{Actor: actorA, OperationID: "shared-over-budget", ExpectedRevision: p.BaseRevision, NewRevision: "R2", ExpectedEpoch: p.AdminEpoch, OfferingSeal: second, PreviewFingerprint: p.Fingerprint, Effects: "metadata-index", TargetEndpoint: "B", GrantID: "grant-B", RoundChoice: "pause", NewRule: rule, OwnerConfirmed: true}
	if _, err = a.Confirm(ctxA, confirm); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatal("shared ledger confirmation accepted over-budget offering")
	}
	if _, err = a.UseGrant(ctxB, actorB, "grant-B", "second-use", second); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatal("shared rule budget allowed 16 bytes against 12 remaining")
	}
	grant.ID = "grant-C"
	grant.Flow = "flow-2"
	if _, err = a.CreateGrant(ctxA, grant); err != nil {
		t.Fatal(err)
	}
	if _, err = a.UseGrant(ctxB, actorB, "grant-C", "distinct-flow-use", second); err != nil {
		t.Fatal("independent flow was charged to another flow", err)
	}
}
