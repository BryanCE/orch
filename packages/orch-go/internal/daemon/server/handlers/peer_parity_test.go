package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// peerContext is the part of a recorded request context the peer checks read: the linked host that
// sent the request, or none when the request came from this machine. The screens are a live
// connection and cannot be recorded, so the test builds the context from this part alone.
type peerContext struct {
	Peer orchd.Optional[orchd.HostId] `json:"peer"`
}

func (c peerContext) request() types.RpcRequestContext {
	return types.RpcRequestContext{Peer: c.Peer}
}
