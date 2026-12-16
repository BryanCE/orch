package verbs_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdFocusParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/focus-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		caseIndex := parity.Arg[int](t, call, 1)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
			if caseIndex == 2 || method != "self" && method != "resolve-lifecycle" && method != "agent-pane" {
				return clienttest.Reply{Refused: true}
			}
			switch method {
			case "self":
				return clienttest.Reply{Result: `{"id":null,"kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
			case "resolve-lifecycle":
				return clienttest.Reply{Result: `{"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"worker","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-a","name":"local","os":"linux"}},"key":"agent-a","view":null,"place":{"kind":"here","plexer":null,"handle":"pane-a"},"holder":null,"callerOwns":true}`}
			case "agent-pane":
				return clienttest.Reply{Result: `{"kind":"done","handle":"pane-a","group":null}`}
			default:
				return clienttest.Reply{Refused: true}
			}
		})
		services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
		var err error
		output := commandstest.Capture(commands.Stdout, func() { err = verbs.CmdFocus(t.Context(), services, args) })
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
