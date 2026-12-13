package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLoginEnded(t *testing.T) {
	signal := "SIGTERM"
	if got := loginEnded(types.PtyExit{ExitCode: 1}); got != "the login exited with code 1" {
		t.Errorf("exit code reason = %q", got)
	}
	if got := loginEnded(types.PtyExit{Signal: &signal}); got != "the login was ended by signal SIGTERM" {
		t.Errorf("signal reason = %q", got)
	}
}

func TestAuthorizeHostHandlerRefusesPeer(t *testing.T) {
	handler := AuthorizeHostHandler(&server.DaemonState{})
	peer := types.HostId("far")
	_, err := handler(context.Background(), wire.HostAuthorizeParams{}, nil, types.RpcRequestContext{Peer: &peer})
	if err == nil || err.Error() != "a linked host's orchd never adds a host" {
		t.Errorf("err = %v", err)
	}
}
