package commands_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdLogsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/logs-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			dir := t.TempDir()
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
}
