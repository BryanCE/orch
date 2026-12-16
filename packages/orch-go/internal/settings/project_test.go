package settings_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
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

func TestProjectSettingsParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/settings/project.ts") {
		switch recorded.Fn {
		case "parseProjectSettingsRoot":
			got, err := settings.ParseProjectSettingsRoot(settings.TestRegistry(t), parity.Arg[*schema.Value](t, recorded, 0), parity.Arg[string](t, recorded, 1), parity.Arg[string](t, recorded, 2))
			parity.SameResult(t, recorded, got, err)
		case "parseProjectSettingsText":
			sameParsedText(t, recorded)
		case "mergeProjectSettings":
			sameMerged(t, recorded)
		case "globalOnlySettings":
			got, err := settings.GlobalOnlySettings(testProjectManager(t))
			parity.SameResult(t, recorded, got, err)
		case "validProjectSettings":
			got, err := settings.ValidProjectSettings(parity.Arg[types.ProjectSettings](t, recorded, 0))
			parity.SameResult(t, recorded, got, err)
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

// sameParsedText compares ParseProjectSettingsText. The JSON syntax message is the JS engine's own
// wording and differs by runtime and by decoder; the text before it is orch's and must match.
func sameParsedText(t *testing.T, recorded parity.Call) {
	got, err := settings.ParseProjectSettingsText(settings.TestRegistry(t), parity.Arg[string](t, recorded, 0), parity.Arg[string](t, recorded, 1), parity.Arg[string](t, recorded, 2))
	if err == nil {
		parity.Same(t, recorded, got)
		return
	}
	var want struct {
		Error string `json:"error"`
	}
	prefix := parity.Arg[string](t, recorded, 1) + ": expected valid JSON, found "
	if json.Unmarshal(recorded.Result, &want) != nil || !strings.HasPrefix(want.Error, prefix) {
		parity.SameError(t, recorded, err)
		return
	}
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("parseProjectSettingsText error = %q, want prefix %q", err.Error(), prefix)
	}
}

// sameMerged compares MergeProjectSettings over the values its root parses to.
func sameMerged(t *testing.T, recorded parity.Call) {
	root := parity.Arg[*schema.Value](t, recorded, 2)
	values, err := settings.ParseProjectSettingsRoot(settings.TestRegistry(t), root, parity.Arg[string](t, recorded, 0), "")
	if err != nil {
		parity.SameError(t, recorded, err)
		return
	}
	got, err := settings.MergeProjectSettings(parity.Arg[string](t, recorded, 0), parity.Arg[types.OrchSettings](t, recorded, 1), values)
	parity.SameResult(t, recorded, got, err)
}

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

func testProjectManager(t *testing.T) projectSettingsManager {
	t.Helper()
	return projectSettingsManager{settings: types.OrchSettings{}}
}
