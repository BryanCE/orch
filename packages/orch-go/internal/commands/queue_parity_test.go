package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestScopeFromFlagsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/queue.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			flags := parity.Arg[types.QueueScopeFlags](t, call, 0)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "resolve-target" { return clienttest.Reply{Refused: true} }
				return clienttest.Reply{Result: `{"callerOwns":true,"holder":null,"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"view":{"id":"agent-a","name":"agent-a","label":null,"harnessId":"pi","createdAt":1,"kind":"agent","spawnedBy":null,"spawnedByName":null,"rootAgentId":"root-a","heldBy":null,"environment":{"plexer":null,"handle":null,"space":null,"worktree":null,"branch":null,"worktreeBase":null,"worktreeProvider":null,"host":{"id":"host-local","name":"local","os":"linux"},"cwd":"/"},"tuning":{"model":null,"thinking":null},"form":null,"endedAt":null}}`}
			})
			var settings types.OrchSettings
			settings.Daemon.RequestTimeoutMS = 100
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: cleanParitySettings{settings}}
			got, err := ScopeFromFlags(t.Context(), services, flags)
			if err != nil { parity.Same(t, call, err) } else { parity.Same(t, call, got) }
			if flags.Agent != nil || flags.Pack != nil {
				if len(fake.Sent()) != 1 { t.Fatalf("requests = %d, want one resolve-target", len(fake.Sent())) }
			} else if len(fake.Sent()) != 0 {
				t.Fatalf("requests = %d, want none", len(fake.Sent()))
			}
		})
	}
}

