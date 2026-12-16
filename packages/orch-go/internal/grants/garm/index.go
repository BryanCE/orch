// garm, level 2: a separate program that holds the signer and every grant. orch reaches it only
// through its JSON protocol (`garm call`), parsed here, once, into orch's own types; nothing past
// this file sees garm's wire shape.

package garm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm/terminal"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// requestID is the id garm gives a grant request.
type requestID string

// garmOff is garm's state with no signer. TypeScript's GarmSigning names it kind "off".
const garmOff types.SignerKind = "off"

// Garm is garm as orch reaches it: its calls, and garm's own off-or-signer state. It is every grant
// layer method but Signer, which layer adds once the held signer is known.
type Garm interface {
	Signing(ctx context.Context) (*types.GrantSigning, error)
	Pending(ctx context.Context) ([]orchd.GrantRequest, error)
	Request(ctx context.Context, action types.GrantAction, by orchd.Optional[string], reuse bool) (orchd.GrantRequest, error)
	Gate(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (types.GateVerdict, error)
	Spend(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (bool, error)
	Approve(ctx context.Context, id string) (float64, error)
	Deny(ctx context.Context, id string) error
	Challenge(ctx context.Context, id string) (types.GuardChallenge, error)
	ApproveSigned(ctx context.Context, id, nonce, signature string) (float64, error)
	SetSigning(ctx context.Context, to types.SigningChoice, key *orchd.EnrolledKey) (types.SigningStep, error)
}

// client makes garm's calls. Each call runs `binary call` with the request as its standard
// input, in environment with garm's folder set to orchDir's, and waits no longer than the call timeout.
type client struct {
	orchDir     types.OrchDir
	settings    types.GrantSettings
	binary      string
	environment []string
	runner      run.Runner
}

var _ Garm = client{}

// GarmOf returns garm as orch reaches it for orchDir. binary is the garm orch runs, and environment
// is the environment it runs in.
func GarmOf(orchDir types.OrchDir, settings types.GrantSettings, binary string, environment []string, runner run.Runner) client {
	return client{orchDir: orchDir, settings: settings, binary: binary, environment: environment, runner: runner}
}

// wireAction is an action as garm sends it.
type wireAction struct {
	Kind   string            `json:"kind"`
	Params map[string]string `json:"params"`
}

// wireRequest is a request as garm holds it.
type wireRequest struct {
	ID     requestID          `json:"id"`
	Action wireAction         `json:"action"`
	By     types.Null[string] `json:"by"`
	At     float64            `json:"at"`
}

// wireSigning is garm's signing state: state "off", or state "signer" with the signer's kind, the
// name of its key and the key. Only a "signer" state carries a key.
type wireSigning struct {
	State   string             `json:"state"`
	Signer  types.SignerKind   `json:"signer"`
	KeyName string             `json:"key_name"`
	Key     *orchd.EnrolledKey `json:"key"`
}

// wireSignerRef names the signer that signs a challenge and the name of its key.
type wireSignerRef struct {
	Signer  types.SignerKind `json:"signer"`
	KeyName string           `json:"key_name"`
}

// wireStep is one answer to set-signing: the request to approve first, the key that is ready, or
// the signing that is set.
type wireStep struct {
	State   string          `json:"state"`
	ID      types.RequestId `json:"id"`
	KeyName string          `json:"key_name"`
	Signing *wireSigning    `json:"signing"`
}

// wireRefusal is garm's refusal of a call: its code and its reason.
type wireRefusal struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// wireAnswer is garm's answer to a call: ok with the call's result, or refused.
type wireAnswer struct {
	Ok      json.RawMessage `json:"ok"`
	Refused *wireRefusal    `json:"refused"`
}

type stateReply struct {
	Signing *wireSigning `json:"signing"`
}

type pendingReply struct {
	Requests []wireRequest `json:"requests"`
}

type requestReply struct {
	Request wireRequest `json:"request"`
	New     bool        `json:"new"`
}

type admitReply struct {
	Granted bool `json:"granted"`
}

type spendReply struct {
	Spent bool `json:"spent"`
}

type decidedReply struct {
	ID      requestID `json:"id"`
	Expires float64   `json:"expires"`
}

type deniedReply struct {
	ID requestID `json:"id"`
}

func stringPointer(value types.Null[string]) orchd.Optional[string] {
	if !value.Set {
		return orchd.Optional[string]{}
	}
	return orchd.Some(value.Value)
}

// garmRequest is one call garm accepts. Each variant is one struct; its fields are in key order, so
// the bytes sent are the same for every call.
type garmRequest interface{ garmRequest() }

type stateRequest struct {
	Op string `json:"op"`
}

type pendingRequest struct {
	Op string `json:"op"`
}

type requestRequest struct {
	Action types.GrantAction  `json:"action"`
	By     types.Null[string] `json:"by"`
	Op     string             `json:"op"`
	Reuse  bool               `json:"reuse"`
}

type admitRequest struct {
	Action types.GrantAction `json:"action"`
	Op     string            `json:"op"`
}

type spendRequest struct {
	Action types.GrantAction  `json:"action"`
	By     types.Null[string] `json:"by"`
	Op     string             `json:"op"`
}

type approveRequest struct {
	ID    requestID `json:"id"`
	Op    string    `json:"op"`
	TTLMS int64     `json:"ttl_ms"`
}

type denyRequest struct {
	ID requestID `json:"id"`
	Op string    `json:"op"`
}

type challengeRequest struct {
	ID    requestID `json:"id"`
	Op    string    `json:"op"`
	TTLMS int64     `json:"ttl_ms"`
}

type approveSignedRequest struct {
	ID        requestID `json:"id"`
	Nonce     string    `json:"nonce"`
	Op        string    `json:"op"`
	Signature string    `json:"signature"`
	TTLMS     int64     `json:"ttl_ms"`
}

type setSigningRequest struct {
	Key     *orchd.EnrolledKey  `json:"key"`
	KeyName string              `json:"key_name"`
	Op      string              `json:"op"`
	To      types.SigningChoice `json:"to"`
}

func (stateRequest) garmRequest()         {}
func (pendingRequest) garmRequest()       {}
func (requestRequest) garmRequest()       {}
func (admitRequest) garmRequest()         {}
func (spendRequest) garmRequest()         {}
func (approveRequest) garmRequest()       {}
func (denyRequest) garmRequest()          {}
func (challengeRequest) garmRequest()     {}
func (approveSignedRequest) garmRequest() {}
func (setSigningRequest) garmRequest()    {}

// ask makes one call to garm and parses its ok result as T. A refusal comes back as a
// grants.GuardRefusal; a call that cannot answer comes back as an error.
func ask[T any](ctx context.Context, guard client, body garmRequest) (T, error) {
	var out T
	raw, err := guard.call(ctx, body)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("garm answered an unexpected shape: %w", err)
	}
	return out, nil
}

// call sends body to `garm call` and returns the ok result of its answer. It returns a
// grants.GuardRefusal when garm refuses.
func (g client) call(ctx context.Context, body garmRequest) (json.RawMessage, error) {
	input, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, time.Duration(g.settings.CallTimeoutMS)*time.Millisecond)
	defer cancel()
	output, err := g.runner(callCtx, run.Command{
		Name:  g.binary,
		Args:  []string{"call"},
		Input: string(input),
		Env:   terminal.GarmEnv(g.environment, g.orchDir),
	})
	if err != nil {
		var exited *exec.ExitError
		if errors.As(err, &exited) && callCtx.Err() == nil {
			return nil, fmt.Errorf("garm failed: %s", js.Trim(string(exited.Stderr)))
		}
		return nil, fmt.Errorf("orchd cannot run garm at %s: %w", g.binary, err)
	}
	var answer wireAnswer
	if err := json.Unmarshal(output, &answer); err != nil {
		return nil, fmt.Errorf("garm answered an unexpected shape: %w", err)
	}
	if answer.Refused != nil {
		code := grants.GuardRefusalCode(answer.Refused.Code)
		if !slices.Contains(orchd.GuardRefusalCodeValues, code) {
			return nil, fmt.Errorf("garm refused with an unknown code %q", answer.Refused.Code)
		}
		return nil, grants.GuardRefusal{Code: code, Message: answer.Refused.Message}
	}
	if answer.Ok == nil {
		return nil, errors.New("garm answered neither ok nor refused")
	}
	return answer.Ok, nil
}

// signingOf is garm's signing state as orch reads it: garmOff, or the signer with its key. It
// returns an error for a state that is neither off nor signer, and for a signer with no key.
func signingOf(signing wireSigning) (*types.GrantSigning, error) {
	switch signing.State {
	case "off":
		return &types.GrantSigning{Kind: garmOff}, nil
	case "signer":
		if !signing.Signer.Valid() {
			return nil, errors.New(`Invalid option: expected one of "tpm"|"pin"|"hello"`)
		}
		if signing.Key == nil {
			return nil, signerWithoutKey(signing.Signer)
		}
		return &types.GrantSigning{Kind: signing.Signer, KeyName: signing.KeyName, Key: signing.Key}, nil
	}
	return nil, fmt.Errorf("garm answered an unexpected shape: signing state %q is neither off nor signer", signing.State)
}

// signerWithoutKey is the error for a signer garm answered without its key.
func signerWithoutKey(kind types.SignerKind) error {
	return fmt.Errorf("garm answered an unexpected shape: signer %q has no key", kind)
}

// requestOf is a request garm holds, as orch reads it.
func requestOf(request wireRequest) orchd.GrantRequest {
	return orchd.GrantRequest{
		Id:          string(request.ID),
		Kind:        orchd.GrantKind(request.Action.Kind),
		Params:      request.Action.Params,
		RequestedBy: stringPointer(request.By),
		RequestedAt: request.At,
	}
}

// Signing is garm's own state: garmOff, the signer it holds, or null when it has no state yet.
func (g client) Signing(ctx context.Context) (*types.GrantSigning, error) {
	state, err := ask[stateReply](ctx, g, stateRequest{Op: "state"})
	if err != nil || state.Signing == nil {
		return nil, err
	}
	return signingOf(*state.Signing)
}

// Pending returns every request of orch's garm holds that asks an action orch knows, in garm's order.
func (g client) Pending(ctx context.Context) ([]orchd.GrantRequest, error) {
	reply, err := ask[pendingReply](ctx, g, pendingRequest{Op: "pending"})
	if err != nil {
		return nil, err
	}
	requests := make([]orchd.GrantRequest, 0, len(reply.Requests))
	for _, request := range reply.Requests {
		if policy.IsGrantKind(request.Action.Kind) {
			requests = append(requests, requestOf(request))
		}
	}
	return requests, nil
}

// Request asks garm for action on behalf of by. With reuse, garm answers with the request already
// pending for exactly this action.
func (g client) Request(ctx context.Context, action types.GrantAction, by orchd.Optional[string], reuse bool) (orchd.GrantRequest, error) {
	asked, err := ask[requestReply](ctx, g, requestRequest{Action: action, By: types.Null[string]{Set: by.Set, Value: by.Value}, Op: "request", Reuse: reuse})
	if err != nil {
		return orchd.GrantRequest{}, err
	}
	return orchd.GrantRequest{
		Id:          string(asked.Request.ID),
		Kind:        orchd.GrantKind(action.Kind),
		Params:      asked.Request.Action.Params,
		RequestedBy: stringPointer(asked.Request.By),
		RequestedAt: asked.Request.At,
	}, nil
}

// Gate asks garm whether action passes now. When it does not, the verdict names the request a human
// answers for it.
func (g client) Gate(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (types.GateVerdict, error) {
	admit, err := ask[admitReply](ctx, g, admitRequest{Action: action, Op: "admit"})
	if err != nil {
		return types.GateVerdict{}, err
	}
	if admit.Granted {
		return types.GateVerdict{Granted: true}, nil
	}
	request, err := g.Request(ctx, action, by, true)
	if err != nil {
		return types.GateVerdict{}, err
	}
	return types.GateVerdict{Granted: false, RequestID: types.RequestId(request.Id)}, nil
}

// Spend uses garm's approval of exactly action once, on behalf of by. It reports false when none passes.
func (g client) Spend(ctx context.Context, action types.GrantAction, by orchd.Optional[string]) (bool, error) {
	spend, err := ask[spendReply](ctx, g, spendRequest{Action: action, By: types.Null[string]{Set: by.Set, Value: by.Value}, Op: "spend"})
	if err != nil {
		return false, err
	}
	return spend.Spent, nil
}

// Approve has garm approve request id with the human's answer, for the approval's time to live. It
// returns when the approval expires.
func (g client) Approve(ctx context.Context, id string) (float64, error) {
	decided, err := ask[decidedReply](ctx, g, approveRequest{ID: requestID(id), Op: "approve", TTLMS: g.settings.ApprovalTTLMS})
	if err != nil {
		return 0, err
	}
	return decided.Expires, nil
}

// Deny has garm deny request id.
func (g client) Deny(ctx context.Context, id string) error {
	_, err := ask[deniedReply](ctx, g, denyRequest{ID: requestID(id), Op: "deny"})
	return err
}

// Challenge returns the challenge the signer signs to approve request id: the nonce, the exact
// action it signs, when it expires, and the signer that signs it.
func (g client) Challenge(ctx context.Context, id string) (types.GuardChallenge, error) {
	answer, err := ask[map[string]json.RawMessage](ctx, g, challengeRequest{ID: requestID(id), Op: "challenge", TTLMS: g.settings.ChallengeTTLMS})
	if err != nil {
		return types.GuardChallenge{}, err
	}
	var challenge orchd.GrantChallengeResult
	if err := json.Unmarshal(answer["nonce"], &challenge.Nonce); err != nil {
		return types.GuardChallenge{}, fmt.Errorf("garm answered an unexpected shape: %w", err)
	}
	if err := json.Unmarshal(answer["action"], &challenge.Action); err != nil {
		return types.GuardChallenge{}, fmt.Errorf("garm answered an unexpected shape: %w", err)
	}
	if err := json.Unmarshal(answer["expires"], &challenge.ExpiresAt); err != nil {
		return types.GuardChallenge{}, fmt.Errorf("garm answered an unexpected shape: %w", err)
	}
	var signer struct {
		Kind    orchd.SignerKind `json:"signer"`
		KeyName string           `json:"key_name"`
	}
	if err := json.Unmarshal(answer["signer"], &signer); err != nil {
		return types.GuardChallenge{}, fmt.Errorf("garm answered an unexpected shape: %w", err)
	}
	challenge.Signer = orchd.SignerView{Kind: signer.Kind, KeyName: signer.KeyName}
	issued := types.GuardChallenge{
		Id:        id,
		Nonce:     challenge.Nonce,
		ExpiresAt: challenge.ExpiresAt,
		Signer:    challenge.Signer,
	}
	issued.Action.Kind = challenge.Action.Kind
	issued.Action.Params = challenge.Action.Params
	return issued, nil
}

// ApproveSigned has garm approve request id with the signer's signature over the challenge nonce.
// It returns when the approval expires.
func (g client) ApproveSigned(ctx context.Context, id, nonce, signature string) (float64, error) {
	decided, err := ask[decidedReply](ctx, g, approveSignedRequest{ID: requestID(id), Nonce: nonce, Op: "approve-signed", Signature: signature, TTLMS: g.settings.ApprovalTTLMS})
	if err != nil {
		return 0, err
	}
	return decided.Expires, nil
}

// SetSigning takes one step of making to how garm approves grants, with the key enrolled under the
// configured key name. It returns the request to approve first, the key that is ready, or the signing set.
func (g client) SetSigning(ctx context.Context, to types.SigningChoice, key *orchd.EnrolledKey) (types.SigningStep, error) {
	step, err := ask[wireStep](ctx, g, setSigningRequest{Key: key, KeyName: g.settings.KeyName, Op: "set-signing", To: to})
	if err != nil {
		return types.SigningStep{}, err
	}
	switch step.State {
	case "needs-approval":
		return types.SigningStep{State: "needs-approval", RequestID: step.ID}, nil
	case "ready":
		return types.SigningStep{State: "ready", KeyName: step.KeyName}, nil
	case "set":
		if step.Signing == nil {
			return types.SigningStep{}, errors.New("garm answered set without its signing")
		}
		signing, err := signingOf(*step.Signing)
		if err != nil {
			return types.SigningStep{}, err
		}
		return types.SigningStep{State: "set", Signing: signing}, nil
	}
	return types.SigningStep{}, fmt.Errorf("garm answered an unknown signing step %q", step.State)
}

// HeldSigner returns the signer garm holds, or nil when it holds none. When the human did not choose
// garm and no garm is installed at binary, there is nothing to ask; when they chose garm, an
// unreachable garm is an error.
func HeldSigner(ctx context.Context, garm Garm, chosenGarm bool, binary string) (*types.GrantSigner, error) {
	if !chosenGarm {
		if _, err := os.Stat(binary); err != nil {
			return nil, nil
		}
	}
	signing, err := garm.Signing(ctx)
	if err != nil {
		return nil, err
	}
	if signing == nil || signing.Kind == garmOff {
		return nil, nil
	}
	if signing.Key == nil {
		return nil, signerWithoutKey(signing.Kind)
	}
	return &types.GrantSigner{Kind: signing.Kind, KeyName: signing.KeyName, Key: *signing.Key}, nil
}

// layer is garm's grants while it holds signer: garm answers every call, and the signer is the
// one that approves grants.
type layer struct {
	Garm
	signer types.GrantSigner
}

var _ types.GrantLayerGuard = layer{}

// GarmLayer returns garm's grants while it holds signer.
func GarmLayer(garm Garm, signer types.GrantSigner) layer {
	return layer{Garm: garm, signer: signer}
}

// Signing is the held signer, which approves grants.
func (l layer) Signing(context.Context) (*types.GrantSigning, error) {
	key := l.signer.Key
	return &types.GrantSigning{Kind: l.signer.Kind, KeyName: l.signer.KeyName, Key: &key}, nil
}

// Signer is the held signer.
func (l layer) Signer(context.Context) (*types.GrantSigner, error) {
	signer := l.signer
	return &signer, nil
}
