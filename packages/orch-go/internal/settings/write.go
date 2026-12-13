package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/runtimes"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// SettingsUpdater is what a settings write needs of a manager: the file it writes, the scope that
// names the schema a write is validated with, and the one text-level update under the storage lock.
type SettingsUpdater interface {
	File() types.SettingsFilePath
	Scope() types.SettingsScope
	Update(ctx context.Context, mutate func(current *string) string) error
}

// settingsUpdateFailure carries a validation error out of a mutation. The manager's mutation
// returns text only, and a TypeScript throw inside it aborts the write, so a panic does too: it
// unwinds out of Update and writeUpdateText turns it back into the returned error.
type settingsUpdateFailure struct{ err error }

// writeUpdateText runs body under the manager's storage lock. An error from body aborts the write.
func writeUpdateText(ctx context.Context, settings SettingsUpdater, body func(current *string) (string, error)) (err error) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		failure, ok := recovered.(settingsUpdateFailure)
		if !ok {
			panic(recovered)
		}
		err = failure.err
	}()
	return settings.Update(ctx, func(current *string) string {
		text, bodyErr := body(current)
		if bodyErr != nil {
			panic(settingsUpdateFailure{err: bodyErr})
		}
		return text
	})
}

// writeEncodeCompact encodes a value as JSON the way JSON.stringify does: no HTML escaping, no newline.
func writeEncodeCompact(value any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}

// writeEncodeIndented encodes a value as JSON.stringify(value, null, 2) + "\n" does.
func writeEncodeIndented(value any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

// writeJSONShape returns value as json.Unmarshal decodes it into an any: maps, slices, strings, float64, bools and nil.
func writeJSONShape(value any) (any, error) {
	encoded, err := writeEncodeCompact(value)
	if err != nil {
		return nil, err
	}
	var shaped any
	if err := json.Unmarshal([]byte(encoded), &shaped); err != nil {
		return nil, err
	}
	return shaped, nil
}

// writeToRecord returns a JSON object value as a generic record.
func writeToRecord(value any) (map[string]any, error) {
	shaped, err := writeJSONShape(value)
	if err != nil {
		return nil, err
	}
	record, ok := shaped.(map[string]any)
	if !ok {
		return nil, errors.New("settings root must be an object")
	}
	return record, nil
}

// writeFromRecord decodes a generic record into a settings file.
func writeFromRecord(record map[string]any) (types.SettingsFile, error) {
	encoded, err := writeEncodeCompact(record)
	if err != nil {
		return types.SettingsFile{}, err
	}
	var file types.SettingsFile
	if err := json.Unmarshal([]byte(encoded), &file); err != nil {
		return types.SettingsFile{}, err
	}
	return file, nil
}

// writeWithKeys puts the keys another build wrote back into a record, where their parent still exists.
func writeWithKeys(record map[string]any, keys []UnknownKey) (*schema.Value, error) {
	encoded, err := writeEncodeCompact(record)
	if err != nil {
		return nil, err
	}
	value, err := schema.Decode([]byte(encoded))
	if err != nil {
		return nil, err
	}
	return WithKeys(value, keys), nil
}

// writeEncodeValue encodes a settings root the way the file holds it: JSON.stringify(value, null, 2) and a newline.
func writeEncodeValue(value *schema.Value) string {
	return string(schema.EncodeIndented(value, "  ")) + "\n"
}

func writeAsRecord(value any) map[string]any {
	record, _ := value.(map[string]any)
	return record
}

// writeStringList reads a JSON array of strings.
func writeStringList(value any) ([]string, bool) {
	switch list := value.(type) {
	case []string:
		return list, true
	case []any:
		items := make([]string, 0, len(list))
		for _, item := range list {
			text, ok := item.(string)
			if !ok {
				return nil, false
			}
			items = append(items, text)
		}
		return items, true
	}
	return nil, false
}

// writeSection returns a copy of the record held at key, empty when there is none.
func writeSection(root map[string]any, key string) map[string]any {
	return writeCopyRecord(writeAsRecord(root[key]))
}

// writeWith returns a copy of the record with key set.
func writeWith(record map[string]any, key string, value any) map[string]any {
	copied := writeCopyRecord(record)
	copied[key] = value
	return copied
}

// withoutEmptyLists drops the harnesses whose list is empty: for both model maps an empty list means the same
// thing as no entry, and recording `[]` leaves settings.json claiming a selection nobody made.
func withoutEmptyLists(lists map[types.AdapterId][]string) map[types.AdapterId][]string {
	kept := map[types.AdapterId][]string{}
	for _, harness := range types.ADAPTER_IDS {
		if models := lists[harness]; len(models) > 0 {
			kept[harness] = models
		}
	}
	return kept
}

// WriteSettingsAllowedModels records which models each harness may launch, replacing any previous set.
func WriteSettingsAllowedModels(ctx context.Context, settings types.SettingsManager, allowed map[types.AdapterId][]string) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return writeWith(root, "models", writeWith(writeSection(root, "models"), "allowed", withoutEmptyLists(allowed))), nil
	})
}

// WriteSettingsPreferredModels records the preferred quicklist each harness exposes to its native picker.
func WriteSettingsPreferredModels(ctx context.Context, settings types.SettingsManager, preferred map[types.AdapterId][]string) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return writeWith(root, "models", writeWith(writeSection(root, "models"), "preferred", withoutEmptyLists(preferred))), nil
	})
}

// withDefaultsAllowed adds each harness's default model to its allowlist. An empty list already allows every model.
func withDefaultsAllowed(root *schema.Value) *schema.Value {
	allowed := root.Get("models").Get("allowed")
	if allowed == nil || allowed.Kind != schema.Object {
		return root
	}
	defaultModels := root.Get("defaults").Get("models")
	grown := map[string]*schema.Value{}
	for _, harness := range types.ADAPTER_IDS {
		name := string(harness)
		held := allowed.Get(name)
		if held == nil || held.Kind != schema.Array {
			continue
		}
		patterns := make([]string, 0, len(held.Items))
		for _, item := range held.Items {
			patterns = append(patterns, item.Str)
		}
		var recorded *string
		if model := defaultModels.Get(name); model != nil && model.Kind == schema.String {
			text := model.Str
			recorded = &text
		}
		effective := AllowlistWithDefault(patterns, recorded)
		if len(effective) == len(patterns) {
			continue
		}
		items := make([]*schema.Value, len(effective))
		for index, pattern := range effective {
			items[index] = &schema.Value{Kind: schema.String, Str: pattern}
		}
		grown[name] = &schema.Value{Kind: schema.Array, Items: items}
	}
	if len(grown) == 0 {
		return root
	}
	copied := cloneValue(root)
	copiedAllowed := copied.Get("models").Get("allowed")
	for _, harness := range types.ADAPTER_IDS {
		if list, isGrown := grown[string(harness)]; isGrown {
			copiedAllowed.Set(string(harness), list)
		}
	}
	return copied
}

// serializeSettingsRoot validates and serializes a settings root for the storage layer to write; keys another build wrote stay.
func serializeSettingsRoot(file string, candidate any) (string, error) {
	shaped, err := writeJSONShape(candidate)
	if err != nil {
		return "", err
	}
	parsed, err := ParseSettingsRoot(shaped, file)
	if err != nil {
		return "", err
	}
	updated := withDefaultsAllowed(parsed.Output)
	if err := RequireEnabledComposition(file, parsed.Settings); err != nil {
		return "", err
	}
	return writeEncodeValue(WithKeys(updated, parsed.Ignored)), nil
}

// writeOrderedField is one key of a JSON object with its encoded value.
type writeOrderedField struct {
	key   string
	value json.RawMessage
}

// writeOrderedObject is a JSON object that encodes its keys in the order it holds them.
type writeOrderedObject []writeOrderedField

// MarshalJSON encodes the object with its keys in order.
func (object writeOrderedObject) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteByte('{')
	for index, field := range object {
		if index > 0 {
			buffer.WriteByte(',')
		}
		key, err := writeEncodeCompact(field.key)
		if err != nil {
			return nil, err
		}
		buffer.WriteString(key)
		buffer.WriteByte(':')
		buffer.Write(field.value)
	}
	buffer.WriteByte('}')
	return buffer.Bytes(), nil
}

// writeDecodeOrdered reads the top level of a JSON object, keeping its key order.
func writeDecodeOrdered(encoded string) (writeOrderedObject, error) {
	decoder := json.NewDecoder(strings.NewReader(encoded))
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if delimiter, ok := token.(json.Delim); !ok || delimiter != '{' {
		return nil, errors.New("settings root must be an object")
	}
	object := writeOrderedObject{}
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, _ := keyToken.(string)
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, err
		}
		object = append(object, writeOrderedField{key: key, value: raw})
	}
	return object, nil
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
	}
	return types.ProjectSettingsScope{}, false
}

// serializeProjectRoot validates and serializes a project file's root. An install-only key is refused by name.
func serializeProjectRoot(file string, scope types.ProjectSettingsScope, candidate any) (string, error) {
	shaped, err := writeJSONShape(candidate)
	if err != nil {
		return "", err
	}
	parsed, err := ParseProjectSettingsRoot(shaped, file, string(scope.Install.File()))
	if err != nil {
		return "", err
	}
	encoded, err := writeEncodeCompact(parsed)
	if err != nil {
		return "", err
	}
	object, err := writeDecodeOrdered(encoded)
	if err != nil {
		return "", err
	}
	version, err := writeEncodeCompact(SETTINGS_SCHEMA)
	if err != nil {
		return "", err
	}
	replaced := false
	for index := range object {
		if object[index].key == SCHEMA_VERSION_KEY {
			object[index].value = json.RawMessage(version)
			replaced = true
		}
	}
	if !replaced {
		object = append(object, writeOrderedField{key: SCHEMA_VERSION_KEY, value: json.RawMessage(version)})
	}
	return writeEncodeIndented(object)
}

// settingsMutation turns the raw root a write starts from into the root it writes.
type settingsMutation func(root map[string]any) (map[string]any, error)

// updateSettingsFile applies one schema-validated mutation under the settings storage lock.
func updateSettingsFile(ctx context.Context, settings SettingsUpdater, mutate settingsMutation) error {
	file := string(settings.File())
	if scope, isProject := writeProjectScopeOf(settings.Scope()); isProject {
		installFile := string(scope.Install.File())
		return writeUpdateText(ctx, settings, func(current *string) (string, error) {
			var root map[string]any
			if current == nil {
				root = map[string]any{SCHEMA_VERSION_KEY: SETTINGS_SCHEMA}
			} else {
				parsed, err := ParseProjectSettingsText(*current, file, installFile)
				if err != nil {
					return "", err
				}
				if root, err = writeToRecord(parsed); err != nil {
					return "", err
				}
			}
			mutated, err := mutate(root)
			if err != nil {
				return "", err
			}
			return serializeProjectRoot(file, scope, withoutEmptySections(mutated))
		})
	}
	return writeUpdateText(ctx, settings, func(current *string) (string, error) {
		root := map[string]any{SCHEMA_VERSION_KEY: SETTINGS_SCHEMA}
		var ignored []UnknownKey
		if current != nil {
			parsed, err := ParseSettingsText(*current, file)
			if err != nil {
				return "", err
			}
			if root, err = writeToRecord(parsed.Output); err != nil {
				return "", err
			}
			ignored = parsed.Ignored
		}
		mutated, err := mutate(root)
		if err != nil {
			return "", err
		}
		if len(ignored) == 0 {
			return serializeSettingsRoot(file, mutated)
		}
		kept, err := writeWithKeys(mutated, ignored)
		if err != nil {
			return "", err
		}
		return serializeSettingsRoot(file, kept)
	})
}

// withoutEmptySections returns a project root without its empty sections. An empty section overrides nothing, because the
// merge spreads it over the install's, so a project file never keeps one.
func withoutEmptySections(root map[string]any) map[string]any {
	kept := map[string]any{}
	for key, value := range root {
		if held, isRecord := value.(map[string]any); isRecord && len(held) == 0 {
			continue
		}
		kept[key] = value
	}
	return kept
}

func writeCopyRecord(root map[string]any) map[string]any {
	copied := make(map[string]any, len(root))
	for key, value := range root {
		copied[key] = value
	}
	return copied
}

// copiedSettingsPath is a copy of a root and the copy of the object at the end of a path, nil when the path is not there.
type copiedSettingsPath struct {
	candidate map[string]any
	cursor    map[string]any
}

// copySettingsPath copies the root and each existing object along a dotted path.
func copySettingsPath(root map[string]any, segments []string, createMissing bool) copiedSettingsPath {
	candidate := writeCopyRecord(root)
	cursor := candidate
	if len(segments) == 0 {
		return copiedSettingsPath{candidate: candidate, cursor: cursor}
	}
	for _, segment := range segments[:len(segments)-1] {
		existing := cursor[segment]
		existingRecord, isRecord := existing.(map[string]any)
		if !isRecord && !createMissing {
			return copiedSettingsPath{candidate: candidate}
		}
		next := map[string]any{}
		if isRecord {
			next = writeCopyRecord(existingRecord)
		}
		cursor[segment] = next
		cursor = next
	}
	return copiedSettingsPath{candidate: candidate, cursor: cursor}
}

func setSettingsPathRecord(root map[string]any, segments []string, value any) (map[string]any, error) {
	if len(segments) == 0 {
		return nil, errors.New("settings key must not be empty")
	}
	copied := copySettingsPath(root, segments, true)
	if copied.cursor == nil {
		return nil, errors.New("settings key must not be empty")
	}
	copied.cursor[segments[len(segments)-1]] = value
	return copied.candidate, nil
}

func setSettingsPath(root map[string]any, segments []string, value any) (map[string]any, error) {
	return setSettingsPathRecord(root, segments, value)
}

// WriteSettingsValue writes one schema setting through the same whole-file validator as every specialised writer.
func WriteSettingsValue(ctx context.Context, settings types.SettingsManager, key string, value any) error {
	segments := strings.Split(key, ".")
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return setSettingsPath(root, segments, value)
	})
}

func deleteSettingsPathRecord(root map[string]any, segments []string) (map[string]any, error) {
	copied := copySettingsPath(root, segments, false)
	if copied.cursor == nil {
		return copied.candidate, nil
	}
	if len(segments) == 0 {
		return nil, errors.New("settings key must not be empty")
	}
	delete(copied.cursor, segments[len(segments)-1])
	pruneEmptyParents(copied.candidate, segments[:len(segments)-1])
	return copied.candidate, nil
}

// pruneEmptyParents removes each object on `path` that a delete left empty, deepest first. The root stays.
func pruneEmptyParents(root map[string]any, path []string) {
	for depth := len(path); depth > 0; depth-- {
		parentPath := make([]any, 0, depth-1)
		for _, segment := range path[:depth-1] {
			parentPath = append(parentPath, segment)
		}
		parent, isRecord := util.ValueAtPath(root, parentPath).(map[string]any)
		if !isRecord {
			return
		}
		child, isChildRecord := parent[path[depth-1]].(map[string]any)
		if !isChildRecord || len(child) > 0 {
			return
		}
		delete(parent, path[depth-1])
	}
}

func deleteSettingsPath(root map[string]any, segments []string) (map[string]any, error) {
	return deleteSettingsPathRecord(root, segments)
}

// settingsPathValue is what a dotted path holds in a root: whether it is there, and the value.
type settingsPathValue struct {
	found bool
	value any
}

func writeLookupSettingsPath(root any, segments []string) settingsPathValue {
	cursor := root
	for _, segment := range segments {
		record, isRecord := cursor.(map[string]any)
		if !isRecord {
			return settingsPathValue{}
		}
		next, has := record[segment]
		if !has {
			return settingsPathValue{}
		}
		cursor = next
	}
	return settingsPathValue{found: true, value: cursor}
}

// repairText returns the text a repair field holds, or an error naming what the repair lacks.
func repairText(repair types.SettingsRepair, name string, field *string) (string, error) {
	if field == nil {
		return "", fmt.Errorf("settings repair %s has no %s", writeJSONQuote(string(repair.Kind)), name)
	}
	return *field, nil
}

func writeJSONQuote(text string) string {
	quoted, err := writeEncodeCompact(text)
	if err != nil {
		return `""`
	}
	return quoted
}

// ApplySettingsRepairs applies set, drop and rename repairs to a settings file's raw root, validating only after all
// are made, with the schema of the file it is: the install file's, or a project file's. A file
// that is not there starts empty.
func ApplySettingsRepairs(ctx context.Context, settings SettingsUpdater, repairs []types.SettingsRepair) error {
	// Choosing nothing writes nothing. Falling through to the validator would reject the very
	// file the person just decided to leave as it is, and report that decision as an error.
	if len(repairs) == 0 {
		return nil
	}
	file := string(settings.File())
	scope, isProject := writeProjectScopeOf(settings.Scope())
	return writeUpdateText(ctx, settings, func(current *string) (string, error) {
		var parsed any = map[string]any{SCHEMA_VERSION_KEY: SETTINGS_SCHEMA}
		if current != nil {
			if err := json.Unmarshal([]byte(*current), &parsed); err != nil {
				return "", err
			}
		}
		root, isRecord := parsed.(map[string]any)
		if !isRecord {
			return "", fmt.Errorf("%s: settings root must be an object", file)
		}
		candidate := writeCopyRecord(root)

		for _, repair := range repairs {
			switch repair.Kind {
			case types.SettingsRepairRename:
				from, err := repairText(repair, "from", repair.From)
				if err != nil {
					return "", err
				}
				to, err := repairText(repair, "to", repair.To)
				if err != nil {
					return "", err
				}
				source := writeLookupSettingsPath(candidate, strings.Split(from, "."))
				destination := writeLookupSettingsPath(candidate, strings.Split(to, "."))
				if destination.found {
					return "", fmt.Errorf("cannot rename %s to %s: destination already holds a value", writeJSONQuote(from), writeJSONQuote(to))
				}
				if !source.found {
					continue
				}
				if candidate, err = deleteSettingsPathRecord(candidate, strings.Split(from, ".")); err != nil {
					return "", err
				}
				if candidate, err = setSettingsPathRecord(candidate, strings.Split(to, "."), source.value); err != nil {
					return "", err
				}
			case types.SettingsRepairSet:
				path, err := repairText(repair, "path", repair.Path)
				if err != nil {
					return "", err
				}
				var value any
				if len(repair.Value) > 0 {
					if err := json.Unmarshal(repair.Value, &value); err != nil {
						return "", err
					}
				}
				if candidate, err = setSettingsPathRecord(candidate, strings.Split(path, "."), value); err != nil {
					return "", err
				}
			case types.SettingsRepairDrop:
				path, err := repairText(repair, "path", repair.Path)
				if err != nil {
					return "", err
				}
				if candidate, err = deleteSettingsPathRecord(candidate, strings.Split(path, ".")); err != nil {
					return "", err
				}
			default:
				return "", fmt.Errorf("unknown settings repair kind %s", writeJSONQuote(string(repair.Kind)))
			}
		}

		if isProject {
			return serializeProjectRoot(file, scope, withoutEmptySections(candidate))
		}
		return serializeSettingsRoot(file, candidate)
	})
}

// ClearSettingsValue removes one setting from settings.json so its default wins again, through the same
// whole-file validator as every write. Removing an absent key is a no-op, not an error.
func ClearSettingsValue(ctx context.Context, settings types.SettingsManager, key string) error {
	segments := strings.Split(key, ".")
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return deleteSettingsPath(root, segments)
	})
}

// WriteSettingsRuntime records the declared JS runtime as the top-level `runtime` key. Idempotent: re-recording the
// same selection leaves the file byte-identical, and a different selection replaces the single
// scalar in place — the shape has no room to accumulate a second runtime entry.
func WriteSettingsRuntime(ctx context.Context, settings types.SettingsManager, runtime runtimes.OrchRuntime) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return writeWith(root, "runtime", string(runtime)), nil
	})
}

// WriteSettingsDefault upserts one string entry in the `defaults` section of settings.json. The key is
// `adapter`, with an adapter id as the value, or `backend`, with a backend id.
func WriteSettingsDefault(ctx context.Context, settings types.SettingsManager, key string, value string) error {
	if key != "adapter" && key != "backend" {
		return fmt.Errorf("settings default key must be adapter or backend, found %s", writeJSONQuote(key))
	}
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return writeWith(root, "defaults", writeWith(writeSection(root, "defaults"), key, value)), nil
	})
}

// WriteSettingsModels records the model each enabled harness launches on, replacing any previous set.
func WriteSettingsModels(ctx context.Context, settings types.SettingsManager, models map[types.AdapterId]string) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		recorded := make(map[string]any, len(models))
		for harness, model := range models {
			recorded[string(harness)] = model
		}
		return writeWith(root, "defaults", writeWith(writeSection(root, "defaults"), "models", recorded)), nil
	})
}

// ThinkingUpdate is what WriteSettingsThinking records. Thinking is the level a launch uses
// when nothing overrides it. ByHarness holds a per-harness override: a nil entry clears that override
// and falls back to the global default, and a harness with no entry is left as it is.
type ThinkingUpdate struct {
	Thinking  *types.ThinkingLevel
	ByHarness map[types.AdapterId]*types.ThinkingLevel
}

// WriteSettingsThinking records the thinking effort a launch uses when nothing overrides it.
//
// Thinking is its OWN axis: it applies to any model and any harness, so it is never
// a suffix on a stored model id. `ByHarness` carries a
// per-harness override for a ladder that genuinely does not line up; a nil entry
// CLEARS that override and falls back to the global default.
func WriteSettingsThinking(ctx context.Context, settings types.SettingsManager, update ThinkingUpdate) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		defaults := writeSection(root, "defaults")
		current := writeCopyRecord(writeAsRecord(defaults["thinking_by_harness"]))
		for _, harness := range types.ADAPTER_IDS {
			level, present := update.ByHarness[harness]
			if !present {
				continue
			}
			if level == nil {
				delete(current, string(harness))
			} else {
				current[string(harness)] = string(*level)
			}
		}
		if update.Thinking != nil {
			defaults["thinking"] = string(*update.Thinking)
		}
		defaults["thinking_by_harness"] = current
		return writeWith(root, "defaults", defaults), nil
	})
}

// SkillsUpdate is the user's answer to "may orch install its skills?" and, when they named them,
// which store holds the files and which harness directories link into it. A nil Store or Link is not named.
type SkillsUpdate struct {
	Install bool
	Store   *string
	Link    []string
}

// defaultSkills returns the default skills store and link list.
func defaultSkills() (string, []string, error) {
	shaped, err := writeToRecord(SettingsDefaults())
	if err != nil {
		return "", nil, err
	}
	skills := writeAsRecord(shaped["skills"])
	store, _ := skills["store"].(string)
	link, _ := writeStringList(skills["link"])
	return store, link, nil
}

// WriteSettingsSkills records the user's answer to "may orch install its skills?" and, when they named them,
// which store holds the files and which harness directories link into it.
func WriteSettingsSkills(ctx context.Context, settings types.SettingsManager, skills SkillsUpdate) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		recorded := writeAsRecord(root["skills"])
		defaultStore, defaultLink, err := defaultSkills()
		if err != nil {
			return nil, err
		}
		store := defaultStore
		if skills.Store != nil {
			store = *skills.Store
		} else if recordedStore, isText := recorded["store"].(string); isText {
			store = recordedStore
		}
		link := defaultLink
		if skills.Link != nil {
			link = skills.Link
		} else if recordedLink, isList := writeStringList(recorded["link"]); isList {
			link = recordedLink
		}
		return writeWith(root, "skills", map[string]any{
			"install": skills.Install,
			"store":   store,
			"link":    append([]string{}, link...),
		}), nil
	})
}

// SettingsEnabled is the setup-enabled provider sets.
type SettingsEnabled struct {
	Adapters []types.AdapterId
	Backends []types.BackendId
}

// WriteSettingsEnabled records the setup-enabled provider sets in settings.json.
func WriteSettingsEnabled(ctx context.Context, settings types.SettingsManager, enabled SettingsEnabled) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		return writeWith(root, "enabled", map[string]any{
			"adapters": append([]types.AdapterId{}, enabled.Adapters...),
			"backends": append([]types.BackendId{}, enabled.Backends...),
		}), nil
	})
}

// WriteSettingsFullTree seeds the complete settings tree while preserving every value already present.
func WriteSettingsFullTree(ctx context.Context, settings types.SettingsManager) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		file, err := writeFromRecord(root)
		if err != nil {
			return nil, err
		}
		values, err := writeToRecord(SettingsValues(file))
		if err != nil {
			return nil, err
		}
		delete(values, "runtime")
		delete(values, "enabled")
		tree := writeCopyRecord(root)
		if tree["enabled"] == nil {
			tree["enabled"] = map[string]any{"adapters": []any{}, "backends": []any{}}
		}
		for key, value := range values {
			tree[key] = value
		}
		return tree, nil
	})
}

// WriteSettingsNotify upserts notifier entries into the settings.json `notify` array, keyed by sink id: an id
// already configured is replaced where it sits, a new one is appended. One sink id, one entry.
func WriteSettingsNotify(ctx context.Context, settings types.SettingsManager, entries []types.NotifyEntry) error {
	return updateSettingsFile(ctx, settings, func(root map[string]any) (map[string]any, error) {
		written := map[string]types.NotifyEntry{}
		for _, entry := range entries {
			written[entry.ID] = entry
		}
		existing, _ := root["notify"].([]any)
		upserted := make([]any, 0, len(existing)+len(entries))
		configured := map[string]bool{}
		for _, item := range existing {
			id := ""
			if record, isRecord := item.(map[string]any); isRecord {
				id, _ = record["id"].(string)
			}
			configured[id] = true
			if replacement, isWritten := written[id]; isWritten {
				upserted = append(upserted, replacement)
				continue
			}
			upserted = append(upserted, item)
		}
		for _, entry := range entries {
			if !configured[entry.ID] {
				upserted = append(upserted, entry)
			}
		}
		return writeWith(root, "notify", upserted), nil
	})
}
