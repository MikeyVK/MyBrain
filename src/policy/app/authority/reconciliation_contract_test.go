// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/mikeyvk/mybrain/policy/app/authority"
	"github.com/mikeyvk/mybrain/policy/app/endpoint"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"
)

func TestTwoEndpointsDurableReconciliation(t *testing.T) {
	ctx := context.Background()
	pg, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	pg.SetMaxOpenConns(1)
	schema := "policy_c5_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = pg.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer pg.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = pg.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	budget := &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	initial := preview.Rule{Root: "root", Action: "metadata-index", Origin: "R1", Allowed: true, Budget: budget}
	chosen := preview.Rule{Root: "root", Action: "metadata-index", Origin: "B-choice", Allowed: true, Budget: budget}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	frozen := authority.FrozenOffering{Offering: offer, Members: []authority.FrozenMember{{ID: "member-1", Bytes: 12}}}
	seal, err := authority.FrozenSeal(frozen)
	if err != nil {
		t.Fatal(err)
	}
	auth := func(ctx context.Context, a authority.Actor) error {
		if ctx.Value(principalKey{}) != a {
			return authority.ErrUnauthorized
		}
		return nil
	}
	service, err := authority.Open(ctx, pg, "owner", "A", "R1", initial, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	actorA := authority.Actor{Owner: "owner", Endpoint: "A"}
	actorB := authority.Actor{Owner: "owner", Endpoint: "B"}
	ctxA := context.WithValue(ctx, principalKey{}, actorA)
	ctxB := context.WithValue(ctx, principalKey{}, actorB)
	registered, err := service.RegisterFrozen(ctxA, actorA, frozen)
	if err != nil || registered != seal {
		t.Fatal("frozen offering registration failed")
	}
	boot := func(id string) []byte {
		return []byte(fmt.Sprintf(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"device-%s"}}`, id))
	}
	dir := t.TempDir()
	open := func(id string) (*sql.DB, *endpoint.Driver) {
		t.Helper()
		db, err := sql.Open("sqlite", filepath.Join(dir, id+".sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		d, err := endpoint.Open(ctx, db, id, boot(id))
		if err != nil {
			t.Fatal(err)
		}
		return db, d
	}
	dbA, a := open("A")
	dbB, b := open("B")
	defer dbB.Close()
	draft := endpoint.Entry{OperationID: "draft-A", OriginDevice: "A", Disclosure: "shared", Reach: "device-only", Root: "root", BaseRevision: "R1", BaseEpoch: 1, RoundChoice: "frozen", FrozenMembers: []string{"m1"}, Kind: "draft", Rule: initial}
	if err = a.Put(ctx, draft); err != nil {
		t.Fatal(err)
	}
	localAll := endpoint.Entry{OperationID: "offline-all-A", OriginDevice: "A", Disclosure: "shared", Reach: "all", Root: "root", BaseRevision: "R1", BaseEpoch: 1, RoundChoice: "frozen", FrozenMembers: []string{"m1"}, Kind: "local-confirmed", Rule: chosen}
	if err = a.Put(ctx, localAll); err != nil {
		t.Fatal(err)
	}
	if err = b.AcceptShared(ctx, localAll); err != nil {
		t.Fatal(err)
	}
	beforeShared, err := b.Get(ctx, localAll.OperationID)
	if err != nil || endpoint.Applies(beforeShared, "B") {
		t.Fatal("offline all choice applied on B before NAS confirmation")
	}
	if err = dbA.Close(); err != nil {
		t.Fatal(err)
	}
	dbA, a = open("A")
	defer dbA.Close()
	if got, err := a.Get(ctx, "draft-A"); err != nil || got.Kind != "draft" {
		t.Fatal("offline draft lost")
	}
	takeover, err := service.Takeover(ctxB, authority.TakeoverRequest{Actor: actorB, OperationID: "takeover", TargetEndpoint: "B", ExpectedEpoch: 1, OwnerConfirmed: true})
	if err != nil || takeover.Epoch != 2 {
		t.Fatal("takeover failed")
	}
	input := authority.PreviewInput{Actor: actorB, Revision: "R1", Epoch: 2, Seal: seal, Effects: "metadata-index", RoundChoice: "frozen", TargetEndpoint: "B", Rule: initial, ProposedRule: chosen, Offering: offer}
	result, err := authority.EvaluatePreview(input)
	if err != nil {
		t.Fatal(err)
	}
	req := authority.ConfirmRequest{Actor: actorB, OperationID: "decision-B", ExpectedRevision: "R1", NewRevision: "R2", ExpectedEpoch: 2, OfferingSeal: seal, PreviewFingerprint: result.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", TargetEndpoint: "B", NewRule: chosen}
	decision, err := service.Confirm(ctxB, req)
	if err != nil || decision.Status != "confirmed-pending" {
		t.Fatal("confirmation failed")
	}
	old := req
	old.Actor = actorA
	old.OperationID = "old-A"
	old.ExpectedEpoch = 1
	old.NewRule = draft.Rule
	if _, err = service.Confirm(ctxA, old); !errors.Is(err, authority.ErrStale) {
		t.Fatalf("stale A request was not retained: %v", err)
	}
	former := old
	former.OperationID = "former-A-current"
	former.ExpectedRevision = "R2"
	former.NewRevision = "R3"
	former.ExpectedEpoch = 2
	if _, err = service.Confirm(ctxA, former); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatal("former active endpoint with current basis could confirm")
	}
	if _, err = service.Conflict(ctxA, actorA, old.OperationID); err != nil {
		t.Fatal("original A conflict missing")
	}

	stale := req
	stale.OperationID = "stale-A-draft"
	stale.NewRule = draft.Rule
	stale.ExpectedEpoch = 1
	if _, err = service.Confirm(ctxB, stale); !errors.Is(err, authority.ErrStale) {
		t.Fatal("stale draft accepted")
	}
	if _, err = service.Conflict(ctxB, actorB, stale.OperationID); err != nil {
		t.Fatal("conflict missing")
	}
	current, err := service.Rule(ctxB, actorB, "R2")
	if err != nil || !reflect.DeepEqual(current, chosen) {
		t.Fatal("current alternative missing")
	}
	if saved, err := a.Get(ctx, "draft-A"); err != nil || saved.Rule.Origin != "R1" || saved.RoundChoice != "frozen" {
		t.Fatal("original draft lost")
	}
	if queued, err := a.Outbox(ctx); err != nil || len(queued) != 1 || queued[0].OperationID != "offline-all-A" {
		t.Fatal("unconfirmed draft dispatched or confirmed choice missing")
	}
	if _, _, err := b.Effective(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("rule installed before explicit installation")
	}
	if _, err = a.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("spurious A acknowledgment")
	}
	if _, err = b.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("spurious B acknowledgment")
	}
	product, err := service.Compose(ctxB, actorB, []authority.EndpointBinding{{Device: "A", DB: dbA, Bootstrap: boot("A")}, {Device: "B", DB: dbB, Bootstrap: boot("B")}})
	if err != nil {
		t.Fatal(err)
	}
	a, _ = product.Endpoint("A")
	b, _ = product.Endpoint("B")
	if err = b.Install(ctxB, decision.OperationID, "R-old", chosen); !errors.Is(err, authority.ErrStale) {
		t.Fatal("old version accepted for installation")
	}
	bad := chosen
	bad.Origin = "tampered"
	if err = b.Install(ctxB, decision.OperationID, decision.Revision, bad); err == nil {
		t.Fatal("invalid install accepted")
	}
	if _, err = b.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("partial install acknowledged")
	}
	if _, _, err := b.Effective(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("partial install changed effective rule")
	}
	if _, err = dbB.ExecContext(ctx, `CREATE TRIGGER reject_install BEFORE INSERT ON endpoint_entries WHEN NEW.operation_id='installed:current' BEGIN SELECT RAISE(FAIL,'synthetic install failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err = b.Install(ctxB, decision.OperationID, decision.Revision, chosen); err == nil {
		t.Fatal("partial SQLite failure accepted")
	}
	if _, err = b.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("failed transaction left receipt")
	}
	if _, _, err = b.Effective(ctx); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("failed transaction left effective state")
	}
	if _, err = dbB.ExecContext(ctx, `DROP TRIGGER reject_install`); err != nil {
		t.Fatal(err)
	}
	if err = product.Install(ctxA, actorA, decision.OperationID); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatal("wrong device installed scoped revision")
	}
	if _, err = service.Acknowledgment(ctxA, actorA, "B", decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("NAS has spurious acknowledgment")
	}
	if err = product.Acknowledge(ctxB, actorB, decision.OperationID, decision.Revision); err == nil {
		t.Fatal("NAS accepted missing receipt")
	}
	if err = product.Install(ctxB, actorB, decision.OperationID); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Acknowledgment(ctx, decision.OperationID); err != nil || got != "R2" {
		t.Fatal("B installation not acknowledged")
	}
	if _, err = a.Acknowledgment(ctx, decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("B install acknowledged A")
	}
	if err = product.Acknowledge(ctxA, actorB, decision.OperationID, decision.Revision); !errors.Is(err, authority.ErrUnauthorized) {
		t.Fatal("forged acknowledgment accepted")
	}
	if err = product.Acknowledge(ctxB, actorB, decision.OperationID, "wrong-revision"); err == nil {
		t.Fatal("mismatched receipt accepted")
	}
	if err = product.Acknowledge(ctxB, actorB, decision.OperationID, decision.Revision); err != nil {
		t.Fatal(err)
	}
	if err = product.Acknowledge(ctxB, actorB, decision.OperationID, decision.Revision); err != nil {
		t.Fatal("identical receipt retry failed")
	}
	ack, err := service.Acknowledgment(ctxA, actorA, "B", decision.OperationID)
	if err != nil || ack.Device != "B" || ack.DecisionID != decision.OperationID || ack.Revision != "R2" {
		t.Fatal("NAS receipt mismatch")
	}
	if _, err = service.Acknowledgment(ctxB, actorB, "A", decision.OperationID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("B receipt applied to A")
	}

	if err = dbB.Close(); err != nil {
		t.Fatal(err)
	}
	dbB, b = open("B")
	defer dbB.Close()
	if got, err := b.Acknowledgment(ctx, decision.OperationID); err != nil || got != "R2" {
		t.Fatal("acknowledgment not durable")
	}
	revision, installed, err := b.Effective(ctx)
	if err != nil || revision != "R2" || !installed.Allowed || !reflect.DeepEqual(installed, chosen) {
		t.Fatal("effective installed rule not durable")
	}
	storedShared, err := b.Get(ctx, localAll.OperationID)
	if err != nil || endpoint.Applies(storedShared, "B") {
		t.Fatal("offline record widened after installation")
	}
	previousBoot := b.Bootstrap()
	if _, err = dbB.ExecContext(ctx, `UPDATE endpoint_meta SET version=99`); err != nil {
		t.Fatal(err)
	}
	if _, err = endpoint.Open(ctx, dbB, "B", boot("B")); !errors.Is(err, endpoint.ErrInvalid) {
		t.Fatal("unknown local schema version accepted")
	}
	if _, err = dbB.ExecContext(ctx, `UPDATE endpoint_meta SET version=1`); err != nil {
		t.Fatal(err)
	}
	reopened, err := endpoint.Open(ctx, dbB, "B", boot("B"))
	if err != nil || reopened.Bootstrap() != previousBoot {
		t.Fatal("invalid transition rewrote bootstrap")
	}
	revision, installed, err = reopened.Effective(ctx)
	if err != nil || revision != "R2" || !reflect.DeepEqual(installed, chosen) {
		t.Fatal("invalid transition changed installed revision")
	}
	service, err = authority.Open(ctx, pg, "owner", "A", "R1", initial, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	restoredAck, err := service.Acknowledgment(ctxA, actorA, "B", decision.OperationID)
	if err != nil || restoredAck.Revision != "R2" {
		t.Fatal("NAS acknowledgment did not survive authority reopen")
	}
	newInput := authority.PreviewInput{Actor: actorB, Revision: "R2", Epoch: 2, Seal: seal, Effects: "metadata-index", RoundChoice: "frozen", TargetEndpoint: "B", Rule: chosen, ProposedRule: chosen, Offering: offer}
	newPreview, err := authority.EvaluatePreview(newInput)
	if err != nil {
		t.Fatal(err)
	}
	next := authority.ConfirmRequest{Actor: actorB, OperationID: "newer-decision", ExpectedRevision: "R2", NewRevision: "R3", ExpectedEpoch: 2, OfferingSeal: seal, PreviewFingerprint: newPreview.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "frozen", TargetEndpoint: "B", NewRule: chosen}
	if _, err = service.Confirm(ctxB, next); err != nil {
		t.Fatal(err)
	}
	if err = product.Acknowledge(ctxB, actorB, decision.OperationID, decision.Revision); !errors.Is(err, authority.ErrStale) {
		t.Fatal("stale receipt accepted for current installation")
	}
	product2, err := service.Compose(ctxB, actorB, []authority.EndpointBinding{{Device: "A", DB: dbA, Bootstrap: boot("A")}, {Device: "B", DB: dbB, Bootstrap: boot("B")}})
	if err != nil {
		t.Fatal(err)
	}
	if err = product2.Install(ctxB, actorB, "newer-decision"); err != nil {
		t.Fatal("ordinary R3 install failed", err)
	}
	currentB, _ := product2.Endpoint("B")
	currentRev, currentRule, err := currentB.Effective(ctx)
	if err != nil || currentRev != "R3" || !reflect.DeepEqual(currentRule, chosen) {
		t.Fatal("newer installation not effective")
	}
	if prior, err := currentB.Acknowledgment(ctx, decision.OperationID); err != nil || prior != "R2" {
		t.Fatal("historical R2 receipt changed")
	}
	if newer, err := currentB.Acknowledgment(ctx, "newer-decision"); err != nil || newer != "R3" {
		t.Fatal("newer receipt missing")
	}
	history, err := service.Decision(ctxB, actorB, decision.OperationID)
	if err != nil || history.BasisRevision != "R1" || history.OfferingSeal != seal {
		t.Fatal("historical basis lost")
	}
}

func TestReconciliationIndependentScopes(t *testing.T) {
	a := endpoint.Entry{OperationID: "independent-A", OriginDevice: "A", Disclosure: "private", Reach: "device-only", Root: "root-A", BaseRevision: "R1", BaseEpoch: 1, RoundChoice: "pause", Kind: "installed", Rule: preview.Rule{Root: "root-A", Action: "metadata-index", Origin: "A", Pending: &preview.Footprints{Known: true, BudgetDisjoint: true, Effects: []string{"effect-A"}, Writes: []string{"write-A"}, Targets: []string{"target-A"}}}}
	b := a
	b.OperationID = "independent-B"
	b.OriginDevice = "B"
	b.Root = "root-B"
	b.Rule.Root = "root-B"
	b.Rule.Pending = &preview.Footprints{Known: true, BudgetDisjoint: true, Effects: []string{"effect-B"}, Reads: []string{"read-B"}, Targets: []string{"target-B"}}
	if endpoint.Reconcile(a, b) != "independent" {
		t.Fatal("proved independent scopes held")
	}
	b.Rule.Pending.Reads = []string{"write-A"}
	if endpoint.Reconcile(a, b) != "hold" {
		t.Fatal("overlapping scopes continued")
	}
	b.Rule.Pending.Reads = []string{"read-B"}
	b.Rule.Pending.Known = false
	if endpoint.Reconcile(a, b) != "hold" {
		t.Fatal("unknown scopes continued")
	}
}
