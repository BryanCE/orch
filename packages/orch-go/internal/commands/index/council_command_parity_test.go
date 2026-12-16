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
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdCouncilParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/council-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 1)), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := clienttest.Dir(t)
			method := ""
			result := ""
			switch caseIndex {
			case 0, 1:
				method, result = "council-round", `{"round":1,"stop":{"stop":"rounds","rounds":1},"deliveries":[],"refused":[]}`
			case 4, 5:
				method, result = "council-message", `{"round":1,"deliveries":[],"refused":[],"finished":[]}`
			case 8, 9:
				method, result = "council-scores", `{"name":"review","directory":"dir","scale":10,"stop":{"stop":"rounds","rounds":1},"stopped":null,"closedAt":null,"members":[],"reviews":[]}`
			case 12, 13:
				method, result = "council-close", `{"closed":[]}`
			}
			fake := clienttest.ServeAnswers(t, dir, func(request string) clienttest.Reply {
				if request != method || result == "" {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: result}
			})
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			output := commandstest.Capture(commands.Stdout, func() { err = index.CmdCouncil(t.Context(), reg, services, args) })
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			parity.Same(t, call, struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output, Sent: fake.Sent()})
		})
	}
}
