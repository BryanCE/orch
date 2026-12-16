package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLoginEnded(t *testing.T) {
	signal := int64(15)
	if got := handlers.XLoginEnded(types.PtyExit{ExitCode: 1}); got != "the login exited with code 1" {
		t.Errorf("exit code reason = %q", got)
	}
	if got := handlers.XLoginEnded(types.PtyExit{Signal: orchd.Some(signal)}); got != "the login was ended by signal 15" {
		t.Errorf("signal reason = %q", got)
	}
}

func TestAuthorizeHostHandlerRefusesPeer(t *testing.T) {
	handler := handlers.AuthorizeHostHandler(&server.DaemonState{})
	peer := orchd.HostId("far")
	_, err := handler(context.Background(), wire.HostAuthorizeParams{}, nil, types.RpcRequestContext{Peer: orchd.Some(peer)})
	if err == nil || err.Error() != "a linked host's orchd never adds a host" {
		t.Errorf("err = %v", err)
	}
}
