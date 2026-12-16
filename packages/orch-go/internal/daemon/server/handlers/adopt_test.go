package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
)

func TestAdoptPaneAgentRefusesAPaneOrchCannotRead(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	_, err := handlers.AdoptPaneAgent(ctx, state, wire.AdoptAgentParams{Name: "found", BackendId: "no-such-backend"})
	expectError(t, err, "cannot adopt found: it sits in no pane orch can read, so orch cannot watch it. Spawn it with orch instead.")
}
