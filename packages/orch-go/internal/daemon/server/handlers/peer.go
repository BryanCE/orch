package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// requirePeer is the peer asking, refused unless the request came from a linked host's orchd.
func requirePeer(request types.RpcRequestContext) (orchd.HostId, error) {
	if !request.Peer.Set {
		return "", client.NewRpcError(orchd.IDENTITYREQUIRED, "only a linked host's orchd may ask this")
	}
	return request.Peer.Value, nil
}

// requireOriginPeer is the peer asking, refused unless its host is the one that asked this host to
// run `key`.
func requireOriginPeer(ctx context.Context, db *store.Store, request types.RpcRequestContext, key types.AgentId) (orchd.HostId, error) {
	peer, err := requirePeer(request)
	if err != nil {
		return "", err
	}
	origin, err := db.OriginOf(ctx, key)
	if err != nil {
		return "", err
	}
	if origin == nil || orchd.HostId(origin.AskedBy) != peer {
		return "", fmt.Errorf("%s was not asked for by the host asking", key)
	}
	return peer, nil
}

// processHere is a process a peer asked about, as the OS here sees it: one on the host this orchd
// greets peers as, or on another side of this same box.
func processHere(thisHost hosts.Here, process orchd.HostedProcess, here orchd.HostIdentity) (types.LocalProcess, error) {
	if process.Host == here.Id {
		observed, err := processidentity.ObservedHere(process.Pid, process.StartToken)
		if err != nil {
			return types.LocalProcess{}, err
		}
		return observed, nil
	}
	local, err := processidentity.LocalProcessOf(thisHost, process)
	if err != nil {
		return types.LocalProcess{}, err
	}
	if local == nil {
		return types.LocalProcess{}, fmt.Errorf("process %d is recorded on host %s, not on %s", process.Pid, process.Host, here.Name)
	}
	return *local, nil
}

// peerHandlers are the peer methods, answering as `here`: the host this orchd greets its peers as.
type peerHandlers struct {
	PeerAlive     func(ctx context.Context, params wire.PeerAliveParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerAliveResult, error)
	PeerRead      func(ctx context.Context, params wire.PeerReadParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerReadResult, error)
	PeerQuestions func(ctx context.Context, params wire.PeerQuestionsParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerQuestionsResult, error)
}

// NewPeerHandlers makes the peer methods.
func NewPeerHandlers(thisHost hosts.Here, here func() orchd.HostIdentity, reader agent.AgentReader, probe processidentity.InstanceProbe) peerHandlers {
	return peerHandlers{
		PeerAlive: func(ctx context.Context, params wire.PeerAliveParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerAliveResult, error) {
			return answerPeerAlive(ctx, thisHost, here, probe, params, request)
		},
		PeerRead: func(ctx context.Context, params wire.PeerReadParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerReadResult, error) {
			if _, err := requireOriginPeer(ctx, reader.Store, request, types.AgentId(params.Key)); err != nil {
				return wire.PeerReadResult{}, err
			}
			placed, err := processplace.PlaceHere(ctx, thisHost, reader.Store, params.Key)
			if err != nil {
				return wire.PeerReadResult{}, err
			}
			return agent.ReadAgent(ctx, reader, placed, params.Read)
		},
		PeerQuestions: func(ctx context.Context, _ wire.PeerQuestionsParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerQuestionsResult, error) {
			return answerPeerQuestions(ctx, reader, request)
		},
	}
}

// answerPeerAlive answers whether each process a peer recorded on this host is still live.
func answerPeerAlive(ctx context.Context, thisHost hosts.Here, here func() orchd.HostIdentity, probe processidentity.InstanceProbe, params wire.PeerAliveParams, request types.RpcRequestContext) (wire.PeerAliveResult, error) {
	if _, err := requirePeer(request); err != nil {
		return wire.PeerAliveResult{}, err
	}
	alive := make([]bool, 0, len(params.Processes))
	for _, process := range params.Processes {
		local, err := processHere(thisHost, process, here())
		if err != nil {
			return wire.PeerAliveResult{}, err
		}
		alive = append(alive, processidentity.RecordedInstanceIsLive(ctx, local, probe))
	}
	return wire.PeerAliveResult{Alive: alive}, nil
}

// answerPeerQuestions lists the pending questions of the agents the asking peer asked this host to run.
func answerPeerQuestions(ctx context.Context, reader agent.AgentReader, request types.RpcRequestContext) (wire.PeerQuestionsResult, error) {
	peer, err := requirePeer(request)
	if err != nil {
		return wire.PeerQuestionsResult{}, err
	}
	rows, err := reader.Store.PendingQuestions(ctx)
	if err != nil {
		return wire.PeerQuestionsResult{}, err
	}
	questions := []orchd.PendingQuestion{}
	for _, row := range rows {
		origin, err := reader.Store.OriginOf(ctx, row.AgentID)
		if err != nil {
			return wire.PeerQuestionsResult{}, err
		}
		if origin == nil || orchd.HostId(origin.AskedBy) != peer {
			continue
		}
		view, err := questionView(ctx, reader.Store, row)
		if err != nil {
			return wire.PeerQuestionsResult{}, err
		}
		questions = append(questions, view)
	}
	return wire.PeerQuestionsResult{Questions: questions}, nil
}
