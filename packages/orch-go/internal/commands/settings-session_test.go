package commands_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProjectDirectoryOf(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	text := `{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":[],"backends":[]}}`
	install := settings.SettingsManagerOver(reg, settings.InMemorySettingsStorage(orchd.Some(text), types.SettingsFilePath("/tmp/orch/settings.json")))
	if got := commands.ProjectDirectoryOf(install); got != nil {
		t.Fatalf("global scope has no project, got %q", *got)
	}
	project, err := settings.ProjectSettingsManager(reg, "/work/p", install, func(file types.SettingsFilePath) settings.SettingsStorage {
		return settings.LendStorage(settings.InMemorySettingsStorage(orchd.Optional[string]{}, file))
	})
	if err != nil {
		t.Fatal(err)
	}
	got := commands.ProjectDirectoryOf(project)
	if got == nil || *got != "/work/p" {
		t.Fatalf("got %v", got)
	}
}

func TestCallTimeoutWithoutHost(t *testing.T) {
	timeout, err := commands.CallTimeout(types.DaemonClient{}, false)
	if err != nil || timeout != nil {
		t.Fatalf("a local call has no link timeout, got %v, %v", timeout, err)
	}
}
