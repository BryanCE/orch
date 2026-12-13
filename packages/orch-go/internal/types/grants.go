package types

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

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

// GrantLayerGuard is the grants one layer holds: every method takes ctx and returns an error,
// because a layer that asks garm runs a process to answer each one.
type GrantLayerGuard interface {
	Signing(ctx context.Context) (*GrantSigning, error)
	Signer(ctx context.Context) (*GrantSigner, error)
	Pending(ctx context.Context) ([]orchd.GrantRequest, error)
	Request(ctx context.Context, action GrantAction, by *string, reuse bool) (orchd.GrantRequest, error)
	Gate(ctx context.Context, action GrantAction, by *string) (GateVerdict, error)
	Spend(ctx context.Context, action GrantAction, by *string) (bool, error)
	Approve(ctx context.Context, id string) (float64, error)
	Deny(ctx context.Context, id string) error
	Challenge(ctx context.Context, id string) (GuardChallenge, error)
	ApproveSigned(ctx context.Context, id, nonce, signature string) (float64, error)
}
type Guard interface {
	GrantLayerGuard
	SetSigning(ctx context.Context, to SigningChoice, key *orchd.EnrolledKey) (SigningStep, error)
}
