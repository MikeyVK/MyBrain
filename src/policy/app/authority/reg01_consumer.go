// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority

import contracts "github.com/mikeyvk/mybrain/contracts/go"

// REG01Consumer keeps the decoded bootstrap and exposes only the public REG-01 read seams.
type REG01Consumer struct{ bootstrap contracts.AgentBoot }

func OpenREG01(raw []byte) (REG01Consumer, *contracts.Failure) {
	return REG01Consumer{}, &contracts.Failure{Code: "INTERNAL_ERROR"}
}
func (c REG01Consumer) Bootstrap() contracts.AgentBoot { return c.bootstrap }
func (c REG01Consumer) ReadNeutral(raw []byte, ref contracts.ExactRef, source contracts.NeutralDefinitionReader) (contracts.NeutralOutcome, *contracts.Failure) {
	return contracts.NeutralOutcome{}, &contracts.Failure{Code: "INTERNAL_ERROR"}
}
func (c REG01Consumer) ReadPrevious(ref contracts.ExactRef, source contracts.NeutralOutcomeReader) (contracts.NeutralOutcome, *contracts.Failure) {
	return contracts.NeutralOutcome{}, &contracts.Failure{Code: "INTERNAL_ERROR"}
}
