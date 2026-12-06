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
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type principalKey struct{}

func TestAuthorityCASAndHistory(t *testing.T) {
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
	if _, err = db.ExecContext(ctx, `CREATE TABLE policy_preview_probe (value INTEGER)`); err != nil {
		t.Fatal("could not prepare transactional probe")
	}
	verify := func(ctx context.Context, tx *sql.Tx, req authority.ConfirmRequest) error {
		if req.PreviewFingerprint == "wrong" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO policy_preview_probe VALUES(1)`); err != nil {
				return err
			}
			return authority.ErrReevaluate
		}
		if tx == nil || req.OfferingSeal != "sealed-12" || req.Effects != "metadata-index" || (req.PreviewFingerprint != "fp-r1" && req.PreviewFingerprint != "fp-r2") {
			return authority.ErrReevaluate
		}
		return nil
	}
	authenticate := func(ctx context.Context, actor authority.Actor) error {
		if ctx.Value(principalKey{}) != actor {
			return authority.ErrUnauthorized
		}
		return nil
	}
	initialRule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}}
	a, err := authority.Open(ctx, db, "owner", "A", "R1", initialRule, verify, authenticate)
	if err != nil {
		t.Fatalf("authority initialization failed: %v", err)
	}
	actorA := authority.Actor{Owner: "owner", Endpoint: "A"}
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxA := context.WithValue(ctx, principalKey{}, actorA)
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	before, err := a.Snapshot(ctxA, actorA)
	if err != nil {
		t.Fatal(err)
	}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	call := func(rule preview.Rule) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", strings.NewReader(`{"root":"root","action":"metadata-index"}`))
		w := httptest.NewRecorder()
		preview.Handler(rule, offer).ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("preview status %d", w.Code)
		}
		var result map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	r1 := call(preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: budget})
	r2 := call(preview.Rule{Root: "root", Action: "metadata-index", Budget: budget, Groups: []preview.GroupRule{{Origin: "R2-allow", Allowed: true}, {Origin: "R2-hold", Allowed: false}}})
	origins, ok := r2["origins"].([]any)
	if !ok || len(origins) != 2 || origins[0] != "R2-allow" || origins[1] != "R2-hold" {
		t.Fatalf("missing R2 origins: %v", r2)
	}
	if r1["decision"] != "permit" || r1["origin"] != "R1" || r2["decision"] != "require-owner" || r1["count"] != float64(1) || r1["bytes"] != float64(12) || r2["count"] != float64(1) || r2["bytes"] != float64(12) {
		t.Fatalf("unexpected public previews: %v %v", r1, r2)
	}
	after, err := a.Snapshot(ctxA, actorA)
	if err != nil || before != after {
		t.Fatal("preview changed durable authority state")
	}
	first := authority.ConfirmRequest{Actor: actorA, OperationID: "op-1", ExpectedRevision: "R1", NewRevision: "R1-confirmed", ExpectedEpoch: 1, OfferingSeal: "sealed-12", PreviewFingerprint: "fp-r1", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: initialRule}
	invalid := first
	invalid.OperationID = "invalid-preview"
	invalid.PreviewFingerprint = "wrong"
	if _, err = a.Confirm(ctxA, invalid); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatalf("invalid preview accepted: %v", err)
	}
	var probeCount int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM policy_preview_probe`).Scan(&probeCount); err != nil || probeCount != 0 {
		t.Fatal("rejected preview failed to roll back transactional writes")
	}
	unchanged, err := a.Snapshot(ctxA, actorA)
	if err != nil || unchanged != before {
		t.Fatal("failed preview verification changed authority state")
	}
	unauthorized := first
	unauthorized.OperationID = "wrong-owner"
	unauthorized.Actor.Owner = "other"
	if _, err = a.Confirm(ctxA, unauthorized); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatalf("wrong owner accepted: %v", err)
	}
	if _, err = a.Confirm(ctxB, first); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatalf("forged endpoint identity accepted: %v", err)
	}
	missingChoice := first
	missingChoice.OperationID = "missing-choice"
	missingChoice.RoundChoice = ""
	if _, err = a.Confirm(ctxA, missingChoice); !errors.Is(err, authority.ErrInvalid) {
		t.Fatalf("missing round choice accepted: %v", err)
	}
	d1, err := a.Confirm(ctxA, first)
	if err != nil {
		t.Fatal(err)
	}
	if d1.BasisRevision != "R1" || d1.OfferingSeal != "sealed-12" || d1.Status != "confirmed-pending" {
		t.Fatalf("incorrect initial decision: %+v", d1)
	}
	if d1.RoundChoice != "frozen" {
		t.Fatalf("round choice was not retained: %+v", d1)
	}
	var storedRule string
	expectedRule, _ := json.Marshal(first.NewRule)
	if err = db.QueryRowContext(ctx, `SELECT rule_json FROM pol_preview_rules WHERE revision=$1`, "R1-confirmed").Scan(&storedRule); err != nil || storedRule != string(expectedRule) {
		t.Fatalf("confirmed rule not durable: %v", err)
	}
	latest, err := a.Takeover(ctxB, authority.TakeoverRequest{Actor: actorB, OperationID: "takeover-1", TargetEndpoint: "B", ExpectedEpoch: 1, OwnerConfirmed: true})
	if err != nil || latest.Epoch != 2 || latest.ActiveEndpoint != "B" {
		t.Fatalf("takeover failed: %+v %v", latest, err)
	}
	retry, err := a.Confirm(ctxA, first)
	if err != nil || retry != d1 {
		t.Fatal("identical accepted retry changed after takeover")
	}
	changed := first
	changed.NewRule.Origin = "different"
	if _, err = a.Confirm(ctxA, changed); !errors.Is(err, authority.ErrOperationReused) {
		t.Fatalf("changed retry accepted: %v", err)
	}
	changedChoice := first
	changedChoice.RoundChoice = "pause"
	if _, err = a.Confirm(ctxA, changedChoice); !errors.Is(err, authority.ErrOperationReused) {
		t.Fatalf("changed round retry accepted: %v", err)
	}
	former := authority.ConfirmRequest{Actor: actorA, OperationID: "former", ExpectedRevision: latest.Revision, NewRevision: "R2", ExpectedEpoch: latest.Epoch, OfferingSeal: "sealed-12", PreviewFingerprint: "fp-r2", Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", NewRule: preview.Rule{Root: "root", Action: "metadata-index", Budget: budget, Groups: []preview.GroupRule{{Origin: "R2-allow", Allowed: true}, {Origin: "R2-hold", Allowed: false}}}}
	if _, err = a.Confirm(ctxA, former); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatalf("former administrator accepted: %v", err)
	}
	stale := former
	stale.Actor = actorB
	stale.OperationID = "stale"
	stale.ExpectedEpoch = 1
	if _, err = a.Confirm(ctxB, stale); !errors.Is(err, authority.ErrStale) {
		t.Fatalf("stale epoch accepted: %v", err)
	}
	staleBase := former
	staleBase.Actor = actorB
	staleBase.OperationID = "stale-base"
	staleBase.ExpectedRevision = "R1"
	if _, err = a.Confirm(ctxB, staleBase); !errors.Is(err, authority.ErrStale) {
		t.Fatalf("stale base accepted: %v", err)
	}
	second := former
	second.Actor = actorB
	second.OperationID = "op-2"
	d2, err := a.Confirm(ctxB, second)
	if err != nil || d2.Revision != "R2" {
		t.Fatalf("new current decision failed: %+v %v", d2, err)
	}
	historical, err := a.Decision(ctxA, actorA, "op-1")
	if err != nil || historical != d1 || historical.BasisRevision != "R1" {
		t.Fatalf("historical basis was not retained: %+v %v", historical, err)
	}
}
