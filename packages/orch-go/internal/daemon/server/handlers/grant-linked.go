// Grants for work this host asked a linked host to run. The request stays on the host the work runs
// on; the human decides it here, where they are, with orch grant as for a request of this host. An
// approval is this host's own first: the layer the human chose here approves the same action naming
// the linked host (orch's own answer, or garm's signature), this orchd spends it at once, and tells
// that host, which records it for the same time to live.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	grantregistry "github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LinkedRequest is a request a linked host holds for this host's work, and that host's name.
type LinkedRequest struct {
	Host    string
	Request orchd.GrantRequest
}

// grantEntry is one request of the grants listing.
type grantEntry = struct {
	Host        *string           `json:"host"`
	Id          string            `json:"id"`
	Kind        orchd.GrantKind   `json:"kind"`
	Params      map[string]string `json:"params"`
	RequestedAt float64           `json:"requestedAt"`
	RequestedBy *string           `json:"requestedBy"`
}

// unreachableGrantHost is one host that did not answer and why.
type unreachableGrantHost = struct {
	Host   string `json:"host"`
	Reason string `json:"reason"`
}

// linkedRequests lists every request the linked hosts running this host's agents hold for it, and the
// hosts that did not answer.
func linkedRequests(ctx context.Context, state *server.DaemonState) ([]LinkedRequest, []unreachableGrantHost, error) {
	asked, err := AskLinkedHosts(ctx, state, func(ctx context.Context, host store.LinkedHost) ([]orchd.GrantRequest, error) {
		hostLink, err := state.Hosts.Link(host.Name)
		if err != nil {
			return nil, err
		}
		answer, err := link.Call[orchd.PeerGrantsResult](ctx, hostLink, "peer-grants", map[string]any{}, 0)
		return answer.Requests, err
	})
	if err != nil {
		return nil, nil, err
	}
	linked := []LinkedRequest{}
	for _, answered := range asked.Answers {
		for _, request := range answered.Answer {
			linked = append(linked, LinkedRequest{Host: answered.Host, Request: request})
		}
	}
	unreachable := []unreachableGrantHost{}
	for _, refused := range asked.Unreachable {
		unreachable = append(unreachable, unreachableGrantHost{Host: refused.Host, Reason: refused.Reason})
	}
	return linked, unreachable, nil
}

// guardHere is the grant system that guards this orchd's directory.
func guardHere(ctx context.Context, state *server.DaemonState, settings types.GrantSettings) (types.Guard, error) {
	now := func() float64 { return float64(time.Now().UnixMilli()) }
	return grantregistry.GuardOf(ctx, state.Directory, state.Store.Get(), settings, now, os.Getenv, os.Environ(), state.PackageRoot(), runtime.GOOS, runtime.GOARCH, run.Exec)
}

// waiting is where request `target` waits: on this host's own grants, or on a linked host for the
// operator to decide here.
type waiting struct {
	here   bool
	guard  types.Guard
	linked LinkedRequest
}

// waitingOn finds where `target` waits. A linked host's request is the operator's alone to decide.
func waitingOn(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, target string, actorIsOperator *bool) (waiting, error) {
	guard, err := guardHere(ctx, state, settings)
	if err != nil {
		return waiting{}, err
	}
	pending, err := guard.Pending(ctx)
	if err != nil {
		return waiting{}, err
	}
	for _, request := range pending {
		if request.Id == target {
			return waiting{here: true}, nil
		}
	}
	if actorIsOperator == nil || !*actorIsOperator {
		return waiting{}, NotTheHuman(target)
	}
	requests, _, err := linkedRequests(ctx, state)
	if err != nil {
		return waiting{}, err
	}
	for _, linked := range requests {
		if linked.Request.Id == target {
			return waiting{here: false, guard: guard, linked: linked}, nil
		}
	}
	return waiting{}, fmt.Errorf("no pending request %s; 'orch grant list' shows what is waiting.", target)
}

// askedHere is the request here the human answers for `linked`: its action, naming its host. Asked
// once; asking again is the same request.
func askedHere(ctx context.Context, guard types.Guard, linked LinkedRequest) (orchd.GrantRequest, error) {
	return guard.Request(ctx, grants.ForHostAction(linked.Request, linked.Host), nil, true)
}

// approveLinked approves here the request that answers `linked` with `approve`, spends that approval at
// once, and has the linked host record it for the same time to live. Answers when it expires.
func approveLinked(ctx context.Context, state *server.DaemonState, guard types.Guard, linked LinkedRequest, approve func(id string) (float64, error)) (float64, error) {
	asked, err := askedHere(ctx, guard, linked)
	if err != nil {
		return 0, err
	}
	expiresAt, err := approve(asked.Id)
	if err != nil {
		return 0, err
	}
	spent, err := guard.Spend(ctx, grants.ForHostAction(linked.Request, linked.Host), nil)
	if err != nil {
		return 0, err
	}
	if !spent {
		return 0, fmt.Errorf("grant %s was approved here but the approval did not pass: report this, it is a bug in orch.", linked.Request.Id)
	}
	ttlMs := expiresAt - float64(time.Now().UnixMilli())
	if ttlMs <= 0 {
		return 0, fmt.Errorf("grant %s expired before it reached %s: approve it again.", linked.Request.Id, linked.Host)
	}
	hostLink, err := state.Hosts.Link(linked.Host)
	if err != nil {
		return 0, err
	}
	if _, err := link.Call[orchd.PeerGrantResult](ctx, hostLink, "peer-grant", map[string]any{"id": linked.Request.Id, "decided": map[string]any{"decision": "approve", "ttlMs": ttlMs}}, 0); err != nil {
		return 0, err
	}
	return expiresAt, nil
}

// ListGrantsEverywhere lists the requests of this host, then those the linked hosts hold for it, newest first.
func ListGrantsEverywhere(ctx context.Context, state *server.DaemonState, settings types.GrantSettings) (wire.GrantsResult, error) {
	own, err := ListGrants(ctx, state.Directory, settings)
	if err != nil {
		return wire.GrantsResult{}, err
	}
	linked, unreachable, err := linkedRequests(ctx, state)
	if err != nil {
		return wire.GrantsResult{}, err
	}
	requests := make([]grantEntry, 0, len(own)+len(linked))
	for _, request := range own {
		requests = append(requests, grantEntry{Host: nil, Id: request.Id, Kind: request.Kind, Params: request.Params, RequestedAt: request.RequestedAt, RequestedBy: request.RequestedBy})
	}
	for _, found := range linked {
		host := found.Host
		request := found.Request
		requests = append(requests, grantEntry{Host: &host, Id: request.Id, Kind: request.Kind, Params: request.Params, RequestedAt: request.RequestedAt, RequestedBy: request.RequestedBy})
	}
	sort.SliceStable(requests, func(left, right int) bool { return requests[left].RequestedAt > requests[right].RequestedAt })
	return wire.GrantsResult{Requests: requests, Unreachable: unreachable}, nil
}

// onHostOfRequest runs `here` when `target` waits on this host's own grants, else `there` on the linked
// host's request.
func onHostOfRequest[R any](ctx context.Context, state *server.DaemonState, settings types.GrantSettings, target string, actorIsOperator *bool, here func() (R, error), there func(guard types.Guard, linked LinkedRequest) (R, error)) (R, error) {
	found, err := waitingOn(ctx, state, settings, target, actorIsOperator)
	if err != nil {
		var zero R
		return zero, err
	}
	if found.here {
		return here()
	}
	return there(found.guard, found.linked)
}

// DecideGrantAnywhere decides a request of this host, or one a linked host holds for it.
func DecideGrantAnywhere(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantParams) (wire.GrantResult, error) {
	return onHostOfRequest(ctx, state, settings, params.Target, params.ActorIsOperator,
		func() (wire.GrantResult, error) { return DecideGrant(ctx, state.Directory, settings, params) },
		func(guard types.Guard, linked LinkedRequest) (wire.GrantResult, error) {
			if params.Decision == orchd.GrantDecisionDeny {
				hostLink, err := state.Hosts.Link(linked.Host)
				if err != nil {
					return wire.GrantResult{}, err
				}
				if _, err := link.Call[orchd.PeerGrantResult](ctx, hostLink, "peer-grant", map[string]any{"id": linked.Request.Id, "decided": map[string]any{"decision": "deny"}}, 0); err != nil {
					return wire.GrantResult{}, err
				}
				return wire.GrantResult{Id: params.Target, Decision: orchd.GrantDecisionDeny, ExpiresAt: nil}, nil
			}
			expiresAt, err := approveLinked(ctx, state, guard, linked, func(id string) (float64, error) {
				return ApproveFor(ctx, guard, id, params.Target)
			})
			if err != nil {
				return wire.GrantResult{}, err
			}
			return wire.GrantResult{Id: params.Target, Decision: orchd.GrantDecisionApprove, ExpiresAt: &expiresAt}, nil
		})
}

// ChallengeGrantAnywhere answers the challenge for a request of this host, or for the one here that
// answers a linked host's.
func ChallengeGrantAnywhere(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantChallengeParams) (wire.GrantChallengeResult, error) {
	return onHostOfRequest(ctx, state, settings, params.Target, params.ActorIsOperator,
		func() (wire.GrantChallengeResult, error) {
			return ChallengeGrant(ctx, state.Directory, settings, params)
		},
		func(guard types.Guard, linked LinkedRequest) (wire.GrantChallengeResult, error) {
			asked, err := askedHere(ctx, guard, linked)
			if err != nil {
				return wire.GrantChallengeResult{}, err
			}
			return ChallengeFor(ctx, guard, asked.Id, params.Target)
		})
}

// ApproveSignedAnywhere approves with the signer's signature, here or for a linked host's request.
func ApproveSignedAnywhere(ctx context.Context, state *server.DaemonState, settings types.GrantSettings, params wire.GrantSignedParams) (wire.GrantSignedResult, error) {
	return onHostOfRequest(ctx, state, settings, params.Target, params.ActorIsOperator,
		func() (wire.GrantSignedResult, error) {
			return ApproveSignedGrantRpc(ctx, state.Directory, settings, params)
		},
		func(guard types.Guard, linked LinkedRequest) (wire.GrantSignedResult, error) {
			expiresAt, err := approveLinked(ctx, state, guard, linked, func(id string) (float64, error) {
				return ApproveSignedFor(ctx, guard, id, params.Target, params.Nonce, params.Signature)
			})
			if err != nil {
				return wire.GrantSignedResult{}, err
			}
			return wire.GrantSignedResult{Id: params.Target, ExpiresAt: expiresAt}, nil
		})
}

// PeerGrants lists the requests this host holds for the asking host's human.
func PeerGrants(ctx context.Context, db *store.Store, request types.RpcRequestContext) (wire.PeerGrantsResult, error) {
	peer, err := RequirePeer(request)
	if err != nil {
		return wire.PeerGrantsResult{}, err
	}
	requests, err := grants.OriginRequests(ctx, db, peer)
	return wire.PeerGrantsResult{Requests: requests}, err
}

// peerDecision is the human's decision on a request: approve for a time to live, or deny.
type peerDecision struct {
	Decision string  `json:"decision"`
	TtlMs    float64 `json:"ttlMs"`
}

// PeerGrant records the asking host's human's decision on one of those requests. Only that host decides it.
func PeerGrant(ctx context.Context, db *store.Store, params wire.PeerGrantParams, request types.RpcRequestContext, now time.Time) (wire.PeerGrantResult, error) {
	peer, err := RequirePeer(request)
	if err != nil {
		return wire.PeerGrantResult{}, err
	}
	var decided peerDecision
	if err := json.Unmarshal(params.Decided, &decided); err != nil {
		return wire.PeerGrantResult{}, err
	}
	expiresAt, err := grants.DecideOriginRequest(ctx, db, params.ID, peer, decided.Decision, decided.TtlMs, float64(now.UnixMilli()))
	if err != nil {
		return wire.PeerGrantResult{}, err
	}
	return wire.PeerGrantResult{Id: params.ID, ExpiresAt: expiresAt}, nil
}
