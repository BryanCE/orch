package verbs_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdTabParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/tab-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		caseIndex := parity.Arg[int](t, call, 1)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
			if method != "tab" || caseIndex == 2 {
				return clienttest.Reply{Refused: true}
			}
			return clienttest.Reply{Result: `{"kind":"list","tabs":[]}`}
		})
		services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
		var commandErr error
		output := commandstest.Capture(commands.Stdout, func() {
			commandErr = verbs.CmdTab(t.Context(), services, args)
		})
		var message *string
		if commandErr != nil {
			text := commandErr.Error()
			message = &text
		}
		parity.Same(t, call, struct {
			Error  *string  `json:"error,omitempty"`
			Output string   `json:"output"`
			Sent   []string `json:"sent"`
		}{Error: message, Output: output, Sent: fake.Sent()})
	})
}
