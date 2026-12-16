package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsSessionParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/settings-session.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "projectDirectoryOf":
				kind := parity.Arg[string](t, call, 0)
				directory := parity.Arg[string](t, call, 1)
				text := `{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"}}`
				reg, err := settings.LoadRegistry()
				if err != nil {
					t.Fatal(err)
				}
				global := settings.InMemorySettingsManager(reg, orchd.Some(text), types.SettingsFilePath("/tmp/orch/settings.json"))
				var manager types.SettingsManager = global
				switch kind {
				case "global":
				case "project":
					project, err := settings.ProjectSettingsManager(reg, directory, global, func(file types.SettingsFilePath) settings.SettingsStorage {
						return settings.LendStorage(settings.InMemorySettingsStorage(orchd.Optional[string]{}, file))
					})
					if err != nil {
						t.Fatalf("create project settings manager: %v", err)
					}
					manager = project
				case "view":
					manager = settings.ProjectViewSettingsManager(reg, directory, global)
				default:
					t.Fatalf("unknown scope kind %q", kind)
				}
				parity.Same(t, call, commands.ProjectDirectoryOf(manager))
			case "setupRequiredMessage":
				orchDir := types.OrchDir(parity.Arg[string](t, call, 0))
				parity.Same(t, call, index.SetupRequiredMessage(orchDir))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
