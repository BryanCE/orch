package verbs_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdPaneParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/pane-command.ts") {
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
				case "fleet":
					return clienttest.Reply{Result: `{"views":[],"presence":[],"entities":[]}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var commandErr error
			output := commandstest.Capture(commands.Stdout, func() { commandErr = verbs.CmdPane(t.Context(), services, args) })
			var message *string
			if commandErr != nil {
				text := commandErr.Error()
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
