// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

// ObservationRef addresses bounded incomplete inventory metadata without treating it as an executable seal.
func ObservationRef(o preview.Offering) (string, error) {
	if o.Root == "" || o.Count < 0 || o.Bytes < 0 || (o.Sealed && o.Complete) {
		return "", ErrInvalid
	}
	raw, err := json.Marshal(o)
	if err != nil || len(raw) > 65536 {
		return "", ErrInvalid
	}
	sum := sha256.Sum256(append([]byte("PolicyObservation/1\x00"), raw...))
	return hex.EncodeToString(sum[:]), nil
}

// RecordObservation stores authenticated incomplete inventory separately from confirmation.
func (a *Authority) RecordObservation(ctx context.Context, actor Actor, o preview.Offering) (string, error) {
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return "", err
	}
	ref, err := ObservationRef(o)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(o)
	if err != nil {
		return "", err
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return "", err
	}
	s, err := lockedState(ctx, tx)
	if err != nil {
		return "", err
	}
	if s.Owner != actor.Owner {
		return "", ErrUnauthorized
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO pol_preview_offerings VALUES($1,'PolicyObservation/1',$2) ON CONFLICT(seal) DO NOTHING`, ref, string(raw)); err != nil {
		return "", err
	}
	var version, stored string
	if err = tx.QueryRowContext(ctx, `SELECT schema_version,offering_json FROM pol_preview_offerings WHERE seal=$1`, ref).Scan(&version, &stored); err != nil {
		return "", err
	}
	if version != "PolicyObservation/1" || stored != string(raw) {
		return "", ErrInvalid
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return ref, nil
}
