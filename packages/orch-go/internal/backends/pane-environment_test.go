package backends_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestResolvePaneHandleRejectsInvalidAgentIDs(t *testing.T) {
	id := "not-an-agent"
	if got := backends.ResolvePaneHandle(context.Background(), nil, &id, types.BackendId("tmux")); got.Set {
		t.Fatalf("invalid id resolved to %q", got.Value)
	}
	if backends.HasPaneHandle(context.Background(), nil, &id, types.BackendId("tmux")) {
		t.Fatal("invalid id has a pane handle")
	}
	if got := backends.ResolvePaneHandle(context.Background(), nil, nil, types.BackendId("tmux")); got.Set {
		t.Fatalf("nil id resolved to %q", got.Value)
	}
}
