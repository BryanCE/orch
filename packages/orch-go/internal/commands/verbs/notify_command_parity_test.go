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

func TestCmdNotifyParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/notify-command.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			args := parity.Arg[[]string](t, call, 0)
			caseIndex := parity.Arg[int](t, call, 1)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "notify-test" || caseIndex == 2 {
					return clienttest.Reply{Refused: true}
				}
				return clienttest.Reply{Result: `{"results":[{"sink":"desktop","ok":true}]}`}
			})
			settingsText := fmt.Sprintf("{\"schemaVersion\":%d,\"runtime\":\"node\",\"notify\":[{\"id\":\"desktop\"}]}", settings.SETTINGS_SCHEMA)
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			services := types.Services{
				OrchDir: types.OrchDir(dir),
				Settings: settings.InMemorySettingsManager(
					reg,
					orchd.Some(settingsText),
					types.SettingsFilePath(filepath.Join(dir, "settings.json")),
				),
			}
			output := commandstest.Capture(commands.Stdout, func() { err = verbs.CmdNotify(t.Context(), services, args) })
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
