package handlers

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RefuseChained rejects a linked host asking this orchd to reach another host.
func RefuseChained(context types.RpcRequestContext, host string) error {
	if context.Peer != nil {
		return fmt.Errorf("a linked host's orchd cannot ask this one to reach %s", host)
	}
	return nil
}

// forwardTo is method's answer from host's orchd. A write forwarded from a linked host names no
// further host.
func forwardTo[R any](ctx context.Context, state *server.DaemonState, request types.RpcRequestContext, host string, call wire.Call[R]) (R, error) {
	var none R
	if err := RefuseChained(request, host); err != nil {
		return none, err
	}
	hostLink, err := state.Hosts.Link(host)
	if err != nil {
		return none, err
	}
	return link.Call(ctx, hostLink, call, 0)
}
