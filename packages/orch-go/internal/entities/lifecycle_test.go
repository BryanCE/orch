package entities_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestLifecycleParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/entities/lifecycle.ts") {
		switch call.Fn {
		case "agentTargetMatches":
			view := parity.Arg[orchd.AgentView](t, call, 0)
			panes := parity.Arg[map[string]store.AgentPane](t, call, 1)
			target := parity.Arg[string](t, call, 2)
			parity.Same(t, call, entities.AgentTargetMatches(view, panes, target))
		case "resolveAgentView":
			views := parity.Arg[[]orchd.AgentView](t, call, 0)
			panes := parity.Arg[map[string]store.AgentPane](t, call, 1)
			presence := parity.Arg[map[string]orchd.PresenceEntry](t, call, 2)
			target := parity.Arg[string](t, call, 3)
			got, err := entities.ResolveAgentView(views, panes, presence, target)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
