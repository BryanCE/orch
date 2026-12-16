package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// projectSettingsFile is a project file as it is written: the global file's shape without its
// global-only keys, every key optional.
type projectSettingsFile = types.SettingsFile

// ManagedProjectSettings reads the project file through its manager and merges it over its global file's settings.
func ManagedProjectSettings(reg *Registry, manager types.SettingsManager, scope types.ProjectSettingsScope) (types.ProjectSettings, error) {
	return ProjectSettings(reg, scope.Directory, scope.Global, func(string) (orchd.Optional[string], error) {
		return manager.Text()
	})
}

// projectFilePath returns the project's settings file, or absent when that path is the global file itself.
func projectFilePath(directory string, global types.SettingsManager) (orchd.Optional[string], error) {
	settings, err := global.Current()
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	projectPath := filepath.FromSlash(settings.Project.File)
	if !filepath.IsAbs(projectPath) {
		projectPath = filepath.Join(directory, projectPath)
	}
	file, err := filepath.Abs(projectPath)
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	globalFile, err := filepath.Abs(string(global.File()))
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	if file == globalFile {
		return orchd.Optional[string]{}, nil
	}
	return orchd.Some(file), nil
}

// globalOnlyKeysIn finds the global-only keys a raw project root holds, as dotted paths.
func globalOnlyKeysIn(reg *Registry, root *schema.Value) []string {
	found := make([]string, 0)
	for _, key := range root.Keys {
		if reg.isGlobalOnlyKey(key) {
			found = append(found, key)
			continue
		}
		inner := root.Get(key)
		if inner.Kind != schema.Object {
			continue
		}
		for _, innerKey := range inner.Keys {
			path := key + "." + innerKey
			if reg.isGlobalOnlyKey(path) {
				found = append(found, path)
			}
		}
	}
	return found
}

// ParseProjectSettingsRoot validates a project file's root, the one check every read and every write of a project file passes.
func ParseProjectSettingsRoot(reg *Registry, raw *schema.Value, file string, globalFile string) (projectSettingsFile, error) {
	if raw.Kind == schema.Object {
		globalOnly := globalOnlyKeysIn(reg, raw)
		if len(globalOnly) > 0 {
			keys := strings.Join(globalOnly, ", ")
			singular := len(globalOnly) == 1
			verb, pronoun := "are", "them"
			belongs := "They belong"
			if singular {
				verb, pronoun, belongs = "is", "it", "It belongs"
			}
			return projectSettingsFile{}, fmt.Errorf("%s: %s %s global-only, so a project file cannot set %s. %s in %s. The global-only keys: %s.", file, keys, verb, pronoun, belongs, globalFile, strings.Join(GlobalOnlyKeys(reg.specs, reg.globalOnlyOrder), ", "))
		}
	}
	output, err := reg.files.Project(schema.Encode(raw))
	if err != nil {
		var invalid *schema.Error
		if errors.As(err, &invalid) {
			return projectSettingsFile{}, fmt.Errorf("%s: this project settings file has invalid values:\n%s", file, schema.Pretty(invalid.Issues))
		}
		return projectSettingsFile{}, err
	}
	return orchjson.Decode[projectSettingsFile](output)
}

// ParseProjectSettingsText parses and validates a project file's text.
func ParseProjectSettingsText(reg *Registry, text string, file string, globalFile string) (projectSettingsFile, error) {
	root, err := decodeSettingsText(text, file)
	if err != nil {
		return projectSettingsFile{}, err
	}
	return ParseProjectSettingsRoot(reg, root, file, globalFile)
}

// MergeProjectSettings merges a project file's keys over the global file's settings.
func MergeProjectSettings(file string, global types.OrchSettings, project projectSettingsFile) (types.OrchSettings, error) {
	runtime := string(global.Runtime)
	enabled := &types.SettingsFileEnabled{Adapters: []string{}, Backends: []string{}}
	for _, adapter := range global.Enabled.Adapters {
		enabled.Adapters = append(enabled.Adapters, string(adapter))
	}
	for _, backend := range global.Enabled.Backends {
		enabled.Backends = append(enabled.Backends, string(backend))
	}
	composition := types.SettingsFile{Runtime: orchd.Some(runtime), Enabled: enabled, Defaults: project.Defaults}
	base, err := writeJSONValue(global)
	if err != nil {
		return types.OrchSettings{}, err
	}
	stored, err := storedValue(project)
	if err != nil {
		return types.OrchSettings{}, err
	}
	overlaySections(base, stored, nil)
	return composedSettings(file, composition, base)
}

// GlobalOnlySettings returns the global file alone, as a project with no file.
func GlobalOnlySettings(global types.SettingsManager) (types.ProjectSettings, error) {
	current, err := global.Current()
	if err != nil {
		return types.ProjectSettings{}, err
	}
	return types.ProjectSettings{State: types.ProjectSettingsState{Kind: "none"}, Settings: current}, nil
}

// ProjectSettingsFor reads a project's file now, without a cache, and merges it over the global file's settings.
func ProjectSettings(reg *Registry, directory string, global types.SettingsManager, read func(file string) (orchd.Optional[string], error)) (types.ProjectSettings, error) {
	base, err := global.Current()
	if err != nil {
		return types.ProjectSettings{}, err
	}
	file, err := projectFilePath(directory, global)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	if !file.Set {
		return GlobalOnlySettings(global)
	}
	held, readErr := read(file.Value)
	if readErr != nil {
		message := file.Value + ": " + readErr.Error()
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "invalid", Message: orchd.Some(message)}, Settings: base}, nil
	}
	if !held.Set {
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "none"}, Settings: base}, nil
	}
	values, parseErr := ParseProjectSettingsText(reg, held.Value, file.Value, string(global.File()))
	if parseErr != nil {
		message := parseErr.Error()
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "invalid", Message: orchd.Some(message)}, Settings: base}, nil
	}
	merged, mergeErr := MergeProjectSettings(file.Value, base, values)
	if mergeErr != nil {
		message := mergeErr.Error()
		return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "invalid", Message: orchd.Some(message)}, Settings: base}, nil
	}
	valueMap := map[string]json.RawMessage{}
	stored, err := storedValue(values)
	if err != nil {
		return types.ProjectSettings{}, err
	}
	for _, key := range stored.Keys {
		valueMap[key] = json.RawMessage(schema.Encode(stored.Get(key)))
	}
	return types.ProjectSettings{File: file, State: types.ProjectSettingsState{Kind: "ok"}, Settings: merged, Values: valueMap}, nil
}

// ValidProjectSettings returns the merged settings, or the invalid file's message as an error.
func ValidProjectSettings(project types.ProjectSettings) (types.OrchSettings, error) {
	if project.State.Kind == "invalid" {
		if !project.State.Message.Set {
			return types.OrchSettings{}, errors.New("")
		}
		return types.OrchSettings{}, errors.New(project.State.Message.Value)
	}
	return project.Settings, nil
}
