// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	"net/http"
)

type PublicPreviewRequest struct {
	Root, Action, TargetEndpoint, Seal, RoundChoice string
	ProposedRule                                    preview.Rule
}
type PublicPreview struct {
	Decision, Origin string
	Origins          []string
	BaseRevision     string
	AdminEpoch       int64
	Fingerprint      string
}

func (a *Authority) Preview(context.Context, Actor, PublicPreviewRequest) (PublicPreview, error) {
	return PublicPreview{}, ErrInvalid
}
func (a *Authority) PreviewHandler(func(*http.Request) (Actor, error)) http.Handler {
	return http.NotFoundHandler()
}
