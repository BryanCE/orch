package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
	whole := node.Type.Set && node.Type.Value == "integer"
	least := node.Minimum
	if !least.Set && whole && node.ExclusiveMinimum.Set {
		next := node.ExclusiveMinimum.Value + 1
		least = orchd.Some(next)
	}
	kind := types.SettingKind{Kind: types.SettingKindNumber, Whole: orchd.Some(whole), Min: least, Max: node.Maximum}
	if node.Nullable {
		none := true
		kind.None = orchd.Some(none)
	}
	return kind
}

func (r *Registry) kindFor(key string) (types.SettingKind, error) {
	if named, ok := namedKind(key); ok {
		return named, nil
	}
	node, err := r.schemaNode(key)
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
	if node.Type.Set {
		nodeType = node.Type.Value
	}
	switch nodeType {
	case "boolean":
		return types.SettingKind{Kind: types.SettingKindBoolean}, nil
	case "integer", "number":
		return numberKind(*node), nil
	case "array":
		return r.arrayKind(key, *node)
	case "string":
		return types.SettingKind{Kind: types.SettingKindText}, nil
	}
	return types.SettingKind{Kind: types.SettingKindList}, nil
}

// arrayKind is a multiple choice when the array's items are an enum, else a free list.
func (r *Registry) arrayKind(key string, node JsonSchemaNode) (types.SettingKind, error) {
	item := r.jsonSchemaNode(node.Items)
	if item == nil || item.Enum == nil {
		return types.SettingKind{Kind: types.SettingKindList}, nil
	}
	choices, err := choicesFor(key, *item)
	if err != nil {
		return types.SettingKind{}, err
	}
	return types.SettingKind{Kind: types.SettingKindMulti, Choices: choices}, nil
}

// readSetting reads the setting at a dotted key as a value of its declared kind. The settings are validated
// against the schema the kind comes from, so a value of another kind is an absent one.
func readSetting(settings types.OrchSettings, key string, kind types.SettingKind) (types.SettingValue, error) {
	tree, err := writeJSONValue(settings)
	if err != nil {
		return nil, err
	}
	value, err := types.SettingValueOf(kind.Kind, valueAtPath(tree, strings.Split(key, ".")))
	if err != nil {
		return types.UnsetValue{}, nil
	}
	return value, nil
}

func (r *Registry) writeDefaultAdapter(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.String || !shared.IsAdapterId(value.Str) {
		return errors.New("defaults.adapter must be a known adapter id")
	}
	return WriteSettingsDefault(r, ctx, manager, "adapter", value.Str)
}

func (r *Registry) writeDefaultBackend(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.String || !shared.IsBackendId(value.Str) {
		return errors.New("defaults.backend must be a known backend id")
	}
	return WriteSettingsDefault(r, ctx, manager, "backend", value.Str)
}

// notifyEntry checks one picked sink against the schema that owns its shape.
func (r *Registry) notifyEntry(candidate *schema.Value) (types.NotifyEntry, error) {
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
	parsed, err := r.parseNotifyEntry(candidate)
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

func (r *Registry) parseNotifyEntry(candidate *schema.Value) (types.NotifyEntry, error) {
	root := newSettingsRoot()
	root.Set("runtime", textValue(string(orchd.OrchRuntimeValues[0])))
	root.Set("notify", &schema.Value{Kind: schema.Array, Items: []*schema.Value{candidate}})
	output, err := r.files.Global(schema.Encode(root))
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

func (r *Registry) writeNotifySinks(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.Array {
		return errors.New("notify must be a list of sinks")
	}
	entries := make([]types.NotifyEntry, 0, len(value.Items))
	for _, candidate := range value.Items {
		entry, err := r.notifyEntry(candidate)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	return WriteNotifyEntries(r, ctx, manager, entries)
}

// WriteNotifyEntries persists whole notify entries - `orch settings notify add`'s writer, and this row's.
// A REPLACE: unchecking a sink and `notify remove` both have to be able to take one away, which setup's
// additive `writeSettingsNotify` cannot say.
func WriteNotifyEntries(reg *Registry, ctx context.Context, manager types.SettingsManager, entries []types.NotifyEntry) error {
	copied := append([]types.NotifyEntry{}, entries...)
	value, err := orchjson.JsonValueFrom(copied)
	if err != nil {
		return err
	}
	return WriteSettingsValue(reg, ctx, manager, "notify", value)
}

// writeAgentWritableSettings checks the allow list against the registry, so a typo fails here and never
// at an agent's write. The allow list itself and a read-only key are refused: neither is an agent's to change.
func (r *Registry) writeAgentWritableSettings(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	keys, isList := types.TreeTexts(value)
	if !isList {
		return fmt.Errorf("%s must be a list of setting keys", policy.WritableSettingsKey)
	}
	for _, key := range keys {
		if refusal := policy.GuardSettingRefusal(key); refusal.Set {
			return errors.New(refusal.Value)
		}
		row, found := r.findSettingRow(key)
		if !found {
			return fmt.Errorf("%s: unknown setting %s", policy.WritableSettingsKey, writeJSONQuote(key))
		}
		if row.write == nil {
			return fmt.Errorf("%s: %s is read-only and cannot be allowed", policy.WritableSettingsKey, key)
		}
	}
	return writeSettingsField(r, ctx, manager, policy.WritableSettingsKey, types.TextTree(keys))
}

func writeSettingValue(ctx context.Context, manager types.SettingsManager, writer settingWriter, value types.SettingValue) error {
	tree, err := types.SettingValueTree(value)
	if err != nil {
		return err
	}
	return writer(ctx, manager, tree)
}

func (r *Registry) writeAppendSystem(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	if value.Kind != schema.String {
		return errors.New(APPEND_SYSTEM_KEY + " takes a file path or the text of one entry")
	}
	return writeAppendSystemPrompt(r, ctx, manager, value.Str)
}

func (r *Registry) writerFor(key string) settingWriter {
	switch key {
	case "defaults.adapter":
		return r.writeDefaultAdapter
	case "defaults.backend":
		return r.writeDefaultBackend
	case "notify":
		return r.writeNotifySinks
	case policy.WritableSettingsKey:
		return r.writeAgentWritableSettings
	case APPEND_SYSTEM_KEY:
		return r.writeAppendSystem
	}
	return nil
}

func (r *Registry) clearerFor(key string) settingClearer {
	if key == APPEND_SYSTEM_KEY {
		return func(ctx context.Context, manager types.SettingsManager) error {
			_, err := ClearPromptEntries(r, ctx, manager)
			return err
		}
	}
	return nil
}

// buildSettingRow declares one setting. A writable setting gets the given writer and clearer, or the
// default ones that write and clear its own key.
func (r *Registry) buildSettingRow(decl settingDecl, group string, writable bool, writer settingWriter, clearer settingClearer) (settingRow, error) {
	key := decl.key
	kind, err := r.kindFor(key)
	if err != nil {
		return settingRow{}, err
	}
	read := func(settings types.OrchSettings) (types.SettingValue, error) { return readSetting(settings, key, kind) }
	row := settingRow{spec: types.SettingSpec{Key: key, Group: group, Help: decl.help, Type: kind, Scope: decl.scope, Read: read}}
	if !writable {
		return row, nil
	}
	if writer == nil {
		writer = func(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
			return writeSettingsField(r, ctx, manager, key, value)
		}
	}
	if clearer == nil {
		clearer = func(ctx context.Context, manager types.SettingsManager) error {
			return clearSettingsValue(r, ctx, manager, key)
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

// Registry is the settings orch declares: the settings file schema, the defaults, and each setting with
// the writers behind it, in display order.
type Registry struct {
	settingsSchema  *schema.Value
	defs            *schema.Value
	defaults        types.TunedSettings
	timeouts        types.OrchSettingsTimeouts
	rows            []settingRow
	specs           []types.SettingSpec
	globalOnlyOrder []string
	files           fileschema.Files
}

// LoadRegistry decodes the embedded settings schema and defaults, and declares every setting. A
// declaration that cannot be built is an error.
func LoadRegistry() (*Registry, error) {
	document, err := schema.Decode(fileschema.SchemaJSON)
	if err != nil {
		return nil, fmt.Errorf("settings schema tree: cannot decode embedded settings schema: %w", err)
	}
	settingsSchema := document.Get("global")
	if settingsSchema == nil {
		return nil, errors.New("settings schema tree: embedded settings schema has no global schema")
	}
	files, err := fileschema.Load(document)
	if err != nil {
		return nil, err
	}
	reg := &Registry{settingsSchema: settingsSchema, defs: settingsSchema.Get("$defs"), files: files}
	if err := json.Unmarshal([]byte(orchd.SettingsDefaultsJSON), &reg.defaults); err != nil {
		return nil, err
	}
	var fromDefaults struct {
		Timeouts types.OrchSettingsTimeouts `json:"timeouts"`
	}
	if err := json.Unmarshal([]byte(orchd.SettingsDefaultsJSON), &fromDefaults); err != nil {
		return nil, err
	}
	reg.timeouts = fromDefaults.Timeouts
	var decls []settingDecl
	declareSettings(
		func(decl settingDecl) { decls = append(decls, decl) },
		func(name string) { reg.globalOnlyOrder = append(reg.globalOnlyOrder, name) },
	)
	for _, decl := range decls {
		group, _, _ := strings.Cut(decl.key, ".")
		row, err := reg.buildSettingRow(decl, group, !isReadOnlyKey(decl.key), reg.writerFor(decl.key), reg.clearerFor(decl.key))
		if err != nil {
			return nil, err
		}
		reg.rows = append(reg.rows, row)
		reg.specs = append(reg.specs, row.spec)
	}
	return reg, nil
}

// Specs is every declared setting, in display order.
func (r *Registry) Specs() []types.SettingSpec {
	return r.specs
}

// Defaults is the value of each setting a settings.json leaves out.
func (r *Registry) Defaults() types.TunedSettings {
	return r.defaults
}

// findSettingRow finds one declared setting, or reports that none is declared under the key.
func (r *Registry) findSettingRow(key string) (settingRow, bool) {
	for _, row := range r.rows {
		if row.spec.Key == key {
			return row, true
		}
	}
	return settingRow{}, false
}

// globalOnlyKeys lists the global-only paths, in the order given. A section is global-only when every setting
// under it is; a name with a dot is global-only when its setting is and its section also has project settings.
func globalOnlyKeys(specs []types.SettingSpec, order []string) []string {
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
func (r *Registry) registeredRow(key string) (settingRow, error) {
	row, found := r.findSettingRow(key)
	if !found {
		return settingRow{}, fmt.Errorf("unknown setting %s", writeJSONQuote(key))
	}
	return row, nil
}

// registeredSetting finds one declared setting or fails with a plain settings error.
func (r *Registry) registeredSetting(key string) (types.SettingSpec, error) {
	row, err := r.registeredRow(key)
	if err != nil {
		return types.SettingSpec{}, err
	}
	return row.spec, nil
}

// WriteRegisteredSetting persists a value through the declaration that owns the setting.
func (r *Registry) WriteRegisteredSetting(manager types.SettingsManager, key string, value types.SettingValue) error {
	row, err := r.registeredRow(key)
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
func (r *Registry) ClearRegisteredSetting(manager types.SettingsManager, key string) error {
	row, err := r.registeredRow(key)
	if err != nil {
		return err
	}
	if row.clear == nil {
		return fmt.Errorf("%s is read-only", key)
	}
	return row.clear(context.Background(), manager)
}
