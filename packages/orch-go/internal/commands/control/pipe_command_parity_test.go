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

func TestCmdPipeParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/pipe-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				return pipeReply(caseIndex, method)
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = control.CmdPipe(t.Context(), services, args) })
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

// pipeReply answers the fake daemon's calls for one pipe case. Case 2 refuses every call.
func pipeReply(caseIndex int, method string) clienttest.Reply {
	if caseIndex == 2 || method != "self" && method != "resolve-target" && method != "agent-read" && method != "message" {
		return clienttest.Reply{Refused: true}
	}
	switch method {
	case "self":
		return clienttest.Reply{Result: `{"id":null,"kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
	case "resolve-target":
		return clienttest.Reply{Result: `{"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"worker","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-a","name":"local","os":"linux"}},"view":null,"holder":null,"callerOwns":true}`}
	case "agent-read":
		return clienttest.Reply{Result: `{"host":null,"reading":{"kind":"result","lookup":{"kind":"found","source":"dispatch","payload":"finished"}}}`}
	case "message":
		return clienttest.Reply{Result: `{"accepted":true,"id":"delivery-a","ack":"queued","answered":false}`}
	default:
		return clienttest.Reply{Refused: true}
	}
}
