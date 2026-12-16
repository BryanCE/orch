package agent_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReadAgentParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/agent/read.ts", dir)
	ctx, state := servertest.IdleState(t, dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "readAgentResult":
				checkReadAgentResult(t, call, ctx, state)
			case "readAgentTail":
				checkReadAgentTail(t, call, ctx, state)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

// checkReadAgentResult compares one ReadAgentResult answer with the TypeScript answer for the same call.
func checkReadAgentResult(t *testing.T, call parity.Call, ctx context.Context, state *server.DaemonState) {
	hereAgent := types.HereAgent{ID: "worker-a"}
	got, err := agent.ReadAgentResult(ctx, state.Directory, "", state.Store.Get(), state.Presence, hereAgent, nil)
	if err != nil {
		t.Fatal(err)
	}
	switch lookup := got.(type) {
	case types.MissingResultLookup:
		parity.Same(t, call, struct {
			Kind   types.ResultLookupKind `json:"kind"`
			Reason string                 `json:"reason"`
		}{lookup.Kind(), lookup.Reason})
	case types.FoundResultLookup:
		parity.Same(t, call, struct {
			Kind    types.ResultLookupKind `json:"kind"`
			Source  types.ResultSource     `json:"source"`
			Payload orchd.JsonValue        `json:"payload"`
		}{lookup.Kind(), lookup.Source, lookup.Payload})
	default:
		t.Fatalf("unknown result lookup %T", got)
	}
}

// checkReadAgentTail compares one ReadAgentTail answer with the TypeScript answer for the same call.
func checkReadAgentTail(t *testing.T, call parity.Call, ctx context.Context, state *server.DaemonState) {
	hereAgent := types.HereAgent{ID: "worker-a"}
	got, err := agent.ReadAgentTail(ctx, state.Directory, "", state.Store.Get(), state.Presence, hereAgent, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	switch lookup := got.(type) {
	case types.MissingTailLookup:
		parity.Same(t, call, struct {
			Kind   types.TailLookupKind `json:"kind"`
			Reason string               `json:"reason"`
		}{lookup.Kind(), lookup.Reason})
	case types.FoundTailLookup:
		parity.Same(t, call, struct {
			Kind        types.TailLookupKind   `json:"kind"`
			SessionPath orchd.Optional[string] `json:"sessionPath"`
			View        orchd.SessionView      `json:"view"`
		}{lookup.Kind(), lookup.SessionPath, lookup.View})
	default:
		t.Fatalf("unknown tail lookup %T", got)
	}
}
