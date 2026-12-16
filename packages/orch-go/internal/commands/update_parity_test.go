package commands_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdUpdateParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/update.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "update-check" || caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				if caseIndex == 1 {
					return clienttest.Reply{Result: `{"name":"orch","installed":"1.0.0","latest":"2.0.0","channel":"stable","newer":true}`}
				}
				return clienttest.Reply{Result: `{"name":"orch","installed":"1.0.0","latest":"1.0.0","channel":"stable","newer":false}`}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			previous := commands.Stdout
			var output strings.Builder
			commands.Stdout = outputpkg.New(&output)
			err := commands.CmdUpdate(t.Context(), services, args)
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
}
