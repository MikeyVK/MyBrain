// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	"io"
	"net/http"
)

type PublicPreviewRequest struct {
	Root, Action, TargetEndpoint, Seal, RoundChoice, GrantID string
	ProposedRule                                             preview.Rule
}
type PublicPreview struct {
	Decision     string   `json:"decision"`
	Origin       string   `json:"origin,omitempty"`
	Origins      []string `json:"origins,omitempty"`
	BaseRevision string   `json:"base_revision,omitempty"`
	AdminEpoch   int64    `json:"admin_epoch,omitempty"`
	Fingerprint  string   `json:"fingerprint,omitempty"`
	Count        *int     `json:"count,omitempty"`
	Bytes        *int     `json:"bytes,omitempty"`
	Complete     *bool    `json:"complete,omitempty"`
	Fresh        *bool    `json:"fresh,omitempty"`
	ObservedAt   string   `json:"observed_at,omitempty"`
}

// Preview reads one consistent authenticated database snapshot and never writes.
func (a *Authority) Preview(ctx context.Context, actor Actor, r PublicPreviewRequest) (PublicPreview, error) {
	if err := a.authenticate(ctx, actor); err != nil {
		return PublicPreview{}, ErrUnauthorized
	}
	if actor.Owner == "" || actor.Endpoint == "" || r.Root == "" || r.Action == "" || r.TargetEndpoint == "" || r.Seal == "" || !validRound(r.RoundChoice) {
		return PublicPreview{}, ErrInvalid
	}
	tx, err := a.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return PublicPreview{}, err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return PublicPreview{}, err
	}
	var owner, revision string
	var epoch int64
	if err = tx.QueryRowContext(ctx, `SELECT owner_id,revision,epoch FROM pol_authority_state WHERE singleton=1`).Scan(&owner, &revision, &epoch); err != nil {
		return PublicPreview{}, err
	}
	if owner != actor.Owner {
		return PublicPreview{}, ErrUnauthorized
	}
	var offerVersion string
	if err = tx.QueryRowContext(ctx, `SELECT schema_version FROM pol_preview_offerings WHERE seal=$1`, r.Seal).Scan(&offerVersion); err != nil {
		return PublicPreview{}, err
	}
	if offerVersion != "FrozenOffering/1" && offerVersion != "PolicyObservation/1" && offerVersion != "Offering/1" {
		return PublicPreview{}, ErrReevaluate
	}
	if offerVersion == "FrozenOffering/1" {
		if _, err = readFrozen(ctx, tx, r.Seal); err != nil {
			return PublicPreview{}, ErrReevaluate
		}
	}
	rule, offer, err := (SQLPreviewSource{}).ReadPreviewInputs(ctx, tx, revision, r.Seal)
	if err != nil {
		return PublicPreview{}, err
	}
	if rule.Root != r.Root || offer.Root != r.Root {
		if err = tx.Commit(); err != nil {
			return PublicPreview{}, err
		}
		return PublicPreview{Decision: "hold"}, nil
	}
	if offerVersion == "Offering/1" && offer.Sealed && offer.Complete {
		return PublicPreview{}, ErrReevaluate
	}
	if rule.Action != r.Action {
		if err = tx.Commit(); err != nil {
			return PublicPreview{}, err
		}
		return PublicPreview{Decision: "hold", Count: &offer.Count, Bytes: &offer.Bytes, Complete: &offer.Complete, Fresh: &offer.Fresh, ObservedAt: offer.ObservedAt}, nil
	}
	var ledgerCount, ledgerBytes, grantCount, grantBytes int64
	if r.GrantID != "" && offerVersion == "FrozenOffering/1" {
		rule, ledgerCount, ledgerBytes, grantCount, grantBytes, err = grantPreviewBasis(ctx, tx, r.GrantID, r.TargetEndpoint, r.Seal, epoch, rule)
		if err != nil {
			return PublicPreview{}, err
		}
	}
	result, err := EvaluatePreview(PreviewInput{Actor: actor, Revision: revision, Epoch: epoch, Seal: r.Seal, Effects: r.Action, RoundChoice: r.RoundChoice, TargetEndpoint: r.TargetEndpoint, GrantID: r.GrantID, LedgerCount: ledgerCount, LedgerBytes: ledgerBytes, GrantCount: grantCount, GrantBytes: grantBytes, Rule: rule, ProposedRule: r.ProposedRule, Offering: offer})
	if err != nil {
		return PublicPreview{}, err
	}
	if err = tx.Commit(); err != nil {
		return PublicPreview{}, err
	}
	if offerVersion == "PolicyObservation/1" || offerVersion == "Offering/1" {
		result.Decision = "hold"
		result.Fingerprint = ""
	}
	return PublicPreview{Decision: result.Decision, Origin: result.Origin, Origins: result.Origins, BaseRevision: revision, AdminEpoch: epoch, Fingerprint: result.Fingerprint, Count: result.Count, Bytes: result.Bytes, Complete: result.Complete, Fresh: result.Fresh, ObservedAt: result.ObservedAt}, nil
}

// PreviewHandler is bound once by the trusted authenticated application composition.
func (a *Authority) PreviewHandler(identity func(*http.Request) (Actor, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sync/v1/policy/preview" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if identity == nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		actor, err := identity(r)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		d.DisallowUnknownFields()
		var input PublicPreviewRequest
		if err = d.Decode(&input); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var trailing any
		if err = d.Decode(&trailing); err != io.EOF {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		result, err := a.Preview(r.Context(), actor, input)
		if err != nil {
			if err == ErrUnauthorized {
				w.WriteHeader(http.StatusUnauthorized)
			} else {
				w.WriteHeader(http.StatusBadRequest)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
}
