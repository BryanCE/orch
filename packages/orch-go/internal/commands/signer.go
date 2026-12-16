package commands

// The human's side of signing: approving a grant with a signature, and choosing how grants are
// approved: orch's own grants, or a garm signer. orchd decides and records; garm, on this
// terminal, holds the key.
// Each step returns its refusal, so the settings editor can show it and stay open.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm/terminal"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CurrentSigning is how this machine's orchd approves grants, or nil when the human has not chosen.
func CurrentSigning(ctx context.Context, out *output.Output, services types.DaemonClient) (*orchd.SigningView, error) {
	answer, err := AskDaemon(ctx, out, services, wire.GrantSignerCall(), nil)
	if err != nil {
		return nil, err
	}
	return answer.Signing, nil
}

// signingKeyed is the kind and key name a signing view carries.
func signingKeyed(signing *orchd.SigningView) (kind, keyName string) {
	encoded, err := json.Marshal(signing)
	if err != nil {
		return "", ""
	}
	var view struct {
		Kind    string `json:"kind"`
		KeyName string `json:"keyName"`
	}
	if json.Unmarshal(encoded, &view) != nil {
		return "", ""
	}
	return view.Kind, view.KeyName
}

// SigningKind is the kind of signer a signing view names: orch, or the garm signer's kind.
func SigningKind(signing *orchd.SigningView) string {
	kind, _ := signingKeyed(signing)
	return kind
}

func keyed(signing *orchd.SigningView) *types.GuardSigner {
	if signing == nil {
		return nil
	}
	kind, keyName := signingKeyed(signing)
	if kind == "orch" {
		return nil
	}
	return &types.GuardSigner{Kind: types.SignerKind(kind), KeyName: keyName}
}

// garmBinaryPath is the garm orch runs: ORCH_GARM_BINARY, else the one shipped beside this executable.
func garmBinaryPath(getenv func(string) string) string {
	executable, err := util.Executable()
	if err != nil {
		executable = ""
	}
	return terminal.GarmBinary(getenv, util.OrchRootAbove(executable), runtime.GOOS, runtime.GOARCH)
}

// runGuardHere runs garm's verb as signer on this terminal.
func runGuardHere(ctx context.Context, services types.DaemonClient, verb string, signer types.GuardSigner, input string, runner run.Runner) (string, error) {
	return terminal.RunGuard(ctx, services.OrchDir, verb, signer, input, garmBinaryPath(services.Getenv), services.Environ(), os.Stderr, runner)
}

func forgetReplaced(ctx context.Context, services types.DaemonClient, before, after *types.GuardSigner, runner run.Runner) {
	if before == nil {
		return
	}
	if after != nil && after.Kind == before.Kind && after.KeyName == before.KeyName {
		return
	}
	if _, err := runGuardHere(ctx, services, "forget", *before, "", runner); err != nil {
		services.Logger.Warn("signer.old-key-retained", orchlog.Text("kind", string(before.Kind)), orchlog.Text("keyName", before.KeyName), orchlog.Text("error", err.Error()))
	}
}

// signGrant approves grant id with the signer's signature over orchd's challenge. Returns when it expires.
func signGrant(ctx context.Context, out *output.Output, services types.DaemonClient, id string, runner run.Runner) (int64, error) {
	challenge, err := CallDaemon(ctx, out, services, wire.GrantChallengeCall(wire.GrantChallengeParams{Target: id}), types.WriteGovernance{}, nil)
	if err != nil {
		return 0, err
	}
	signer := types.GuardSigner{Kind: challenge.Signer.Kind, KeyName: challenge.Signer.KeyName}
	input, err := json.Marshal(struct {
		Nonce  string `json:"nonce"`
		Action struct {
			Kind   string            `json:"kind"`
			Params map[string]string `json:"params"`
		} `json:"action"`
	}{challenge.Nonce, challenge.Action})
	if err != nil {
		return 0, err
	}
	signature, err := runGuardHere(ctx, services, "sign", signer, string(input), runner)
	if err != nil {
		return 0, err
	}
	signed, err := CallDaemon(ctx, out, services, wire.GrantSignedCall(wire.GrantSignedParams{Target: id, Nonce: challenge.Nonce, Signature: signature}), types.WriteGovernance{}, nil)
	if err != nil {
		return 0, err
	}
	return int64(signed.ExpiresAt), nil
}

// SetSigner makes `to` how grants are approved. A signer already set signs the change first; a new one
// enrolls its key on this terminal. The old key is deleted once orchd holds the new choice. Returns what
// changed.
func SetSigner(ctx context.Context, out *output.Output, services types.DaemonClient, to types.SigningChoice, runner run.Runner) (string, error) {
	// orch settings skips registration, and orchd knows the human's terminal as the operator only
	// once it has a row.
	if err := RegisterCaller(ctx, out, services); err != nil {
		return "", err
	}
	current, err := CurrentSigning(ctx, out, services)
	if err != nil {
		return "", err
	}
	before := keyed(current)
	signing, err := settleSignerSet(ctx, out, services, to, before, runner)
	if err != nil {
		return "", err
	}
	after := keyed(&signing)
	forgetReplaced(ctx, services, before, after, runner)
	if after == nil {
		return "orch's own grants: approving a grant is answering orch grant in your own terminal", nil
	}
	return fmt.Sprintf("garm signer %s: approving a grant takes your PIN", after.Kind), nil
}

// settleSignerSet drives grant-signer-set until orchd reports the signer as set, taking the current signer's approval and enrolling a new key on the way.
func settleSignerSet(ctx context.Context, out *output.Output, services types.DaemonClient, to types.SigningChoice, before *types.GuardSigner, runner run.Runner) (orchd.SigningView, error) {
	step, state, err := requestSignerSet(ctx, out, services, to, nil)
	if err != nil {
		return orchd.SigningView{}, err
	}
	if state == orchd.GrantSignerSetResultKindNeedsApproval {
		if err := approveSignerChange(ctx, out, services, step, before, runner); err != nil {
			return orchd.SigningView{}, err
		}
		step, state, err = requestSignerSet(ctx, out, services, to, nil)
		if err != nil {
			return orchd.SigningView{}, err
		}
	}
	if state == orchd.GrantSignerSetResultKindReady && to != "orch" {
		step, state, err = enrollSignerKey(ctx, out, services, to, step, runner)
		if err != nil {
			return orchd.SigningView{}, err
		}
	}
	variant, err := step.Variant()
	if err != nil {
		return orchd.SigningView{}, err
	}
	switch set := variant.(type) {
	case orchd.GrantSignerSetResultSet:
		return set.Signing, nil
	case orchd.GrantSignerSetResultNeedsApproval, orchd.GrantSignerSetResultReady:
	}
	return orchd.SigningView{}, errors.New("orchd did not set the signer: run it again.")
}

// requestSignerSet sends grant-signer-set for `to`, with the enrolled key when there is one, and returns orchd's answer and its kind.
func requestSignerSet(ctx context.Context, out *output.Output, services types.DaemonClient, to types.SigningChoice, key *orchd.EnrolledKey) (orchd.GrantSignerSetResult, orchd.GrantSignerSetResultKind, error) {
	step, err := CallDaemon(ctx, out, services, wire.GrantSignerSetCall(wire.GrantSignerSetParams{To: orchd.GrantSignerSetRequestTo(to), Key: key}), types.WriteGovernance{}, nil)
	if err != nil {
		return step, "", err
	}
	state, err := step.Kind()
	return step, state, err
}

// approveSignerChange prints that the current signer must sign the change, then signs the pending grant request.
func approveSignerChange(ctx context.Context, out *output.Output, services types.DaemonClient, step orchd.GrantSignerSetResult, before *types.GuardSigner, runner run.Runner) error {
	variant, err := step.Variant()
	if err != nil {
		return err
	}
	switch pending := variant.(type) {
	case orchd.GrantSignerSetResultNeedsApproval:
		kind := "signer"
		if before != nil {
			kind = string(before.Kind)
		}
		out.Print(fmt.Sprintf("\nChanging the signer takes your current %s's signature.\n", kind))
		_, err = signGrant(ctx, out, services, pending.RequestId, runner)
		return err
	case orchd.GrantSignerSetResultReady, orchd.GrantSignerSetResultSet:
	}
	return errors.New("orchd did not ask for the signer's approval: run it again.")
}

// enrollSignerKey enrolls a new key for `to` on this terminal, then sends it to orchd and returns orchd's next answer and its kind.
func enrollSignerKey(ctx context.Context, out *output.Output, services types.DaemonClient, to types.SigningChoice, step orchd.GrantSignerSetResult, runner run.Runner) (orchd.GrantSignerSetResult, orchd.GrantSignerSetResultKind, error) {
	variant, err := step.Variant()
	if err != nil {
		return step, "", err
	}
	switch ready := variant.(type) {
	case orchd.GrantSignerSetResultReady:
		out.Print(fmt.Sprintf("\nSetting up the %s signer.\n", to))
		enrolled, err := runGuardHere(ctx, services, "enroll", types.GuardSigner{Kind: types.SignerKind(to), KeyName: ready.KeyName}, "", runner)
		if err != nil {
			return step, "", err
		}
		var key orchd.EnrolledKey
		if err := json.Unmarshal([]byte(enrolled), &key); err != nil {
			return step, "", err
		}
		return requestSignerSet(ctx, out, services, to, &key)
	case orchd.GrantSignerSetResultNeedsApproval, orchd.GrantSignerSetResultSet:
	}
	return step, "", errors.New("orchd did not ask for a signer key: run it again.")
}
