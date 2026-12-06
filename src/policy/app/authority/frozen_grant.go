// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	"math"
)

// FrozenMember identifies one opaque, bounded member of a sealed offering.
type FrozenMember struct {
	ID    string
	Bytes int64
}
type FrozenOffering struct {
	Offering preview.Offering
	Members  []FrozenMember
}

// FrozenSeal binds the complete ordered set of member identifiers and sizes.
func FrozenSeal(f FrozenOffering) (string, error) {
	o := f.Offering
	if !o.Sealed || !o.Complete || o.Root == "" || o.Count != len(f.Members) || o.Count == 0 || o.Bytes < 0 {
		return "", ErrInvalid
	}
	var total int64
	previous := ""
	for _, m := range f.Members {
		if m.ID == "" || m.ID <= previous || m.Bytes < 0 || m.Bytes > math.MaxInt64-total {
			return "", ErrInvalid
		}
		previous = m.ID
		total += m.Bytes
	}
	if total != int64(o.Bytes) {
		return "", ErrInvalid
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// RegisterFrozen records an authenticated inventory seal; it does not grant or dispatch.
func (a *Authority) RegisterFrozen(ctx context.Context, actor Actor, f FrozenOffering) (string, error) {
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return "", err
	}
	seal, err := FrozenSeal(f)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	if len(raw) > 65536 {
		return "", ErrInvalid
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return "", err
	}
	state, err := lockedState(ctx, tx)
	if err != nil {
		return "", err
	}
	if state.Owner != actor.Owner {
		return "", ErrUnauthorized
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO pol_preview_offerings(seal,schema_version,offering_json) VALUES($1,'FrozenOffering/1',$2) ON CONFLICT(seal) DO NOTHING`, seal, string(raw))
	if err != nil {
		return "", err
	}
	var version, stored string
	if err = tx.QueryRowContext(ctx, `SELECT schema_version,offering_json FROM pol_preview_offerings WHERE seal=$1`, seal).Scan(&version, &stored); err != nil {
		return "", err
	}
	if version != "FrozenOffering/1" || stored != string(raw) {
		return "", ErrInvalid
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return seal, nil
}
func readFrozen(ctx context.Context, tx *sql.Tx, seal string) (FrozenOffering, error) {
	var version, raw string
	if err := tx.QueryRowContext(ctx, `SELECT schema_version,offering_json FROM pol_preview_offerings WHERE seal=$1`, seal).Scan(&version, &raw); err != nil {
		return FrozenOffering{}, err
	}
	if version != "FrozenOffering/1" {
		return FrozenOffering{}, ErrInvalid
	}
	f, err := decodeCanonical[FrozenOffering](raw)
	if err != nil {
		return FrozenOffering{}, err
	}
	actual, err := FrozenSeal(f)
	if err != nil || actual != seal {
		return FrozenOffering{}, ErrInvalid
	}
	return f, nil
}

type GrantRequest struct {
	Actor                          Actor
	ID, Root, Action, Target, Flow string
	Epoch                          int64
	MaxCount, MaxBytes             int64
	OwnerConfirmed                 bool
}
type Grant struct {
	ID, Root, Action, Target, Flow, Status          string
	Epoch, MaxCount, MaxBytes, UsedCount, UsedBytes int64
}

// CreateGrant creates a scoped continuing allowance only by an explicit current owner command.
func (a *Authority) CreateGrant(ctx context.Context, r GrantRequest) (Grant, error) {
	if _, err := a.Snapshot(ctx, r.Actor); err != nil {
		return Grant{}, err
	}
	if r.ID == "" || r.Root == "" || r.Action != "metadata-index" || r.Target == "" || r.Epoch < 1 || r.MaxCount < 1 || r.MaxBytes < 0 || !r.OwnerConfirmed {
		return Grant{}, ErrInvalid
	}
	if r.Flow == "" {
		r.Flow = "default"
	}
	intent, err := encoded(r)
	if err != nil {
		return Grant{}, err
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return Grant{}, err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return Grant{}, err
	}
	state, err := lockedState(ctx, tx)
	if err != nil {
		return Grant{}, err
	}
	if state.Owner != r.Actor.Owner || state.ActiveEndpoint != r.Actor.Endpoint {
		return Grant{}, ErrUnauthorized
	}
	if state.Epoch != r.Epoch {
		return Grant{}, ErrStale
	}
	var ruleVersion, ruleRaw string
	if err = tx.QueryRowContext(ctx, `SELECT schema_version,rule_json FROM pol_preview_rules WHERE revision=$1`, state.Revision).Scan(&ruleVersion, &ruleRaw); err != nil {
		return Grant{}, err
	}
	rule, err := decodeCanonical[preview.Rule](ruleRaw)
	if err != nil || ruleVersion != "PolicyRule/1" || rule.Root != r.Root || rule.Action != r.Action {
		return Grant{}, ErrInvalid
	}
	if err = grantSchema(ctx, tx); err != nil {
		return Grant{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO pol_scoped_grants(id,intent,root,action,target,epoch,max_count,max_bytes,used_count,used_bytes,status,flow) VALUES($1,$2,$3,$4,$5,$6,$7,$8,0,0,'active',$9) ON CONFLICT(id) DO NOTHING`, r.ID, intent, r.Root, r.Action, r.Target, r.Epoch, r.MaxCount, r.MaxBytes, r.Flow)
	if err != nil {
		return Grant{}, err
	}
	var stored string
	var g Grant
	err = tx.QueryRowContext(ctx, `SELECT intent,id,root,action,target,epoch,max_count,max_bytes,used_count,used_bytes,status,flow FROM pol_scoped_grants WHERE id=$1`, r.ID).Scan(&stored, &g.ID, &g.Root, &g.Action, &g.Target, &g.Epoch, &g.MaxCount, &g.MaxBytes, &g.UsedCount, &g.UsedBytes, &g.Status, &g.Flow)
	if err != nil {
		return Grant{}, err
	}
	if stored != intent {
		legacy := struct {
			Actor                     Actor
			ID, Root, Action, Target  string
			Epoch, MaxCount, MaxBytes int64
			OwnerConfirmed            bool
		}{r.Actor, r.ID, r.Root, r.Action, r.Target, r.Epoch, r.MaxCount, r.MaxBytes, r.OwnerConfirmed}
		prior, err := encoded(legacy)
		if err != nil || r.Flow != "default" || stored != prior {
			return Grant{}, ErrOperationReused
		}
	}
	if err = tx.Commit(); err != nil {
		return Grant{}, err
	}
	return g, nil
}
func grantSchema(ctx context.Context, tx *sql.Tx) error {
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS pol_scoped_grants (id TEXT PRIMARY KEY,intent TEXT NOT NULL,root TEXT NOT NULL,action TEXT NOT NULL,target TEXT NOT NULL,epoch BIGINT NOT NULL,max_count BIGINT NOT NULL,max_bytes BIGINT NOT NULL,used_count BIGINT NOT NULL,used_bytes BIGINT NOT NULL,status TEXT NOT NULL)`,
		`ALTER TABLE pol_scoped_grants ADD COLUMN IF NOT EXISTS flow TEXT NOT NULL DEFAULT 'default'`,
		`CREATE TABLE IF NOT EXISTS pol_shared_budget_members (root TEXT NOT NULL,action TEXT NOT NULL,flow TEXT NOT NULL,epoch BIGINT NOT NULL,member_id TEXT NOT NULL,member_bytes BIGINT NOT NULL,PRIMARY KEY(root,action,flow,epoch,member_id))`,
		`CREATE TABLE IF NOT EXISTS pol_grant_members (grant_id TEXT NOT NULL,member_id TEXT NOT NULL,member_bytes BIGINT NOT NULL,PRIMARY KEY(grant_id,member_id))`,
		`CREATE TABLE IF NOT EXISTS pol_grant_uses (operation_id TEXT PRIMARY KEY,grant_id TEXT NOT NULL,seal TEXT NOT NULL)`,
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	var conflicts int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM (SELECT g.root,g.action,g.flow,g.epoch,m.member_id FROM pol_grant_members m JOIN pol_scoped_grants g ON g.id=m.grant_id GROUP BY g.root,g.action,g.flow,g.epoch,m.member_id HAVING min(m.member_bytes)<>max(m.member_bytes)) bad`).Scan(&conflicts); err != nil {
		return err
	}
	if conflicts != 0 {
		return ErrReevaluate
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM pol_scoped_grants g LEFT JOIN (SELECT grant_id,count(*) AS n,coalesce(sum(member_bytes),0)::bigint AS bytes FROM pol_grant_members GROUP BY grant_id) m ON m.grant_id=g.id WHERE g.used_count<>coalesce(m.n,0) OR g.used_bytes<>coalesce(m.bytes,0)`).Scan(&conflicts); err != nil {
		return err
	}
	if conflicts != 0 {
		return ErrReevaluate
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM pol_grant_members m JOIN pol_scoped_grants g ON g.id=m.grant_id JOIN pol_shared_budget_members s ON s.root=g.root AND s.action=g.action AND s.flow=g.flow AND s.epoch=g.epoch AND s.member_id=m.member_id WHERE s.member_bytes<>m.member_bytes`).Scan(&conflicts); err != nil {
		return err
	}
	if conflicts != 0 {
		return ErrReevaluate
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pol_shared_budget_members(root,action,flow,epoch,member_id,member_bytes) SELECT g.root,g.action,g.flow,g.epoch,m.member_id,min(m.member_bytes) FROM pol_grant_members m JOIN pol_scoped_grants g ON g.id=m.grant_id GROUP BY g.root,g.action,g.flow,g.epoch,m.member_id ON CONFLICT(root,action,flow,epoch,member_id) DO NOTHING`); err != nil {
		return err
	}
	return nil
}

// SetGrantStatus pauses or irrevocably revokes an existing grant under the current administrator.
func (a *Authority) SetGrantStatus(ctx context.Context, actor Actor, id, status string, epoch int64) error {
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return err
	}
	if id == "" || (status != "active" && status != "paused" && status != "revoked") {
		return ErrInvalid
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return err
	}
	s, err := lockedState(ctx, tx)
	if err != nil {
		return err
	}
	if s.Owner != actor.Owner || s.ActiveEndpoint != actor.Endpoint {
		return ErrUnauthorized
	}
	if s.Epoch != epoch {
		return ErrStale
	}
	if err = grantSchema(ctx, tx); err != nil {
		return err
	}
	var current string
	var grantEpoch int64
	if err = tx.QueryRowContext(ctx, `SELECT status,epoch FROM pol_scoped_grants WHERE id=$1 FOR UPDATE`, id).Scan(&current, &grantEpoch); err != nil {
		return err
	}
	if grantEpoch != epoch {
		return ErrStale
	}
	if current == "revoked" && status != "revoked" {
		return ErrInvalid
	}
	if _, err = tx.ExecContext(ctx, `UPDATE pol_scoped_grants SET status=$1 WHERE id=$2`, status, id); err != nil {
		return err
	}
	return tx.Commit()
}

// UseGrant reserves newly encountered members once, within the grant's shared budget.
func (a *Authority) UseGrant(ctx context.Context, actor Actor, grantID, operationID, seal string) (Grant, error) {
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return Grant{}, err
	}
	if grantID == "" || operationID == "" || seal == "" {
		return Grant{}, ErrInvalid
	}
	tx, err := begin(ctx, a.db)
	if err != nil {
		return Grant{}, err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return Grant{}, err
	}
	state, err := lockedState(ctx, tx)
	if err != nil {
		return Grant{}, err
	}
	if state.Owner != actor.Owner {
		return Grant{}, ErrUnauthorized
	}
	if err = grantSchema(ctx, tx); err != nil {
		return Grant{}, err
	}
	var g Grant
	err = tx.QueryRowContext(ctx, `SELECT id,root,action,target,epoch,max_count,max_bytes,used_count,used_bytes,status,flow FROM pol_scoped_grants WHERE id=$1 FOR UPDATE`, grantID).Scan(&g.ID, &g.Root, &g.Action, &g.Target, &g.Epoch, &g.MaxCount, &g.MaxBytes, &g.UsedCount, &g.UsedBytes, &g.Status, &g.Flow)
	if err != nil {
		return Grant{}, err
	}
	if g.Status != "active" || (g.Target != "all" && g.Target != actor.Endpoint) || g.Epoch != state.Epoch || g.UsedCount < 0 || g.UsedBytes < 0 || g.UsedCount > g.MaxCount || g.UsedBytes > g.MaxBytes {
		return Grant{}, ErrUnauthorized
	}
	f, err := readFrozen(ctx, tx, seal)
	if err != nil {
		return Grant{}, err
	}
	if f.Offering.Root != g.Root || !f.Offering.Fresh {
		return Grant{}, ErrInvalid
	}
	var ruleVersion, ruleRaw string
	if err = tx.QueryRowContext(ctx, `SELECT schema_version,rule_json FROM pol_preview_rules WHERE revision=$1`, state.Revision).Scan(&ruleVersion, &ruleRaw); err != nil {
		return Grant{}, err
	}
	rule, err := decodeCanonical[preview.Rule](ruleRaw)
	if err != nil || ruleVersion != "PolicyRule/1" || rule.Root != g.Root || rule.Action != g.Action {
		return Grant{}, ErrInvalid
	}
	evaluated, err := EvaluatePreview(PreviewInput{Actor: actor, Revision: state.Revision, Epoch: state.Epoch, Seal: seal, Effects: g.Action, RoundChoice: "pause", Rule: rule, ProposedRule: rule, Offering: f.Offering})
	if err != nil || evaluated.Decision != "permit" {
		return Grant{}, ErrReevaluate
	}
	var priorGrant, priorSeal string
	err = tx.QueryRowContext(ctx, `SELECT grant_id,seal FROM pol_grant_uses WHERE operation_id=$1`, operationID).Scan(&priorGrant, &priorSeal)
	if err == nil {
		if priorGrant != grantID || priorSeal != seal {
			return Grant{}, ErrOperationReused
		}
		if err = tx.Commit(); err != nil {
			return Grant{}, err
		}
		return g, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Grant{}, err
	}
	var addCount, addBytes int64
	for _, m := range f.Members {
		var oldBytes int64
		err = tx.QueryRowContext(ctx, `SELECT member_bytes FROM pol_grant_members WHERE grant_id=$1 AND member_id=$2`, grantID, m.ID).Scan(&oldBytes)
		if err == nil {
			if oldBytes != m.Bytes {
				return Grant{}, ErrReevaluate
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Grant{}, err
		}
		if addBytes > math.MaxInt64-m.Bytes {
			return Grant{}, ErrInvalid
		}
		addCount++
		addBytes += m.Bytes
	}
	sharedCount, sharedBytes, err := sharedBudgetUsage(ctx, tx, g.Root, g.Action, g.Flow, g.Epoch)
	if err != nil {
		return Grant{}, err
	}
	var sharedAddCount, sharedAddBytes int64
	for _, m := range f.Members {
		var size int64
		err = tx.QueryRowContext(ctx, `SELECT member_bytes FROM pol_shared_budget_members WHERE root=$1 AND action=$2 AND flow=$3 AND epoch=$4 AND member_id=$5`, g.Root, g.Action, g.Flow, g.Epoch, m.ID).Scan(&size)
		if err == nil {
			if size != m.Bytes {
				return Grant{}, ErrReevaluate
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Grant{}, err
		}
		if sharedAddBytes > math.MaxInt64-m.Bytes {
			return Grant{}, ErrInvalid
		}
		sharedAddCount++
		sharedAddBytes += m.Bytes
	}
	if rule.Budget == nil || !rule.Budget.Known || rule.Budget.RemainingCount < 0 || rule.Budget.RemainingBytes < 0 || sharedCount > int64(rule.Budget.RemainingCount) || sharedBytes > int64(rule.Budget.RemainingBytes) || sharedAddCount > int64(rule.Budget.RemainingCount)-sharedCount || sharedAddBytes > int64(rule.Budget.RemainingBytes)-sharedBytes {
		return Grant{}, ErrReevaluate
	}
	if addCount > g.MaxCount-g.UsedCount || addBytes > g.MaxBytes-g.UsedBytes {
		return Grant{}, ErrReevaluate
	}
	for _, m := range f.Members {
		if _, err = tx.ExecContext(ctx, `INSERT INTO pol_grant_members VALUES($1,$2,$3) ON CONFLICT(grant_id,member_id) DO NOTHING`, grantID, m.ID, m.Bytes); err != nil {
			return Grant{}, err
		}
	}
	for _, m := range f.Members {
		if _, err = tx.ExecContext(ctx, `INSERT INTO pol_shared_budget_members VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(root,action,flow,epoch,member_id) DO NOTHING`, g.Root, g.Action, g.Flow, g.Epoch, m.ID, m.Bytes); err != nil {
			return Grant{}, err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO pol_grant_uses VALUES($1,$2,$3)`, operationID, grantID, seal); err != nil {
		return Grant{}, err
	}
	g.UsedCount += addCount
	g.UsedBytes += addBytes
	if _, err = tx.ExecContext(ctx, `UPDATE pol_scoped_grants SET used_count=$1,used_bytes=$2 WHERE id=$3`, g.UsedCount, g.UsedBytes, grantID); err != nil {
		return Grant{}, err
	}
	if err = tx.Commit(); err != nil {
		return Grant{}, err
	}
	return g, nil
}

// grantPreviewBasis loads the current committed ledger in the preview transaction.
// Previously reserved members count toward this offering without a second charge.
func sharedBudgetUsage(ctx context.Context, tx *sql.Tx, root, action, flow string, epoch int64) (int64, int64, error) {
	var count, total int64
	err := tx.QueryRowContext(ctx, `SELECT count(*),coalesce(sum(member_bytes),0)::bigint FROM pol_shared_budget_members WHERE root=$1 AND action=$2 AND flow=$3 AND epoch=$4`, root, action, flow, epoch).Scan(&count, &total)
	return count, total, err
}
func grantPreviewBasis(ctx context.Context, tx *sql.Tx, id, target, seal string, epoch int64, rule preview.Rule) (preview.Rule, int64, int64, int64, int64, error) {
	var root, action, device, status, flow string
	var grantEpoch, maxCount, maxBytes, usedCount, usedBytes int64
	err := tx.QueryRowContext(ctx, `SELECT root,action,target,status,epoch,max_count,max_bytes,used_count,used_bytes,flow FROM pol_scoped_grants WHERE id=$1`, id).Scan(&root, &action, &device, &status, &grantEpoch, &maxCount, &maxBytes, &usedCount, &usedBytes, &flow)
	if err != nil {
		return preview.Rule{}, 0, 0, 0, 0, err
	}
	limit := int64(^uint(0) >> 1)
	if status != "active" || (device != "all" && device != target) || grantEpoch != epoch || root != rule.Root || action != rule.Action || maxCount < 0 || maxBytes < 0 || usedCount < 0 || usedBytes < 0 || usedCount > maxCount || usedBytes > maxBytes || maxCount > limit || maxBytes > limit || rule.Budget == nil || !rule.Budget.Known || rule.Budget.RemainingCount < 0 || rule.Budget.RemainingBytes < 0 {
		return preview.Rule{}, 0, 0, 0, 0, ErrReevaluate
	}
	frozen, err := readFrozen(ctx, tx, seal)
	if err != nil {
		return preview.Rule{}, 0, 0, 0, 0, err
	}
	sharedCount, sharedBytes, err := sharedBudgetUsage(ctx, tx, root, action, flow, epoch)
	if err != nil {
		return preview.Rule{}, 0, 0, 0, 0, err
	}
	if sharedCount > int64(rule.Budget.RemainingCount) || sharedBytes > int64(rule.Budget.RemainingBytes) {
		return preview.Rule{}, 0, 0, 0, 0, ErrReevaluate
	}
	var grantMatchedCount, grantMatchedBytes, sharedMatchedCount, sharedMatchedBytes int64
	for _, m := range frozen.Members {
		var n int64
		err = tx.QueryRowContext(ctx, `SELECT member_bytes FROM pol_grant_members WHERE grant_id=$1 AND member_id=$2`, id, m.ID).Scan(&n)
		if err == nil {
			if n != m.Bytes {
				return preview.Rule{}, 0, 0, 0, 0, ErrReevaluate
			}
			grantMatchedCount++
			grantMatchedBytes += n
		} else if !errors.Is(err, sql.ErrNoRows) {
			return preview.Rule{}, 0, 0, 0, 0, err
		}
		err = tx.QueryRowContext(ctx, `SELECT member_bytes FROM pol_shared_budget_members WHERE root=$1 AND action=$2 AND flow=$3 AND epoch=$4 AND member_id=$5`, root, action, flow, epoch, m.ID).Scan(&n)
		if err == nil {
			if n != m.Bytes {
				return preview.Rule{}, 0, 0, 0, 0, ErrReevaluate
			}
			sharedMatchedCount++
			sharedMatchedBytes += n
		} else if !errors.Is(err, sql.ErrNoRows) {
			return preview.Rule{}, 0, 0, 0, 0, err
		}
	}
	if grantMatchedCount > usedCount || grantMatchedBytes > usedBytes || sharedMatchedCount > sharedCount || sharedMatchedBytes > sharedBytes {
		return preview.Rule{}, 0, 0, 0, 0, ErrReevaluate
	}
	grantCountLeft := maxCount - usedCount + grantMatchedCount
	grantBytesLeft := maxBytes - usedBytes + grantMatchedBytes
	sharedCountLeft := int64(rule.Budget.RemainingCount) - sharedCount + sharedMatchedCount
	sharedBytesLeft := int64(rule.Budget.RemainingBytes) - sharedBytes + sharedMatchedBytes
	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}
	budget := *rule.Budget
	budget.MaxCount = min(budget.MaxCount, int(maxCount))
	budget.MaxBytes = min(budget.MaxBytes, int(maxBytes))
	budget.RemainingCount = min(int(grantCountLeft), int(sharedCountLeft))
	budget.RemainingBytes = min(int(grantBytesLeft), int(sharedBytesLeft))
	rule.Budget = &budget
	return rule, sharedCount, sharedBytes, usedCount, usedBytes, nil
}
