package handlers_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRequirePeer(t *testing.T) {
	_, err := handlers.RequirePeer(types.RpcRequestContext{})
	var rpcErr *client.RpcError
	if err == nil || err.Error() != "only a linked host's orchd may ask this" {
		t.Fatalf("a request with no peer is refused, got %v %v", err, rpcErr)
	}
	peer := orchd.HostId("h")
	got, err := handlers.RequirePeer(types.RpcRequestContext{Peer: orchd.Some(peer)})
	if err != nil || got != peer {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestProcessHereRefusesAnotherHost(t *testing.T) {
	_, err := handlers.XProcessHere(hoststest.Here(t), orchd.HostedProcess{Host: "other", Pid: 1}, orchd.HostIdentity{Id: "here", Name: "box"})
	if err == nil {
		t.Fatal("a process recorded for a host this box does not host must be refused")
	}
}
