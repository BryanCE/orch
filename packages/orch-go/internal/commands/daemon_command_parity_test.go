package commands_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdDaemonCommandParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/daemon-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
			return clienttest.Reply{Refused: true}
		})
		services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
		var err error
		output := commandstest.Capture(commands.Stdout, func() { err = commands.CmdDaemon(t.Context(), services, args) })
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
