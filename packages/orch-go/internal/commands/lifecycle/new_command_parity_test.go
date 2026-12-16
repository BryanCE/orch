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

func TestCmdNewParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/new-command.ts") {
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
					return clienttest.Reply{Result: `{"id":"operator","kind":"operator","depth":0,"space":null,"stored":null,"view":null}`}
				case "resolve-lifecycle":
					return clienttest.Reply{Result: `{"callerOwns":true,"holder":null,"key":"agent-a","entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"place":{"kind":"here","handle":"%1","plexer":"tmux"},"view":null}`}
				case "admit-model":
					return clienttest.Reply{Result: `{"model":"model-a","takesModel":false}`}
				case "clear-session":
					return clienttest.Reply{Result: `{"ok":true}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = lifecycle.CmdNew(t.Context(), services, args) })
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
