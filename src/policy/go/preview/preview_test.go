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
            body, err := json.Marshal(map[string]any{"root":tc.root, "action":"metadata-index", "sealed":tc.sealed, "complete":tc.complete, "count":1, "bytes":12})
            if err != nil { t.Fatal(err) }
            req := httptest.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body))
            rec := httptest.NewRecorder()
            preview.Handler(preview.Rule{Root:"root-a", Action:"metadata-index", Origin:"group-a"}).ServeHTTP(rec, req)
            if rec.Code != http.StatusOK { t.Fatalf("status = %d", rec.Code) }
            var got map[string]string
            if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil { t.Fatal(err) }
            if got["decision"] != tc.decision || got["origin"] != tc.origin { t.Fatalf("got decision=%q origin=%q, want %q %q", got["decision"], got["origin"], tc.decision, tc.origin) }
        })
    }
}
