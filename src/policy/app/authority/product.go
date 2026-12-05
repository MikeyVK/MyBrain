// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"database/sql"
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
		verify := func(ctx context.Context, device, id, revision string, rule preview.Rule) error {
			actor := Actor{Owner: p.owner, Endpoint: device}
			snapshot, err := a.Snapshot(ctx, actor)
			if err != nil {
				return err
			}
			if snapshot.Revision != revision {
				return ErrStale
			}
			d, err := a.Decision(ctx, actor, id)
			if err != nil {
				return err
			}
			if d.TargetEndpoint != device || d.Revision != revision || d.Status != "confirmed-pending" {
				return ErrUnauthorized
			}
			expected, err := a.Rule(ctx, actor, revision)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(expected, rule) {
				return ErrInvalid
			}
			return nil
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
