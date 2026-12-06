// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"database/sql"
	"errors"
	"github.com/mikeyvk/mybrain/policy/app/endpoint"
	"github.com/mikeyvk/mybrain/policy/go/preview"
	"reflect"
)

// EndpointBinding is supplied once by the application composition root.
type EndpointBinding struct {
	Device    string
	DB        *sql.DB
	Bootstrap []byte
}
type Product struct {
	authority *Authority
	owner     string
	devices   map[string]*endpoint.Driver
}

// Compose binds real, separately stored devices to the authoritative verification path.
func (a *Authority) Compose(ctx context.Context, admin Actor, bindings []EndpointBinding) (*Product, error) {
	if _, err := a.Snapshot(ctx, admin); err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return nil, ErrInvalid
	}
	p := &Product{authority: a, owner: admin.Owner, devices: map[string]*endpoint.Driver{}}
	for _, b := range bindings {
		if b.Device == "" || b.DB == nil || p.devices[b.Device] != nil {
			return nil, ErrInvalid
		}
		verify := func(ctx context.Context, device, id, revision string, rule preview.Rule) ([]string, error) {
			actor := Actor{Owner: p.owner, Endpoint: device}
			snapshot, err := a.Snapshot(ctx, actor)
			if err != nil {
				return nil, err
			}
			if snapshot.Revision != revision {
				return nil, ErrStale
			}
			decision, err := a.Decision(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			if decision.TargetEndpoint != device || decision.Revision != revision || decision.Status != "confirmed-pending" {
				return nil, ErrUnauthorized
			}
			expected, err := a.Rule(ctx, actor, revision)
			if err != nil {
				return nil, err
			}
			if !reflect.DeepEqual(expected, rule) {
				return nil, ErrInvalid
			}
			deviceDriver, ok := p.devices[device]
			if !ok {
				return nil, ErrUnauthorized
			}
			current, _, err := deviceDriver.Effective(ctx)
			if errors.Is(err, sql.ErrNoRows) {
				current = ""
			} else if err != nil {
				return nil, err
			}
			return a.revisionAncestors(ctx, actor, revision, current)
		}
		d, err := endpoint.OpenManaged(ctx, b.DB, b.Device, b.Bootstrap, verify)
		if err != nil {
			return nil, err
		}
		p.devices[b.Device] = d
	}
	return p, nil
}
func (p *Product) Endpoint(device string) (*endpoint.Driver, bool) {
	d, ok := p.devices[device]
	return d, ok
}

// Install verifies the authenticated destination and the persisted decision through the fixed composition.
func (p *Product) Install(ctx context.Context, actor Actor, id string) error {
	if p == nil || actor.Owner != p.owner {
		return ErrUnauthorized
	}
	d, ok := p.devices[actor.Endpoint]
	if !ok {
		return ErrUnauthorized
	}
	decision, err := p.authority.Decision(ctx, actor, id)
	if err != nil {
		return err
	}
	if decision.TargetEndpoint != actor.Endpoint {
		return ErrUnauthorized
	}
	rule, err := p.authority.Rule(ctx, actor, decision.Revision)
	if err != nil {
		return err
	}
	return d.Install(ctx, id, decision.Revision, rule)
}

// Acknowledge reads the real bound endpoint's durable receipt, then stores the NAS assertion.
func (p *Product) Acknowledge(ctx context.Context, actor Actor, id, revision string) error {
	if p == nil || actor.Owner != p.owner {
		return ErrUnauthorized
	}
	d, ok := p.devices[actor.Endpoint]
	if !ok {
		return ErrUnauthorized
	}
	snapshot, err := p.authority.Snapshot(ctx, actor)
	if err != nil {
		return err
	}
	if snapshot.Revision != revision {
		return ErrStale
	}
	decision, err := p.authority.Decision(ctx, actor, id)
	if err != nil {
		return err
	}
	if decision.TargetEndpoint != actor.Endpoint || decision.Revision != revision {
		return ErrUnauthorized
	}
	stored, err := d.Acknowledgment(ctx, id)
	if err != nil {
		return err
	}
	if stored != revision {
		return ErrInvalid
	}
	return p.authority.acknowledgeVerified(ctx, actor, id, revision)
}

// revisionAncestors reads immutable decision lineage; ambiguity fails closed.
func (a *Authority) revisionAncestors(ctx context.Context, actor Actor, revision, installed string) ([]string, error) {
	if _, err := a.Snapshot(ctx, actor); err != nil {
		return nil, err
	}
	if revision == "" {
		return nil, ErrInvalid
	}
	// With no installed basis, there is nothing to order; the SQLite transaction
	// still rejects a concurrently installed revision not in this empty proof.
	if installed == "" || installed == revision {
		return nil, nil
	}
	tx, err := a.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = ensureSchema(ctx, tx); err != nil {
		return nil, err
	}
	seen := map[string]bool{revision: true}
	var ancestors []string
	current := revision
	for {
		var n int
		var parent string
		if err = tx.QueryRowContext(ctx, `SELECT count(*),coalesce(min(basis_revision),'') FROM pol_authority_decisions WHERE revision=$1`, current).Scan(&n, &parent); err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, ErrStale
		}
		if n != 1 || parent == "" || seen[parent] {
			return nil, ErrInvalid
		}
		seen[parent] = true
		ancestors = append(ancestors, parent)
		if parent == installed {
			if err = tx.Commit(); err != nil {
				return nil, err
			}
			return ancestors, nil
		}
		current = parent
	}
}
