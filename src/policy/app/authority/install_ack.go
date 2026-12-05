// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"database/sql"
	"errors"
)

// InstallationAck is a device's authenticated assertion of its durable installation.
type InstallationAck struct{ Device, DecisionID, Revision string }

// Acknowledge verifies the authenticated endpoint and its receipt before the NAS
// stores the per-device acknowledgment independently of the policy decision.
// verify is a trusted composition port, not an untrusted request parameter.
func (a *Authority) Acknowledge(ctx context.Context, actor Actor, id, revision string, verify func(context.Context, Actor, string, string) error) (resultErr error) {
	defer func() { resultErr = classifyConflict(resultErr) }()
	if id == "" || revision == "" || actor.Endpoint == "" || verify == nil {
		return ErrInvalid
	}
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return err
	}
	if err := verify(ctx, actor, id, revision); err != nil {
		return err
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return err
	}
	state, err := lockedState(ctx, tx)
	if err != nil {
		return err
	}
	if actor.Owner != state.Owner {
		return ErrUnauthorized
	}
	var actual, status string
	if err = tx.QueryRowContext(ctx, `SELECT revision,status FROM pol_authority_decisions WHERE operation_id=$1`, id).Scan(&actual, &status); err != nil {
		return err
	}
	if actual != revision || status != "confirmed-pending" {
		return ErrInvalid
	}
	if _, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS pol_installation_acks (device TEXT NOT NULL, decision_id TEXT NOT NULL, revision TEXT NOT NULL, schema_version TEXT NOT NULL, PRIMARY KEY(device,decision_id))`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO pol_installation_acks VALUES($1,$2,$3,'InstallationAck/1') ON CONFLICT(device,decision_id) DO NOTHING`, actor.Endpoint, id, revision); err != nil {
		return err
	}
	var stored, version string
	if err = tx.QueryRowContext(ctx, `SELECT revision,schema_version FROM pol_installation_acks WHERE device=$1 AND decision_id=$2`, actor.Endpoint, id).Scan(&stored, &version); err != nil {
		return err
	}
	if version != "InstallationAck/1" {
		return ErrSchemaVersion
	}
	if stored != revision {
		return ErrOperationReused
	}
	return tx.Commit()
}
func (a *Authority) Acknowledgment(ctx context.Context, actor Actor, device, id string) (InstallationAck, error) {
	if device == "" || id == "" {
		return InstallationAck{}, ErrInvalid
	}
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return InstallationAck{}, err
	}
	var exists bool
	if err := a.db.QueryRowContext(ctx, `SELECT to_regclass('pol_installation_acks') IS NOT NULL`).Scan(&exists); err != nil {
		return InstallationAck{}, err
	}
	if !exists {
		return InstallationAck{}, sql.ErrNoRows
	}
	var ack InstallationAck
	var version string
	err := a.db.QueryRowContext(ctx, `SELECT device,decision_id,revision,schema_version FROM pol_installation_acks WHERE device=$1 AND decision_id=$2`, device, id).Scan(&ack.Device, &ack.DecisionID, &ack.Revision, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return InstallationAck{}, err
	}
	if err != nil {
		return InstallationAck{}, err
	}
	if version != "InstallationAck/1" {
		return InstallationAck{}, ErrSchemaVersion
	}
	return ack, nil
}
