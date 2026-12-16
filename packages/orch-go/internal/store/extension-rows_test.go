package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const extensionRowsParityScript = "scripts/parity/store/extension-rows.ts"

func TestExtensionRowsParity(t *testing.T) {
	ctx := t.Context()
	adapter := types.AgentAdapter{Id: "pi", Extensions: types.Extensions{{Id: "extension", Bridge: &types.BridgeRole{Asks: types.BridgeAskModeTool, Takes: []types.BridgeAction{"dispatch", "message", "answer", "model"}}}}}

	seeded := t.TempDir()
	calls := parity.Calls(t, extensionRowsParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.AgentExtension(ctx, "agent-a", adapter)
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, calls[0], got)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := written.EnsureHarness(ctx, "pi", "pi", int64Ptr(1)); err != nil {
		t.Fatal(err)
	}
	_, err = written.InsertAgent(ctx, types.AgentInput{ID: "agent-a", HarnessID: "pi", Host: testHostIdentity(), Cwd: "/tmp", Name: "agent-a", CreatedAt: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := written.SetExtension(ctx, "agent-a", 3, adapter.Extensions[0].Id); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	requireParityCalls(t, calls, parity.Calls(t, extensionRowsParityScript, fresh, "--read-only"))
}

func testHostIdentity() orchd.HostIdentity {
	return orchd.HostIdentity{Id: "host-a", Name: "local", Os: orchd.HostOsLinux}
}
