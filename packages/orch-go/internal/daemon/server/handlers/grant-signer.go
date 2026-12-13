package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// signingViewOf is the signing choice as a client sees it.
func signingViewOf(signing types.GrantSigning) orchd.SigningView {
	if signing.Kind == "orch" {
		return orchd.SigningView{Kind: "orch"}
	}
	return orchd.SigningView{Kind: string(signing.Kind), KeyName: &signing.KeyName}
}

// ReadSigner is how the human approves grants now.
func ReadSigner(ctx context.Context, directory types.OrchDir, settings types.GrantSettings) (wire.GrantSignerResult, error) {
	guard, err := registry.GuardOf(ctx, directory, settings)
	if err != nil {
		return wire.GrantSignerResult{}, err
	}
	signing, err := guard.Signing(ctx)
	if err != nil {
		return wire.GrantSignerResult{}, err
	}
	if signing == nil {
		return wire.GrantSignerResult{Signing: nil}, nil
	}
	view := signingViewOf(*signing)
	return wire.GrantSignerResult{Signing: &view}, nil
}

// SetSigner is one step of making `to` how grants are approved: the request a set signer must sign
// first, the key name a new signer enrolls under, or the choice made.
func SetSigner(ctx context.Context, directory types.OrchDir, settings types.GrantSettings, params wire.GrantSignerSetParams) (wire.GrantSignerSetResult, error) {
	if params.ActorIsOperator == nil || !*params.ActorIsOperator {
		return wire.GrantSignerSetResult{}, errors.New("only the human sets the signer: run orch settings in your own terminal, never from an agent.")
	}
	guard, err := registry.GuardOf(ctx, directory, settings)
	if err != nil {
		return wire.GrantSignerSetResult{}, err
	}
	step, err := guard.SetSigning(ctx, params.To, params.Key)
	if err != nil {
		return wire.GrantSignerSetResult{}, err
	}
	if step.State == "set" && step.Signing != nil {
		view := signingViewOf(*step.Signing)
		return wire.GrantSignerSetResult{State: "set", Signing: &view}, nil
	}
	return wire.GrantSignerSetResult{State: step.State, RequestID: step.RequestID, KeyName: step.KeyName}, nil
}

// signerTestAction is the action `orch grant test` has the human sign: it approves nothing.
func signerTestAction(test string) types.GrantAction {
	return types.GrantAction{Kind: "signer.test", Params: map[string]string{"test": test}}
}

// TestSigner is `orch grant test`, in two steps around the human's signature. First, ask for an
// action that approves nothing, for the human to sign as `orch grant` signs a real one. Then use
// its approval once, as a real grant is used, and say whether it was accepted.
func TestSigner(ctx context.Context, directory types.OrchDir, settings types.GrantSettings, params wire.GrantTestParams) (wire.GrantTestResult, error) {
	if params.ActorIsOperator == nil || !*params.ActorIsOperator {
		return wire.GrantTestResult{}, errors.New("only the human tests the signer: run orch grant test in your own terminal.")
	}
	guard, err := registry.GuardOf(ctx, directory, settings)
	if err != nil {
		return wire.GrantTestResult{}, err
	}
	signing, err := guard.Signing(ctx)
	if err != nil {
		return wire.GrantTestResult{}, err
	}
	if signing == nil {
		return wire.GrantTestResult{}, errors.New("no signer is chosen, so there is nothing to test: choose one in orch settings, on the grants.signer row.")
	}
	if signing.Kind == "orch" {
		return wire.GrantTestResult{}, errors.New("orch's own grants take no signature, so there is nothing to test: set a garm signer in orch settings, on the grants.signer row.")
	}
	if params.Test == nil {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return wire.GrantTestResult{}, err
		}
		test := hex.EncodeToString(raw[:])
		request, err := guard.Request(ctx, signerTestAction(test), nil, false)
		if err != nil {
			return wire.GrantTestResult{}, err
		}
		return wire.GrantTestResult{State: "asked", RequestID: &request.ID, Test: &test, Signer: ptrOf(string(signing.Kind))}, nil
	}
	accepted, err := guard.Spend(ctx, signerTestAction(*params.Test), nil)
	if err != nil {
		return wire.GrantTestResult{}, err
	}
	return wire.GrantTestResult{State: "used", Accepted: &accepted}, nil
}

func ptrOf[T any](value T) *T { return &value }
