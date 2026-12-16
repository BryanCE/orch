package commands_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdAttachParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/attach-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
			return clienttest.Reply{Refused: true}
		})
		services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
		output := commandstest.Capture(commands.Stdout, func() {
			err := commands.CmdAttach(t.Context(), services, args)
			var message *string
			if err != nil {
				text := err.Error()
				message = &text
			}
			parity.Same(t, call, struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: "", Sent: fake.Sent()})
		})
		if output != "" {
			t.Fatalf("output = %q, want empty", output)
		}
		if sent := fake.Sent(); len(sent) != 0 {
			t.Fatalf("requests = %v, want none", sent)
		}
	})
}
