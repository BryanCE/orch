package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/fileschema"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// settingWriter writes one value to the setting it is declared for, through the manager. It returns
// the error a TypeScript writer would throw.
type settingWriter func(ctx context.Context, manager types.SettingsManager, value any) error

// settingClearer clears one setting through the manager.
type settingClearer func(ctx context.Context, manager types.SettingsManager) error

// settingRow is one declared setting: its spec, and the error-returning writer and clearer behind the
// spec's Write and Clear. A read-only setting has no writer and no clearer.
type settingRow struct {
	spec  types.SettingSpec
	write settingWriter
	clear settingClearer
}

// settingHelp is one declared setting's key and its one-line help, in display order.
type settingHelp struct {
	key  string
	help string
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

var modelKeys = []string{"defaults.models", "models.allowed", "models.preferred"}

// namedKind is the kind a key declares by name, because its schema shape alone does not say how to
// edit it. The bool is false when the key declares no name.
func namedKind(key string) (types.SettingKind, bool) {
	switch {
	case slices.Contains(modelKeys, key):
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
	fields := make(map[string]types.SettingField, len(NOTIFY_SINK_FIELD))
	for id, name := range NOTIFY_SINK_FIELD {
		fields[id] = types.SettingField{Name: name}
	}
	states := make([]string, 0, len(agentstate.AgentStates))
	for _, state := range agentstate.AgentStates {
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
	node, err := SchemaNode(key)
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

// readAt reads the value at a dotted key path. A missing segment reads as nil, the TypeScript undefined.
func readAt(settings types.OrchSettings, key string) any {
	// OrchSettings holds only JSON values, so a marshal failure is a bug in the settings type.
	root, err := orchjson.Reshape[any](settings)
	if err != nil {
		panic(err)
	}
	segments := strings.Split(key, ".")
	path := make([]any, 0, len(segments))
	for _, segment := range segments {
		path = append(path, segment)
	}
	return util.ValueAtPath(root, path)
}

// jsonShaped is value as the JSON it marshals to, the shape a settings writer reads: a typed Go value
// arrives as the maps and lists a settings file holds.
func jsonShaped(value any) (any, error) {
	return orchjson.Reshape[any](value)
}

// jsonText is a value as JSON text, the form the errors quote names in.
func jsonText(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(data)
}

func writeDefaultAdapter(ctx context.Context, manager types.SettingsManager, value any) error {
	text, ok := value.(string)
	if !ok || !shared.IsAdapterId(text) {
		return errors.New("defaults.adapter must be a known adapter id")
	}
	return WriteSettingsDefault(ctx, manager, "adapter", text)
}

func writeDefaultBackend(ctx context.Context, manager types.SettingsManager, value any) error {
	text, ok := value.(string)
	if !ok || !shared.IsBackendId(text) {
		return errors.New("defaults.backend must be a known backend id")
	}
	return WriteSettingsDefault(ctx, manager, "backend", text)
}

// notifyEntry checks one picked sink against the schema that owns its shape.
func notifyEntry(candidate any) (types.NotifyEntry, error) {
	record, ok := candidate.(map[string]any)
	if !ok {
		return types.NotifyEntry{}, fmt.Errorf("each notify sink is an object with an id; choose from %s", strings.Join(NOTIFY_IDS, ", "))
	}
	shown := "undefined"
	raw, present := record["id"]
	if present {
		shown = jsonText(raw)
	}
	id, isText := raw.(string)
	if !isText || !slices.Contains(NOTIFY_IDS, id) {
		return types.NotifyEntry{}, fmt.Errorf("unknown notify sink %s; choose from %s", shown, strings.Join(NOTIFY_IDS, ", "))
	}
	field, hasField := NOTIFY_SINK_FIELD[id]
	var carried any
	if hasField {
		carried = util.ValueAtPath(candidate, []any{field})
		if carried == nil || carried == "" {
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
func parseNotifyEntry(candidate any) (types.NotifyEntry, error) {
	root := map[string]any{
		SCHEMA_VERSION_KEY: SETTINGS_SCHEMA,
		"runtime":          string(runtimes.OrchRuntimes[0]),
		"notify":           []any{candidate},
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return types.NotifyEntry{}, err
	}
	output, err := fileschema.Install(encoded)
	if err != nil {
		var invalid *schema.Error
		if errors.As(err, &invalid) {
			for _, issue := range invalid.Issues {
				path := issue.Path()
				if len(path) >= 2 && path[0] == "notify" && path[1] == 0 {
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

func writeNotifySinks(ctx context.Context, manager types.SettingsManager, value any) error {
	list, ok := value.([]any)
	if !ok {
		return errors.New("notify must be a list of sinks")
	}
	entries := make([]types.NotifyEntry, 0, len(list))
	for _, candidate := range list {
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
	return WriteSettingsValue(ctx, manager, "notify", copied)
}

// writeAgentWritableSettings checks the allow list against the registry, so a typo fails here and never
// at an agent's write. The allow list itself and a read-only key are refused: neither is an agent's to change.
func writeAgentWritableSettings(ctx context.Context, manager types.SettingsManager, value any) error {
	list, ok := value.([]any)
	if !ok {
		return fmt.Errorf("%s must be a list of setting keys", policy.WritableSettingsKey)
	}
	keys := make([]string, 0, len(list))
	for _, entry := range list {
		key, isText := entry.(string)
		if !isText {
			return fmt.Errorf("%s must be a list of setting keys", policy.WritableSettingsKey)
		}
		keys = append(keys, key)
	}
	for _, key := range keys {
		if refusal := policy.GuardSettingRefusal(key); refusal != nil {
			return errors.New(*refusal)
		}
		row, found := findSettingRow(key)
		if !found {
			return fmt.Errorf("%s: unknown setting %s", policy.WritableSettingsKey, jsonText(key))
		}
		if row.write == nil {
			return fmt.Errorf("%s: %s is read-only and cannot be allowed", policy.WritableSettingsKey, key)
		}
	}
	return WriteSettingsValue(ctx, manager, policy.WritableSettingsKey, keys)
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
		return WriteAppendSystemPrompt
	}
	return nil
}

func readerFor(key string) func(types.OrchSettings) any {
	if key == "notify" {
		return func(settings types.OrchSettings) any { return settings.Notify }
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

// mustSettingOutcome panics on a failed write. The types.SettingSpec Write and Clear fields return
// nothing, so a direct call that fails panics rather than dropping the error. WriteRegisteredSetting
// and ClearRegisteredSetting return the error instead.
func mustSettingOutcome(err error) {
	if err != nil {
		panic(err)
	}
}

// buildSettingRow declares one setting. A writable setting gets the given writer and clearer, or the
// default ones that write and clear its own key.
func buildSettingRow(key, group, help string, writable bool, writer settingWriter, clearer settingClearer) (settingRow, error) {
	kind, err := kindFor(key)
	if err != nil {
		return settingRow{}, err
	}
	scope := "project"
	if IsInstallOnlyKey(key) {
		scope = "install"
	}
	read := readerFor(key)
	if read == nil {
		read = func(settings types.OrchSettings) any { return readAt(settings, key) }
	}
	row := settingRow{spec: types.SettingSpec{Key: key, Group: group, Help: help, Type: kind, Scope: scope, Read: read}}
	if !writable {
		return row, nil
	}
	if writer == nil {
		writer = func(ctx context.Context, manager types.SettingsManager, value any) error {
			return WriteSettingsValue(ctx, manager, key, value)
		}
	}
	if clearer == nil {
		clearer = func(ctx context.Context, manager types.SettingsManager) error {
			return ClearSettingsValue(ctx, manager, key)
		}
	}
	row.write = writer
	row.clear = clearer
	row.spec.Write = func(manager types.SettingsManager, value any) {
		mustSettingOutcome(writer(context.Background(), manager, value))
	}
	row.spec.Clear = func(manager types.SettingsManager) {
		mustSettingOutcome(clearer(context.Background(), manager))
	}
	return row, nil
}

// readOnlyKeys are the declared settings orch will not rewrite: runtime names how orch itself is
// executed, so changing it from inside a running orch is not honourable.
var readOnlyKeys = []string{"runtime"}

// SETTINGS_REGISTRY is every setting orch declares, in display order, with its one-line help. It is
// built once when the package loads: a declaration that cannot be built panics, as the TypeScript
// module throws when it loads.
var SETTINGS_REGISTRY []types.SettingSpec

// settingRows are the declared settings with the writers behind them, in the same order.
var settingRows []settingRow

func init() {
	helps := settingHelps
	rows := make([]settingRow, 0, len(helps))
	specs := make([]types.SettingSpec, 0, len(helps))
	for _, entry := range helps {
		group, _, _ := strings.Cut(entry.key, ".")
		row, err := buildSettingRow(entry.key, group, entry.help, !slices.Contains(readOnlyKeys, entry.key), writerFor(entry.key), clearerFor(entry.key))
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

// registeredRow finds one declared setting or fails with a plain settings error.
func registeredRow(key string) (settingRow, error) {
	row, found := findSettingRow(key)
	if !found {
		return settingRow{}, fmt.Errorf("unknown setting %s", jsonText(key))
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

// WriteRegisteredSetting persists a value through the declaration that owns the setting. The value is
// read as its JSON form, so a typed Go value and a value decoded from a file take the same path.
func WriteRegisteredSetting(manager types.SettingsManager, key string, value any) error {
	row, err := registeredRow(key)
	if err != nil {
		return err
	}
	if row.write == nil {
		return fmt.Errorf("%s is read-only", key)
	}
	shaped, err := jsonShaped(value)
	if err != nil {
		return err
	}
	return row.write(context.Background(), manager, shaped)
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
