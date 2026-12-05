// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package endpoint

import (
	"context"
	"database/sql"
	"errors"
	contracts "github.com/mikeyvk/mybrain/contracts/go"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

var (
	ErrNotImplemented  = errors.New("endpoint not implemented")
	ErrInvalid         = errors.New("invalid endpoint record")
	ErrPrivate         = errors.New("private record cannot be shared")
	ErrOperationReused = errors.New("operation identifier reused")
)

type Entry struct {
	OperationID, OriginDevice, Disclosure, Reach, Root, BaseRevision, RoundChoice, Kind string
	BaseEpoch                                                                           int64
	FrozenMembers                                                                       []string
	Rule                                                                                preview.Rule
}
type Driver struct{ db *sql.DB }

func Open(ctx context.Context, db *sql.DB, device string, bootstrap []byte) (*Driver, error) {
	return nil, ErrNotImplemented
}
func (d *Driver) Bootstrap() contracts.AgentBoot             { return contracts.AgentBoot{} }
func (d *Driver) Put(ctx context.Context, value Entry) error { return ErrNotImplemented }
func (d *Driver) Get(ctx context.Context, id string) (Entry, error) {
	return Entry{}, ErrNotImplemented
}
func (d *Driver) Outbox(ctx context.Context) ([]Entry, error)         { return nil, ErrNotImplemented }
func (d *Driver) AcceptShared(ctx context.Context, value Entry) error { return ErrNotImplemented }
func Applies(value Entry, device string) bool                         { return false }
func Reconcile(local, remote Entry) string                            { return "hold" }
