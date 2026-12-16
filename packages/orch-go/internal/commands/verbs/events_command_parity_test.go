package verbs_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEventsCommandsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/events-command.ts") {
		t.Run(fmt.Sprint(call.Fn, parity.Arg[int](t, call, 0)), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 1)
			dir := clienttest.Dir(t)
			clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply { return clienttest.Reply{Refused: true} })
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var err error
			output := commandstest.Capture(commands.Stdout, func() {
				if call.Fn == "cmdEvents" {
					err = verbs.CmdEvents(context.Background(), services, args)
				} else if call.Fn == "cmdMonitor" {
					err = verbs.CmdMonitor(context.Background(), services, args)
				} else {
					t.Fatalf("unknown parity function %q", call.Fn)
				}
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
			}{Error: message, Output: output, Sent: []string{}}
			parity.Same(t, call, result)
		})
	}
}
