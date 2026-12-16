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

func TestCmdRestartParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/restart-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "daemon-status":
					return clienttest.Reply{Result: `{"pid":1,"startedAt":"2020-01-01T00:00:00.000Z","uptimeSec":0,"codeHash":"test","socket":"test.sock","subsystems":{"workLoop":"running","livenessTick":"running","settingsWatch":"running"},"held":0}`}
				case "self":
					return clienttest.Reply{Result: `{"id":"operator","kind":"operator","depth":0,"space":null,"stored":null,"view":null}`}
				case "resolve-lifecycle":
					return clienttest.Reply{Result: `{"callerOwns":true,"holder":null,"key":"agent-a","entity":{"key":"agent-a","paneId":null,"managed":true,"name":"agent-a","tabLabel":null,"agent":null,"focused":false,"backendStatus":null,"backend":null,"presence":null,"sessionPath":null,"presenceOnly":false,"ended":false,"space":null,"host":{"id":"host-local","name":"local","os":"linux"}},"place":{"kind":"here","handle":"%1","plexer":"tmux"},"view":null}`}
				case "lifecycle":
					if caseIndex == 2 {
						return clienttest.Reply{Refused: true}
					}
					return clienttest.Reply{Result: `{"ok":true,"reason":null,"command":null,"relaunched":null,"bridge":false,"form":null}`}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			commands.ExitCode = 0
			output := commandstest.Capture(commands.Stdout, func() { err = lifecycle.CmdRestart(t.Context(), services, args) })
			exitCode := commands.ExitCode
			commands.ExitCode = 0
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			result := struct {
				Error    *string  `json:"error,omitempty"`
				ExitCode int      `json:"exitCode"`
				Output   string   `json:"output"`
				Sent     []string `json:"sent"`
			}{Error: message, ExitCode: exitCode, Output: output, Sent: fake.Sent()}
			parity.Same(t, call, result)
		})
	}
}
