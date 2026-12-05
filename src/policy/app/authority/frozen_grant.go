// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf
package authority

import (
	"context"
	"errors"
	"github.com/mikeyvk/mybrain/policy/go/preview"
)

type FrozenMember struct {
	ID    string
	Bytes int64
}
type FrozenOffering struct {
	Offering preview.Offering
	Members  []FrozenMember
}
type GrantRequest struct {
	Actor                    Actor
	ID, Root, Action, Target string
	Epoch                    int64
	MaxCount, MaxBytes       int64
	OwnerConfirmed           bool
}
type Grant struct {
	ID, Root, Action, Target, Status                string
	Epoch, MaxCount, MaxBytes, UsedCount, UsedBytes int64
}

var errGrantUnimplemented = errors.New("grant not implemented")

func FrozenSeal(FrozenOffering) (string, error) { return "constant", nil }
func (a *Authority) RegisterFrozen(context.Context, Actor, FrozenOffering) (string, error) {
	return "", errGrantUnimplemented
}
func (a *Authority) CreateGrant(context.Context, GrantRequest) (Grant, error) {
	return Grant{}, errGrantUnimplemented
}
func (a *Authority) SetGrantStatus(context.Context, Actor, string, string, int64) error {
	return errGrantUnimplemented
}
func (a *Authority) UseGrant(context.Context, Actor, string, string, string) (Grant, error) {
	return Grant{}, errGrantUnimplemented
}
