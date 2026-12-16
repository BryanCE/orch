package server_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGovernanceStampsRawParamsAgainstStore(t *testing.T) {
	ctx := context.Background()
	handle := storetest.Handle(t, t.TempDir())
	state := &server.DaemonState{Store: handle}
	enabledAt := int64(1)
	if err := handle.Get().EnsureHarness(ctx, "pi", "pi", &enabledAt); err != nil {
		t.Fatal(err)
	}
	if _, err := handle.Get().InsertAgent(ctx, types.AgentInput{
		ID: "agent-a", HarnessID: "pi", Host: orchd.HostIdentity{Id: "host-a", Name: "host", Os: orchd.HostOsLinux},
		Cwd: "/work", Name: "agent-a", CreatedAt: 1,
	}); err != nil {
		t.Fatal(err)
	}

	params := json.RawMessage(`{"caller":{"launch":"agent-a","pid":1,"session":null},"actor":"forged","actorSpace":"forged-space","actorIsOperator":true,"value":1}`)
	stamped, err := server.StampGovernance(ctx, state, params)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"caller":{"launch":"agent-a","pid":1,"session":null},"value":1,"actor":"agent-a","actorIsOperator":false}`
	if string(stamped) != want {
		t.Fatalf("stamped params = %s, want %s", stamped, want)
	}

	peer := orchd.HostId("peer-a")
	forwarded, err := server.GovernedParams(ctx, state, params, orchd.Some(peer))
	if err != nil {
		t.Fatal(err)
	}
	const wantPeer = `{"caller":{"launch":"agent-a","pid":1,"session":null},"value":1}`
	if string(forwarded) != wantPeer {
		t.Fatalf("peer params = %s, want %s", forwarded, wantPeer)
	}
}

func TestGovernanceRequiresCallerCredential(t *testing.T) {
	ctx := context.Background()
	handle := storetest.Handle(t, t.TempDir())
	_, err := server.StampGovernance(ctx, &server.DaemonState{Store: handle}, json.RawMessage(`{"value":1}`))
	if err == nil || err.Error() != "a governed write must carry the caller's credential: orchd stamps who it comes from, and a client never says it." {
		t.Fatalf("missing caller error = %v", err)
	}
}
