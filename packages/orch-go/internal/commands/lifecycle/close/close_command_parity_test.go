package close_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle/close"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdCloseCommandParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/close-command.ts") {
		t.Run(call.Fn+fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				switch method {
				case "close-targets":
					return clienttest.Reply{Result: `{"refusal":null,"targets":[{"key":"agent-a","name":"Agent A","handle":null,"backendId":null,"placeKnown":false,"host":{"id":"host-local","name":"local","os":"linux"},"recorded":null}]}`}
				case "agent-closed":
					return clienttest.Reply{Result: `{"outcome":"signalled"}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = close.CmdClose(t.Context(), services, args) })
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
