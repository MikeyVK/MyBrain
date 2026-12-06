// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package endpoint

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	contracts "github.com/mikeyvk/mybrain/contracts/go"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

var (
	ErrInvalid         = errors.New("invalid endpoint record")
	ErrStale           = errors.New("stale endpoint installation")
	ErrPrivate         = errors.New("private record cannot be shared")
	ErrOperationReused = errors.New("operation identifier reused")
)

type Entry struct {
	OperationID, OriginDevice, Disclosure, Reach, Root, BaseRevision, RoundChoice, Kind string
	BaseEpoch                                                                           int64
	FrozenMembers                                                                       []string
	Rule                                                                                preview.Rule
}
type Driver struct {
	db            *sql.DB
	device        string
	bootstrap     contracts.AgentBoot
	verifyInstall func(context.Context, string, string, string, preview.Rule) ([]string, error)
}

// ValidatedBootstrap binds the decoded view to the digest of the same copied bytes.
type ValidatedBootstrap struct {
	view   contracts.AgentBoot
	digest [32]byte
	valid  bool
}

// DecodeBootstrap validates a private copy and hashes that same copy.
func DecodeBootstrap(raw []byte) (ValidatedBootstrap, *contracts.Failure) {
	copied := bytes.Clone(raw)
	view, failure := contracts.DecodeAgentBoot(copied)
	if failure != nil {
		return ValidatedBootstrap{}, failure
	}
	return ValidatedBootstrap{view: view, digest: sha256.Sum256(copied), valid: true}, nil
}
func (b ValidatedBootstrap) View() contracts.AgentBoot { return b.view }
func (b ValidatedBootstrap) Digest() [32]byte          { return b.digest }

// ResumeValidated only opens a previously paired endpoint.
func ResumeValidated(ctx context.Context, db *sql.DB, bootstrap ValidatedBootstrap) (*Driver, error) {
	if db == nil || !bootstrap.valid || bootstrap.view.Enrollment.Kind != "paired" || bootstrap.view.Enrollment.DeviceCredentialRef == "" {
		return nil, ErrInvalid
	}
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('endpoint_meta','endpoint_entries')`).Scan(&count); err != nil {
		return nil, err
	}
	if count != 2 {
		return nil, ErrInvalid
	}
	if err = validateEndpointSchema(ctx, tx); err != nil {
		return nil, err
	}
	var version int
	var device, storedHash string
	if err = tx.QueryRowContext(ctx, `SELECT version,device,bootstrap_hash FROM endpoint_meta WHERE singleton=1`).Scan(&version, &device, &storedHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalid
		}
		return nil, err
	}
	if version != 1 || device == "" || storedHash != hex.EncodeToString(bootstrap.digest[:]) {
		return nil, ErrInvalid
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &Driver{db: db, device: device, bootstrap: bootstrap.view}, nil
}

// validateEndpointSchema checks the complete v1 table layout without changing state.
func validateEndpointSchema(ctx context.Context, tx *sql.Tx) error {
	type column struct {
		name, kind        string
		required, primary int
	}
	tables := []struct {
		query   string
		columns []column
	}{
		{`PRAGMA table_xinfo('endpoint_meta')`, []column{{"singleton", "INTEGER", 0, 1}, {"version", "INTEGER", 1, 0}, {"device", "TEXT", 1, 0}, {"bootstrap_hash", "TEXT", 1, 0}}},
		{`PRAGMA table_xinfo('endpoint_entries')`, []column{{"operation_id", "TEXT", 0, 1}, {"version", "INTEGER", 1, 0}, {"origin", "TEXT", 1, 0}, {"disclosure", "TEXT", 1, 0}, {"kind", "TEXT", 1, 0}, {"inbound", "INTEGER", 1, 0}, {"entry_json", "TEXT", 1, 0}}},
	}
	for _, table := range tables {
		rows, err := tx.QueryContext(ctx, table.query)
		if err != nil {
			return err
		}
		i := 0
		for rows.Next() {
			var cid, required, primary, hidden int
			var name, kind string
			var defaultValue sql.NullString
			if err = rows.Scan(&cid, &name, &kind, &required, &defaultValue, &primary, &hidden); err != nil {
				rows.Close()
				return err
			}
			if i >= len(table.columns) || cid != i || name != table.columns[i].name || kind != table.columns[i].kind || required != table.columns[i].required || primary != table.columns[i].primary || hidden != 0 || defaultValue.Valid {
				rows.Close()
				return ErrInvalid
			}
			i++
		}
		err = rows.Err()
		closeErr := rows.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		if i != len(table.columns) {
			return ErrInvalid
		}
	}
	return nil
}

func Open(ctx context.Context, db *sql.DB, device string, raw []byte) (*Driver, error) {
	if db == nil || device == "" {
		return nil, ErrInvalid
	}
	boot, failure := contracts.DecodeAgentBoot(raw)
	if failure != nil || boot.Enrollment.Kind != "paired" || boot.Enrollment.DeviceCredentialRef == "" {
		return nil, ErrInvalid
	}
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('endpoint_meta','endpoint_entries')`).Scan(&count); err != nil {
		return nil, err
	}
	if count == 0 {
		if _, err = tx.ExecContext(ctx, `CREATE TABLE endpoint_meta (singleton INTEGER PRIMARY KEY CHECK(singleton=1), version INTEGER NOT NULL, device TEXT NOT NULL, bootstrap_hash TEXT NOT NULL)`); err != nil {
			return nil, err
		}
		if _, err = tx.ExecContext(ctx, `CREATE TABLE endpoint_entries (operation_id TEXT PRIMARY KEY, version INTEGER NOT NULL, origin TEXT NOT NULL, disclosure TEXT NOT NULL, kind TEXT NOT NULL, inbound INTEGER NOT NULL CHECK(inbound IN (0,1)), entry_json TEXT NOT NULL)`); err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		if _, err = tx.ExecContext(ctx, `INSERT INTO endpoint_meta VALUES (1,1,?,?)`, device, hex.EncodeToString(sum[:])); err != nil {
			return nil, err
		}
	} else if count != 2 {
		return nil, ErrInvalid
	}
	var version int
	var storedDevice, storedHash string
	if err = tx.QueryRowContext(ctx, `SELECT version,device,bootstrap_hash FROM endpoint_meta WHERE singleton=1`).Scan(&version, &storedDevice, &storedHash); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	if version != 1 || storedDevice != device || storedHash != hex.EncodeToString(sum[:]) {
		return nil, ErrInvalid
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &Driver{db: db, device: device, bootstrap: boot}, nil
}

// OpenManaged binds the verifier at composition time; installation requests cannot choose it.
func OpenManaged(ctx context.Context, db *sql.DB, device string, raw []byte, verify func(context.Context, string, string, string, preview.Rule) ([]string, error)) (*Driver, error) {
	if verify == nil {
		return nil, ErrInvalid
	}
	d, err := Open(ctx, db, device, raw)
	if err != nil {
		return nil, err
	}
	d.verifyInstall = verify
	return d, nil
}
func (d *Driver) Device() string                 { return d.device }
func (d *Driver) Bootstrap() contracts.AgentBoot { return d.bootstrap }
func valid(e Entry) bool {
	if e.OperationID == "" || e.OriginDevice == "" || e.Root == "" || e.BaseRevision == "" || e.BaseEpoch < 1 || e.Rule.Root != e.Root || e.Rule.Action != "metadata-index" {
		return false
	}
	if e.Disclosure != "private" && e.Disclosure != "shared" {
		return false
	}
	if e.Reach != "device-only" && e.Reach != "all" {
		return false
	}
	if e.Disclosure == "private" && e.Reach != "device-only" {
		return false
	}
	if e.Kind != "draft" && e.Kind != "local-confirmed" && e.Kind != "installed" {
		return false
	}
	if e.RoundChoice != "frozen" && e.RoundChoice != "pause" && e.RoundChoice != "restart" {
		return false
	}
	seen := map[string]bool{}
	for _, m := range e.FrozenMembers {
		if m == "" || seen[m] {
			return false
		}
		seen[m] = true
	}
	if e.RoundChoice == "frozen" && len(e.FrozenMembers) == 0 {
		return false
	}
	return true
}
func (d *Driver) store(ctx context.Context, e Entry, inbound bool) error {
	if !valid(e) {
		return ErrInvalid
	}
	if !inbound && e.OriginDevice != d.device {
		return ErrInvalid
	}
	if inbound && (e.Disclosure != "shared" || e.Kind != "local-confirmed") {
		return ErrInvalid
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	flag := 0
	if inbound {
		flag = 1
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO endpoint_entries VALUES (?,1,?,?,?,?,?) ON CONFLICT(operation_id) DO NOTHING`, e.OperationID, e.OriginDevice, e.Disclosure, e.Kind, flag, string(raw))
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var existing string
		var previous, version int
		if err = tx.QueryRowContext(ctx, `SELECT entry_json,inbound,version FROM endpoint_entries WHERE operation_id=?`, e.OperationID).Scan(&existing, &previous, &version); err != nil {
			return err
		}
		if existing != string(raw) || previous != flag || version != 1 {
			return ErrOperationReused
		}
	}
	return tx.Commit()
}
func (d *Driver) Put(ctx context.Context, e Entry) error {
	if e.Kind == "installed" {
		return ErrInvalid
	}
	return d.store(ctx, e, false)
}
func (d *Driver) Get(ctx context.Context, id string) (Entry, error) {
	var e Entry
	var raw string
	var version int
	if err := d.db.QueryRowContext(ctx, `SELECT version,entry_json FROM endpoint_entries WHERE operation_id=?`, id).Scan(&version, &raw); err != nil {
		return e, err
	}
	if version != 1 {
		return e, ErrInvalid
	}
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return Entry{}, err
	}
	if !valid(e) || e.OperationID != id {
		return Entry{}, ErrInvalid
	}
	return e, nil
}
func (d *Driver) Outbox(ctx context.Context) ([]Entry, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT version,entry_json FROM endpoint_entries WHERE inbound=0 AND disclosure='shared' AND kind='local-confirmed' ORDER BY operation_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		var v int
		var raw string
		var e Entry
		if err = rows.Scan(&v, &raw); err != nil {
			return nil, err
		}
		if v != 1 {
			return nil, ErrInvalid
		}
		if err = json.Unmarshal([]byte(raw), &e); err != nil {
			return nil, err
		}
		if !valid(e) || e.OriginDevice != d.device || e.Disclosure != "shared" || e.Kind != "local-confirmed" {
			return nil, ErrInvalid
		}
		out = append(out, e)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
func (d *Driver) AcceptShared(ctx context.Context, e Entry) error {
	if e.Disclosure == "private" {
		return ErrPrivate
	}
	return d.store(ctx, e, true)
}
func Applies(e Entry, device string) bool {
	if !valid(e) || e.Kind != "local-confirmed" || device == "" {
		return false
	}
	// A local confirmation is provisional regardless of its requested reach.
	// Remote execution requires the separately confirmed and installed revision.
	return e.OriginDevice == device
}

// Reconcile reports only a candidate independence; the composition must still
// revalidate the evidence and current authority before dispatch.
func Reconcile(local, remote Entry) string {
	if !valid(local) || !valid(remote) || local.Root == remote.Root || local.Kind != "installed" || remote.Kind != "installed" {
		return "hold"
	}
	a, b := local.Rule.Pending, remote.Rule.Pending
	if a == nil || b == nil || !a.Known || !b.Known || !a.BudgetDisjoint || !b.BudgetDisjoint {
		return "hold"
	}
	overlaps := func(x, y []string) bool {
		for _, v := range x {
			if v == "" {
				return true
			}
			for _, w := range y {
				if w == "" || v == w {
					return true
				}
			}
		}
		for _, w := range y {
			if w == "" {
				return true
			}
		}
		return false
	}
	if overlaps(a.Effects, b.Effects) || overlaps(a.Targets, b.Targets) || overlaps(a.Writes, b.Writes) || overlaps(a.Writes, b.Reads) || overlaps(a.Reads, b.Writes) {
		return "hold"
	}
	return "independent"
}

// Install relies on the composition's trusted verifier to authenticate a current
// confirmed decision and its exact rule. The effective rule and receipt change
// atomically; neither operation confirms a decision at the authority.
func (d *Driver) Install(ctx context.Context, id, revision string, rule preview.Rule) error {
	if id == "" || id == "current" || revision == "" || d.verifyInstall == nil || rule.Root == "" || rule.Action != "metadata-index" {
		return ErrInvalid
	}
	ancestors, err := d.verifyInstall(ctx, d.device, id, revision, rule)
	if err != nil {
		return err
	}
	receipt := Entry{OperationID: "installed:" + id, OriginDevice: d.device, Disclosure: "private", Reach: "device-only", Root: rule.Root, BaseRevision: revision, BaseEpoch: 1, RoundChoice: "pause", Kind: "installed", Rule: rule}
	current := receipt
	current.OperationID = "installed:current"
	raw, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	effective, err := json.Marshal(current)
	if err != nil {
		return err
	}
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var existingJSON string
	var existingVersion int
	err = tx.QueryRowContext(ctx, `SELECT version,entry_json FROM endpoint_entries WHERE operation_id='installed:current'`).Scan(&existingVersion, &existingJSON)
	if err == nil {
		var installed Entry
		if existingVersion != 1 || json.Unmarshal([]byte(existingJSON), &installed) != nil || !valid(installed) || installed.Kind != "installed" || installed.OriginDevice != d.device {
			return ErrInvalid
		}
		if installed.BaseRevision == revision && existingJSON != string(effective) {
			return ErrInvalid
		}
		if installed.BaseRevision != revision {
			allowed := false
			for _, prior := range ancestors {
				if prior == installed.BaseRevision {
					allowed = true
					break
				}
			}
			if !allowed {
				return ErrStale
			}
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO endpoint_entries VALUES (?,1,?,?,?,?,?) ON CONFLICT(operation_id) DO NOTHING`, receipt.OperationID, receipt.OriginDevice, receipt.Disclosure, receipt.Kind, 0, string(raw))
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var existing string
		var version int
		if err = tx.QueryRowContext(ctx, `SELECT version,entry_json FROM endpoint_entries WHERE operation_id=?`, receipt.OperationID).Scan(&version, &existing); err != nil {
			return err
		}
		if version != 1 || existing != string(raw) {
			return ErrOperationReused
		}
		return tx.Commit()
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO endpoint_entries VALUES (?,1,?,?,?,?,?) ON CONFLICT(operation_id) DO UPDATE SET version=excluded.version,origin=excluded.origin,disclosure=excluded.disclosure,kind=excluded.kind,inbound=excluded.inbound,entry_json=excluded.entry_json`, current.OperationID, current.OriginDevice, current.Disclosure, current.Kind, 0, string(effective))
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (d *Driver) Acknowledgment(ctx context.Context, id string) (string, error) {
	if id == "" || id == "current" {
		return "", ErrInvalid
	}
	e, err := d.Get(ctx, "installed:"+id)
	if err != nil {
		return "", err
	}
	if e.Kind != "installed" || e.OriginDevice != d.device {
		return "", ErrInvalid
	}
	return e.BaseRevision, nil
}
func (d *Driver) Effective(ctx context.Context) (string, preview.Rule, error) {
	e, err := d.Get(ctx, "installed:current")
	if err != nil {
		return "", preview.Rule{}, err
	}
	if e.Kind != "installed" || e.OriginDevice != d.device {
		return "", preview.Rule{}, ErrInvalid
	}
	return e.BaseRevision, e.Rule, nil
}
