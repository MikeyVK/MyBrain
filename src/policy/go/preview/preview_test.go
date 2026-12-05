// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package preview_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mikeyvk/mybrain/policy/go/preview"
)

func TestPublicMetadataPreview(t *testing.T) {
	cases := []struct {
		name, root       string
		sealed, complete bool
		decision, origin string
	}{
		{"complete", "root-a", true, true, "permit", "group-a"},
		{"incomplete", "root-a", true, false, "hold", ""},
		{"outside scope", "root-b", true, true, "hold", ""},
		{"unsealed", "root-a", false, true, "hold", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"root": tc.root, "action": "metadata-index"})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			preview.Handler(preview.Rule{Root: "root-a", Action: "metadata-index", Origin: "group-a", Allowed: true, Budget: validBudget()}, preview.Offering{Root: tc.root, Sealed: tc.sealed, Complete: tc.complete, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-12-05T00:00:00Z"}).ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			origin, _ := got["origin"].(string)
			if got["decision"] != tc.decision || origin != tc.origin {
				t.Fatalf("got decision=%q origin=%q, want %q %q", got["decision"], origin, tc.decision, tc.origin)
			}
		})
	}
}

func TestPreviewRejectsCallerRule(t *testing.T) {
	h := preview.Handler(preview.Rule{Root: "root-a", Action: "metadata-index", Origin: "group-a", Allowed: true, Budget: validBudget()}, preview.Offering{Root: "root-a", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-12-05T00:00:00Z"})
	body, err := json.Marshal(map[string]any{"root": "root-a", "action": "metadata-index", "rule_root": "root-a"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("caller supplied rule: status = %d", rec.Code)
	}
}

func TestPreviewDoesNotDiscloseForeignOffering(t *testing.T) {
	rule := preview.Rule{Root: "root-a", Action: "metadata-index", Origin: "group-a", Allowed: true, Budget: validBudget()}
	offer := preview.Offering{Root: "root-a", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-12-05T00:00:00Z"}
	handler := preview.Handler(rule, offer)
	request := func(h http.Handler, root string) map[string]any {
		t.Helper()
		body, err := json.Marshal(map[string]any{"root": root, "action": "metadata-index"})
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	within := request(handler, "root-a")
	if within["decision"] != "permit" || within["count"] != float64(1) || within["bytes"] != float64(12) || within["complete"] != true {
		t.Fatalf("in scope: %v", within)
	}
	foreign := request(handler, "root-b")
	if foreign["decision"] != "hold" {
		t.Fatalf("foreign decision: %v", foreign)
	}
	for _, key := range []string{"count", "bytes", "complete", "origin", "origins", "fresh", "observed_at"} {
		if _, ok := foreign[key]; ok {
			t.Errorf("foreign response disclosed %s: %v", key, foreign)
		}
	}
	mismatch := request(preview.Handler(rule, preview.Offering{Root: "root-b", Sealed: true, Complete: true, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-12-05T00:00:00Z"}), "root-a")
	if mismatch["decision"] != "hold" {
		t.Fatalf("mismatched decision: %v", mismatch)
	}
	for _, key := range []string{"count", "bytes", "complete", "origin", "origins", "fresh", "observed_at"} {
		if _, ok := mismatch[key]; ok {
			t.Errorf("mismatched inventory disclosed %s: %v", key, mismatch)
		}
	}
	incomplete := request(preview.Handler(rule, preview.Offering{Root: "root-a", Sealed: true, Complete: false, Count: 1, Bytes: 12, Fresh: true, ObservedAt: "2026-12-05T00:00:00Z"}), "root-a")
	if incomplete["decision"] != "hold" || incomplete["count"] != float64(1) || incomplete["bytes"] != float64(12) || incomplete["complete"] != false {
		t.Errorf("in-scope incomplete: %v", incomplete)
	}
}

func TestWholeOfferingAndRuleProvenance(t *testing.T) {
	base := preview.Rule{Root: "root-a", Action: "metadata-index", Origin: "group-a", Allowed: true, Budget: &preview.Budget{Known: true, MaxCount: 2, MaxBytes: 12, RemainingCount: 2, RemainingBytes: 12}}
	offer := preview.Offering{Root: "root-a", Sealed: true, Complete: true, Fresh: true, Count: 2, Bytes: 12, ObservedAt: "2026-12-05T00:00:00Z", Pages: []preview.Page{{Count: 1, Bytes: 5}, {Count: 1, Bytes: 7}}}
	call := func(rule preview.Rule, value preview.Offering) map[string]any {
		t.Helper()
		before, _ := json.Marshal([]any{rule, value})
		body, _ := json.Marshal(map[string]any{"root": "root-a", "action": "metadata-index"})
		h := preview.Handler(rule, value)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)))
		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		after, _ := json.Marshal([]any{rule, value})
		if !bytes.Equal(before, after) {
			t.Fatal("preview mutated input")
		}
		return got
	}
	want := func(got map[string]any, decision, origin string) {
		t.Helper()
		value, _ := got["origin"].(string)
		if got["decision"] != decision || value != origin {
			t.Fatalf("got %v want %s/%s", got, decision, origin)
		}
	}
	groups := base
	groups.Groups = []preview.GroupRule{{Origin: "group-a", Allowed: true}, {Origin: "group-b", Allowed: false}}
	conflict := call(groups, offer)
	want(conflict, "require-owner", "")
	conflictOrigins, ok := conflict["origins"].([]any)
	if !ok || len(conflictOrigins) != 2 || conflictOrigins[0] != "group-a" || conflictOrigins[1] != "group-b" {
		t.Fatalf("conflicting group origins: %v", conflict)
	}
	compatible := base
	compatible.Groups = []preview.GroupRule{{Origin: "group-b", Allowed: true}, {Origin: "group-a", Allowed: true}}
	got := call(compatible, offer)
	want(got, "permit", "group-a")
	origins, ok := got["origins"].([]any)
	if !ok || len(origins) != 2 || origins[0] != "group-a" || origins[1] != "group-b" {
		t.Fatalf("group origins: %v", got)
	}
	if got["observed_at"] != "2026-12-05T00:00:00Z" || got["fresh"] != true {
		t.Fatalf("freshness: %v", got)
	}
	exception := groups
	exception.Exception = &preview.GroupRule{Origin: "device-a", Allowed: true}
	want(call(exception, offer), "permit", "device-a")
	denied := groups
	denied.Exception = &preview.GroupRule{Origin: "device-a", Allowed: false}
	want(call(denied, offer), "hold", "device-a")
	overflow := offer
	overflow.Pages = []preview.Page{{Count: 1, Bytes: 6}, {Count: 1, Bytes: 7}}
	overflow.Bytes = 13
	want(call(base, overflow), "hold", "")
	invalidTime := offer
	invalidTime.ObservedAt = ""
	want(call(base, invalidTime), "hold", "")
	missing := offer
	missing.Fresh = false
	want(call(base, missing), "hold", "")
	unknown := base
	unknown.Budget = &preview.Budget{}
	want(call(unknown, offer), "hold", "")
	exhausted := base
	exhausted.Budget = &preview.Budget{Known: true, MaxCount: 2, MaxBytes: 12, RemainingCount: 1, RemainingBytes: 12}
	want(call(exhausted, offer), "hold", "")
	pending := base
	pending.Pending = &preview.Footprints{Known: false}
	want(call(pending, offer), "hold", "")
	pending.Pending = &preview.Footprints{Known: true, Writes: []string{"x"}, OtherReads: []string{"x"}}
	want(call(pending, offer), "hold", "")
	pending.Pending = &preview.Footprints{Known: true, Writes: []string{"x"}, OtherReads: []string{"y"}, Targets: []string{"a"}, OtherTargets: []string{"b"}, Effects: []string{"x"}, OtherEffects: []string{"y"}}
	want(call(pending, offer), "hold", "")
	pending.Pending.BudgetDisjoint = true
	want(call(pending, offer), "permit", "group-a")
	want(call(base, offer), "permit", "group-a")
	want(call(base, offer), "permit", "group-a")
}

func validBudget() *preview.Budget {
	return &preview.Budget{Known: true, MaxCount: 100, MaxBytes: 1000, RemainingCount: 100, RemainingBytes: 1000}
}
