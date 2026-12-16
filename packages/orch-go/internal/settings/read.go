package settings

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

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
		for _, id := range orchd.AdapterIdValues {
			supported = append(supported, string(id))
		}
	case "backend", "backends":
		for _, id := range orchd.BackendIdValues {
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

// runtimeError says the file declares no runtime, or one orch does not support, and lists the
// accepted ones.
func runtimeError(file string, root *schema.Value) error {
	runtimes := orchd.OrchRuntimeValues
	accepted := make([]string, len(runtimes))
	for index, runtime := range runtimes {
		accepted[index] = string(runtime)
	}
	problem := `has no top-level "runtime" key, so orch does not know which JS runtime to run its harness shims under`
	if found := root.Get("runtime"); found != nil {
		problem = fmt.Sprintf("declares runtime %s, which is not a runtime orch supports", jsonOrUndefined(found))
	}
	return fmt.Errorf("%s: %s. Accepted values: %s.\nRun: orch setup", file, problem, strings.Join(accepted, ", "))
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
		if len(path) > 0 && path[0] == schema_version_key {
			return fmt.Errorf("%s: this settings file was written by an older orch (schemaVersion %s; this orch reads %d) and cannot be read.\nRun: orch setup", file, jsonOrUndefined(root.Get(schema_version_key)), SETTINGS_SCHEMA)
		}
	}
	// The runtime is declared, never inferred: there is deliberately no default-on-read.
	if slices.ContainsFunc(paths, func(path []string) bool { return len(path) > 0 && path[0] == "runtime" }) {
		return runtimeError(file, root)
	}
	for _, path := range paths {
		if provider := unknownProviderId(root, path); provider != nil {
			return fmt.Errorf("%s: %s: unknown %s %s - supported %ss: %s\nRun: orch setup", file, provider.at, provider.noun, provider.found, provider.noun, strings.Join(provider.supported, ", "))
		}
	}
	return fmt.Errorf("%s: this settings file has invalid values:\n%s\nFix those keys by hand, or re-record the file with: orch setup", file, schema.Pretty(issues))
}

// parsedSettings are the declared settings, and the keys another build wrote that this build keeps but ignores.
type parsedSettings struct {
	Settings types.SettingsFile
	// Output is the declared settings with their keys in the schema's order, empty lists and all.
	Output  *schema.Value
	Ignored []unknownKey
}

// parseSettingsValue validates a raw settings root. Fails on a bad value or a misspelled key.
func parseSettingsValue(reg *Registry, raw *schema.Value, file string) (parsedSettings, error) {
	check, err := checkSettingsKeys(reg, raw)
	if err != nil {
		return parsedSettings{}, err
	}
	if !check.Result.Success {
		return parsedSettings{}, invalidSettingsError(file, raw, check.Result.Issues)
	}
	if len(check.Typos) > 0 {
		named := make([]string, len(check.Typos))
		for index, typo := range check.Typos {
			named[index] = fmt.Sprintf("%s (did you mean %s?)", strings.Join(typo.Key.At, "."), typo.Meant)
		}
		return parsedSettings{}, fmt.Errorf("%s: not a settings key: %s\nFix the key by hand, or run: orch settings", file, strings.Join(named, ", "))
	}
	return parsedSettings{Settings: check.Result.Data, Output: check.Result.Output, Ignored: check.Ignored}, nil
}

func validateSettingsJSON(text, file string) error {
	var value json.RawMessage
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		return fmt.Errorf("%s: expected valid JSON, found %s", file, err.Error())
	}
	return nil
}

// decodeSettingsText reads a settings file's text as a JSON tree. file is only used in messages.
func decodeSettingsText(text string, file string) (*schema.Value, error) {
	if err := validateSettingsJSON(text, file); err != nil {
		return nil, err
	}
	root, err := schema.Decode([]byte(text))
	if err != nil {
		return nil, fmt.Errorf("%s: expected valid JSON, found %s", file, err.Error())
	}
	return root, nil
}

// parseSettingsText parses and validates settings text. file is only used in messages. Fails loudly on any defect.
func parseSettingsText(reg *Registry, text string, file string) (parsedSettings, error) {
	root, err := decodeSettingsText(text, file)
	if err != nil {
		return parsedSettings{}, err
	}
	return parseSettingsValue(reg, root, file)
}

// ReadSettingsFile parses and schema-validates settings.json, or returns nil when the file is absent. Fails loudly on any defect.
func ReadSettingsFile(reg *Registry, file string) (*types.SettingsFile, error) {
	text, err := ReadProjectFile(file)
	if err != nil {
		return nil, err
	}
	if !text.Set {
		return nil, nil
	}
	parsed, err := parseSettingsText(reg, text.Value, file)
	if err != nil {
		return nil, err
	}
	return &parsed.Settings, nil
}

// ReapUnreadableSettings moves an unreadable settings.json aside so `orch setup` can re-record from
// scratch, and returns the backup path; absent when the file is absent or already readable. A file from
// an older schema is malformed data rather than something to migrate: setup reaps it. This is the
// one place that does so, and no ordinary command reaches it.
func ReapUnreadableSettings(reg *Registry, orchDir types.OrchDir, suffix string) (orchd.Optional[string], error) {
	file := string(SettingsPath(string(orchDir)))
	if _, err := os.Stat(file); err != nil {
		return orchd.Optional[string]{}, nil
	}
	if _, err := ReadSettingsFile(reg, file); err == nil {
		return orchd.Optional[string]{}, nil
	}
	backup := file + "." + suffix
	if err := os.RemoveAll(backup); err != nil {
		return orchd.Optional[string]{}, err
	}
	if err := util.ReplaceFile(file, backup); err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(backup), nil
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

// requireEnabledComposition rejects defaults outside the enabled sets: composition validation the pure
// schema cannot do. Unknown ids never reach here: the schema's enums are the closed provider sets.
func requireEnabledComposition(file string, root types.SettingsFile) error {
	if root.Defaults == nil {
		return nil
	}
	for _, check := range []struct {
		noun    string
		chosen  orchd.Optional[string]
		enabled []string
	}{
		{"adapter", root.Defaults.Adapter, enabledIds(root, true)},
		{"backend", root.Defaults.Backend, enabledIds(root, false)},
	} {
		if !check.chosen.Set || slices.Contains(check.enabled, check.chosen.Value) {
			continue
		}
		listed := strings.Join(check.enabled, ", ")
		if listed == "" {
			listed = "(none)"
		}
		return fmt.Errorf("%s: defaults.%s: \"%s\" is not an enabled %s - enabled: %s; re-run orch setup", file, check.noun, check.chosen.Value, check.noun, listed)
	}
	return nil
}

// settingsDefaultsValue is the built-in settings as an object every caller may change.
func settingsDefaultsValue() (*schema.Value, error) {
	defaults, err := schema.Decode([]byte(orchd.SettingsDefaultsJSON))
	if err != nil {
		return nil, fmt.Errorf("decode built-in settings defaults: %w", err)
	}
	return defaults, nil
}

// storedValue is a settings file as the JSON tree it writes.
func storedValue(root types.SettingsFile) (*schema.Value, error) {
	stored, err := writeJSONValue(root)
	if err != nil {
		return nil, fmt.Errorf("encode settings file: %w", err)
	}
	return stored, nil
}

// overlaySections lies each section of over onto base, field by field, except the skipped keys: a section that is
// an object on both sides keeps the base's other fields, and any other section replaces the base's.
func overlaySections(base, over *schema.Value, skipped []string) {
	for _, key := range over.Keys {
		if slices.Contains(skipped, key) {
			continue
		}
		section := over.Get(key)
		held := base.Get(key)
		if held != nil && held.Kind == schema.Object && section.Kind == schema.Object {
			for _, field := range section.Keys {
				held.Set(field, section.Get(field))
			}
			continue
		}
		base.Set(key, section)
	}
}

// settingsValues fills every settings section that has a built-in value, preserving user entries.
// The result holds every section except runtime and enabled, as the JSON tree of OrchSettings.
// Each section lies over its defaults field by field: an absent field takes its default, and a stored
// field wins, null included, because a stored null is the user's own choice.
func settingsValues(root types.SettingsFile) (*schema.Value, error) {
	stored, err := storedValue(root)
	if err != nil {
		return nil, err
	}
	values, err := settingsDefaultsValue()
	if err != nil {
		return nil, err
	}
	overlaySections(values, stored, []string{schema_version_key, "runtime", "enabled"})
	withEmptyField := func(section *schema.Value, field string, empty *schema.Value) {
		if section.Get(field) == nil {
			section.Set(field, empty)
		}
	}
	emptyList := func() *schema.Value { return &schema.Value{Kind: schema.Array} }
	for _, key := range []string{"models", "hosts", "spaces"} {
		withEmptyField(values, key, newObject())
	}
	withEmptyField(values, "notify", emptyList())
	withSection := func(key string, fields map[string]func() *schema.Value) {
		if section := values.Get(key); section != nil && section.Kind == schema.Object {
			for _, field := range slices.Sorted(maps.Keys(fields)) {
				withEmptyField(section, field, fields[field]())
			}
		}
	}
	withSection("defaults", map[string]func() *schema.Value{"models": newObject, "forms": newObject, "extensions": newObject})
	withSection("fleet", map[string]func() *schema.Value{"max_agents_per_space": newObject})
	withSection("workers", map[string]func() *schema.Value{"allow_tools": emptyList, "verify_commands": emptyList})
	withSection("models", map[string]func() *schema.Value{"allowed": newObject, "preferred": newObject})
	return values, nil
}

// SettingsFromFile turns a validated file root into the fully populated settings every reader uses.
func SettingsFromFile(file string, root types.SettingsFile) (types.OrchSettings, error) {
	values, err := settingsValues(root)
	if err != nil {
		return types.OrchSettings{}, err
	}
	runtime := ""
	if root.Runtime.Set {
		runtime = root.Runtime.Value
	}
	values.Set("runtime", textValue(runtime))
	enabled := newObject()
	enabled.Set("adapters", types.TextTree(enabledIds(root, true)))
	enabled.Set("backends", types.TextTree(enabledIds(root, false)))
	values.Set("enabled", enabled)
	return composedSettings(file, root, values)
}

// composedSettings decodes values as settings once the file's composition passes requireEnabledComposition.
func composedSettings(file string, composition types.SettingsFile, values *schema.Value) (types.OrchSettings, error) {
	if err := requireEnabledComposition(file, composition); err != nil {
		return types.OrchSettings{}, err
	}
	return orchjson.Decode[types.OrchSettings](schema.Encode(values))
}

// AllowedModelPatterns returns settings model-allowlist patterns, empty when the user set none.
func AllowedModelPatterns(settings types.OrchSettings, harness types.AdapterId) []string {
	patterns := settings.Models.Allowed[harness]
	recorded, ok := settings.Defaults.Models[harness]
	if !ok {
		return append([]string{}, patterns...)
	}
	return AllowlistWithDefault(patterns, orchd.Some(recorded))
}

// AllowlistWithDefault adds the harness's default model to an allowlist that excludes it.
func AllowlistWithDefault(patterns []string, recorded orchd.Optional[string]) []string {
	if !recorded.Set || len(patterns) == 0 {
		return append([]string{}, patterns...)
	}
	bare := policy.SplitThinkingSuffix(recorded.Value).Bare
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
