package lifecycle_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestOwnedAgentKeysParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lifecycle/index.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			keys := parity.Arg[[]string](t, call, 0)
			refused := parity.Arg[bool](t, call, 1)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "owned-agents" || refused {
					return clienttest.Reply{Refused: true}
				}
				result, err := json.Marshal(struct {
					Keys []string `json:"keys"`
				}{Keys: keys})
				if err != nil {
					t.Fatal(err)
				}
				return clienttest.Reply{Result: string(result)}
			})
			result, err := lifecycle.OwnedAgentKeys(context.Background(), types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)})
			if len(fake.Sent()) != 2 {
				t.Fatalf("requests = %d, want daemon-status then owned-agents", len(fake.Sent()))
			}
			parity.SameResult(t, call, result, err)
		})
	}
}
