package commands_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdReapParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/reap-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		caseIndex := parity.Arg[int](t, call, 1)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
			if method == "self" && caseIndex < 2 {
				return clienttest.Reply{Result: `{"id":"operator","kind":"operator","space":null,"view":null,"depth":0,"stored":null}`}
			}
			if method == "reap" && caseIndex == 2 {
				return clienttest.Reply{Refused: true}
			}
			if method == "reap" {
				return clienttest.Reply{Result: `{"reaped":[{"id":"agent-a","name":"alpha"}]}`}
			}
			return clienttest.Reply{Refused: true}
		})
		services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
		previous := commands.Stdout
		var output strings.Builder
		commands.Stdout = outputpkg.New(&output)
		err := commands.CmdReap(t.Context(), services, args, nil)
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
