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
	"github.com/mikeyvk/mybrain/policy/go/preview"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestProductInstallsLongDecisionHistory(t *testing.T) {
	ctx := context.Background()
	pg, err := sql.Open("pgx", os.Getenv("MYBRAIN_TEST_PG_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	pg.SetMaxOpenConns(1)
	schema := "longpolicy_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = pg.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer pg.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	if _, err = pg.ExecContext(ctx, "SET search_path TO "+schema); err != nil {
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
	rule := preview.Rule{Root: "root", Action: "metadata-index", Origin: "rule", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 1, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}}
	a, err := authority.Open(ctx, pg, "owner", "A", "R0", rule, authority.NewPreviewVerifier(authority.SQLPreviewSource{}), auth)
	if err != nil {
		t.Fatal(err)
	}
	offer := preview.Offering{Root: "root", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-01-01T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 12}}}
	seal, err := a.RegisterFrozen(authenticated, actor, authority.FrozenOffering{Offering: offer, Members: []authority.FrozenMember{{ID: "member", Bytes: 12}}})
	if err != nil {
		t.Fatal(err)
	}
	boot := []byte(`{"schema_version":"AgentBoot/1","state_location":"C:\\Neutral\\State","management_origin":"http://127.0.0.1:5137","credential_provider":{"kind":"user_bound","provider_ref":"synthetic-provider"},"enrollment":{"kind":"paired","nas_authority":{"incarnation":"00000000-0000-4000-8000-000000000021","origin":"https://nas.example.invalid"},"trust":{"kind":"pin","certificate_sha256":"0000000000000000000000000000000000000000000000000000000000000000"},"device_credential_ref":"device-A"}}`)
	local, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "endpoint.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	product, err := a.Compose(authenticated, actor, []authority.EndpointBinding{{Device: "A", DB: local, Bootstrap: boot}})
	if err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 1025; n++ {
		base := fmt.Sprintf("R%d", n-1)
		rev := fmt.Sprintf("R%d", n)
		id := fmt.Sprintf("decision-%d", n)
		p, err := authority.EvaluatePreview(authority.PreviewInput{Actor: actor, Revision: base, Epoch: 1, Seal: seal, Effects: "metadata-index", RoundChoice: "pause", TargetEndpoint: "A", Rule: rule, ProposedRule: rule, Offering: offer})
		if err != nil {
			t.Fatal(err)
		}
		req := authority.ConfirmRequest{Actor: actor, OperationID: id, ExpectedRevision: base, NewRevision: rev, ExpectedEpoch: 1, OfferingSeal: seal, PreviewFingerprint: p.Fingerprint, Effects: "metadata-index", OwnerConfirmed: true, RoundChoice: "pause", TargetEndpoint: "A", NewRule: rule}
		if _, err = a.Confirm(authenticated, req); err != nil {
			t.Fatalf("valid decision %d failed: %v", n, err)
		}
		if n >= 1023 {
			if err = product.Install(authenticated, actor, id); err != nil {
				t.Fatalf("long history successor rejected at %d: %v", n, err)
			}
			device, _ := product.Endpoint("A")
			current, _, err := device.Effective(ctx)
			if err != nil || current != rev {
				t.Fatalf("incorrect installed revision at %d", n)
			}
			if receipt, err := device.Acknowledgment(ctx, id); err != nil || receipt != rev {
				t.Fatalf("missing receipt at %d", n)
			}
		}
	}
	if err = product.Install(authenticated, actor, "decision-1023"); !errors.Is(err, authority.ErrStale) {
		t.Fatal("former decision installed after later revisions")
	}
	device, _ := product.Endpoint("A")
	current, _, err := device.Effective(ctx)
	if err != nil || current != "R1025" {
		t.Fatal("stale attempt changed effective revision")
	}
}
