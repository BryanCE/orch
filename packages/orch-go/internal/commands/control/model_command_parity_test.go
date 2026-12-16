package control_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdModelParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/model-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				switch method {
				case "self":
					return clienttest.Reply{Result: `{"id":"operator","kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
				case "resolve-target":
					return clienttest.Reply{Result: `{"entity":{"key":"agent-a","paneId":"pane-a","managed":true,"name":"worker","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"view":{"id":"agent-a","name":"worker","label":null,"harnessId":"pi","createdAt":1,"kind":"agent","spawnedBy":null,"spawnedByName":null,"rootAgentId":"agent-a","heldBy":null,"environment":{"plexer":null,"handle":null,"space":null,"worktree":null,"branch":null,"worktreeBase":null,"worktreeProvider":null,"host":{"id":"host-local","name":"local","os":"linux"},"cwd":"/"},"tuning":{"model":null,"thinking":null},"form":null,"endedAt":null},"holder":null,"callerOwns":true}`}
				case "admit-model":
					return clienttest.Reply{Result: `{"model":"model-a","takesModel":false}`}
				case "agent-status":
					return clienttest.Reply{Result: `{"status":null}`}
				case "set-model":
					return clienttest.Reply{Result: `{"ok":true,"applied":"model-a"}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var message *string
			output := commandstest.Capture(commands.Stdout, func() {
				if err := control.CmdModel(t.Context(), services, args); err != nil {
					text := err.Error()
					message = &text
				}
			})
			parity.Same(t, call, struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output, Sent: fake.Sent()})
		})
	}
}
