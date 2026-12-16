package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReadFleetParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/fleet.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			scenario := parity.Arg[string](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "fleet" || scenario == "refuse" {
					return clienttest.Reply{Refused: true}
				}
				if scenario == "empty" {
					return clienttest.Reply{Result: `{"entities":[],"presence":[],"views":[]}`}
				}
				return clienttest.Reply{Result: `{"entities":[],"presence":[],"views":[{"id":"agent-a","name":"agent-a","label":null,"harnessId":"pi","createdAt":1,"kind":"agent","spawnedBy":null,"spawnedByName":null,"rootAgentId":"agent-a","heldBy":null,"environment":{"plexer":null,"handle":null,"space":null,"worktree":null,"branch":null,"worktreeBase":null,"worktreeProvider":null,"host":{"id":"host-local","name":"local","os":"linux"},"cwd":"/"},"tuning":{"model":null,"thinking":null},"form":null,"endedAt":null}]}`}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			result, err := commands.ReadFleet(t.Context(), services, scenario == "empty")
			if err != nil {
				parity.Same(t, call, map[string]string{"error": err.Error()})
				return
			}
			sent := fake.Sent()
			if len(sent) != 2 || !strings.Contains(sent[0], `"method":"daemon-status"`) || !strings.Contains(sent[1], `"method":"fleet"`) {
				t.Fatalf("requests = %v, want daemon-status then fleet", sent)
			}
			if skipBackends := scenario == "empty"; skipBackends != strings.Contains(sent[1], `"skipBackends":true`) {
				t.Fatalf("fleet params = %s, skipBackends = %t", sent[0], skipBackends)
			}
			parity.Same(t, call, result)
		})
	}
}
