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
    cases := []struct { name, root string; sealed, complete bool; decision, origin string }{
        {"complete", "root-a", true, true, "permit", "group-a"},
        {"incomplete", "root-a", true, false, "hold", ""},
        {"outside scope", "root-b", true, true, "hold", ""},
        {"unsealed", "root-a", false, true, "hold", ""},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            body, err := json.Marshal(map[string]any{"root":tc.root, "action":"metadata-index"})
            if err != nil { t.Fatal(err) }
            req := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body))
            rec := httptest.NewRecorder()
            preview.Handler(preview.Rule{Root:"root-a", Action:"metadata-index", Origin:"group-a", Allowed:true}, preview.Offering{Root:tc.root, Sealed:tc.sealed, Complete:tc.complete, Count:1, Bytes:12}).ServeHTTP(rec, req)
            if rec.Code != http.StatusOK { t.Fatalf("status = %d", rec.Code) }
            var got map[string]any
            if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
            if got["decision"] != tc.decision || got["origin"] != tc.origin { t.Fatalf("got decision=%q origin=%q, want %q %q", got["decision"], got["origin"], tc.decision, tc.origin) }
        })
    }
}

func TestPreviewRejectsCallerRule(t *testing.T) {
    h := preview.Handler(preview.Rule{Root:"root-a", Action:"metadata-index", Origin:"group-a", Allowed:true}, preview.Offering{Root:"root-a", Sealed:true, Complete:true, Count:1, Bytes:12})
    body, err := json.Marshal(map[string]any{"root":"root-a", "action":"metadata-index", "rule_root":"root-a"})
    if err != nil { t.Fatal(err) }
    rec := httptest.NewRecorder()
    h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)))
    if rec.Code != http.StatusBadRequest { t.Fatalf("caller supplied rule: status = %d", rec.Code) }
}

func TestPreviewDoesNotDiscloseForeignOffering(t *testing.T) {
    rule := preview.Rule{Root:"root-a", Action:"metadata-index", Origin:"group-a", Allowed:true}
    offer := preview.Offering{Root:"root-a", Sealed:true, Complete:true, Count:1, Bytes:12}
    handler := preview.Handler(rule, offer)
    request := func(h http.Handler, root string) map[string]any {
        t.Helper()
        body, err := json.Marshal(map[string]any{"root":root,"action":"metadata-index"})
        if err != nil { t.Fatal(err) }
        rec := httptest.NewRecorder()
        h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body)))
        if rec.Code != http.StatusOK { t.Fatalf("status=%d",rec.Code) }
        var got map[string]any
        if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
        return got
    }
    within := request(handler,"root-a")
    if within["decision"] != "permit" || within["count"] != float64(1) || within["bytes"] != float64(12) || within["complete"] != true { t.Fatalf("in scope: %v",within) }
    foreign := request(handler,"root-b")
    if foreign["decision"] != "hold" { t.Fatalf("foreign decision: %v",foreign) }
    for _, key := range []string{"count","bytes","complete","origin"} { if _, ok := foreign[key]; ok { t.Errorf("foreign response disclosed %s: %v",key,foreign) } }
    mismatch := request(preview.Handler(rule,preview.Offering{Root:"root-b", Sealed:true, Complete:true, Count:1, Bytes:12}),"root-a")
    for _, key := range []string{"count","bytes","complete","origin"} { if _, ok := mismatch[key]; ok { t.Errorf("mismatched inventory disclosed %s: %v",key,mismatch) } }
    incomplete := request(preview.Handler(rule,preview.Offering{Root:"root-a", Sealed:true, Complete:false, Count:1, Bytes:12}),"root-a")
    if incomplete["decision"] != "hold" || incomplete["count"] != float64(1) || incomplete["bytes"] != float64(12) || incomplete["complete"] != false { t.Errorf("in-scope incomplete: %v",incomplete) }
}
