package index_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdSetupParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/setup-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
				return clienttest.Reply{Refused: true}
			})
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			output := commandstest.Capture(commands.Stdout, func() {
				err = index.CmdSetup(t.Context(), reg, services, args, setup.TerminalPrompter(commands.Stdout), false)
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
