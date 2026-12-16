package commands_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdQueueParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/queue-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "queue-list" || caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"tasks":[]}`}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var commandErr error
			output := commandstest.Capture(commands.Stdout, func() { commandErr = commands.CmdQueue(t.Context(), services, args) })
			var message *string
			if commandErr != nil {
				text := commandErr.Error()
				message = &text
			}
			result := struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output, Sent: fake.Sent()}
			if len(result.Sent) == 1 && !strings.Contains(result.Sent[0], `"method":"queue-list"`) {
				t.Fatalf("sent = %v, want queue-list", result.Sent)
			}
			parity.Same(t, call, result)
		})
	}
}
