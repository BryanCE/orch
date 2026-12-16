package status_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdStatusParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/index-command.ts") {
		t.Run(fmt.Sprint(parity.Arg[int](t, call, 0)), func(t *testing.T) {
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
				return clienttest.Reply{Refused: true}
			})
			index := parity.Arg[int](t, call, 0)
			options := status.StatusOptions{Hide: status.StatusHide{Columns: map[string]struct{}{}, States: map[string]struct{}{}}}
			if index == 0 {
				options.JSON = true
			} else {
				options.Capacity = true
			}
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir), Now: func() time.Time { return time.UnixMilli(0) }}
			var err error
			output := commandstest.Capture(commands.Stdout, func() { err = status.CmdStatus(t.Context(), services, options) })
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
