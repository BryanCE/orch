package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/fileschema"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// settingWriter writes one value to the setting it is declared for, through the manager. It returns
// the error a TypeScript writer would throw.
type settingWriter func(ctx context.Context, manager types.SettingsManager, value *schema.Value) error

// settingClearer clears one setting through the manager.
type settingClearer func(ctx context.Context, manager types.SettingsManager) error

// settingRow is one declared setting: its spec, and the error-returning writer and clearer behind the
// spec's Write and Clear. A read-only setting has no writer and no clearer.
type settingRow struct {
	spec  types.SettingSpec
	write settingWriter
	clear settingClearer
}

// settingDecl is one declared setting: its key, where it may live, and its one-line help.
type settingDecl struct {
	key   string
	scope types.SettingScope
	help  string
}

func choicesFor(key string, node JsonSchemaNode) ([]string, error) {
	if node.Enum == nil {
		return nil, fmt.Errorf("settings schema has no string choices for %s", key)
	}
	choices := make([]string, 0, len(node.Enum))
	for _, value := range node.Enum {
		if value == nil || value.Kind != schema.String {
			return nil, fmt.Errorf("settings schema has no string choices for %s", key)
		}
		choices = append(choices, value.Str)
	}
	return choices, nil
}

// isModelKey reports whether a dotted setting key holds model choices.
func isModelKey(key string) bool {
	switch key {
	case "defaults.models", "models.allowed", "models.preferred":
		return true
	}
	return false
}

// namedKind is the kind a key declares by name, because its schema shape alone does not say how to
// edit it. The bool is false when the key declares no name.
func namedKind(key string) (types.SettingKind, bool) {
	switch {
	case isModelKey(key):
		return types.SettingKind{Kind: types.SettingKindModels}, true
	case key == "workers.compact_at_tokens":
		return types.SettingKind{Kind: types.SettingKindCompaction}, true
	case key == "council.models":
		return types.SettingKind{Kind: types.SettingKindLineup}, true
	case key == APPEND_SYSTEM_KEY:
		return types.SettingKind{Kind: types.SettingKindPrompt}, true
	case key != "notify":
		return types.SettingKind{}, false
	}
	// Sinks are checked off a list; the ones that carry a value declare the field to ask for.
	fields := make(map[string]types.SettingField, len(notify_sink_field))
	for id, name := range notify_sink_field {
		fields[id] = types.SettingField{Name: name}
	}
	agentStates := orchd.AgentStateValues
	states := make([]string, 0, len(agentStates))
	for _, state := range agentStates {
		states = append(states, string(state))
	}
	return types.SettingKind{
		Kind:          types.SettingKindSinks,
		Choices:       NOTIFY_IDS,
		Fields:        fields,
		States:        states,
		DefaultStates: NOTIFY_DEFAULT_ON,
	}, true
}

func numberKind(node JsonSchemaNode) types.SettingKind {
	whole := node.Type != nil && *node.Type == "integer"
	least := node.Minimum
	if least == nil && whole && node.ExclusiveMinimum != nil {
		next := *node.ExclusiveMinimum + 1
		least = &next
	}
	kind := types.SettingKind{Kind: types.SettingKindNumber, Whole: &whole, Min: least, Max: node.Maximum}
	if node.Nullable {
		none := true
		kind.None = &none
	}
	return kind
}

func kindFor(key string) (types.SettingKind, error) {
	if named, ok := namedKind(key); ok {
		return named, nil
	}
	node, err := schemaNode(key)
	if err != nil {
		return types.SettingKind{}, err
	}
	if node.Enum != nil {
		choices, err := choicesFor(key, *node)
		if err != nil {
			return types.SettingKind{}, err
		}
		return types.SettingKind{Kind: types.SettingKindChoice, Choices: choices}, nil
	}
	nodeType := ""
	if node.Type != nil {
		nodeType = *node.Type
	}
	switch {
	case nodeType == "boolean":
		return types.SettingKind{Kind: types.SettingKindBoolean}, nil
	case nodeType == "integer" || nodeType == "number":
		return numberKind(*node), nil
	case nodeType == "array":
		if item := jsonSchemaNode(node.Items); item != nil && item.Enum != nil {
			choices, err := choicesFor(key, *item)
			if err != nil {
				return types.SettingKind{}, err
			}
			return types.SettingKind{Kind: types.SettingKindMulti, Choices: choices}, nil
		}
		return types.SettingKind{Kind: types.SettingKindList}, nil
	case nodeType == "string":
		return types.SettingKind{Kind: types.SettingKindText}, nil
	}
	return types.SettingKind{Kind: types.SettingKindList}, nil
}

// readSetting reads the setting at a dotted key as a value of its declared kind. The settings are validated
// against the schema the kind comes from, so a value of another kind is an absent one.
func readSetting(settings types.OrchSettings, key string, kind types.SettingKind) types.SettingValue {
	tree, err := writeJSONValue(settings)
	if err != nil {
		panic(err)
	}
	value, err := types.SettingValueOf(kind.Kind, valueAtPath(tree, strings.Split(key, ".")))
	if err != nil {
		return types.UnsetValue{}
	}
	return value
}

func writeDefaultAdapter(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.String || !shared.IsAdapterId(value.Str) {
		return errors.New("defaults.adapter must be a known adapter id")
	}
	return WriteSettingsDefault(ctx, manager, "adapter", value.Str)
}

func writeDefaultBackend(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.String || !shared.IsBackendId(value.Str) {
		return errors.New("defaults.backend must be a known backend id")
	}
	return WriteSettingsDefault(ctx, manager, "backend", value.Str)
}

// notifyEntry checks one picked sink against the schema that owns its shape.
func notifyEntry(candidate *schema.Value) (types.NotifyEntry, error) {
	if candidate.Kind != schema.Object {
		return types.NotifyEntry{}, fmt.Errorf("each notify sink is an object with an id; choose from %s", strings.Join(NOTIFY_IDS, ", "))
	}
	shown := "undefined"
	raw := candidate.Get("id")
	if raw != nil {
		shown = string(schema.Encode(raw))
	}
	if raw == nil || raw.Kind != schema.String || !slices.Contains(NOTIFY_IDS, raw.Str) {
		return types.NotifyEntry{}, fmt.Errorf("unknown notify sink %s; choose from %s", shown, strings.Join(NOTIFY_IDS, ", "))
	}
	id := raw.Str
	if field, hasField := notify_sink_field[id]; hasField {
		carried := candidate.Get(field)
		if carried == nil || carried.Kind == schema.Null || carried.Kind == schema.String && carried.Str == "" {
			return types.NotifyEntry{}, fmt.Errorf("the %s sink needs a %s", id, field)
		}
	}
	parsed, err := parseNotifyEntry(candidate)
	if err != nil {
		return types.NotifyEntry{}, fmt.Errorf("%s: %w", id, err)
	}
	return parsed, nil
}

// parseNotifyEntry checks one notify entry against the schema that owns its shape. The file schema
// is the one place the entry's shape is declared, so the entry is checked as the only item of the
// notify list of an otherwise minimal settings root, and only the issues under that item count.
func notifyEntryPath(path []schema.PathStep) bool {
	if len(path) < 2 {
		return false
	}
	switch key := path[0].(type) {
	case schema.PathKey:
		if key != "notify" {
			return false
		}
	case schema.PathIndex:
		return false
	}
	switch index := path[1].(type) {
	case schema.PathKey:
		return false
	case schema.PathIndex:
		return index == 0
	}
	return false
}

func parseNotifyEntry(candidate *schema.Value) (types.NotifyEntry, error) {
	root := newSettingsRoot()
	root.Set("runtime", textValue(string(orchd.OrchRuntimeValues[0])))
	root.Set("notify", &schema.Value{Kind: schema.Array, Items: []*schema.Value{candidate}})
	output, err := fileschema.Global(schema.Encode(root))
	if err != nil {
		var invalid *schema.Error
		if errors.As(err, &invalid) {
			for _, issue := range invalid.Issues {
				if notifyEntryPath(issue.Path()) {
					return types.NotifyEntry{}, errors.New(issue.Message())
				}
			}
			return types.NotifyEntry{}, errors.New("not a valid sink")
		}
		return types.NotifyEntry{}, err
	}
	var parsed struct {
		Notify []types.NotifyEntry `json:"notify"`
	}
	if err := json.Unmarshal(output, &parsed); err != nil {
		return types.NotifyEntry{}, err
	}
	if len(parsed.Notify) != 1 {
		return types.NotifyEntry{}, errors.New("not a valid sink")
	}
	return parsed.Notify[0], nil
}

func writeNotifySinks(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.Array {
		return errors.New("notify must be a list of sinks")
	}
	entries := make([]types.NotifyEntry, 0, len(value.Items))
	for _, candidate := range value.Items {
		entry, err := notifyEntry(candidate)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	return WriteNotifyEntries(ctx, manager, entries)
}

// WriteNotifyEntries persists whole notify entries - `orch settings notify add`'s writer, and this row's.
// A REPLACE: unchecking a sink and `notify remove` both have to be able to take one away, which setup's
// additive `writeSettingsNotify` cannot say.
func WriteNotifyEntries(ctx context.Context, manager types.SettingsManager, entries []types.NotifyEntry) error {
	copied := append([]types.NotifyEntry{}, entries...)
	value, err := orchjson.JsonValueFrom(copied)
	if err != nil {
		return err
	}
	return WriteSettingsValue(ctx, manager, "notify", value)
}

// writeAgentWritableSettings checks the allow list against the registry, so a typo fails here and never
// at an agent's write. The allow list itself and a read-only key are refused: neither is an agent's to change.
func writeAgentWritableSettings(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	keys, isList := types.TreeTexts(value)
	if !isList {
		return fmt.Errorf("%s must be a list of setting keys", policy.WritableSettingsKey)
	}
	for _, key := range keys {
		if refusal := policy.GuardSettingRefusal(key); refusal != nil {
			return errors.New(*refusal)
		}
		row, found := findSettingRow(key)
		if !found {
			return fmt.Errorf("%s: unknown setting %s", policy.WritableSettingsKey, writeJSONQuote(key))
		}
		if row.write == nil {
			return fmt.Errorf("%s: %s is read-only and cannot be allowed", policy.WritableSettingsKey, key)
		}
	}
	return writeSettingsField(ctx, manager, policy.WritableSettingsKey, types.TextTree(keys))
}

func writeSettingValue(ctx context.Context, manager types.SettingsManager, writer settingWriter, value types.SettingValue) error {
	tree, err := types.SettingValueTree(value)
	if err != nil {
		return err
	}
	return writer(ctx, manager, tree)
}

func writeAppendSystem(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.String {
		return errors.New(APPEND_SYSTEM_KEY + " takes a file path or the text of one entry")
	}
	return writeAppendSystemPrompt(ctx, manager, value.Str)
}

func writerFor(key string) settingWriter {
	switch key {
	case "defaults.adapter":
		return writeDefaultAdapter
	case "defaults.backend":
		return writeDefaultBackend
	case "notify":
		return writeNotifySinks
	case policy.WritableSettingsKey:
		return writeAgentWritableSettings
	case APPEND_SYSTEM_KEY:
		return writeAppendSystem
	}
	return nil
}

func clearerFor(key string) settingClearer {
	if key == APPEND_SYSTEM_KEY {
		return func(ctx context.Context, manager types.SettingsManager) error {
			_, err := ClearPromptEntries(ctx, manager)
			return err
		}
	}
	return nil
}

// buildSettingRow declares one setting. A writable setting gets the given writer and clearer, or the
// default ones that write and clear its own key.
func buildSettingRow(decl settingDecl, group string, writable bool, writer settingWriter, clearer settingClearer) (settingRow, error) {
	key := decl.key
	kind, err := kindFor(key)
	if err != nil {
		return settingRow{}, err
	}
	read := func(settings types.OrchSettings) types.SettingValue { return readSetting(settings, key, kind) }
	row := settingRow{spec: types.SettingSpec{Key: key, Group: group, Help: decl.help, Type: kind, Scope: decl.scope, Read: read}}
	if !writable {
		return row, nil
	}
	if writer == nil {
		writer = func(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
			return writeSettingsField(ctx, manager, key, value)
		}
	}
	if clearer == nil {
		clearer = func(ctx context.Context, manager types.SettingsManager) error {
			return clearSettingsValue(ctx, manager, key)
		}
	}
	row.write = writer
	row.clear = clearer
	row.spec.Write = func(manager types.SettingsManager, value types.SettingValue) error {
		return writeSettingValue(context.Background(), manager, writer, value)
	}
	row.spec.Clear = func(manager types.SettingsManager) error { return clearer(context.Background(), manager) }
	return row, nil
}

// isReadOnlyKey reports whether orch will not rewrite a declared setting: runtime names how orch itself
// is executed, so changing it from inside a running orch is not honourable.
func isReadOnlyKey(key string) bool {
	switch key {
	case "runtime":
		return true
	}
	return false
}

// SETTINGS_REGISTRY is every setting orch declares, in display order, with its one-line help. It is
// built once when the package loads: a declaration that cannot be built panics, as the TypeScript
// module throws when it loads.
var SETTINGS_REGISTRY []types.SettingSpec

// settingRows are the declared settings with the writers behind them, in the same order.
var settingRows []settingRow

// globalOnlyOrder names the global-only sections and fleet caps in the order the TypeScript registry lists them.
var globalOnlyOrder []string

func init() {
	var decls []settingDecl
	declareSettings(
		func(decl settingDecl) { decls = append(decls, decl) },
		func(name string) { globalOnlyOrder = append(globalOnlyOrder, name) },
	)
	rows := make([]settingRow, 0, len(decls))
	specs := make([]types.SettingSpec, 0, len(decls))
	for _, decl := range decls {
		group, _, _ := strings.Cut(decl.key, ".")
		row, err := buildSettingRow(decl, group, !isReadOnlyKey(decl.key), writerFor(decl.key), clearerFor(decl.key))
		if err != nil {
			panic(err)
		}
		rows = append(rows, row)
		specs = append(specs, row.spec)
	}
	settingRows = rows
	SETTINGS_REGISTRY = specs
}

// findSettingRow finds one declared setting, or reports that none is declared under the key.
func findSettingRow(key string) (settingRow, bool) {
	for _, row := range settingRows {
		if row.spec.Key == key {
			return row, true
		}
	}
	return settingRow{}, false
}

// GlobalOnlyKeys lists the global-only paths, in the order given. A section is global-only when every setting
// under it is; a name with a dot is global-only when its setting is and its section also has project settings.
func GlobalOnlyKeys(specs []types.SettingSpec, order []string) []string {
	total := map[string]int{}
	global := map[string]int{}
	for _, spec := range specs {
		section, _, _ := strings.Cut(spec.Key, ".")
		total[section]++
		if spec.Scope == types.SettingScopeGlobal {
			global[section]++
		}
	}
	keys := []string{}
	for _, name := range order {
		section, _, dotted := strings.Cut(name, ".")
		if !dotted && total[section] > 0 && global[section] == total[section] {
			keys = append(keys, name)
		} else if dotted && global[section] != total[section] && settingIsGlobal(specs, name) {
			keys = append(keys, name)
		}
	}
	return keys
}

// settingIsGlobal reports whether the setting declared under key is global-only.
func settingIsGlobal(specs []types.SettingSpec, key string) bool {
	for _, spec := range specs {
		if spec.Key == key {
			return spec.Scope == types.SettingScopeGlobal
		}
	}
	return false
}

// registeredRow finds one declared setting or fails with a plain settings error.
func registeredRow(key string) (settingRow, error) {
	row, found := findSettingRow(key)
	if !found {
		return settingRow{}, fmt.Errorf("unknown setting %s", writeJSONQuote(key))
	}
	return row, nil
}

// RegisteredSetting finds one declared setting or fails with a plain settings error.
func RegisteredSetting(key string) (types.SettingSpec, error) {
	row, err := registeredRow(key)
	if err != nil {
		return types.SettingSpec{}, err
	}
	return row.spec, nil
}

// WriteRegisteredSetting persists a value through the declaration that owns the setting.
func WriteRegisteredSetting(manager types.SettingsManager, key string, value types.SettingValue) error {
	row, err := registeredRow(key)
	if err != nil {
		return err
	}
	if row.write == nil {
		return fmt.Errorf("%s is read-only", key)
	}
	return writeSettingValue(context.Background(), manager, row.write, value)
}

// ClearRegisteredSetting clears a setting through its declaration: most keys leave settings.json so the
// next level wins. A read-only setting has no clear and is refused.
func ClearRegisteredSetting(manager types.SettingsManager, key string) error {
	row, err := registeredRow(key)
	if err != nil {
		return err
	}
	if row.clear == nil {
		return fmt.Errorf("%s is read-only", key)
	}
	return row.clear(context.Background(), manager)
}
