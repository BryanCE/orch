package backends

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestResolvePaneHandleRejectsInvalidAgentIDs(t *testing.T) {
	id := "not-an-agent"
	if got := ResolvePaneHandle(context.Background(), nil, &id, types.BackendId("tmux"), nil); got != nil {
		t.Fatalf("invalid id resolved to %q", *got)
	}
	if HasPaneHandle(context.Background(), nil, &id, types.BackendId("tmux"), nil) {
		t.Fatal("invalid id has a pane handle")
	}
	if got := ResolvePaneHandle(context.Background(), nil, nil, types.BackendId("tmux"), nil); got != nil {
		t.Fatalf("nil id resolved to %q", *got)
	}
}
