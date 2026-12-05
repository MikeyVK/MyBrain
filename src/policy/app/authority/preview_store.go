// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

// SQLPreviewSource reads versioned policy inputs from the authority transaction.
type SQLPreviewSource struct{}

// OfferingSeal is a content address for complete canonical offering metadata.
func OfferingSeal(offer preview.Offering) (string, error) {
	if !offer.Sealed {
		return "", ErrInvalid
	}
	data, err := json.Marshal(offer)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func decodeCanonical[T any](raw string) (T, error) {
	var value T
	if len(raw) == 0 || len(raw) > 65536 {
		return value, ErrInvalid
	}
	decoder := json.NewDecoder(bytes.NewBufferString(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return value, err
	}
	canonical, err := json.Marshal(value)
	if err != nil {
		return value, err
	}
	if !bytes.Equal(canonical, []byte(raw)) {
		return value, ErrInvalid
	}
	return value, nil
}

func (SQLPreviewSource) ReadPreviewInputs(ctx context.Context, tx *sql.Tx, revision, seal string) (preview.Rule, preview.Offering, error) {
	if tx == nil || revision == "" || seal == "" {
		return preview.Rule{}, preview.Offering{}, ErrInvalid
	}
	var ruleVersion, ruleJSON, offerVersion, offerJSON string
	if err := tx.QueryRowContext(ctx, `SELECT schema_version,rule_json FROM pol_preview_rules WHERE revision=$1`, revision).Scan(&ruleVersion, &ruleJSON); err != nil {
		return preview.Rule{}, preview.Offering{}, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT schema_version,offering_json FROM pol_preview_offerings WHERE seal=$1`, seal).Scan(&offerVersion, &offerJSON); err != nil {
		return preview.Rule{}, preview.Offering{}, err
	}
	if ruleVersion != "PolicyRule/1" || (offerVersion != "Offering/1" && offerVersion != "FrozenOffering/1" && offerVersion != "PolicyObservation/1") {
		return preview.Rule{}, preview.Offering{}, ErrInvalid
	}
	rule, err := decodeCanonical[preview.Rule](ruleJSON)
	if err != nil {
		return preview.Rule{}, preview.Offering{}, err
	}
	if offerVersion == "FrozenOffering/1" {
		frozen, err := decodeCanonical[FrozenOffering](offerJSON)
		if err != nil {
			return preview.Rule{}, preview.Offering{}, err
		}
		actual, err := FrozenSeal(frozen)
		if err != nil || actual != seal {
			return preview.Rule{}, preview.Offering{}, ErrInvalid
		}
		return rule, frozen.Offering, nil
	}
	if offerVersion == "PolicyObservation/1" {
		offer, err := decodeCanonical[preview.Offering](offerJSON)
		if err != nil {
			return preview.Rule{}, preview.Offering{}, err
		}
		actual, err := ObservationRef(offer)
		if err != nil || actual != seal {
			return preview.Rule{}, preview.Offering{}, ErrInvalid
		}
		return rule, offer, nil
	}
	offer, err := decodeCanonical[preview.Offering](offerJSON)
	if err != nil {
		return preview.Rule{}, preview.Offering{}, err
	}
	actual, err := OfferingSeal(offer)
	if err != nil || actual != seal {
		return preview.Rule{}, preview.Offering{}, ErrInvalid
	}
	return rule, offer, nil
}
