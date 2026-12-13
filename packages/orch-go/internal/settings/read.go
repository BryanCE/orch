package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// backendIds are every backend id, the closed set a settings file's backend ids come from.
var backendIds = []types.BackendId{types.BackendIdHerdr, types.BackendIdTmux, types.BackendIdOrca, types.BackendIdHeadless, types.BackendIdHeld}

// providerIdIssue describes a rejected provider id: the value and the closed set.
type providerIdIssue struct {
	noun      string
	at        string
	found     string
	supported []string
}

// jsonOrUndefined is a value as JSON.stringify prints it, undefined for an absent one.
func jsonOrUndefined(value *schema.Value) string {
	if value == nil {
		return "undefined"
	}
	return string(schema.Encode(value))
}

// unknownProviderId describes a rejected provider id so the operator sees the value and the closed
// set, never a raw enum dump. `enabled.adapters[0]` and `defaults.adapter` both name one adapter.
func unknownProviderId(root *schema.Value, path []string) *providerIdIssue {
	if len(path) < 2 {
		return nil
	}
	key := path[1]
	var supported []string
	switch key {
	case "adapter", "adapters":
		for _, id := range types.ADAPTER_IDS {
			supported = append(supported, string(id))
		}
	case "backend", "backends":
		for _, id := range backendIds {
			supported = append(supported, string(id))
		}
	default:
		return nil
	}
	return &providerIdIssue{
		noun:      strings.TrimSuffix(key, "s"),
		at:        strings.Join(path, "."),
		found:     jsonOrUndefined(valueAtPath(root, path)),
		supported: supported,
	}
}

// invalidSettingsError is plain guidance naming the file, what is wrong, and the exact command that
// fixes it. A raw schema issue dump never reaches the operator.
func invalidSettingsError(file string, parsed *schema.Value, issues []schema.Issue) error {
	var root *schema.Value
	if parsed != nil && parsed.Kind == schema.Object {
		root = parsed
	}
	paths := make([][]string, len(issues))
	for index, issue := range issues {
		paths[index] = pathSteps(issue.Path())
	}
	for _, path := range paths {
		if len(path) > 0 && path[0] == SCHEMA_VERSION_KEY {
			return fmt.Errorf("%s: this settings file was written by an older orch (schemaVersion %s; this orch reads %d) and cannot be read.\nRun: orch setup", file, jsonOrUndefined(root.Get(SCHEMA_VERSION_KEY)), SETTINGS_SCHEMA)
		}
	}
	// The runtime is declared, never inferred: there is deliberately no default-on-read.
	for _, path := range paths {
		if len(path) > 0 && path[0] == "runtime" {
			accepted := make([]string, len(runtimes.OrchRuntimes))
			for index, runtime := range runtimes.OrchRuntimes {
				accepted[index] = string(runtime)
			}
			problem := `has no top-level "runtime" key, so orch does not know which JS runtime to run its harness shims under`
			if found := root.Get("runtime"); found != nil {
				problem = fmt.Sprintf("declares runtime %s, which is not a runtime orch supports", jsonOrUndefined(found))
			}
			return fmt.Errorf("%s: %s. Accepted values: %s.\nRun: orch setup", file, problem, strings.Join(accepted, ", "))
		}
	}
	for _, path := range paths {
		if provider := unknownProviderId(root, path); provider != nil {
			return fmt.Errorf("%s: %s: unknown %s %s - supported %ss: %s\nRun: orch setup", file, provider.at, provider.noun, provider.found, provider.noun, strings.Join(provider.supported, ", "))
		}
	}
	return fmt.Errorf("%s: this settings file has invalid values:\n%s\nFix those keys by hand, or re-record the file with: orch setup", file, schema.Pretty(issues))
}

// ParsedSettings are the declared settings, and the keys another build wrote that this build keeps but ignores.
type ParsedSettings struct {
	Settings types.SettingsFile
	// Output is the declared settings with their keys in the schema's order, empty lists and all.
	Output  *schema.Value
	Ignored []UnknownKey
}

// parseSettingsValue validates a raw settings root. Fails on a bad value or a misspelled key.
func parseSettingsValue(raw *schema.Value, file string) (ParsedSettings, error) {
	check := CheckSettingsKeys(raw)
	if !check.Result.Success {
		return ParsedSettings{}, invalidSettingsError(file, raw, check.Result.Issues)
	}
	if len(check.Typos) > 0 {
		named := make([]string, len(check.Typos))
		for index, typo := range check.Typos {
			named[index] = fmt.Sprintf("%s (did you mean %s?)", strings.Join(typo.Key.At, "."), typo.Meant)
		}
		return ParsedSettings{}, fmt.Errorf("%s: not a settings key: %s\nFix the key by hand, or run: orch settings", file, strings.Join(named, ", "))
	}
	return ParsedSettings{Settings: check.Result.Data, Output: check.Result.Output, Ignored: check.Ignored}, nil
}

// ParseSettingsRoot validates a raw settings root. file is only used in messages. Fails on a bad value or a misspelled key.
func ParseSettingsRoot(raw any, file string) (ParsedSettings, error) {
	encoded, err := json.Marshal(raw)
	if err != nil {
		return ParsedSettings{}, err
	}
	value, err := schema.Decode(encoded)
	if err != nil {
		return ParsedSettings{}, err
	}
	return parseSettingsValue(value, file)
}

// ParseSettingsText parses and validates settings text. file is only used in messages. Fails loudly on any defect.
func ParseSettingsText(text string, file string) (ParsedSettings, error) {
	var syntax any
	if err := json.Unmarshal([]byte(text), &syntax); err != nil {
		return ParsedSettings{}, fmt.Errorf("%s: expected valid JSON, found %s", file, util.ErrorMessage(err))
	}
	value, err := schema.Decode([]byte(text))
	if err != nil {
		return ParsedSettings{}, fmt.Errorf("%s: expected valid JSON, found %s", file, util.ErrorMessage(err))
	}
	return parseSettingsValue(value, file)
}

// ReadSettingsFile parses and schema-validates settings.json, or returns nil when the file is absent. Fails loudly on any defect.
func ReadSettingsFile(file string) (*types.SettingsFile, error) {
	text, err := readSettingsText(file)
	if err != nil {
		return nil, err
	}
	if text == nil {
		return nil, nil
	}
	parsed, err := ParseSettingsText(*text, file)
	if err != nil {
		return nil, err
	}
	return &parsed.Settings, nil
}

// ReapUnreadableSettings moves an unreadable settings.json aside so `orch setup` can re-record from
// scratch, and returns the backup path; nil when the file is absent or already readable. A file from
// an older schema is malformed data rather than something to migrate: setup reaps it. This is the
// one place that does so, and no ordinary command reaches it.
func ReapUnreadableSettings(orchDir types.OrchDir, suffix string) (*string, error) {
	file := string(SettingsPath(string(orchDir)))
	if _, err := os.Stat(file); err != nil {
		return nil, nil
	}
	if _, err := ReadSettingsFile(file); err == nil {
		return nil, nil
	}
	backup := file + "." + suffix
	if err := os.RemoveAll(backup); err != nil {
		return nil, err
	}
	if err := os.Rename(file, backup); err != nil {
		return nil, err
	}
	return &backup, nil
}

// enabledIds are the ids of one enabled set, or none.
func enabledIds(root types.SettingsFile, adapters bool) []string {
	if root.Enabled == nil {
		return nil
	}
	if adapters {
		return root.Enabled.Adapters
	}
	return root.Enabled.Backends
}

// RequireEnabledComposition rejects defaults outside the enabled sets: composition validation the pure
// schema cannot do. Unknown ids never reach here: the schema's enums are the closed provider sets.
func RequireEnabledComposition(file string, root types.SettingsFile) error {
	if root.Defaults == nil {
		return nil
	}
	for _, check := range []struct {
		noun    string
		chosen  *string
		enabled []string
	}{
		{"adapter", root.Defaults.Adapter, enabledIds(root, true)},
		{"backend", root.Defaults.Backend, enabledIds(root, false)},
	} {
		if check.chosen == nil || slices.Contains(check.enabled, *check.chosen) {
			continue
		}
		listed := strings.Join(check.enabled, ", ")
		if listed == "" {
			listed = "(none)"
		}
		return fmt.Errorf("%s: defaults.%s: \"%s\" is not an enabled %s - enabled: %s; re-run orch setup", file, check.noun, *check.chosen, check.noun, listed)
	}
	return nil
}

// settingsDefaultsRecord is the built-in settings as a record every caller may change.
func settingsDefaultsRecord() map[string]any {
	var defaults map[string]any
	if err := json.Unmarshal([]byte(orchd.SettingsDefaultsJSON), &defaults); err != nil {
		panic(err)
	}
	return defaults
}

// recordOf is a settings file as the record of the JSON it writes. A settings file is plain JSON values, so it always encodes.
func recordOf(root types.SettingsFile) map[string]any {
	encoded, err := json.Marshal(root)
	if err != nil {
		panic(err)
	}
	var stored map[string]any
	if err := json.Unmarshal(encoded, &stored); err != nil {
		panic(err)
	}
	return stored
}

// SettingsValues fills every settings section that has a built-in value, preserving user entries.
// The result holds every section except runtime and enabled, as the record of the JSON of OrchSettings.
// Each section lies over its defaults field by field: an absent field takes its default, and a stored
// field wins, null included, because a stored null is the user's own choice.
func SettingsValues(root types.SettingsFile) map[string]any {
	stored := recordOf(root)
	values := settingsDefaultsRecord()
	for key, section := range stored {
		if key == SCHEMA_VERSION_KEY || key == "runtime" || key == "enabled" {
			continue
		}
		defaultSection, defaulted := values[key].(map[string]any)
		storedSection, isSection := section.(map[string]any)
		if defaulted && isSection {
			for field, value := range storedSection {
				defaultSection[field] = value
			}
			continue
		}
		values[key] = section
	}
	withEmpty := func(section map[string]any, field string, empty any) {
		if _, held := section[field]; !held {
			section[field] = empty
		}
	}
	for key, empty := range map[string]any{"models": map[string]any{}, "hosts": map[string]any{}, "spaces": map[string]any{}, "notify": []any{}} {
		if _, held := values[key]; !held {
			values[key] = empty
		}
	}
	if section, ok := values["defaults"].(map[string]any); ok {
		withEmpty(section, "models", map[string]any{})
		withEmpty(section, "forms", map[string]any{})
		withEmpty(section, "extensions", map[string]any{})
	}
	if section, ok := values["fleet"].(map[string]any); ok {
		withEmpty(section, "max_agents_per_space", map[string]any{})
	}
	if section, ok := values["workers"].(map[string]any); ok {
		withEmpty(section, "allow_tools", []any{})
		withEmpty(section, "verify_commands", []any{})
	}
	if section, ok := values["models"].(map[string]any); ok {
		withEmpty(section, "allowed", map[string]any{})
		withEmpty(section, "preferred", map[string]any{})
	}
	return values
}

// SettingsFromFile turns a validated file root into the fully populated settings every reader uses.
func SettingsFromFile(file string, root types.SettingsFile) (types.OrchSettings, error) {
	if err := RequireEnabledComposition(file, root); err != nil {
		return types.OrchSettings{}, err
	}
	values := SettingsValues(root)
	runtime := ""
	if root.Runtime != nil {
		runtime = *root.Runtime
	}
	values["runtime"] = runtime
	values["enabled"] = map[string]any{
		"adapters": append([]string{}, enabledIds(root, true)...),
		"backends": append([]string{}, enabledIds(root, false)...),
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return types.OrchSettings{}, err
	}
	var settings types.OrchSettings
	if err := json.Unmarshal(encoded, &settings); err != nil {
		return types.OrchSettings{}, err
	}
	return settings, nil
}

// AllowedModelPatterns returns settings model-allowlist patterns, empty when the user set none.
func AllowedModelPatterns(settings types.OrchSettings, harness types.AdapterId) []string {
	patterns := settings.Models.Allowed[harness]
	recorded, ok := settings.Defaults.Models[harness]
	if !ok {
		return append([]string{}, patterns...)
	}
	return AllowlistWithDefault(patterns, &recorded)
}

// AllowlistWithDefault adds the harness's default model to an allowlist that excludes it.
func AllowlistWithDefault(patterns []string, recorded *string) []string {
	if recorded == nil || len(patterns) == 0 {
		return append([]string{}, patterns...)
	}
	bare := policy.SplitThinkingSuffix(*recorded).Bare
	if MatchesModelPattern(patterns, bare) {
		return append([]string{}, patterns...)
	}
	return append(append([]string{}, patterns...), bare)
}

// MatchesModelPattern reports whether one of the allowlist patterns matches the bare model.
func MatchesModelPattern(patterns []string, bareModel string) bool {
	for _, pattern := range patterns {
		glob := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, `.*`)
		matched, err := regexp.MatchString("^"+glob+"$", bareModel)
		if err == nil && matched {
			return true
		}
	}
	return false
}
