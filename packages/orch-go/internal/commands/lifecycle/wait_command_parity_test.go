package lifecycle_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdWaitParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/wait-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if caseIndex == 2 && method == "resolve-lifecycle" {
					return clienttest.Reply{Refused: true}
				}
				switch method {
				case "resolve-lifecycle":
					return clienttest.Reply{Result: `{"entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"key":"agent-a","view":null,"place":{"kind":"host","host":"remote"},"holder":null,"callerOwns":true}`}
				case "agent-wait":
					return clienttest.Reply{Result: `{"reached":true,"state":"done"}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir), Now: func() time.Time { return time.UnixMilli(0) }}
			var err error
			output := commandstest.Capture(commands.Stdout, func() {
				err = lifecycle.CmdWait(t.Context(), services, args)
			})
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
