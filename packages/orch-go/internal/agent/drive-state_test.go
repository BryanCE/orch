package agent_test

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/agent"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

// buildLeaseFacts returns lease facts for an agent held by the operator orch-1.
func buildLeaseFacts() shared.LeaseFacts {
	views := map[string]orchd.AgentView{}
	holder := "orch-1"
	views["agent"] = orchd.AgentView{HeldBy: &orchd.AgentHolder{OrchId: holder}}
	views[holder] = orchd.AgentView{Name: "operator"}
	return shared.LeaseFacts{
		ViewOf: func(id types.AgentId) (*orchd.AgentView, error) {
			view, ok := views[string(id)]
			if !ok {
				return nil, nil
			}
			return &view, nil
		},
		HolderAlive: func(types.AgentId) (bool, error) { return true, nil },
	}
}

func TestDriveStateFrom(t *testing.T) {
	current := "orch-1"
	facts := buildLeaseFacts()
	state, err := agent.DriveStateFrom(types.AgentId("agent"), facts, orchd.Some(current))
	if err != nil || state.Kind != orchd.DriveStateKindLeased || state.Owner != "operator" || !state.Mine {
		t.Fatalf("leased state: %#v, %v", state, err)
	}
	facts.HolderAlive = func(types.AgentId) (bool, error) { return false, nil }
	state, err = agent.DriveStateFrom(types.AgentId("agent"), facts, orchd.Optional[string]{})
	if err != nil || state.Owner != shared.DeadHolderDriver || state.Kind != orchd.DriveStateKindUnleased {
		t.Fatalf("gone holder state: %#v, %v", state, err)
	}
	state, err = agent.DriveStateFrom(types.AgentId("missing"), facts, orchd.Optional[string]{})
	if err != nil || state.Owner != shared.NoOrchDriver {
		t.Fatalf("unleased state: %#v, %v", state, err)
	}
}

func TestDriveStateFromViewError(t *testing.T) {
	facts := buildLeaseFacts()
	facts.ViewOf = func(types.AgentId) (*orchd.AgentView, error) { return nil, errors.New("store failed") }
	if _, err := agent.DriveStateFrom(types.AgentId("agent"), facts, orchd.Optional[string]{}); err == nil || err.Error() != "store failed" {
		t.Fatalf("view error: %v", err)
	}
}
