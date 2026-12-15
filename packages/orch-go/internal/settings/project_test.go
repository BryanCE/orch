package settings

import (
	"encoding/json"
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
	text     *string
}

func (m projectSettingsManager) File() types.SettingsFilePath { return m.file }
func (m projectSettingsManager) Current() (types.OrchSettings, error) {
	return m.settings, nil
}
func (m projectSettingsManager) Text() (*string, error) { return m.text, nil }
func (m projectSettingsManager) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}

func TestProjectSettingsParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/settings/project.ts") {
		switch recorded.Fn {
		case "parseProjectSettingsRoot":
			got, err := ParseProjectSettingsRoot(testRegistry(t), parity.Arg[*schema.Value](t, recorded, 0), parity.Arg[string](t, recorded, 1), parity.Arg[string](t, recorded, 2))
			if err != nil {
				parity.Same(t, recorded, err)
			} else {
				parity.Same(t, recorded, got)
			}
		case "parseProjectSettingsText":
			got, err := ParseProjectSettingsText(testRegistry(t), parity.Arg[string](t, recorded, 0), parity.Arg[string](t, recorded, 1), parity.Arg[string](t, recorded, 2))
			if err != nil {
				// The JSON syntax message is the JS engine's own wording and differs by runtime and
				// by decoder. The text before it is orch's and must match.
				var want struct {
					Error string `json:"error"`
				}
				prefix := parity.Arg[string](t, recorded, 1) + ": expected valid JSON, found "
				if json.Unmarshal(recorded.Result, &want) == nil && strings.HasPrefix(want.Error, prefix) {
					if !strings.HasPrefix(err.Error(), prefix) {
						t.Errorf("parseProjectSettingsText error = %q, want prefix %q", err.Error(), prefix)
					}
					continue
				}
				parity.Same(t, recorded, err)
			} else {
				parity.Same(t, recorded, got)
			}
		case "mergeProjectSettings":
			root := parity.Arg[*schema.Value](t, recorded, 2)
			values, err := ParseProjectSettingsRoot(testRegistry(t), root, parity.Arg[string](t, recorded, 0), "")
			if err != nil {
				parity.Same(t, recorded, err)
				continue
			}
			got, err := MergeProjectSettings(parity.Arg[string](t, recorded, 0), parity.Arg[types.OrchSettings](t, recorded, 1), values)
			if err != nil {
				parity.Same(t, recorded, err)
			} else {
				parity.Same(t, recorded, got)
			}
		case "globalOnlySettings":
			got, err := GlobalOnlySettings(testProjectManager(t))
			if err != nil {
				parity.Same(t, recorded, err)
			} else {
				parity.Same(t, recorded, got)
			}
		case "validProjectSettings":
			var project types.ProjectSettings
			if err := json.Unmarshal(recorded.Args[0], &project); err != nil {
				t.Fatalf("decode validProjectSettings input: %v", err)
			}
			got, err := ValidProjectSettings(project)
			if err != nil {
				parity.Same(t, recorded, err)
			} else {
				parity.Same(t, recorded, got)
			}
		default:
			t.Fatalf("unknown parity function %q", recorded.Fn)
		}
	}
}

func TestProjectFileReadPaths(t *testing.T) {
	directory := t.TempDir()
	settings := types.OrchSettings{}
	settings.Project.File = ".orch/settings.json"
	manager := projectSettingsManager{file: types.SettingsFilePath(filepath.Join(directory, "settings.json")), settings: settings}

	file, err := projectFilePath(directory, manager)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(directory, ".orch", "settings.json")
	if file == nil || *file != want {
		t.Fatalf("ProjectFilePath() = %v, want %q", file, want)
	}

	project, err := ProjectSettings(testRegistry(t), directory, manager, ReadProjectFile)
	if err != nil {
		t.Fatal(err)
	}
	if project.State.Kind != "none" || project.File == nil || *project.File != want {
		t.Fatalf("ProjectSettings(testRegistry(t), ) = %#v, want absent project file at %q", project, want)
	}

	settings.Project.File = "settings.json"
	manager.settings = settings
	manager.file = types.SettingsFilePath(filepath.Join(directory, "settings.json"))
	file, err = projectFilePath(directory, manager)
	if err != nil {
		t.Fatal(err)
	}
	if file != nil {
		t.Fatalf("ProjectFilePath() = %q, want nil for global file", *file)
	}
	globalOnly, err := GlobalOnlySettings(manager)
	if err != nil {
		t.Fatal(err)
	}
	if globalOnly.State.Kind != "none" || globalOnly.File != nil {
		t.Fatalf("GlobalOnlySettings() = %#v, want no project file", globalOnly)
	}
	settings.Project.File = ".orch/settings.json"
	manager.settings = settings
	managed, err := ManagedProjectSettings(testRegistry(t), manager, types.ProjectSettingsScope{Directory: directory, Global: manager})
	if err != nil {
		t.Fatal(err)
	}
	if managed.State.Kind != "none" {
		t.Fatalf("ManagedProjectSettings(testRegistry(t), ) state = %q, want none", managed.State.Kind)
	}
	all, err := CreateSettingsHandler(testRegistry(t), manager, func(string) {}).ForProject(nil)
	if err != nil {
		t.Fatal(err)
	}
	if all.State.Kind != "none" || all.File != nil {
		t.Fatalf("ForProject(nil) = %#v, want global-only settings", all)
	}
}

func testProjectManager(t *testing.T) projectSettingsManager {
	t.Helper()
	return projectSettingsManager{settings: types.OrchSettings{}}
}
