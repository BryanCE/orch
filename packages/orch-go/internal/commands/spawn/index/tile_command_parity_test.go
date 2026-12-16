package index_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdTileParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/tile-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "tile" || caseIndex == 2 || caseIndex == 3 {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"outcome":"answer","reason":"no-environment-role","text":"No environment role."}`}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = index.CmdTile(t.Context(), services, args) })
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
