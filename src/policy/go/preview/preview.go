// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package preview

import "net/http"

type Rule struct { Root, Action, Origin string }

type Offering struct { Root string; Sealed, Complete bool; Count, Bytes int }

func Handler(rule Rule, offering Offering) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _, _ = w.Write([]byte("{\"decision\":\"hold\"}"))
    })
}
