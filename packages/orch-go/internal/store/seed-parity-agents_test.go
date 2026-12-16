package store_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// seedParityAgents writes the harness and the agent rows a parity script seeds before it writes a row that
// references an agent: harness "pi", host "host-a", and one agent per id, created at 5.
func seedParityAgents(ctx context.Context, t *testing.T, s *store.Store, ids ...types.AgentId) {
	t.Helper()
	one := int64(1)
	if err := s.EnsureHarness(ctx, "pi", "pi", &one); err != nil {
		t.Fatal(err)
	}
	host := orchd.HostIdentity{Id: "host-a", Name: "alpha", Os: "linux"}
	for _, id := range ids {
		if _, err := s.InsertAgent(ctx, types.AgentInput{ID: id, HarnessID: "pi", Host: host, Cwd: "/work", Name: string(id), CreatedAt: 5}); err != nil {
			t.Fatal(err)
		}
	}
}
