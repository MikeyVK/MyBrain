// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package preview

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"time"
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
	Known, BudgetDisjoint                               bool
	Effects, Reads, Writes, Targets                     []string
	OtherEffects, OtherReads, OtherWrites, OtherTargets []string
}
type Page struct{ Count, Bytes int }
type Offering struct {
	Root             string
	Sealed, Complete bool
	Count, Bytes     int
	Fresh            bool
	ObservedAt       string
	Pages            []Page
}
type request struct {
	Root   string `json:"root"`
	Action string `json:"action"`
}
type result struct {
	Decision   string   `json:"decision"`
	Origin     string   `json:"origin,omitempty"`
	Origins    []string `json:"origins,omitempty"`
	Count      *int     `json:"count,omitempty"`
	Bytes      *int     `json:"bytes,omitempty"`
	Complete   *bool    `json:"complete,omitempty"`
	Fresh      *bool    `json:"fresh,omitempty"`
	ObservedAt string   `json:"observed_at,omitempty"`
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
			out.Fresh = &offering.Fresh
			out.ObservedAt = offering.ObservedAt
		}
		if rule.Root != "" && req.Root == rule.Root && offering.Root == req.Root && rule.Action == "metadata-index" && req.Action == rule.Action && offering.Sealed && offering.Complete && offering.Fresh && validObservedAt(offering.ObservedAt) && offering.Count > 0 && offering.Bytes >= 0 && validPages(offering) && withinBudget(rule.Budget, offering) && independent(rule.Pending) {
			decision, origin := chooseRule(rule)
			out.Decision = decision
			out.Origin = origin
			if origin != "" || decision == "require-owner" {
				out.Origins = ruleOrigins(rule)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
}

func chooseRule(rule Rule) (string, string) {
	if rule.Exception != nil {
		if rule.Exception.Origin == "" {
			return "hold", ""
		}
		if !rule.Exception.Allowed {
			return "hold", rule.Exception.Origin
		}
		return "permit", rule.Exception.Origin
	}
	if len(rule.Groups) == 0 {
		if rule.Origin == "" {
			return "hold", ""
		}
		if !rule.Allowed {
			return "hold", rule.Origin
		}
		return "permit", rule.Origin
	}
	selected := rule.Groups[0]
	if selected.Origin == "" {
		return "hold", ""
	}
	for _, group := range rule.Groups[1:] {
		if group.Origin == "" {
			return "hold", ""
		}
		if group.Allowed != selected.Allowed {
			return "require-owner", ""
		}
		if group.Origin < selected.Origin {
			selected.Origin = group.Origin
		}
	}
	if !selected.Allowed {
		return "hold", selected.Origin
	}
	return "permit", selected.Origin
}

func validPages(o Offering) bool {
	if len(o.Pages) == 0 {
		return true
	}
	max := int(^uint(0) >> 1)
	var count, size int
	for _, page := range o.Pages {
		if page.Count < 0 || page.Bytes < 0 || count > max-page.Count || size > max-page.Bytes {
			return false
		}
		count += page.Count
		size += page.Bytes
	}
	return count == o.Count && size == o.Bytes
}

func withinBudget(b *Budget, o Offering) bool {
	return b != nil && b.Known && b.MaxCount >= 0 && b.MaxBytes >= 0 && b.RemainingCount >= 0 && b.RemainingBytes >= 0 && o.Count <= b.MaxCount && o.Bytes <= b.MaxBytes && o.Count <= b.RemainingCount && o.Bytes <= b.RemainingBytes
}

func intersects(a, b []string) bool {
	for _, left := range a {
		for _, right := range b {
			if left == "" || right == "" || left == right {
				return true
			}
		}
	}
	return false
}

func independent(p *Footprints) bool {
	if p == nil {
		return true
	}
	if !p.Known || !p.BudgetDisjoint {
		return false
	}
	return !intersects(p.Effects, p.OtherEffects) && !intersects(p.Targets, p.OtherTargets) && !intersects(p.Writes, p.OtherWrites) && !intersects(p.Writes, p.OtherReads) && !intersects(p.Reads, p.OtherWrites)
}

func validObservedAt(value string) bool { _, err := time.Parse(time.RFC3339, value); return err == nil }

func ruleOrigins(rule Rule) []string {
	if rule.Exception != nil {
		return []string{rule.Exception.Origin}
	}
	if len(rule.Groups) == 0 {
		return []string{rule.Origin}
	}
	origins := make([]string, 0, len(rule.Groups))
	seen := make(map[string]bool)
	for _, group := range rule.Groups {
		if !seen[group.Origin] {
			origins = append(origins, group.Origin)
			seen[group.Origin] = true
		}
	}
	sort.Strings(origins)
	return origins
}
