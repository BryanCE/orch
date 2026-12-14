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
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"
	"runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm/terminal"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CurrentSigning is how this machine's orchd approves grants, or nil when the human has not chosen.
func CurrentSigning(ctx context.Context, services types.DaemonClient) (*orchd.SigningView, error) {
	answer, err := AskDaemon[wire.GrantSignerResult](ctx, services, "grant-signer", nil, nil)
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

// guardSignerOf reads the signer a value names, as its JSON spells it.
func guardSignerOf(value any) (types.GuardSigner, error) {
	signer, err := orchjson.Reshape[types.GuardSigner](value)
	if err != nil {
		return types.GuardSigner{}, err
	}
	return signer, nil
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
func garmBinaryPath() string {
	executable, err := os.Executable()
	if err != nil {
		executable = ""
	}
	return terminal.GarmBinary(os.Getenv, util.OrchRootAbove(executable), runtime.GOOS, runtime.GOARCH)
}

// runGuardHere runs garm's verb as signer on this terminal.
func runGuardHere(ctx context.Context, services types.DaemonClient, verb string, signer types.GuardSigner, input string, runner run.Runner) (string, error) {
	return terminal.RunGuard(ctx, services.OrchDir, verb, signer, input, garmBinaryPath(), os.Environ(), os.Stderr, runner)
}

func forgetReplaced(ctx context.Context, services types.DaemonClient, before, after *types.GuardSigner, runner run.Runner) {
	if before == nil {
		return
	}
	if after != nil && after.Kind == before.Kind && after.KeyName == before.KeyName {
		return
	}
	if _, err := runGuardHere(ctx, services, "forget", *before, "", runner); err != nil {
		services.Logger.Warn("signer.old-key-retained", orchlog.Fields(map[string]any{"kind": before.Kind, "keyName": before.KeyName, "error": util.ErrorMessage(err)}), nil)
	}
}

// SignGrant approves grant id with the signer's signature over orchd's challenge. Returns when it expires.
func SignGrant(ctx context.Context, services types.DaemonClient, id string, runner run.Runner) (int64, error) {
	challenge, err := CallDaemon[wire.GrantChallengeResult](ctx, services, "grant-challenge", map[string]any{"target": id}, types.WriteGovernance{}, nil)
	if err != nil {
		return 0, err
	}
	signer, err := guardSignerOf(challenge.Signer)
	if err != nil {
		return 0, err
	}
	input, err := json.Marshal(struct {
		Nonce  any `json:"nonce"`
		Action any `json:"action"`
	}{challenge.Nonce, challenge.Action})
	if err != nil {
		return 0, err
	}
	signature, err := runGuardHere(ctx, services, "sign", signer, string(input), runner)
	if err != nil {
		return 0, err
	}
	signed, err := CallDaemon[wire.GrantSignedResult](ctx, services, "grant-signed", map[string]any{"target": id, "nonce": challenge.Nonce, "signature": signature}, types.WriteGovernance{}, nil)
	if err != nil {
		return 0, err
	}
	return int64(signed.ExpiresAt), nil
}

func textOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// SetSigner makes `to` how grants are approved. A signer already set signs the change first; a new one
// enrolls its key on this terminal. The old key is deleted once orchd holds the new choice. Returns what
// changed.
func SetSigner(ctx context.Context, services types.DaemonClient, to types.SigningChoice, runner run.Runner) (string, error) {
	// orch settings skips registration, and orchd knows the human's terminal as the operator only
	// once it has a row.
	if err := RegisterCaller(ctx, services); err != nil {
		return "", err
	}
	current, err := CurrentSigning(ctx, services)
	if err != nil {
		return "", err
	}
	before := keyed(current)
	step, err := CallDaemon[wire.GrantSignerSetResult](ctx, services, "grant-signer-set", map[string]any{"to": to, "key": nil}, types.WriteGovernance{}, nil)
	if err != nil {
		return "", err
	}
	state, err := step.Kind()
	if err != nil {
		return "", err
	}
	if state == orchd.GrantSignerSetResultKindNeedsApproval {
		pending, err := step.AsNeedsApproval()
		if err != nil {
			return "", err
		}
		kind := "signer"
		if before != nil {
			kind = string(before.Kind)
		}
		fmt.Fprintf(os.Stdout, "\nChanging the signer takes your current %s's signature.\n", kind)
		if _, err := SignGrant(ctx, services, pending.RequestId, runner); err != nil {
			return "", err
		}
		step, err = CallDaemon[wire.GrantSignerSetResult](ctx, services, "grant-signer-set", map[string]any{"to": to, "key": nil}, types.WriteGovernance{}, nil)
		if err != nil {
			return "", err
		}
		state, err = step.Kind()
		if err != nil {
			return "", err
		}
	}
	if state == orchd.GrantSignerSetResultKindReady && to != "orch" {
		ready, err := step.AsReady()
		if err != nil {
			return "", err
		}
		fmt.Fprintf(os.Stdout, "\nSetting up the %s signer.\n", to)
		enrolled, err := runGuardHere(ctx, services, "enroll", types.GuardSigner{Kind: types.SignerKind(to), KeyName: ready.KeyName}, "", runner)
		if err != nil {
			return "", err
		}
		var key orchd.EnrolledKey
		if err := json.Unmarshal([]byte(enrolled), &key); err != nil {
			return "", err
		}
		step, err = CallDaemon[wire.GrantSignerSetResult](ctx, services, "grant-signer-set", map[string]any{"to": to, "key": key}, types.WriteGovernance{}, nil)
		if err != nil {
			return "", err
		}
		state, err = step.Kind()
		if err != nil {
			return "", err
		}
	}
	if state != orchd.GrantSignerSetResultKindSet {
		return "", errors.New("orchd did not set the signer: run it again.")
	}
	set, err := step.AsSet()
	if err != nil {
		return "", err
	}
	after := keyed(&set.Signing)
	forgetReplaced(ctx, services, before, after, runner)
	if after == nil {
		return "orch's own grants: approving a grant is answering orch grant in your own terminal", nil
	}
	return fmt.Sprintf("garm signer %s: approving a grant takes your PIN", after.Kind), nil
}
