package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/fileschema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ProjectSettingsState describes what was found at a project's settings file.
type ProjectSettingsState = types.ProjectSettingsState

// ProjectSettingsFile is a project file as it is written: the install file's shape without its
// install-only keys, every key optional.
type ProjectSettingsFile = types.SettingsFile

// ManagedProjectSettings reads the project file through its manager and merges it over its install's settings.
func ManagedProjectSettings(manager types.SettingsManager, scope types.ProjectSettingsScope) (types.ProjectSettings, error) {
	return ProjectSettings(scope.Directory, scope.Install, func(string) (*string, error) {
		return manager.Text(), nil
	})
}

// ProjectFilePath returns the project's settings file, or nil when that path is the install file itself.
func ProjectFilePath(directory string, install types.SettingsManager) (*string, error) {
	settings, err := install.Current()
	if err != nil {
		return nil, err
	}
	projectPath := filepath.FromSlash(settings.Project.File)
	if !filepath.IsAbs(projectPath) {
		projectPath = filepath.Join(directory, projectPath)
	}
	file, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, err
	}
	installFile, err := filepath.Abs(string(install.File()))
	if err != nil {
		return nil, err
	}
	if file == installFile {
		return nil, nil
	}
	return &file, nil
}

// installOnlyKeysIn finds the install-only keys a raw project root holds, as dotted paths.
func installOnlyKeysIn(root map[string]any) []string {
	found := make([]string, 0)
	for key, value := range root {
		if IsInstallOnlyKey(key) {
			found = append(found, key)
			continue
		}
		inner, ok := value.(map[string]any)
		if !ok {
			continue
		}
		for innerKey := range inner {
			path := key + "." + innerKey
			if IsInstallOnlyKey(path) {
				found = append(found, path)
			}
		}
	}
	return found
}

// ParseProjectSettingsRoot validates a project file's root, the one check every read and every write of a project file passes.
func ParseProjectSettingsRoot(raw any, file string, installFile string) (ProjectSettingsFile, error) {
	if root, ok := raw.(map[string]any); ok {
		installOnly := installOnlyKeysIn(root)
		if len(installOnly) > 0 {
			keys := strings.Join(installOnly, ", ")
			singular := len(installOnly) == 1
			verb, pronoun := "are", "them"
			belongs := "They belong"
			if singular {
				verb, pronoun, belongs = "is", "it", "It belongs"
			}
			return ProjectSettingsFile{}, fmt.Errorf("%s: %s %s install-only, so a project file cannot set %s. %s in %s. The install-only keys: %s.", file, keys, verb, pronoun, belongs, installFile, strings.Join(INSTALL_ONLY_KEYS, ", "))
		}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return ProjectSettingsFile{}, err
	}
	output, err := fileschema.Project(encoded)
	if err != nil {
		var invalid *schema.Error
		if errors.As(err, &invalid) {
			return ProjectSettingsFile{}, fmt.Errorf("%s: this project settings file has invalid values:\n%s", file, schema.Pretty(invalid.Issues))
		}
		return ProjectSettingsFile{}, err
	}
	var parsed ProjectSettingsFile
	if err := json.Unmarshal(output, &parsed); err != nil {
		return ProjectSettingsFile{}, err
	}
	return parsed, nil
}

// ParseProjectSettingsText parses and validates a project file's text.
func ParseProjectSettingsText(text string, file string, installFile string) (ProjectSettingsFile, error) {
	var raw any
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return ProjectSettingsFile{}, fmt.Errorf("%s: expected valid JSON, found %s", file, util.ErrorMessage(err))
	}
	return ParseProjectSettingsRoot(raw, file, installFile)
}

// MergeProjectSettings merges a project file's keys over the install's settings.
func MergeProjectSettings(file string, install types.OrchSettings, project ProjectSettingsFile) (types.OrchSettings, error) {
	runtime := string(install.Runtime)
	enabled := &types.SettingsFileEnabled{Adapters: []string{}, Backends: []string{}}
	for _, adapter := range install.Enabled.Adapters {
		enabled.Adapters = append(enabled.Adapters, string(adapter))
	}
	for _, backend := range install.Enabled.Backends {
		enabled.Backends = append(enabled.Backends, string(backend))
	}
	composition := types.SettingsFile{Runtime: &runtime, Enabled: enabled, Defaults: project.Defaults}
	if err := RequireEnabledComposition(file, composition); err != nil {
		return types.OrchSettings{}, err
	}
	installJSON, err := json.Marshal(install)
	if err != nil {
		return types.OrchSettings{}, err
	}
	projectJSON, err := json.Marshal(project)
	if err != nil {
		return types.OrchSettings{}, err
	}
	var base map[string]json.RawMessage
	var overrides map[string]json.RawMessage
	if err := json.Unmarshal(installJSON, &base); err != nil {
		return types.OrchSettings{}, err
	}
	if err := json.Unmarshal(projectJSON, &overrides); err != nil {
		return types.OrchSettings{}, err
	}
	for key, override := range overrides {
		var baseSection map[string]json.RawMessage
		var projectSection map[string]json.RawMessage
		if err := json.Unmarshal(base[key], &baseSection); err == nil && baseSection != nil && json.Unmarshal(override, &projectSection) == nil && projectSection != nil {
			for field, value := range projectSection {
				baseSection[field] = value
			}
			merged, err := json.Marshal(baseSection)
			if err != nil {
				return types.OrchSettings{}, err
			}
			base[key] = merged
		} else {
			base[key] = override
		}
	}
	merged, err := json.Marshal(base)
	if err != nil {
		return types.OrchSettings{}, err
	}
	var settings types.OrchSettings
	if err := json.Unmarshal(merged, &settings); err != nil {
		return types.OrchSettings{}, err
	}
	return settings, nil
}

// InstallOnlySettings returns the install file alone, as a project with no file.
func InstallOnlySettings(install types.SettingsManager) (types.ProjectSettings, error) {
	current, err := install.Current()
	if err != nil {
		return types.ProjectSettings{}, err
	}
	return types.ProjectSettings{File: nil, State: types.ProjectSettingsState{Kind: "none"}, Settings: current}, nil
}

func readProjectFile(file string) (*string, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	text := string(data)
	return &text, nil
}

// ProjectSettingsFor reads a project's file now, without a cache, and merges it over the install's settings.
func ProjectSettings(directory string, install types.SettingsManager, read func(file string) (*string, error)) (types.ProjectSettings, error) {
	if read == nil {
		read = readProjectFile
	}
	base, err := install.Current()
	if err != nil {
		return types.ProjectSettings{}, err
	}
	file, err := ProjectFilePath(directory, install)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	if file == nil {
		return InstallOnlySettings(install)
	}
	held, readErr := read(*file)
	if readErr != nil {
		message := *file + ": " + util.ErrorMessage(readErr)
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "invalid", Message: &message}, Settings: base}, nil
	}
	if held == nil {
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "none"}, Settings: base}, nil
	}
	values, parseErr := ParseProjectSettingsText(*held, *file, string(install.File()))
	if parseErr != nil {
		message := util.ErrorMessage(parseErr)
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "invalid", Message: &message}, Settings: base}, nil
	}
	merged, mergeErr := MergeProjectSettings(*file, base, values)
	if mergeErr != nil {
		message := util.ErrorMessage(mergeErr)
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "invalid", Message: &message}, Settings: base}, nil
	}
	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	var valueMap map[string]json.RawMessage
	if err := json.Unmarshal(valuesJSON, &valueMap); err != nil {
		return types.ProjectSettings{}, err
	}
	return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "ok"}, Settings: merged, Values: valueMap}, nil
}

// SettingsForProjects returns the merged settings for a project, or the install settings when directory is nil.
func SettingsForProjects(install types.SettingsManager) func(*string) (types.ProjectSettings, error) {
	return func(directory *string) (types.ProjectSettings, error) {
		if directory == nil {
			return InstallOnlySettings(install)
		}
		return ProjectSettings(*directory, install, readProjectFile)
	}
}

// ValidProjectSettings returns the merged settings, or the invalid file's message as an error.
func ValidProjectSettings(project types.ProjectSettings) (types.OrchSettings, error) {
	if project.State.Kind == "invalid" {
		if project.State.Message == nil {
			return types.OrchSettings{}, errors.New("")
		}
		return types.OrchSettings{}, errors.New(*project.State.Message)
	}
	return project.Settings, nil
}
