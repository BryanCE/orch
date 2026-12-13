package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

type GuardChallenge struct {
	Nonce     string      `json:"nonce"`
	Action    GuardAction `json:"action"`
	ExpiresAt float64     `json:"expiresAt"`
	Signer    GuardSigner `json:"signer"`
}
type GuardAction struct {
	Kind   string            `json:"kind"`
	Params map[string]string `json:"params"`
}
type GuardSigner struct {
	Kind    SignerKind `json:"kind"`
	KeyName string     `json:"keyName"`
}
type SigningStep struct {
	State     string        `json:"state"`
	RequestID string        `json:"requestId,omitempty"`
	KeyName   string        `json:"keyName,omitempty"`
	Signing   *GrantSigning `json:"signing,omitempty"`
}
type GateVerdict struct {
	Granted   bool   `json:"granted"`
	RequestID string `json:"requestId,omitempty"`
}
type GrantLayerGuard interface {
	Signing() *GrantSigning
	Signer() *GrantSigner
	Pending() []orchd.GrantRequest
	Request(action GrantAction, by *string, reuse bool) (orchd.GrantRequest, error)
	Gate(action GrantAction, by *string) (GateVerdict, error)
	Spend(action GrantAction, by *string) (bool, error)
	Approve(id string) (float64, error)
	Deny(id string) error
	Challenge(id string) (GuardChallenge, error)
	ApproveSigned(id, nonce, signature string) (float64, error)
}
type Guard interface {
	GrantLayerGuard
	SetSigning(to SigningChoice, key *orchd.EnrolledKey) (SigningStep, error)
}
