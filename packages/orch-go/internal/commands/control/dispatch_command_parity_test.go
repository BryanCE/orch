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

func TestCmdDispatchParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/dispatch-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				return dispatchReply(caseIndex, method)
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = control.CmdDispatch(t.Context(), services, args) })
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

// dispatchReply answers the fake daemon's calls for one dispatch case. Case 2 refuses every call.
func dispatchReply(caseIndex int, method string) clienttest.Reply {
	if caseIndex == 2 || method != "self" && method != "resolve-target" && method != "admit-model" && method != "dispatch" {
		return clienttest.Reply{Refused: true}
	}
	switch method {
	case "self":
		return clienttest.Reply{Result: `{"id":null,"kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
	case "resolve-target":
		return clienttest.Reply{Result: `{"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"worker","tabLabel":null,"agent":"pi","focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-a","name":"local","os":"linux"}},"view":null,"holder":null,"callerOwns":true}`}
	case "admit-model":
		return clienttest.Reply{Result: `{"model":"pi/default","takesModel":false}`}
	case "dispatch":
		return clienttest.Reply{Result: `{"accepted":true,"id":"delivery-a","ack":"queued","answered":false}`}
	default:
		return clienttest.Reply{Refused: true}
	}
}
