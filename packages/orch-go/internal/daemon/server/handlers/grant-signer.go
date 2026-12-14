package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// signingViewOf is the signing choice as a client sees it: orch's own grants, or a garm signer and its key's name.
func signingViewOf(signing types.GrantSigning) (orchd.SigningView, error) {
	var view orchd.SigningView
	if signing.Kind == "orch" {
		return orchd.NewSigningViewOrch(orchd.SigningViewOrch{Kind: "orch"})
	}
	err := view.FromSignerView(orchd.SignerView{KeyName: signing.KeyName, Kind: orchd.SignerKind(signing.Kind)})
	return view, err
}

// ReadSigner is how the human approves grants now.
func ReadSigner(ctx context.Context, state *server.DaemonState, settings types.GrantSettings) (wire.GrantSignerResult, error) {
	guard, err := server.GuardOf(ctx, state, settings)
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
	view, err := signingViewOf(*signing)
	if err != nil {
		return wire.GrantSignerResult{}, err
	}
	return wire.GrantSignerResult{Signing: &view}, nil
}

// SetSigner is one step of making `to` how grants are approved: the request a set signer must sign
// first, the key name a new signer enrolls under, or the choice made.
func SetSigner(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantSignerSetParams) (wire.GrantSignerSetResult, error) {
	if params.ActorIsOperator == nil || !*params.ActorIsOperator {
		return wire.GrantSignerSetResult{}, errors.New("only the human sets the signer: run orch settings in your own terminal, never from an agent.")
	}
	guard, err := server.GuardOf(ctx, state, settings)
	if err != nil {
		return wire.GrantSignerSetResult{}, err
	}
	step, err := guard.SetSigning(ctx, types.SigningChoice(params.To), params.Key)
	if err != nil {
		return wire.GrantSignerSetResult{}, err
	}
	if step.State == "set" && step.Signing != nil {
		view, err := signingViewOf(*step.Signing)
		if err != nil {
			return wire.GrantSignerSetResult{}, err
		}
		return signerSetResultOf(signerSetStep{State: "set", Signing: &view})
	}
	return signerSetResultOf(signerSetStep{State: step.State, RequestID: step.RequestID, KeyName: step.KeyName})
}

// signerSetStep is one step of setting the signer, as the protocol carries it: the request a set
// signer must sign, the key name a new signer enrolls under, or the choice made.
type signerSetStep struct {
	State     string             `json:"state"`
	RequestID string             `json:"requestId,omitempty"`
	KeyName   string             `json:"keyName,omitempty"`
	Signing   *orchd.SigningView `json:"signing,omitempty"`
}

// signerSetResultOf builds the protocol result for the signer's current state.
func signerSetResultOf(step signerSetStep) (wire.GrantSignerSetResult, error) {
	switch step.State {
	case "needs-approval":
		return orchd.NewGrantSignerSetResultNeedsApproval(orchd.GrantSignerSetResultNeedsApproval{
			RequestId: step.RequestID, State: orchd.GrantSignerSetResultNeedsApprovalState(step.State),
		})
	case "ready":
		return orchd.NewGrantSignerSetResultReady(orchd.GrantSignerSetResultReady{
			KeyName: step.KeyName, State: orchd.GrantSignerSetResultReadyState(step.State),
		})
	case "set":
		if step.Signing == nil {
			return wire.GrantSignerSetResult{}, errors.New("signer result is missing its signing view")
		}
		return orchd.NewGrantSignerSetResultSet(orchd.GrantSignerSetResultSet{
			Signing: *step.Signing, State: orchd.GrantSignerSetResultSetState(step.State),
		})
	default:
		return wire.GrantSignerSetResult{}, fmt.Errorf("unknown signer state %q", step.State)
	}
}

// signerTestOutcome is one step of testing the signer, as the protocol carries it.
type signerTestOutcome struct {
	State     string  `json:"state"`
	RequestID *string `json:"requestId,omitempty"`
	Test      *string `json:"test,omitempty"`
	Signer    *string `json:"signer,omitempty"`
	Accepted  *bool   `json:"accepted,omitempty"`
}

// signerTestResultOf builds the protocol result for the grant test's current state.
func signerTestResultOf(outcome signerTestOutcome) (wire.GrantTestResult, error) {
	switch outcome.State {
	case "asked":
		if outcome.RequestID == nil || outcome.Test == nil || outcome.Signer == nil {
			return wire.GrantTestResult{}, errors.New("asked signer test result is missing a required value")
		}
		return orchd.NewGrantTestResultAsked(orchd.GrantTestResultAsked{
			RequestId: *outcome.RequestID, Signer: orchd.SignerKind(*outcome.Signer),
			State: orchd.GrantTestResultAskedState(outcome.State), Test: *outcome.Test,
		})
	case "used":
		if outcome.Accepted == nil {
			return wire.GrantTestResult{}, errors.New("used signer test result is missing its acceptance")
		}
		return orchd.NewGrantTestResultUsed(orchd.GrantTestResultUsed{
			Accepted: *outcome.Accepted, State: orchd.GrantTestResultUsedState(outcome.State),
		})
	default:
		return wire.GrantTestResult{}, fmt.Errorf("unknown signer test state %q", outcome.State)
	}
}

// signerTestAction is the action `orch grant test` has the human sign: it approves nothing.
func signerTestAction(test string) types.GrantAction {
	return types.GrantAction{Kind: "signer.test", Params: map[string]string{"test": test}}
}

// TestSigner is `orch grant test`, in two steps around the human's signature. First, ask for an
// action that approves nothing, for the human to sign as `orch grant` signs a real one. Then use
// its approval once, as a real grant is used, and say whether it was accepted.
func TestSigner(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantTestParams) (wire.GrantTestResult, error) {
	if params.ActorIsOperator == nil || !*params.ActorIsOperator {
		return wire.GrantTestResult{}, errors.New("only the human tests the signer: run orch grant test in your own terminal.")
	}
	guard, err := server.GuardOf(ctx, state, settings)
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
		return signerTestResultOf(signerTestOutcome{State: "asked", RequestID: &request.Id, Test: &test, Signer: ptrOf(string(signing.Kind))})
	}
	accepted, err := guard.Spend(ctx, signerTestAction(*params.Test), nil)
	if err != nil {
		return wire.GrantTestResult{}, err
	}
	return signerTestResultOf(signerTestOutcome{State: "used", Accepted: &accepted})
}

func ptrOf[T any](value T) *T { return &value }
