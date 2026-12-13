package handlers

import (
	"context"
	"errors"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	grantrefusal "github.com/BryanCE/orch/packages/orch-go/internal/grants/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ListGrants is every request the human has yet to decide.
func ListGrants(ctx context.Context, state *server.DaemonState, settings types.GrantSettings) ([]orchd.GrantRequest, error) {
	guard, err := server.GuardOf(ctx, state, settings)
	if err != nil {
		return nil, err
	}
	return guard.Pending(ctx)
}

func pendingRequest(ctx context.Context, guard types.Guard, target string) (orchd.GrantRequest, error) {
	waiting, err := guard.Pending(ctx)
	if err != nil {
		return orchd.GrantRequest{}, err
	}
	for _, request := range waiting {
		if request.Id == target {
			return request, nil
		}
	}
	return orchd.GrantRequest{}, fmt.Errorf("no pending request %s; 'orch grant list' shows what is waiting.", target)
}

// NotTheHuman is the refusal of a decision an agent made.
func NotTheHuman(id string) error {
	return fmt.Errorf("only the human decides grant %s: run it in your own terminal, never from an agent.", id)
}

// notChosen is the refusal while no choice of how grants are approved is made: none is, until the
// human makes one.
func notChosen(id string) error {
	return fmt.Errorf("grant %s cannot be approved: choose how grants are approved first, in orch settings on the grants.signer row.", id)
}

// operatorsRequest is the pending request `target`, when the caller is the operator.
func operatorsRequest(ctx context.Context, guard types.Guard, target string, actorIsOperator *bool) (orchd.GrantRequest, error) {
	request, err := pendingRequest(ctx, guard, target)
	if err != nil {
		return orchd.GrantRequest{}, err
	}
	if actorIsOperator == nil || !*actorIsOperator {
		return orchd.GrantRequest{}, NotTheHuman(request.Id)
	}
	return request, nil
}

// DecideGrant is the human's decision on one pending request.
func DecideGrant(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantParams) (wire.GrantResult, error) {
	guard, err := server.GuardOf(ctx, state, settings)
	if err != nil {
		return wire.GrantResult{}, err
	}
	request, err := pendingRequest(ctx, guard, params.Target)
	if err != nil {
		return wire.GrantResult{}, err
	}
	operator := params.ActorIsOperator != nil && *params.ActorIsOperator
	if string(params.Decision) == "deny" {
		if !operator {
			return wire.GrantResult{}, NotTheHuman(request.Id)
		}
		if err := guard.Deny(ctx, request.Id); err != nil {
			return wire.GrantResult{}, err
		}
		return wire.GrantResult{Id: request.Id, Decision: params.Decision, ExpiresAt: nil}, nil
	}
	if !operator {
		return wire.GrantResult{}, NotTheHuman(request.Id)
	}
	expiresAt, err := ApproveFor(ctx, guard, request.Id, request.Id)
	if err != nil {
		return wire.GrantResult{}, err
	}
	return wire.GrantResult{Id: request.Id, Decision: params.Decision, ExpiresAt: &expiresAt}, nil
}

// signingRefused is what a challenge or signed approval refused by garm means for grant `id`.
func signingRefused(err error, id string) error {
	var refused grantrefusal.GuardRefusal
	if !errors.As(err, &refused) {
		return err
	}
	if refused.Code == "not-chosen" {
		return notChosen(id)
	}
	if refused.Code == "signing-off" {
		return fmt.Errorf("grant %s takes no signature under orch's own grants. Approve it with orch grant %s.", id, id)
	}
	return fmt.Errorf("grant %s is not approved: %s.", id, refused.Message)
}

// ApproveFor approves request `id` with the human's answer; a refusal names `shown`, the id the
// human typed.
func ApproveFor(ctx context.Context, guard types.Guard, id string, shown string) (float64, error) {
	expiresAt, err := guard.Approve(ctx, id)
	if err != nil {
		var refused grantrefusal.GuardRefusal
		if errors.As(err, &refused) && refused.Code == "signature-required" {
			return 0, fmt.Errorf("approving grant %s takes your signature: run 'orch grant %s' in your own terminal.", shown, shown)
		}
		return 0, signingRefused(err, shown)
	}
	return expiresAt, nil
}

// signerViewOf is the signer that signs a challenge, as a client sees it.
func signerViewOf(signer types.GuardSigner) orchd.SignerView {
	return orchd.SignerView{KeyName: signer.KeyName, Kind: orchd.SignerKind(signer.Kind)}
}

// ChallengeFor is the challenge for request `id`, answered as `shown`, the id the human typed.
func ChallengeFor(ctx context.Context, guard types.Guard, id string, shown string) (wire.GrantChallengeResult, error) {
	challenge, err := guard.Challenge(ctx, id)
	if err != nil {
		return wire.GrantChallengeResult{}, signingRefused(err, shown)
	}
	return wire.GrantChallengeResult{Id: shown, Nonce: challenge.Nonce, Action: challenge.Action, ExpiresAt: challenge.ExpiresAt, Signer: signerViewOf(challenge.Signer)}, nil
}

// ApproveSignedFor approves request `id` with the signer's signature; a refusal names `shown`.
func ApproveSignedFor(ctx context.Context, guard types.Guard, id string, shown string, nonce string, signature string) (float64, error) {
	expiresAt, err := guard.ApproveSigned(ctx, id, nonce, signature)
	if err != nil {
		return 0, signingRefused(err, shown)
	}
	return expiresAt, nil
}

// ChallengeGrant issues the challenge the human signs with garm to approve one pending request,
// and names the signer that signs it.
func ChallengeGrant(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantChallengeParams) (wire.GrantChallengeResult, error) {
	guard, err := server.GuardOf(ctx, state, settings)
	if err != nil {
		return wire.GrantChallengeResult{}, err
	}
	request, err := operatorsRequest(ctx, guard, params.Target, params.ActorIsOperator)
	if err != nil {
		return wire.GrantChallengeResult{}, err
	}
	return ChallengeFor(ctx, guard, request.Id, request.Id)
}

// ApproveSignedGrantRpc approves a request with the human's signature over its challenge; garm
// records it only when the signer's key consented to exactly this action, unanswered and in time.
func ApproveSignedGrantRpc(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantSignedParams) (wire.GrantSignedResult, error) {
	guard, err := server.GuardOf(ctx, state, settings)
	if err != nil {
		return wire.GrantSignedResult{}, err
	}
	request, err := operatorsRequest(ctx, guard, params.Target, params.ActorIsOperator)
	if err != nil {
		return wire.GrantSignedResult{}, err
	}
	expiresAt, err := ApproveSignedFor(ctx, guard, request.Id, request.Id, params.Nonce, params.Signature)
	if err != nil {
		return wire.GrantSignedResult{}, err
	}
	return wire.GrantSignedResult{Id: request.Id, ExpiresAt: expiresAt}, nil
}
