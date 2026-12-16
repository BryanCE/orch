package index_test

import (
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReportHeadlessSpawnParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/report.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			request := parity.Arg[struct {
				JSON bool `json:"json"`
			}](t, call, 0)
			spawned := parity.Arg[index.Spawned](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(string) clienttest.Reply {
				return clienttest.Reply{Refused: true}
			})
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Logger: &taggedLogger{}}
			var reportErr error
			output := commandstest.Capture(commands.Stdout, func() {
				reportErr = index.ReportHeadlessSpawn(t.Context(), services, spawn.SpawnRequest{JSON: request.JSON}, spawned)
			})
			var message *string
			if reportErr != nil {
				text := reportErr.Error()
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
