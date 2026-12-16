package commands_test

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdLogsParity(t *testing.T) {
	parity.EachCall(t, parity.Calls(t, "scripts/parity/commands/logs-command.ts"), func(t *testing.T, call parity.Call) {
		args := parity.Arg[[]string](t, call, 0)
		dir := clienttest.Dir(t)
		fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
			return clienttest.Reply{Refused: true}
		})
		services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir), Now: func() time.Time { return time.UnixMilli(0) }}
		output := commandstest.Capture(commands.Stdout, func() {
			err := commands.CmdLogs(t.Context(), services, args)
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
