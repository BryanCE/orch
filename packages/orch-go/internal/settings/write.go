package settings

import (
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"maps"
	"slices"
	"strings"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// settingsUpdater is what a settings write needs of a manager: the file it writes, the scope that
// names the schema a write is validated with, and the one text-level update under the storage lock.
type settingsUpdater interface {
	File() types.SettingsFilePath
	Scope() types.SettingsScope
	Update(ctx context.Context, mutate func(current orchd.Optional[string]) (string, error)) error
}

// writeJSONValue returns a value as the settings tree it encodes to.
func writeJSONValue[T any](candidate T) (*schema.Value, error) {
	encoded, err := orchjson.Stringify(candidate, false)
	if err != nil {
		return nil, err
	}
	return schema.Decode([]byte(encoded))
}

// writeFromRoot decodes a settings root into a settings file.
func writeFromRoot(root *schema.Value) (types.SettingsFile, error) {
	return orchjson.Decode[types.SettingsFile](schema.Encode(root))
}

// writeEncodeValue encodes a settings root the way the file holds it: JSON.stringify(value, null, 2) and a newline.
func writeEncodeValue(value *schema.Value) string {
	return string(schema.EncodeIndented(value, "  ")) + "\n"
}

// newObject is an empty JSON object.
func newObject() *schema.Value { return &schema.Value{Kind: schema.Object} }

func textValue(text string) *schema.Value { return &schema.Value{Kind: schema.String, Str: text} }

func boolValue(flag bool) *schema.Value { return &schema.Value{Kind: schema.Bool, Bool: flag} }

func numberValue(number float64) *schema.Value {
	return &schema.Value{Kind: schema.Number, Num: number}
}

func nullValue() *schema.Value { return &schema.Value{Kind: schema.Null} }

// listsValue is an object of string arrays, its keys in alphabetical order.
func listsValue(lists map[types.AdapterId][]string) *schema.Value {
	object := newObject()
	for _, name := range slices.Sorted(maps.Keys(lists)) {
		object.Set(string(name), types.TextTree(lists[name]))
	}
	return object
}

// writeSection returns a copy of the object held at key, empty when there is none.
func writeSection(root *schema.Value, key string) *schema.Value {
	if held := root.Get(key); held != nil && held.Kind == schema.Object {
		return cloneValue(held)
	}
	return newObject()
}

// writeWith returns a copy of the object with key set.
func writeWith(object *schema.Value, key string, field *schema.Value) *schema.Value {
	copied := cloneValue(object)
	copied.Set(key, field)
	return copied
}

// withoutEmptyLists drops the harnesses whose list is empty: for both model maps an empty list means the same
// thing as no entry, and recording `[]` leaves settings.json claiming a selection nobody made.
func withoutEmptyLists(lists map[types.AdapterId][]string) map[types.AdapterId][]string {
	kept := make(map[types.AdapterId][]string)
	for _, harness := range orchd.AdapterIdValues {
		if models := lists[harness]; len(models) > 0 {
			kept[harness] = models
		}
	}
	return kept
}
func writeModelPatterns(reg *Registry, ctx context.Context, manager types.SettingsManager, key string, patterns map[types.AdapterId][]string) error {
	return updateSettingsFile(reg, ctx, manager, func(root *schema.Value) (*schema.Value, error) {
		return writeWith(root, "models", writeWith(writeSection(root, "models"), key, listsValue(withoutEmptyLists(patterns)))), nil
	})
}

// WriteSettingsAllowedModels records which models each harness may launch, replacing any previous set.
func WriteSettingsAllowedModels(reg *Registry, ctx context.Context, settings types.SettingsManager, allowed map[types.AdapterId][]string) error {
	return writeModelPatterns(reg, ctx, settings, "allowed", allowed)
}

// WriteSettingsPreferredModels records the preferred quicklist each harness exposes to its native picker.
func WriteSettingsPreferredModels(reg *Registry, ctx context.Context, settings types.SettingsManager, preferred map[types.AdapterId][]string) error {
	return writeModelPatterns(reg, ctx, settings, "preferred", preferred)
}

// grownAllowlist is a harness's allowlist with its default model added, and whether adding it changed
// the list. A held value that is not a list is left alone.
func grownAllowlist(held, model *schema.Value) (*schema.Value, bool) {
	if held == nil || held.Kind != schema.Array {
		return nil, false
	}
	patterns := make([]string, 0, len(held.Items))
	for _, item := range held.Items {
		patterns = append(patterns, item.Str)
	}
	var recorded orchd.Optional[string]
	if model != nil && model.Kind == schema.String {
		recorded = orchd.Some(model.Str)
	}
	effective := AllowlistWithDefault(patterns, recorded)
	if len(effective) == len(patterns) {
		return nil, false
	}
	items := make([]*schema.Value, len(effective))
	for index, pattern := range effective {
		items[index] = &schema.Value{Kind: schema.String, Str: pattern}
	}
	return &schema.Value{Kind: schema.Array, Items: items}, true
}

// withDefaultsAllowed adds each harness's default model to its allowlist. An empty list already allows every model.
func withDefaultsAllowed(root *schema.Value) *schema.Value {
	allowed := root.Get("models").Get("allowed")
	if allowed == nil || allowed.Kind != schema.Object {
		return root
	}
	defaultModels := root.Get("defaults").Get("models")
	grown := map[string]*schema.Value{}
	for _, harness := range orchd.AdapterIdValues {
		name := string(harness)
		if list, isGrown := grownAllowlist(allowed.Get(name), defaultModels.Get(name)); isGrown {
			grown[name] = list
		}
	}
	if len(grown) == 0 {
		return root
	}
	copied := cloneValue(root)
	copiedAllowed := copied.Get("models").Get("allowed")
	for _, harness := range orchd.AdapterIdValues {
		if list, isGrown := grown[string(harness)]; isGrown {
			copiedAllowed.Set(string(harness), list)
		}
	}
	return copied
}

// serializeSettingsRoot validates and serializes a settings root for the storage layer to write; keys another build wrote stay.
func serializeSettingsRoot(reg *Registry, file string, candidate *schema.Value) (string, error) {
	parsed, err := parseSettingsValue(reg, candidate, file)
	if err != nil {
		return "", err
	}
	updated := withDefaultsAllowed(parsed.output)
	if err := requireEnabledComposition(file, parsed.settings); err != nil {
		return "", err
	}
	return writeEncodeValue(withKeys(updated, parsed.ignored)), nil
}

// writeProjectScopeOf returns the project scope a settings scope is, when it is one.
func writeProjectScopeOf(scope types.SettingsScope) (types.ProjectSettingsScope, bool) {
	switch value := scope.(type) {
	case types.ProjectSettingsScope:
		return value, true
	case *types.ProjectSettingsScope:
		if value != nil {
			return *value, true
		}
	case types.GlobalSettingsScope, types.ViewSettingsScope:
		return types.ProjectSettingsScope{}, false
	}
	return types.ProjectSettingsScope{}, false
}

// serializeProjectRoot validates and serializes a project file's root. A global-only key is refused by name.
// It writes the root as the write made it, not a typed copy of it: a typed copy drops every empty list and object.
func serializeProjectRoot(reg *Registry, file string, scope types.ProjectSettingsScope, candidate *schema.Value) (string, error) {
	if _, err := parseProjectSettingsRoot(reg, candidate, file, string(scope.Global.File())); err != nil {
		return "", err
	}
	return writeEncodeValue(writeWith(candidate, schema_version_key, numberValue(SETTINGS_SCHEMA))), nil
}

// settingsMutation turns the raw root a write starts from into the root it writes.
type settingsMutation func(root *schema.Value) (*schema.Value, error)

// writeObjectRoot reads a settings file's text as a JSON object.
func writeObjectRoot(file, text string) (*schema.Value, error) {
	root, err := schema.Decode([]byte(text))
	if err != nil {
		return nil, err
	}
	if root.Kind != schema.Object {
		return nil, fmt.Errorf("%s: settings root must be an object", file)
	}
	return root, nil
}

// newSettingsRoot is the root of a file that is not there yet: its schema version and nothing else.
func newSettingsRoot() *schema.Value {
	root := newObject()
	root.Set(schema_version_key, numberValue(SETTINGS_SCHEMA))
	return root
}

// updateSettingsFile applies one schema-validated mutation under the settings storage lock.
func updateSettingsFile(reg *Registry, ctx context.Context, settings settingsUpdater, mutate settingsMutation) error {
	file := string(settings.File())
	if scope, isProject := writeProjectScopeOf(settings.Scope()); isProject {
		globalFile := string(scope.Global.File())
		return settings.Update(ctx, func(current orchd.Optional[string]) (string, error) {
			root := newSettingsRoot()
			if current.Set {
				if _, err := parseProjectSettingsText(reg, current.Value, file, globalFile); err != nil {
					return "", err
				}
				// The record is the file as written, so an empty list or object already in it survives the write.
				var err error
				if root, err = writeObjectRoot(file, current.Value); err != nil {
					return "", err
				}
			}
			mutated, err := mutate(root)
			if err != nil {
				return "", err
			}
			return serializeProjectRoot(reg, file, scope, withoutEmptySections(mutated))
		})
	}
	return settings.Update(ctx, func(current orchd.Optional[string]) (string, error) {
		root := newSettingsRoot()
		var ignored []unknownKey
		if current.Set {
			parsed, err := parseSettingsText(reg, current.Value, file)
			if err != nil {
				return "", err
			}
			root = parsed.output
			ignored = parsed.ignored
		}
		mutated, err := mutate(cloneValue(root))
		if err != nil {
			return "", err
		}
		return serializeSettingsRoot(reg, file, withKeys(mutated, ignored))
	})
}

// withoutEmptySections returns a project root without its empty sections. An empty section overrides nothing, because the
// merge spreads it over the global file's, so a project file never keeps one.
func withoutEmptySections(root *schema.Value) *schema.Value {
	kept := cloneValue(root)
	for _, key := range root.Keys {
		if held := root.Get(key); held.Kind == schema.Object && len(held.Keys) == 0 {
			deleteKey(kept, key)
		}
	}
	return kept
}

// objectAt is the object at the end of a path of keys in root. With create, a missing step or a step that holds
// no object becomes an empty one; without it, nil stands for a path that is not there.
func objectAt(root *schema.Value, steps []string, create bool) *schema.Value {
	cursor := root
	for _, step := range steps {
		next := cursor.Get(step)
		if next == nil || next.Kind != schema.Object {
			if !create {
				return nil
			}
			next = newObject()
			cursor.Set(step, next)
		}
		cursor = next
	}
	return cursor
}

func setSettingsPath(root *schema.Value, segments []string, field *schema.Value) (*schema.Value, error) {
	if len(segments) == 0 {
		return nil, errors.New("settings key must not be empty")
	}
	candidate := cloneValue(root)
	objectAt(candidate, segments[:len(segments)-1], true).Set(segments[len(segments)-1], field)
	return candidate, nil
}

// WriteSettingsValue writes one schema setting through the same whole-file validator as every specialised writer.
func WriteSettingsValue[T any](reg *Registry, ctx context.Context, settings types.SettingsManager, key string, value T) error {
	field, err := writeJSONValue(value)
	if err != nil {
		return err
	}
	return writeSettingsField(reg, ctx, settings, key, field)
}

// writeSettingsField writes a JSON tree at a dotted key.
func writeSettingsField(reg *Registry, ctx context.Context, settings types.SettingsManager, key string, field *schema.Value) error {
	segments := strings.Split(key, ".")
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		return setSettingsPath(root, segments, field)
	})
}

func deleteSettingsPath(root *schema.Value, segments []string) (*schema.Value, error) {
	candidate := cloneValue(root)
	if len(segments) == 0 {
		return nil, errors.New("settings key must not be empty")
	}
	parents := segments[:len(segments)-1]
	if holder := objectAt(candidate, parents, false); holder != nil {
		deleteKey(holder, segments[len(segments)-1])
		pruneEmptyParents(candidate, parents)
	}
	return candidate, nil
}

// pruneEmptyParents removes each object on `path` that a delete left empty, deepest first. The root stays.
func pruneEmptyParents(root *schema.Value, path []string) {
	for depth := len(path); depth > 0; depth-- {
		parent := objectAt(root, path[:depth-1], false)
		if parent == nil {
			return
		}
		child := parent.Get(path[depth-1])
		if child == nil || child.Kind != schema.Object || len(child.Keys) > 0 {
			return
		}
		deleteKey(parent, path[depth-1])
	}
}

// objectPathValue is what a dotted path holds in a root, nil when a step is not an object key.
func objectPathValue(root *schema.Value, segments []string) *schema.Value {
	cursor := root
	for _, segment := range segments {
		if cursor == nil || cursor.Kind != schema.Object {
			return nil
		}
		cursor = cursor.Get(segment)
	}
	return cursor
}

// repairText returns the text a repair field holds, or an error naming what the repair lacks.
func repairText(repair types.SettingsRepair, name string, field orchd.Optional[string]) (string, error) {
	if !field.Set {
		return "", fmt.Errorf("settings repair %s has no %s", writeJSONQuote(string(repair.Kind)), name)
	}
	return field.Value, nil
}

func writeJSONQuote(text string) string {
	quoted, err := orchjson.Stringify(text, false)
	if err != nil {
		return `""`
	}
	return quoted
}

// ApplySettingsRepairs applies set, drop and rename repairs to a settings file's raw root, validating only after all
// are made, with the schema of the file it is: the global file's, or a project file's. A file
// that is not there starts empty.
func ApplySettingsRepairs(reg *Registry, ctx context.Context, settings settingsUpdater, repairs []types.SettingsRepair) error {
	// Choosing nothing writes nothing. Falling through to the validator would reject the very
	// file the person just decided to leave as it is, and report that decision as an error.
	if len(repairs) == 0 {
		return nil
	}
	file := string(settings.File())
	scope, isProject := writeProjectScopeOf(settings.Scope())
	return settings.Update(ctx, func(current orchd.Optional[string]) (string, error) {
		candidate := newSettingsRoot()
		if current.Set {
			var err error
			if candidate, err = writeObjectRoot(file, current.Value); err != nil {
				return "", err
			}
		}
		for _, repair := range repairs {
			var err error
			if candidate, err = applyRepair(candidate, repair); err != nil {
				return "", err
			}
		}
		if isProject {
			return serializeProjectRoot(reg, file, scope, withoutEmptySections(candidate))
		}
		return serializeSettingsRoot(reg, file, candidate)
	})
}

// renameRepair moves the value at the repair's from path to its to path, refusing to overwrite one.
func renameRepair(root *schema.Value, repair types.SettingsRepair) (*schema.Value, error) {
	from, err := repairText(repair, "from", repair.From)
	if err != nil {
		return nil, err
	}
	to, err := repairText(repair, "to", repair.To)
	if err != nil {
		return nil, err
	}
	source := objectPathValue(root, strings.Split(from, "."))
	if objectPathValue(root, strings.Split(to, ".")) != nil {
		return nil, fmt.Errorf("cannot rename %s to %s: destination already holds a value", writeJSONQuote(from), writeJSONQuote(to))
	}
	if source == nil {
		return root, nil
	}
	dropped, err := deleteSettingsPath(root, strings.Split(from, "."))
	if err != nil {
		return nil, err
	}
	return setSettingsPath(dropped, strings.Split(to, "."), source)
}

// applyRepair returns the root with one set, drop or rename repair made.
func applyRepair(root *schema.Value, repair types.SettingsRepair) (*schema.Value, error) {
	switch repair.Kind {
	case types.SettingsRepairRename:
		return renameRepair(root, repair)
	case types.SettingsRepairSet:
		path, err := repairText(repair, "path", repair.Path)
		if err != nil {
			return nil, err
		}
		field := nullValue()
		if len(repair.Value) > 0 {
			if field, err = schema.Decode(repair.Value); err != nil {
				return nil, err
			}
		}
		return setSettingsPath(root, strings.Split(path, "."), field)
	case types.SettingsRepairDrop:
		path, err := repairText(repair, "path", repair.Path)
		if err != nil {
			return nil, err
		}
		return deleteSettingsPath(root, strings.Split(path, "."))
	default:
		return nil, fmt.Errorf("unknown settings repair kind %s", writeJSONQuote(string(repair.Kind)))
	}
}

// clearSettingsValue removes one setting from settings.json so its default wins again, through the same
// whole-file validator as every write. Removing an absent key is a no-op, not an error.
func clearSettingsValue(reg *Registry, ctx context.Context, settings types.SettingsManager, key string) error {
	segments := strings.Split(key, ".")
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		return deleteSettingsPath(root, segments)
	})
}

// WriteSettingsRuntime records the declared JS runtime as the top-level `runtime` key. Idempotent: re-recording the
// same selection leaves the file byte-identical, and a different selection replaces the single
// scalar in place — the shape has no room to accumulate a second runtime entry.
func WriteSettingsRuntime(reg *Registry, ctx context.Context, settings types.SettingsManager, runtime runtime.OrchRuntime) error {
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		return writeWith(root, "runtime", textValue(string(runtime))), nil
	})
}

// WriteSettingsDefault upserts one string entry in the `defaults` section of settings.json. The key is
// `adapter`, with an adapter id as the value, or `backend`, with a backend id.
func WriteSettingsDefault(reg *Registry, ctx context.Context, settings types.SettingsManager, key string, value string) error {
	if key != "adapter" && key != "backend" {
		return fmt.Errorf("settings default key must be adapter or backend, found %s", writeJSONQuote(key))
	}
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		return writeWith(root, "defaults", writeWith(writeSection(root, "defaults"), key, textValue(value))), nil
	})
}

// WriteSettingsModels records the model each enabled harness launches on, replacing any previous set.
func WriteSettingsModels(reg *Registry, ctx context.Context, settings types.SettingsManager, models map[types.AdapterId]string) error {
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		recorded := newObject()
		for _, harness := range slices.Sorted(maps.Keys(models)) {
			recorded.Set(string(harness), textValue(models[harness]))
		}
		return writeWith(root, "defaults", writeWith(writeSection(root, "defaults"), "models", recorded)), nil
	})
}

// thinkingUpdate is what writeSettingsThinking records. Thinking is the level a launch uses
// when nothing overrides it. ByHarness holds a per-harness override: a nil entry clears that override
// and falls back to the global default, and a harness with no entry is left as it is.
type thinkingUpdate struct {
	Thinking  orchd.Optional[orchd.ThinkingLevel]
	ByHarness map[types.AdapterId]*types.ThinkingLevel
}

// writeSettingsThinking records the thinking effort a launch uses when nothing overrides it.
//
// Thinking is its OWN axis: it applies to any model and any harness, so it is never
// a suffix on a stored model id. `ByHarness` carries a
// per-harness override for a ladder that genuinely does not line up; a nil entry
// CLEARS that override and falls back to the global default.
func writeSettingsThinking(reg *Registry, ctx context.Context, settings types.SettingsManager, update thinkingUpdate) error {
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		defaults := writeSection(root, "defaults")
		current := writeSection(defaults, "thinking_by_harness")
		for _, harness := range orchd.AdapterIdValues {
			level, present := update.ByHarness[harness]
			if !present {
				continue
			}
			if level == nil {
				deleteKey(current, string(harness))
			} else {
				current.Set(string(harness), textValue(string(*level)))
			}
		}
		if update.Thinking.Set {
			defaults.Set("thinking", textValue(string(update.Thinking.Value)))
		}
		defaults.Set("thinking_by_harness", current)
		return writeWith(root, "defaults", defaults), nil
	})
}

// SkillsUpdate is the user's answer to "may orch install its skills?" and, when they named them,
// which store holds the files and which harness directories link into it. An unset store or a nil link is not named.
type SkillsUpdate struct {
	Install bool
	store   orchd.Optional[string]
	link    []string
}

// WriteSettingsSkills records the user's answer to "may orch install its skills?" and, when they named them,
// which store holds the files and which harness directories link into it.
func WriteSettingsSkills(reg *Registry, ctx context.Context, settings types.SettingsManager, skills SkillsUpdate) error {
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		recorded := root.Get("skills")
		store := reg.Defaults().Skills.Store
		if skills.store.Set {
			store = skills.store.Value
		} else if recordedStore := recorded.Get("store"); recordedStore != nil && recordedStore.Kind == schema.String {
			store = recordedStore.Str
		}
		link := reg.Defaults().Skills.Link
		if skills.link != nil {
			link = skills.link
		} else if recordedLink, isList := types.TreeTexts(recorded.Get("link")); isList {
			link = recordedLink
		}
		section := newObject()
		section.Set("install", boolValue(skills.Install))
		section.Set("store", textValue(store))
		section.Set("link", types.TextTree(link))
		return writeWith(root, "skills", section), nil
	})
}

// SettingsEnabled is the setup-enabled provider sets.
type SettingsEnabled struct {
	Adapters []types.AdapterId
	Backends []types.BackendId
}

// WriteSettingsEnabled records the setup-enabled provider sets in settings.json.
func WriteSettingsEnabled(reg *Registry, ctx context.Context, settings types.SettingsManager, enabled SettingsEnabled) error {
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		section := newObject()
		section.Set("adapters", types.TextTree(typedTexts(enabled.Adapters)))
		section.Set("backends", types.TextTree(typedTexts(enabled.Backends)))
		return writeWith(root, "enabled", section), nil
	})
}

func typedTexts[T ~string](ids []T) []string {
	texts := make([]string, len(ids))
	for index, id := range ids {
		texts[index] = string(id)
	}
	return texts
}

// WriteSettingsFullTree seeds the complete settings tree while preserving every value already present.
func WriteSettingsFullTree(reg *Registry, ctx context.Context, settings types.SettingsManager) error {
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		file, err := writeFromRoot(root)
		if err != nil {
			return nil, err
		}
		values, err := settingsValues(file)
		if err != nil {
			return nil, err
		}
		deleteKey(values, "runtime")
		deleteKey(values, "enabled")
		tree := cloneValue(root)
		if held := tree.Get("enabled"); held == nil || held.Kind == schema.Null {
			empty := newObject()
			empty.Set("adapters", types.TextTree(nil))
			empty.Set("backends", types.TextTree(nil))
			tree.Set("enabled", empty)
		}
		for _, key := range values.Keys {
			tree.Set(key, values.Get(key))
		}
		return tree, nil
	})
}

// WriteSettingsNotify upserts notifier entries into the settings.json `notify` array, keyed by sink id: an id
// already configured is replaced where it sits, a new one is appended. One sink id, one entry.
func WriteSettingsNotify(reg *Registry, ctx context.Context, settings types.SettingsManager, entries []types.NotifyEntry) error {
	written := map[types.NotifySinkId]*schema.Value{}
	for _, entry := range entries {
		encoded, err := writeJSONValue(entry)
		if err != nil {
			return err
		}
		written[entry.ID] = encoded
	}
	return updateSettingsFile(reg, ctx, settings, func(root *schema.Value) (*schema.Value, error) {
		upserted := &schema.Value{Kind: schema.Array}
		configured := map[types.NotifySinkId]bool{}
		if existing := root.Get("notify"); existing != nil && existing.Kind == schema.Array {
			for _, item := range existing.Items {
				id := types.NotifySinkId(item.Text("id"))
				configured[id] = true
				if replacement, isWritten := written[id]; isWritten {
					upserted.Items = append(upserted.Items, replacement)
					continue
				}
				upserted.Items = append(upserted.Items, item)
			}
		}
		for _, entry := range entries {
			if !configured[entry.ID] {
				upserted.Items = append(upserted.Items, written[entry.ID])
			}
		}
		return writeWith(root, "notify", upserted), nil
	})
}
