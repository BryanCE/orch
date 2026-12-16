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

func TestCmdRunsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/runs-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "runs" || caseIndex >= 2 {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"runs":[{"dispatchId":"dispatch-a","agentKey":"agent-a","model":"model-a","task":"task-a","state":"done","startedAt":0,"finishedAt":3000,"tokensIn":10,"tokensOut":5,"cost":0.5}]}`}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			var output strings.Builder
			previous := commands.Stdout
			commands.Stdout = outputpkg.New(&output)
			err := commands.CmdRuns(t.Context(), services, args)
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
