package lifecycle_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdRenameParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/rename-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			caseIndex := parity.Arg[int](t, call, 1)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				switch method {
				case "self":
					return clienttest.Reply{Result: `{"id":null,"kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
				case "resolve-lifecycle":
					return clienttest.Reply{Result: `{"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":null},"key":"agent-a","view":null,"place":{"kind":"here","plexer":null,"handle":"pane-a"},"holder":null,"callerOwns":true}`}
				case "rename":
					return clienttest.Reply{Result: `{"id":"agent-a","name":"new-name","chrome":"renamed","chromeError":null}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			args := parity.Arg[[]string](t, call, 0)
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = lifecycle.CmdRename(t.Context(), services, args) })
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			result := struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output, Sent: fake.Sent()}
			parity.Same(t, call, result)
		})
	}
}
