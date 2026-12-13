package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLifecycleHereRefusesUnknownRequest(t *testing.T) {
	_, err := LifecycleHere(context.Background(), &server.DaemonState{}, types.HereAgent{}, orchd.LifecycleRequest{})
	if err == nil {
		t.Error("an unknown lifecycle request returned no error")
	}
}
