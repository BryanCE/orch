package settings

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

type SettingsEdit = settingsEdit
type SettingsLockPolicy = settingsLockPolicy
type SettingsChange = settingsChange
type SettingsKeyCheck = settingsKeyCheck

var PromptPathFrom = promptPathFrom

type PromptPath = promptPath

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
