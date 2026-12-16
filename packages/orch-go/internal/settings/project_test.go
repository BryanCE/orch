package settings_test

import (
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type projectSettingsManager struct {
	types.SettingsManager
	file     types.SettingsFilePath
	settings types.OrchSettings
	text     orchd.Optional[string]
}

func (m projectSettingsManager) File() types.SettingsFilePath { return m.file }
func (m projectSettingsManager) Current() (types.OrchSettings, error) {
	return m.settings, nil
}
func (m projectSettingsManager) Text() (orchd.Optional[string], error) { return m.text, nil }
func (m projectSettingsManager) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}

// sameParsedText compares ParseProjectSettingsText. The JSON syntax message is the JS engine's own
// wording and differs by runtime and by decoder; the text before it is orch's and must match.

// sameMerged compares MergeProjectSettings over the values its root parses to.

func TestProjectFileReadPaths(t *testing.T) {
	directory := t.TempDir()
	cfg := types.OrchSettings{}
	cfg.Project.File = ".orch/settings.json"
	manager := projectSettingsManager{file: types.SettingsFilePath(filepath.Join(directory, "settings.json")), settings: cfg}

	file, err := settings.ProjectFilePath(directory, manager)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(directory, ".orch", "settings.json")
	if file != orchd.Some(want) {
		t.Fatalf("ProjectFilePath() = %v, want %q", file, want)
	}

	project, err := settings.ProjectSettings(settings.TestRegistry(t), directory, manager, settings.ReadProjectFile)
	if err != nil {
		t.Fatal(err)
	}
	if project.State.Kind != "none" || project.File != orchd.Some(want) {
		t.Fatalf("ProjectSettings(testRegistry(t), ) = %#v, want absent project file at %q", project, want)
	}
	managed, err := settings.ManagedProjectSettings(settings.TestRegistry(t), manager, types.ProjectSettingsScope{Directory: directory, Global: manager})
	if err != nil {
		t.Fatal(err)
	}
	if managed.State.Kind != "none" {
		t.Fatalf("ManagedProjectSettings(testRegistry(t), ) state = %q, want none", managed.State.Kind)
	}
	all, err := settings.CreateSettingsHandler(settings.TestRegistry(t), manager, func(string) {}).ForProject(orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if all.State.Kind != "none" || all.File.Set {
		t.Fatalf("ForProject(nil) = %#v, want global-only settings", all)
	}
}

func TestProjectFileIsAbsentWhenItIsTheGlobalFile(t *testing.T) {
	directory := t.TempDir()
	cfg := types.OrchSettings{}
	cfg.Project.File = "settings.json"
	manager := projectSettingsManager{file: types.SettingsFilePath(filepath.Join(directory, "settings.json")), settings: cfg}
	file, err := settings.ProjectFilePath(directory, manager)
	if err != nil {
		t.Fatal(err)
	}
	if file.Set {
		t.Fatalf("ProjectFilePath() = %q, want absent for global file", file.Value)
	}
	globalOnly, err := settings.GlobalOnlySettings(manager)
	if err != nil {
		t.Fatal(err)
	}
	if globalOnly.State.Kind != "none" || globalOnly.File.Set {
		t.Fatalf("GlobalOnlySettings() = %#v, want no project file", globalOnly)
	}
}
