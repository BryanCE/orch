package commands_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdDoctorParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/doctor-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
			return clienttest.Reply{Refused: true}
		})
		services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
		previous := commands.Stdout
		var output strings.Builder
		commands.Stdout = outputpkg.New(&output)
		err := commands.CmdDoctor(t.Context(), services, args, setup.TerminalPrompter(commands.Stdout))
		commands.Stdout = previous
		var message *string
		if err != nil {
			text := err.Error()
			message = &text
		}
		result := struct {
			Error  *string  `json:"error,omitempty"`
			Output string   `json:"output"`
			Sent   []string `json:"sent"`
		}{Error: message, Output: output.String(), Sent: fake.Sent()}
		parity.Same(t, call, result)
	})
}
