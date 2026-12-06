// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// Package authority provides a transaction boundary for shared policy revisions.
package authority

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/mikeyvk/mybrain/policy/go/preview"
)

var (
	ErrUnauthorized    = errors.New("unauthorized")
	ErrStale           = errors.New("stale basis or epoch")
	ErrOperationReused = errors.New("operation identifier reused")
	ErrReevaluate      = errors.New("preview must be reevaluated")
	ErrInvalid         = errors.New("invalid authority request")
	ErrSchemaVersion   = errors.New("unsupported authority schema version")
)

// Actor is the owner and endpoint identity authenticated by the application boundary.
type Actor struct{ Owner, Endpoint string }
type ConfirmRequest struct {
	Actor                                                                                                          Actor
	OperationID, ExpectedRevision, NewRevision, OfferingSeal, PreviewFingerprint, Effects, TargetEndpoint, GrantID string
	ExpectedEpoch                                                                                                  int64
	OwnerConfirmed                                                                                                 bool
	NewRule                                                                                                        preview.Rule
	RoundChoice                                                                                                    string
}
type TakeoverRequest struct {
	Actor                       Actor
	OperationID, TargetEndpoint string
	ExpectedEpoch               int64
	OwnerConfirmed              bool
}
type Decision struct{ OperationID, BasisRevision, Revision, OfferingSeal, PreviewFingerprint, Effects, Status, RoundChoice, TargetEndpoint string }
type Snapshot struct {
	Owner, ActiveEndpoint, Revision string
	Epoch                           int64
}

// PreviewVerifier must read trusted preview inputs and validate fingerprint and effects through the supplied transaction.
type PreviewVerifier func(context.Context, *sql.Tx, ConfirmRequest) error

// Authenticator verifies that the request context authenticates the claimed owner and endpoint.
type Authenticator func(context.Context, Actor) error
type Authority struct {
	db           *sql.DB
	verify       PreviewVerifier
	authenticate Authenticator
}

func Open(ctx context.Context, db *sql.DB, owner, endpoint, revision string, initialRule preview.Rule, verify PreviewVerifier, authenticate Authenticator) (*Authority, error) {
	if db == nil || verify == nil || authenticate == nil || owner == "" || endpoint == "" || revision == "" || initialRule.Root == "" || initialRule.Action == "" {
		return nil, ErrInvalid
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var stateExists, schemaExists, operationsExist, decisionsExist, rulesExist, offeringsExist, conflictsExist bool
	if err = tx.QueryRowContext(ctx, `SELECT to_regclass('pol_authority_state') IS NOT NULL, to_regclass('pol_authority_schema') IS NOT NULL, to_regclass('pol_authority_operations') IS NOT NULL, to_regclass('pol_authority_decisions') IS NOT NULL, to_regclass('pol_preview_rules') IS NOT NULL, to_regclass('pol_preview_offerings') IS NOT NULL, to_regclass('pol_authority_conflicts') IS NOT NULL`).Scan(&stateExists, &schemaExists, &operationsExist, &decisionsExist, &rulesExist, &offeringsExist, &conflictsExist); err != nil {
		return nil, err
	}
	if stateExists {
		if !schemaExists || !operationsExist || !decisionsExist || !rulesExist || !offeringsExist || !conflictsExist {
			return nil, ErrSchemaVersion
		}
		if err = ensureSchema(ctx, tx); err != nil {
			return nil, err
		}
	} else if schemaExists || operationsExist || decisionsExist || rulesExist || offeringsExist || conflictsExist {
		return nil, ErrSchemaVersion
	}
	for _, query := range []string{
		`CREATE TABLE IF NOT EXISTS pol_authority_schema (singleton INTEGER PRIMARY KEY CHECK (singleton=1), version INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS pol_authority_state (singleton INTEGER PRIMARY KEY CHECK (singleton=1), owner_id TEXT NOT NULL, active_endpoint TEXT NOT NULL, revision TEXT NOT NULL, epoch BIGINT NOT NULL CHECK (epoch>0))`,
		`CREATE TABLE IF NOT EXISTS pol_authority_conflicts (operation_id TEXT PRIMARY KEY, intent TEXT NOT NULL, current_revision TEXT NOT NULL, current_epoch BIGINT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS pol_authority_operations (operation_id TEXT PRIMARY KEY, kind TEXT NOT NULL, intent TEXT NOT NULL, outcome TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS pol_preview_rules (revision TEXT PRIMARY KEY, schema_version TEXT NOT NULL, rule_json TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS pol_preview_offerings (seal TEXT PRIMARY KEY, schema_version TEXT NOT NULL, offering_json TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS pol_authority_decisions (operation_id TEXT PRIMARY KEY, basis_revision TEXT NOT NULL, revision TEXT NOT NULL, offering_seal TEXT NOT NULL, preview_fingerprint TEXT NOT NULL, effects TEXT NOT NULL, status TEXT NOT NULL, round_choice TEXT NOT NULL, target_endpoint TEXT NOT NULL DEFAULT '')`,
		`CREATE INDEX IF NOT EXISTS pol_authority_decisions_revision_idx ON pol_authority_decisions(revision)`,
	} {
		if _, err = tx.ExecContext(ctx, query); err != nil {
			return nil, err
		}
	}
	if _, err = tx.ExecContext(ctx, `ALTER TABLE pol_authority_decisions ADD COLUMN IF NOT EXISTS target_endpoint TEXT NOT NULL DEFAULT ''`); err != nil {
		return nil, err
	}
	if !stateExists {
		if _, err = tx.ExecContext(ctx, `INSERT INTO pol_authority_schema(singleton,version) VALUES(1,1)`); err != nil {
			return nil, err
		}
	}
	created, err := tx.ExecContext(ctx, `INSERT INTO pol_authority_state(singleton,owner_id,active_endpoint,revision,epoch) VALUES(1,$1,$2,$3,1) ON CONFLICT(singleton) DO NOTHING`, owner, endpoint, revision)
	if err != nil {
		return nil, err
	}
	count, err := created.RowsAffected()
	if err != nil {
		return nil, err
	}
	if count == 1 {
		ruleJSON, err := encoded(initialRule)
		if err != nil {
			return nil, err
		}
		if len(ruleJSON) > 65536 {
			return nil, ErrInvalid
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO pol_preview_rules(revision,schema_version,rule_json) VALUES($1,$2,$3)`, revision, "PolicyRule/1", ruleJSON); err != nil {
			return nil, err
		}
	}
	var storedOwner string
	if err = tx.QueryRowContext(ctx, `SELECT owner_id FROM pol_authority_state WHERE singleton=1`).Scan(&storedOwner); err != nil {
		return nil, err
	}
	if storedOwner != owner {
		return nil, ErrUnauthorized
	}
	var hasGrants bool
	if err = tx.QueryRowContext(ctx, `SELECT to_regclass('pol_scoped_grants') IS NOT NULL`).Scan(&hasGrants); err != nil {
		return nil, err
	}
	if hasGrants {
		if err = grantSchema(ctx, tx); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &Authority{db: db, verify: verify, authenticate: authenticate}, nil
}

type schemaReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func ensureSchema(ctx context.Context, reader schemaReader) error {
	var version int
	err := reader.QueryRowContext(ctx, `SELECT version FROM pol_authority_schema WHERE singleton=1`).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSchemaVersion
	}
	if err != nil {
		return err
	}
	if version != 1 {
		return ErrSchemaVersion
	}
	return nil
}

func lockedState(ctx context.Context, tx *sql.Tx) (Snapshot, error) {
	var s Snapshot
	err := tx.QueryRowContext(ctx, `SELECT owner_id,active_endpoint,revision,epoch FROM pol_authority_state WHERE singleton=1 FOR UPDATE`).Scan(&s.Owner, &s.ActiveEndpoint, &s.Revision, &s.Epoch)
	return s, err
}
func encoded(value any) (string, error) { b, err := json.Marshal(value); return string(b), err }
func lookup(ctx context.Context, tx *sql.Tx, id, kind, intent string) (string, bool, error) {
	var k, i, out string
	err := tx.QueryRowContext(ctx, `SELECT kind,intent,outcome FROM pol_authority_operations WHERE operation_id=$1`, id).Scan(&k, &i, &out)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if k != kind || i != intent {
		return "", false, ErrOperationReused
	}
	return out, true, nil
}
func lookupConflict(ctx context.Context, tx *sql.Tx, id, intent string) (bool, error) {
	var stored string
	err := tx.QueryRowContext(ctx, `SELECT intent FROM pol_authority_conflicts WHERE operation_id=$1`, id).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if stored != intent {
		return false, ErrOperationReused
	}
	return true, nil
}

func store(ctx context.Context, tx *sql.Tx, id, kind, intent string, out any) error {
	value, err := encoded(out)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO pol_authority_operations(operation_id,kind,intent,outcome) VALUES($1,$2,$3,$4)`, id, kind, intent, value)
	return err
}

type sqlStateError interface{ SQLState() string }

func classifyConflict(err error) error {
	var state sqlStateError
	if errors.As(err, &state) && state.SQLState() == "40001" {
		return ErrStale
	}
	return err
}

func validRound(choice string) bool {
	return choice == "pause" || choice == "frozen" || choice == "restart"
}

func begin(ctx context.Context, db *sql.DB) (*sql.Tx, error) {
	return db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
}

func (a *Authority) Snapshot(ctx context.Context, actor Actor) (Snapshot, error) {
	if err := a.authenticate(ctx, actor); err != nil {
		return Snapshot{}, ErrUnauthorized
	}
	if err := ensureSchema(ctx, a.db); err != nil {
		return Snapshot{}, err
	}
	var s Snapshot
	err := a.db.QueryRowContext(ctx, `SELECT owner_id,active_endpoint,revision,epoch FROM pol_authority_state WHERE singleton=1`).Scan(&s.Owner, &s.ActiveEndpoint, &s.Revision, &s.Epoch)
	if err != nil {
		return Snapshot{}, err
	}
	if actor.Owner == "" || actor.Owner != s.Owner || actor.Endpoint == "" {
		return Snapshot{}, ErrUnauthorized
	}
	return s, nil
}

func (a *Authority) Confirm(ctx context.Context, req ConfirmRequest) (_ Decision, resultErr error) {
	defer func() { resultErr = classifyConflict(resultErr) }()
	if err := a.authenticate(ctx, req.Actor); err != nil {
		return Decision{}, ErrUnauthorized
	}
	if req.OperationID == "" || req.ExpectedRevision == "" || req.NewRevision == "" || req.OfferingSeal == "" || req.PreviewFingerprint == "" || req.Effects == "" || req.ExpectedEpoch < 1 || !req.OwnerConfirmed || req.Actor.Endpoint == "" || req.NewRevision == req.ExpectedRevision || req.NewRule.Root == "" || req.NewRule.Action != req.Effects || !validRound(req.RoundChoice) {
		return Decision{}, ErrInvalid
	}
	intent, err := encoded(req)
	if err != nil {
		return Decision{}, err
	}
	if len(intent) > 65536 {
		return Decision{}, ErrInvalid
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return Decision{}, err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return Decision{}, err
	}
	state, err := lockedState(ctx, tx)
	if err != nil {
		return Decision{}, err
	}
	if req.Actor.Owner == "" || req.Actor.Owner != state.Owner {
		return Decision{}, ErrUnauthorized
	}
	conflictFound, err := lookupConflict(ctx, tx, req.OperationID, intent)
	if err != nil {
		return Decision{}, err
	}
	if conflictFound {
		return Decision{}, ErrStale
	}
	out, found, err := lookup(ctx, tx, req.OperationID, "confirm", intent)
	if err != nil {
		return Decision{}, err
	}
	if found {
		var d Decision
		if err = json.Unmarshal([]byte(out), &d); err != nil {
			return Decision{}, err
		}
		return d, nil
	}
	if req.ExpectedRevision != state.Revision || req.ExpectedEpoch != state.Epoch {
		if _, err = tx.ExecContext(ctx, `INSERT INTO pol_authority_conflicts(operation_id,intent,current_revision,current_epoch) VALUES($1,$2,$3,$4)`, req.OperationID, intent, state.Revision, state.Epoch); err != nil {
			return Decision{}, err
		}
		if err = tx.Commit(); err != nil {
			return Decision{}, err
		}
		return Decision{}, ErrStale
	}
	if req.Actor.Endpoint != state.ActiveEndpoint {
		return Decision{}, ErrUnauthorized
	}
	if err = a.verify(ctx, tx, req); err != nil {
		return Decision{}, err
	}
	ruleJSON, err := encoded(req.NewRule)
	if err != nil {
		return Decision{}, err
	}
	if len(ruleJSON) > 65536 {
		return Decision{}, ErrInvalid
	}
	inserted, err := tx.ExecContext(ctx, `INSERT INTO pol_preview_rules(revision,schema_version,rule_json) VALUES($1,$2,$3) ON CONFLICT(revision) DO NOTHING`, req.NewRevision, "PolicyRule/1", ruleJSON)
	if err != nil {
		return Decision{}, err
	}
	insertedCount, err := inserted.RowsAffected()
	if err != nil {
		return Decision{}, err
	}
	if insertedCount != 1 {
		return Decision{}, ErrStale
	}
	d := Decision{OperationID: req.OperationID, BasisRevision: state.Revision, Revision: req.NewRevision, OfferingSeal: req.OfferingSeal, PreviewFingerprint: req.PreviewFingerprint, Effects: req.Effects, Status: "confirmed-pending", RoundChoice: req.RoundChoice, TargetEndpoint: req.TargetEndpoint}
	if _, err = tx.ExecContext(ctx, `INSERT INTO pol_authority_decisions(operation_id,basis_revision,revision,offering_seal,preview_fingerprint,effects,status,round_choice,target_endpoint) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, d.OperationID, d.BasisRevision, d.Revision, d.OfferingSeal, d.PreviewFingerprint, d.Effects, d.Status, d.RoundChoice, d.TargetEndpoint); err != nil {
		return Decision{}, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE pol_authority_state SET revision=$1 WHERE singleton=1 AND revision=$2 AND epoch=$3 AND active_endpoint=$4`, req.NewRevision, req.ExpectedRevision, req.ExpectedEpoch, req.Actor.Endpoint)
	if err != nil {
		return Decision{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return Decision{}, err
	}
	if count != 1 {
		return Decision{}, ErrStale
	}
	if err = store(ctx, tx, req.OperationID, "confirm", intent, d); err != nil {
		return Decision{}, err
	}
	if err = tx.Commit(); err != nil {
		return Decision{}, err
	}
	return d, nil
}

func (a *Authority) Takeover(ctx context.Context, req TakeoverRequest) (_ Snapshot, resultErr error) {
	defer func() { resultErr = classifyConflict(resultErr) }()
	if err := a.authenticate(ctx, req.Actor); err != nil {
		return Snapshot{}, ErrUnauthorized
	}
	if req.OperationID == "" || req.Actor.Endpoint == "" || req.TargetEndpoint == "" || req.Actor.Endpoint != req.TargetEndpoint || req.ExpectedEpoch < 1 || !req.OwnerConfirmed {
		return Snapshot{}, ErrInvalid
	}
	intent, err := encoded(req)
	if err != nil {
		return Snapshot{}, err
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return Snapshot{}, err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return Snapshot{}, err
	}
	state, err := lockedState(ctx, tx)
	if err != nil {
		return Snapshot{}, err
	}
	if req.Actor.Owner == "" || req.Actor.Owner != state.Owner {
		return Snapshot{}, ErrUnauthorized
	}
	var conflictExists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pol_authority_conflicts WHERE operation_id=$1)`, req.OperationID).Scan(&conflictExists); err != nil {
		return Snapshot{}, err
	}
	if conflictExists {
		return Snapshot{}, ErrOperationReused
	}
	out, found, err := lookup(ctx, tx, req.OperationID, "takeover", intent)
	if err != nil {
		return Snapshot{}, err
	}
	if found {
		var s Snapshot
		if err = json.Unmarshal([]byte(out), &s); err != nil {
			return Snapshot{}, err
		}
		return s, nil
	}
	if req.ExpectedEpoch != state.Epoch {
		return Snapshot{}, ErrStale
	}
	result, err := tx.ExecContext(ctx, `UPDATE pol_authority_state SET active_endpoint=$1,epoch=epoch+1 WHERE singleton=1 AND epoch=$2`, req.TargetEndpoint, req.ExpectedEpoch)
	if err != nil {
		return Snapshot{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return Snapshot{}, err
	}
	if count != 1 {
		return Snapshot{}, ErrStale
	}
	state.ActiveEndpoint = req.TargetEndpoint
	state.Epoch++
	if err = store(ctx, tx, req.OperationID, "takeover", intent, state); err != nil {
		return Snapshot{}, err
	}
	if err = tx.Commit(); err != nil {
		return Snapshot{}, err
	}
	return state, nil
}

func (a *Authority) Decision(ctx context.Context, actor Actor, id string) (Decision, error) {
	if id == "" {
		return Decision{}, ErrInvalid
	}
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return Decision{}, err
	}
	var d Decision
	err := a.db.QueryRowContext(ctx, `SELECT operation_id,basis_revision,revision,offering_seal,preview_fingerprint,effects,status,round_choice,target_endpoint FROM pol_authority_decisions WHERE operation_id=$1`, id).Scan(&d.OperationID, &d.BasisRevision, &d.Revision, &d.OfferingSeal, &d.PreviewFingerprint, &d.Effects, &d.Status, &d.RoundChoice, &d.TargetEndpoint)
	return d, err
}

// Conflict preserves a stale proposal alongside the current accepted revision.
type Conflict struct {
	OperationID                                                   string
	Actor                                                         Actor
	BasisRevision, CurrentRevision, ProposedRevision, RoundChoice string
	BasisEpoch, CurrentEpoch                                      int64
	ProposedRule                                                  preview.Rule
}

func (a *Authority) Conflict(ctx context.Context, actor Actor, id string) (Conflict, error) {
	if id == "" {
		return Conflict{}, ErrInvalid
	}
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return Conflict{}, err
	}
	var intent, current string
	var epoch int64
	if err := a.db.QueryRowContext(ctx, `SELECT intent,current_revision,current_epoch FROM pol_authority_conflicts WHERE operation_id=$1`, id).Scan(&intent, &current, &epoch); err != nil {
		return Conflict{}, err
	}
	var req ConfirmRequest
	if err := json.Unmarshal([]byte(intent), &req); err != nil {
		return Conflict{}, err
	}
	return Conflict{OperationID: req.OperationID, Actor: req.Actor, BasisRevision: req.ExpectedRevision, CurrentRevision: current, ProposedRevision: req.NewRevision, RoundChoice: req.RoundChoice, BasisEpoch: req.ExpectedEpoch, CurrentEpoch: epoch, ProposedRule: req.NewRule}, nil
}
func (a *Authority) Rule(ctx context.Context, actor Actor, revision string) (preview.Rule, error) {
	if revision == "" {
		return preview.Rule{}, ErrInvalid
	}
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return preview.Rule{}, err
	}
	var version, raw string
	if err := a.db.QueryRowContext(ctx, `SELECT schema_version,rule_json FROM pol_preview_rules WHERE revision=$1`, revision).Scan(&version, &raw); err != nil {
		return preview.Rule{}, err
	}
	if version != "PolicyRule/1" {
		return preview.Rule{}, ErrSchemaVersion
	}
	return decodeCanonical[preview.Rule](raw)
}
