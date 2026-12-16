package settings

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type SettingsEdit = settingsEdit
type SettingsLockPolicy = settingsLockPolicy
type SettingsChange = settingsChange
type SettingsKeyCheck = settingsKeyCheck

var PromptPathFrom = promptPathFrom

type PromptPath = promptPath
type DefaultPromptFile = unnamedPromptFile

var WritePromptEntries = writePromptEntries
var ReadPromptEntries = readPromptEntries
var TextValue = textValue
var ProjectFilePath = projectFilePath
var TreeOf = treeOf
var TestRegistry = testRegistry

const Schema_version_key = schema_version_key
const Settings_check_no_fixed_path = settings_check_no_fixed_path
const Settings_check_command_pattern = settings_check_command_pattern
const Settings_check_http_url = settings_check_http_url
const Settings_check_relative_path = settings_check_relative_path

var Notify_sink_field = notify_sink_field
var NotifySimpleIDs = notifySimpleIDs
var FileSettingsStorage = fileSettingsStorage
var ProjectSettingsStorage = projectSettingsStorage

type UnknownKey = unknownKey

var ValueAtPath = valueAtPath
var DeepestDirectory = deepestDirectory

type SettingsWatch = settingsWatch

func WatchSettings[T any](file types.SettingsFilePath, opts types.SettingsWatchOptions[T]) (*settingsWatch, error) {
	return watchSettings(file, opts)
}

var ClearSettingsValue = clearSettingsValue
var WriteSettingsThinking = writeSettingsThinking

type ThinkingUpdate = thinkingUpdate

var SetSettingsPath = setSettingsPath
var ObjectPathValue = objectPathValue
var DeleteSettingsPath = deleteSettingsPath
var WithoutEmptySections = withoutEmptySections
var WithoutEmptyLists = withoutEmptyLists

const SETTINGS_FILE = settings_FILE

type ResolveOptions = resolveOptions

var AbsentSettingsMessage = absentSettingsMessage
var AutomaticRepairState = automaticRepairState
var CheckSettingsKeys = checkSettingsKeys
var DeclaredRuntime = declaredRuntime
var EditedKey = editedKey
var MergeProjectSettings = mergeProjectSettings
var MisspelledKey = misspelledKey
var NumberNoun = numberNoun
var ParseProjectSettingsRoot = parseProjectSettingsRoot
var ParseProjectSettingsText = parseProjectSettingsText
var RepairActionLabel = repairActionLabel
var RepairChoicesFor = repairChoicesFor
var ResolveSetting = resolveSetting
var ResolveWithSource = resolveWithSource
var StripAnsi = stripAnsi
var WindowBounds = windowBounds
var WithKeys = withKeys
var NumberKind = numberKind
var NamesFile = namesFile
var GlobalOnlyKeys = globalOnlyKeys

type JSONSchemaNode = jsonSchemaNode

func (r *Registry) RegisteredSetting(key string) (types.SettingSpec, error) {
	return r.registeredSetting(key)
}

func (r *Registry) NotifyEntry(candidate *schema.Value) (types.NotifyEntry, error) {
	return r.notifyEntry(candidate)
}

func (r *Registry) WriteAgentWritableSettings(ctx context.Context, manager types.SettingsManager, value *schema.Value) error {
	return r.writeAgentWritableSettings(ctx, manager, value)
}

func (r *Registry) JSONSchemaNode(candidate *schema.Value) *jsonSchemaNode {
	return r.jsonSchemaNode(candidate)
}

func (r *Registry) SchemaNode(key string) (*jsonSchemaNode, error) {
	return r.schemaNode(key)
}

func (r *Registry) SchemaKeyPaths() []string {
	return r.schemaKeyPaths()
}

func (r *Registry) PinnedSchemaValue(key string) *schema.Value {
	return r.pinnedSchemaValue(key)
}

func (r *Registry) SettingsSchema() *schema.Value {
	return r.settingsSchema
}

func (r *Registry) GlobalOnlyOrder() []string {
	return r.globalOnlyOrder
}

func (r *Registry) IsGlobalOnlyKey(key string) bool {
	return r.isGlobalOnlyKey(key)
}

// SetStore sets the store of an update, for the external test.
func SetStore(v *SkillsUpdate, x orchd.Optional[string]) { v.store = x }

// SetLink sets the link of an update, for the external test.
func SetLink(v *SkillsUpdate, x []string) { v.link = x }

// SettingsStorageFile forwards to the file of a storage, for the external test.
func SettingsStorageFile(v SettingsStorage) types.SettingsFilePath { return v.file() }

// SettingsStorageRead forwards to the read of a storage, for the external test.
func SettingsStorageRead(v SettingsStorage) (orchd.Optional[string], error) { return v.read() }

// SettingsStorageWithLock forwards to the locked write of a storage, for the external test.
func SettingsStorageWithLock(v SettingsStorage, policy settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error {
	return v.withLock(policy, fn)
}

// testRegistry is the registry a test declares settings through.
func testRegistry(t testing.TB) *Registry {
	t.Helper()
	reg, err := LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func treeOf(t *testing.T, text string) *schema.Value {
	t.Helper()
	root, err := schema.Decode([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return root
}
