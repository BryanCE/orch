package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProjectDirectoryOf(t *testing.T) {
	text := `{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":[],"backends":[]}}`
	install := settings.SettingsManagerOver(settings.InMemorySettingsStorage(&text, settings.ReportedSettingsPath("/tmp/orch/settings.json")))
	if got := ProjectDirectoryOf(install); got != nil {
		t.Fatalf("install scope has no project, got %q", *got)
	}
	project, err := settings.ProjectSettingsManager("/work/p", install, func(file types.SettingsFilePath) settings.SettingsStorage {
		return settings.InMemorySettingsStorage(nil, file)
	})
	if err != nil {
		t.Fatal(err)
	}
	got := ProjectDirectoryOf(project)
	if got == nil || *got != "/work/p" {
		t.Fatalf("got %v", got)
	}
}

func TestCallTimeoutWithoutHost(t *testing.T) {
	timeout, err := callTimeout(types.DaemonClient{}, nil)
	if err != nil || timeout != nil {
		t.Fatalf("a local call has no link timeout, got %v, %v", timeout, err)
	}
}
