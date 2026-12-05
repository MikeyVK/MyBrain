// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/mikeyvk/mybrain/policy/go/preview"
)

// EvidenceSource reads the trusted rule and immutable sealed offering on the same transaction.
type EvidenceSource interface {
	ReadPreviewInputs(context.Context, *sql.Tx, string, string) (preview.Rule, preview.Offering, error)
}

type PreviewInput struct {
	Actor                    Actor
	Revision                 string
	Epoch                    int64
	Seal, Effects            string
	RoundChoice              string
	TargetEndpoint           string
	GrantID                  string
	LedgerCount, LedgerBytes int64
	GrantCount, GrantBytes   int64
	Rule                     preview.Rule
	ProposedRule             preview.Rule
	Offering                 preview.Offering
}
type PreviewResult struct {
	Decision, Origin string
	Origins          []string
	Fingerprint      string
	Count            *int   `json:"count,omitempty"`
	Bytes            *int   `json:"bytes,omitempty"`
	Complete         *bool  `json:"complete,omitempty"`
	Fresh            *bool  `json:"fresh,omitempty"`
	ObservedAt       string `json:"observed_at,omitempty"`
}

type responseCapture struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (r *responseCapture) Header() http.Header    { return r.header }
func (r *responseCapture) WriteHeader(status int) { r.status = status }
func (r *responseCapture) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(data)
}

// EvaluatePreview is pure: it calls the same public preview implementation and hashes its complete basis.
func EvaluatePreview(input PreviewInput) (PreviewResult, error) {
	if input.Actor.Owner == "" || input.Actor.Endpoint == "" || input.Revision == "" || input.Epoch < 1 || input.Seal == "" || input.Effects == "" || input.Rule.Root == "" || input.Rule.Root != input.Offering.Root || input.Rule.Action != input.Effects || input.ProposedRule.Root != input.Rule.Root || input.ProposedRule.Action != input.Effects || !validRound(input.RoundChoice) {
		return PreviewResult{}, ErrInvalid
	}
	body, err := json.Marshal(struct {
		Root   string `json:"root"`
		Action string `json:"action"`
	}{input.Rule.Root, input.Rule.Action})
	if err != nil {
		return PreviewResult{}, err
	}
	request, err := http.NewRequest(http.MethodPost, "/sync/v1/policy/preview", bytes.NewReader(body))
	if err != nil {
		return PreviewResult{}, err
	}
	rec := &responseCapture{header: make(http.Header)}
	preview.Handler(input.Rule, input.Offering).ServeHTTP(rec, request)
	if rec.status != http.StatusOK {
		return PreviewResult{}, ErrReevaluate
	}
	var result PreviewResult
	if err = json.Unmarshal(rec.body.Bytes(), &result); err != nil {
		return PreviewResult{}, err
	}
	basis, err := json.Marshal(input)
	if err != nil {
		return PreviewResult{}, err
	}
	sum := sha256.Sum256(basis)
	result.Fingerprint = hex.EncodeToString(sum[:])
	return result, nil
}

// NewPreviewVerifier reloads the authorized basis inside Confirm's transaction.
func NewPreviewVerifier(source EvidenceSource) PreviewVerifier {
	return func(ctx context.Context, tx *sql.Tx, req ConfirmRequest) error {
		if source == nil || tx == nil {
			return ErrReevaluate
		}
		if req.TargetEndpoint != "" {
			if _, err := readFrozen(ctx, tx, req.OfferingSeal); err != nil {
				return ErrReevaluate
			}
		}
		rule, offer, err := source.ReadPreviewInputs(ctx, tx, req.ExpectedRevision, req.OfferingSeal)
		if err != nil {
			return ErrReevaluate
		}
		var ledgerCount, ledgerBytes, grantCount, grantBytes int64
		if req.GrantID != "" {
			rule, ledgerCount, ledgerBytes, grantCount, grantBytes, err = grantPreviewBasis(ctx, tx, req.GrantID, req.TargetEndpoint, req.OfferingSeal, req.ExpectedEpoch, rule)
			if err != nil {
				return ErrReevaluate
			}
		}
		result, err := EvaluatePreview(PreviewInput{Actor: req.Actor, Revision: req.ExpectedRevision, Epoch: req.ExpectedEpoch, Seal: req.OfferingSeal, Effects: req.Effects, RoundChoice: req.RoundChoice, TargetEndpoint: req.TargetEndpoint, GrantID: req.GrantID, LedgerCount: ledgerCount, LedgerBytes: ledgerBytes, GrantCount: grantCount, GrantBytes: grantBytes, Rule: rule, ProposedRule: req.NewRule, Offering: offer})
		if err != nil || (result.Decision != "permit" && result.Decision != "require-owner") || result.Fingerprint != req.PreviewFingerprint {
			return ErrReevaluate
		}
		return nil
	}
}
