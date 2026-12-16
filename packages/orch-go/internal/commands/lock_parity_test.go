package commands_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdLockParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/lock-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
				return clienttest.Reply{Refused: true}
			})
			args := parity.Arg[[]string](t, call, 0)
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir), Now: func() time.Time { return time.UnixMilli(0) }}
			var runShell commands.ShellRunner = func(context.Context, string, []string) int { return 0 }
			var code int
			var err error
			output := commandstest.Capture(commands.Stdout, func() { code, err = commands.CmdLock(t.Context(), services, args, runShell) })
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
			if code != 0 {
				t.Fatalf("refused command returned exit code %d", code)
			}
			parity.Same(t, call, result)
		})
	}
}
