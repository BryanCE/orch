package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestScopeFromFlagsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/queue.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			flags := parity.Arg[types.QueueScopeFlags](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "resolve-target" {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"callerOwns":true,"holder":null,"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"view":{"id":"agent-a","name":"agent-a","label":null,"harnessId":"pi","createdAt":1,"kind":"agent","spawnedBy":null,"spawnedByName":null,"rootAgentId":"root-a","heldBy":null,"environment":{"plexer":null,"handle":null,"space":null,"worktree":null,"branch":null,"worktreeBase":null,"worktreeProvider":null,"host":{"id":"host-local","name":"local","os":"linux"},"cwd":"/"},"tuning":{"model":null,"thinking":null},"form":null,"endedAt":null}}`}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			got, err := commands.ScopeFromFlags(t.Context(), services, flags)
			if err != nil {
				parity.SameError(t, call, err)
			} else {
				parity.Same(t, call, got)
			}
			wantMethods := scopeLookupMethods(flags)
			sent := fake.Sent()
			if len(sent) != len(wantMethods) {
				t.Fatalf("requests = %d, want %v", len(sent), wantMethods)
			}
			for index, method := range wantMethods {
				if !strings.Contains(sent[index], `"method":"`+method+`"`) {
					t.Errorf("request %d = %s, want method %q", index, sent[index], method)
				}
			}
		})
	}
}

// scopeLookupMethods lists the daemon methods a scope resolution sends for these flags: none unless exactly one of agent or pack names the target.
func scopeLookupMethods(flags types.QueueScopeFlags) []string {
	if flags.Agent.Set && !flags.Pack.Set && !flags.Space.Set || flags.Pack.Set && !flags.Agent.Set && !flags.Space.Set {
		return []string{"daemon-status", "resolve-target"}
	}
	return nil
}
