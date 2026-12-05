// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package preview

import (
	"encoding/json"
	"io"
	"net/http"
)

type Rule struct {
	Root, Action, Origin string
	Allowed              bool
	Groups               []GroupRule
	Exception            *GroupRule
	Budget               *Budget
	Pending              *Footprints
}
type GroupRule struct {
	Origin  string
	Allowed bool
}
type Budget struct {
	Known                                              bool
	MaxCount, MaxBytes, RemainingCount, RemainingBytes int
}
type Footprints struct {
	Known                                               bool
	Effects, Reads, Writes, Targets                     []string
	OtherEffects, OtherReads, OtherWrites, OtherTargets []string
}
type Page struct{ Count, Bytes int }
type Offering struct {
	Root             string
	Sealed, Complete bool
	Count, Bytes     int
	Fresh            bool
	Pages            []Page
}
type request struct {
	Root   string `json:"root"`
	Action string `json:"action"`
}
type result struct {
	Decision string `json:"decision"`
	Origin   string `json:"origin,omitempty"`
	Count    *int   `json:"count,omitempty"`
	Bytes    *int   `json:"bytes,omitempty"`
	Complete *bool  `json:"complete,omitempty"`
}

func Handler(rule Rule, offering Offering) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sync/v1/policy/preview" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		var req request
		if err := d.Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var trailing any
		if err := d.Decode(&trailing); err != io.EOF {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		out := result{Decision: "hold"}
		if rule.Root != "" && req.Root == rule.Root && offering.Root == req.Root {
			out.Count = &offering.Count
			out.Bytes = &offering.Bytes
			out.Complete = &offering.Complete
		}
		if rule.Allowed && rule.Root != "" && rule.Origin != "" && rule.Action == "metadata-index" && req.Action == rule.Action && req.Root == rule.Root && offering.Root == req.Root && offering.Sealed && offering.Complete && offering.Count > 0 && offering.Bytes >= 0 {
			out.Decision = "permit"
			out.Origin = rule.Origin
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
}
