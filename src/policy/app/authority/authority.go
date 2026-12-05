// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority

import (
	"context"
	"database/sql"
	"errors"
)

var (
	ErrNotImplemented  = errors.New("authority not implemented")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrStale           = errors.New("stale basis or epoch")
	ErrOperationReused = errors.New("operation identifier reused")
)

// Actor carries identity authenticated by the application boundary.
type Actor struct{ Owner, Endpoint string }
type ConfirmRequest struct {
	Actor                                                                                 Actor
	OperationID, ExpectedRevision, NewRevision, OfferingSeal, PreviewFingerprint, Effects string
	ExpectedEpoch                                                                         int64
	OwnerConfirmed                                                                        bool
}
type TakeoverRequest struct {
	Actor                       Actor
	OperationID, TargetEndpoint string
	ExpectedEpoch               int64
	OwnerConfirmed              bool
}
type Decision struct{ OperationID, BasisRevision, Revision, OfferingSeal, PreviewFingerprint, Effects, Status string }
type Snapshot struct {
	Owner, ActiveEndpoint, Revision string
	Epoch                           int64
}
type Authority struct{ db *sql.DB }

func Open(ctx context.Context, db *sql.DB, owner, endpoint, revision string) (*Authority, error) {
	return nil, ErrNotImplemented
}
func (a *Authority) Snapshot(ctx context.Context, actor Actor) (Snapshot, error) {
	return Snapshot{}, ErrNotImplemented
}
func (a *Authority) Confirm(ctx context.Context, req ConfirmRequest) (Decision, error) {
	return Decision{}, ErrNotImplemented
}
func (a *Authority) Takeover(ctx context.Context, req TakeoverRequest) (Snapshot, error) {
	return Snapshot{}, ErrNotImplemented
}
func (a *Authority) Decision(ctx context.Context, actor Actor, id string) (Decision, error) {
	return Decision{}, ErrNotImplemented
}
