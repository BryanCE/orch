package verbs_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/commandstest"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdModelsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/models-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "harness-catalogues" || caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"catalogues":[{"id":"pi","models":[{"spec":"model-a"}],"suggested":null,"compaction":false,"signIn":null,"error":null}]}`}
			})
			settingsText := fmt.Sprintf("{\n  \"schemaVersion\": %d,\n  \"runtime\": \"node\",\n  \"enabled\": {\"adapters\": [\"pi\"], \"backends\": []}\n}\n", settings.SETTINGS_SCHEMA)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			services := types.Services{
				OrchDir:  types.OrchDir(dir),
				Settings: settings.InMemorySettingsManager(reg, orchd.Some(settingsText), types.SettingsFilePath(filepath.Join(dir, "settings.json"))),
			}
			var message *string
			output := commandstest.Capture(commands.Stdout, func() {
				if err := verbs.CmdModels(t.Context(), services, args); err != nil {
					text := err.Error()
					message = &text
				}
			})
			parity.Same(t, call, struct {
				Error  *string  `json:"error,omitempty"`
				Output string   `json:"output"`
				Sent   []string `json:"sent"`
			}{Error: message, Output: output, Sent: fake.Sent()})
		})
	}
}
