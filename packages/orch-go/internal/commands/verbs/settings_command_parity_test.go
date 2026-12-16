package verbs_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdSettingsCommandParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/settings-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method == "settings-read" && caseIndex != 4 {
					return clienttest.Reply{Result: `{"host":null,"global":{"file":"/fixed/settings.json","text":"{\n  \"schemaVersion\": 1,\n  \"runtime\": \"node\"\n}\n"},"project":null}`}
				}
				if method == "settings-write" && caseIndex == 1 {
					return clienttest.Reply{Result: `{"host":null,"file":"/fixed/settings.json","text":"{\n  \"schemaVersion\": 1,\n  \"runtime\": \"node\"\n}\n","rewrote":["defaults.thinking"]}`}
				}
				return clienttest.Reply{Refused: true}
			})
			services := types.Services{OrchDir: types.OrchDir(dir), Settings: clienttest.DefaultSettings(t, dir)}
			previous := commands.Stdout
			var output strings.Builder
			commands.Stdout = outputpkg.New(&output)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			err = verbs.CmdSettings(context.Background(), reg, services, args, run.Runner(nil), setup.Prompter(nil))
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
