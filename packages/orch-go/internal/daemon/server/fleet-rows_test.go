package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestLeasePayloadFromUnknownAgent(t *testing.T) {
	facts := shared.LeaseFacts{
		ViewOf:      func(types.AgentId) (*orchd.AgentView, error) { return nil, nil },
		HolderAlive: func(types.AgentId) (bool, error) { return false, nil },
	}
	payload, err := server.LeasePayloadFrom("a1", facts)
	if err != nil {
		t.Fatal(err)
	}
	if payload.LeaseKnown || payload.Lease != nil {
		t.Fatalf("an unknown agent has no known lease, got %+v", payload)
	}
}

func TestFleetNamesEmpty(t *testing.T) {
	names := server.FleetNames(nil, map[string]orchd.AgentView{}, map[string]string{})
	if len(names.Agents) != 0 || len(names.Spaces) != 0 {
		t.Fatalf("no rows name nothing, got %+v", names)
	}
}
