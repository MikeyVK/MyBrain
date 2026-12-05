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

func TestPublicPreviewRechecksSharedLedger(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "ledgerpreview_" + strconv.FormatInt(time.Now().UnixNano(), 10)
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
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}}
	service, err := authority.Open(ctx, db, "owner", "A", "R1", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	offer := authority.FrozenOffering{Offering: preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}, Members: []authority.FrozenMember{{ID: "member-1", Bytes: 12}}}
	first, err := service.RegisterFrozen(authenticated, actor, offer)
	if err != nil {
		t.Fatal(err)
	}
	offer.Members = []authority.FrozenMember{{ID: "member-2", Bytes: 12}}
	second, err := service.RegisterFrozen(authenticated, actor, offer)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateGrant(authenticated, authority.GrantRequest{Actor: actor, ID: "shared-ledger", Root: "root", Action: "metadata-index", Target: "A", Epoch: 1, MaxCount: 2, MaxBytes: 24, OwnerConfirmed: true})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"Root": "root", "Action": "metadata-index", "TargetEndpoint": "A", "Seal": first, "RoundChoice": "pause", "GrantID": "shared-ledger", "ProposedRule": rule})
	handler := service.PreviewHandler(func(*http.Request) (authority.Actor, error) { return actor, nil })
	req := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)).WithContext(authenticated)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("public preview omitted shared ledger: %d", w.Code)
	}
	var result authority.PublicPreview
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Fingerprint == "" {
		t.Fatal("ledger preview missing fingerprint")
	}
	if _, err = service.UseGrant(authenticated, actor, "shared-ledger", "charge-second", second); err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(map[string]any{"GrantID": "shared-ledger"})
	var confirm authority.ConfirmRequest
	if err = json.Unmarshal(encoded, &confirm); err != nil {
		t.Fatal(err)
	}
	confirm.Actor = actor
	confirm.OperationID = "stale-ledger"
	confirm.ExpectedRevision = result.BaseRevision
	confirm.NewRevision = "R2"
	confirm.ExpectedEpoch = result.AdminEpoch
	confirm.OfferingSeal = first
	confirm.PreviewFingerprint = result.Fingerprint
	confirm.Effects = "metadata-index"
	confirm.TargetEndpoint = "A"
	confirm.RoundChoice = "pause"
	confirm.NewRule = rule
	confirm.OwnerConfirmed = true
	if _, err = service.Confirm(authenticated, confirm); !errors.Is(err, authority.ErrReevaluate) {
		t.Fatal("changed ledger accepted without reevaluation")
	}
}

func TestTargetedLegacyOfferingCannotConfirm(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "legacytarget_" + strconv.FormatInt(time.Now().UnixNano(), 10)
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
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}}
	service, err := authority.Open(ctx, db, "owner", "A", "R1", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	seal, err := authority.OfferingSeal(offer)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(offer)
	if _, err = db.ExecContext(ctx, `INSERT INTO pol_preview_offerings VALUES($1,'Offering/1',$2)`, seal, string(raw)); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(authority.PublicPreviewRequest{Root: "root", Action: "metadata-index", TargetEndpoint: "B", Seal: seal, RoundChoice: "pause", ProposedRule: rule})
	r := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)).WithContext(authenticated)
	w := httptest.NewRecorder()
	service.PreviewHandler(func(*http.Request) (authority.Actor, error) { return actor, nil }).ServeHTTP(w, r)
	if w.Code == http.StatusOK {
		t.Error("targeted public preview accepted legacy seal without members")
	}
	p, err := authority.EvaluatePreview(authority.PreviewInput{Actor: actor, Revision: "R1", Epoch: 1, Seal: seal, Effects: "metadata-index", RoundChoice: "pause", TargetEndpoint: "B", Rule: rule, ProposedRule: rule, Offering: offer})
	if err != nil {
		t.Fatal(err)
	}
	req := authority.ConfirmRequest{Actor: actor, OperationID: "legacy-target", ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 1, OfferingSeal: seal, PreviewFingerprint: p.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "pause", TargetEndpoint: "B", NewRule: rule}
	if _, err = service.Confirm(authenticated, req); !errors.Is(err, authority.ErrReevaluate) {
		t.Error("targeted confirmation accepted legacy seal without members")
	}
}

func TestPublicPreviewHoldsIncompleteAndHidesForeignMetadata(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := "previewmeta_" + strconv.FormatInt(time.Now().UnixNano(), 10)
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
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}}
	service, err := authority.Open(ctx, db, "owner", "A", "R1", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	f := authority.FrozenOffering{Offering: offer, Members: []authority.FrozenMember{{ID: "member", Bytes: 12}}}
	complete, err := service.RegisterFrozen(authenticated, actor, f)
	if err != nil {
		t.Fatal(err)
	}
	observation := func(o preview.Offering) string {
		t.Helper()
		ref, err := service.RecordObservation(authenticated, actor, o)
		if err != nil {
			t.Fatal(err)
		}
		return ref
	}
	partial := offer
	partial.Complete = false
	legacyRef, err := authority.OfferingSeal(partial)
	if err != nil {
		t.Fatal(err)
	}
	legacyRaw, err := json.Marshal(partial)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO pol_preview_offerings VALUES($1,'Offering/1',$2)`, legacyRef, string(legacyRaw)); err != nil {
		t.Fatal(err)
	}
	partialRef, err := service.RecordObservation(authenticated, actor, partial)
	if err != nil {
		t.Fatalf("legacy observation reference collides: %v", err)
	}
	unsealed := offer
	unsealed.Sealed = false
	unsealedRef := observation(unsealed)
	handler := service.PreviewHandler(func(*http.Request) (authority.Actor, error) { return actor, nil })
	call := func(root, seal string, grants ...string) map[string]any {
		grant := ""
		if len(grants) > 0 {
			grant = grants[0]
		}
		t.Helper()
		body, _ := json.Marshal(authority.PublicPreviewRequest{Root: root, Action: "metadata-index", TargetEndpoint: "B", Seal: seal, RoundChoice: "pause", GrantID: grant, ProposedRule: rule})
		r := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)).WithContext(authenticated)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Errorf("public bounded preview returned status %d", w.Code)
			return nil
		}
		var v map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	check := func(v map[string]any, decision string, done bool) {
		t.Helper()
		if v["decision"] != decision || v["count"] != float64(1) || v["bytes"] != float64(12) || v["complete"] != done || v["fresh"] != true || v["observed_at"] != "2026-01-01T00:00:00Z" {
			t.Errorf("public bounded metadata missing or incorrect: %v", v)
		}
	}
	check(call("root", complete), "permit", true)
	check(call("root", partialRef), "hold", false)
	check(call("root", legacyRef), "hold", false)
	check(call("root", unsealedRef), "hold", true)
	check(call("root", partialRef, "unavailable-grant"), "hold", false)
	foreign := call("foreign", complete)
	if foreign["decision"] != "hold" {
		t.Errorf("foreign root did not hold: %v", foreign)
	}
	for _, k := range []string{"count", "bytes", "complete", "fresh", "observed_at"} {
		if _, ok := foreign[k]; ok {
			t.Errorf("foreign root leaked %s", k)
		}
	}
}
