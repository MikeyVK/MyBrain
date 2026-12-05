// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority_test

import (
	"bytes"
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
	"strconv"
	"testing"
	"time"
)

func TestPublicPreviewProvidesConfirmBasis(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "pubpreview_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = db.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: budget}
	next := rule
	next.Origin = "R2"
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	service, err := authority.Open(ctx, db, "owner", "A", "R1", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := authority.Actor{Owner: "owner", Endpoint: "A"}
	authenticated := context.WithValue(ctx, principalKey{}, actor)
	offer := authority.FrozenOffering{Offering: preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}, Members: []authority.FrozenMember{{ID: "member", Bytes: 12}}}
	seal, err := service.RegisterFrozen(authenticated, actor, offer)
	if err != nil {
		t.Fatal(err)
	}
	handler := service.PreviewHandler(func(*http.Request) (authority.Actor, error) { return actor, nil })
	call := func() authority.PublicPreview {
		t.Helper()
		body, _ := json.Marshal(authority.PublicPreviewRequest{Root: "root", Action: "metadata-index", TargetEndpoint: "B", Seal: seal, RoundChoice: "pause", ProposedRule: next})
		r := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)).WithContext(authenticated)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("public preview unavailable: %d", w.Code)
		}
		var result authority.PublicPreview
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	var operationsBefore int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM pol_authority_operations`).Scan(&operationsBefore); err != nil {
		t.Fatal(err)
	}
	before, err := service.Snapshot(authenticated, actor)
	if err != nil {
		t.Fatal(err)
	}
	p := call()
	after, err := service.Snapshot(authenticated, actor)
	if err != nil || before != after {
		t.Fatal("preview mutated authority")
	}
	var operationsAfter int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM pol_authority_operations`).Scan(&operationsAfter); err != nil || operationsAfter != operationsBefore {
		t.Fatal("preview wrote an operation")
	}
	if p.BaseRevision != "R1" || p.AdminEpoch != 1 || p.Fingerprint == "" || p.Decision != "permit" {
		t.Fatal("preview omitted current basis")
	}
	req := authority.ConfirmRequest{Actor: actor, OperationID: "public-preview", ExpectedRevision: p.BaseRevision, NewRevision: "R2", ExpectedEpoch: p.AdminEpoch, OfferingSeal: seal, PreviewFingerprint: p.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "pause", TargetEndpoint: "B", NewRule: next}
	decision, err := service.Confirm(authenticated, req)
	if err != nil || decision.BasisRevision != "R1" {
		t.Fatal("public preview could not confirm")
	}
	p = call()
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	if _, err = service.Takeover(ctxB, authority.TakeoverRequest{Actor: actorB, OperationID: "takeover-preview", TargetEndpoint: "B", ExpectedEpoch: p.AdminEpoch, OwnerConfirmed: true}); err != nil {
		t.Fatal(err)
	}
	stale := req
	stale.OperationID = "stale-preview"
	stale.ExpectedRevision = p.BaseRevision
	stale.NewRevision = "R3"
	stale.ExpectedEpoch = p.AdminEpoch
	stale.PreviewFingerprint = p.Fingerprint
	if _, err = service.Confirm(authenticated, stale); !errors.Is(err, authority.ErrStale) {
		t.Fatal("changed preview basis accepted")
	}
}
