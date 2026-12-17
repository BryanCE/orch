package verbs

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
)

func WriteEmptyOrJson[T any](out *output.Output, items []T, jsonOut bool, emptyText string, jsonValue ...json.RawMessage) bool {
	return writeEmptyOrJson(out, items, jsonOut, emptyText, jsonValue...)
}

func LastItems[T any](items []T, count int64) []T { return lastItems(items, count) }

func Emit[T any](out *output.Output, value T, text string, asJSON bool) {
	emit(out, value, text, asJSON)
}

var AuthorizeInstructions = authorizeInstructions
var CommitCell = commitCell
var EmptyScopeNotice = emptyScopeNotice

type EventsLiveStreamPorts = eventsLiveStreamPorts

var EventsScopeNotice = eventsScopeNotice
var FieldNames = fieldNames
var FormatViewModel = formatViewModel
var FormatViewTokens = formatViewTokens
var HostFromFlags = hostFromFlags
var HostName = hostName
var IsoTime = isoTime
var JsonEntry = jsonEntry
var LastSeenCell = lastSeenCell
var LinkCell = linkCell
var MissingResult = missingResult
var AllowedModelsRow = allowedModelsRow
var NamedTarget = namedTarget
var NumberText = numberText
var OrDash = orDash
var OwnedAgentCount = ownedAgentCount
var PadUTF16 = padUTF16
var PinnedOrigin = pinnedOrigin
var PlaceOn = placeOn
var PrintInstalledSkills = printInstalledSkills
var PrintResults = printResults
var Quoted = quoted
var ReadEntryNumber = readEntryNumber
var ReadNotifyStates = readNotifyStates
var ReadSinceSeq = readSinceSeq
var ReadSplit = readSplit
var ReadZoomMode = readZoomMode
var ReasonCell = reasonCell
var RejectUndeclaredFlags = rejectUndeclaredFlags
var RequiredWord = requiredWord

type ResultEntry = resultEntry
type HostedResult = hostedResult

func EntryOf(hosted hostedResult, target string) resultEntry {
	return resultEntry{hostedResult: hosted, Target: target}
}

type EventsOptions = eventStreamOptions
type LocalBuild = runningBuild

var RunSpace = runSpace
var SinkFieldValue = sinkFieldValue
var SkewWarning = skewWarning

var TailEntries = tailEntries
var TailLastText = tailLastText
var UnitsOf = unitsOf
var UnusableOrch = unusableOrch
var WithoutHost = withoutHost
var WriteSessionText = writeSessionText

var BuildSections = buildSections
var EventAcceptor = eventAcceptor
var XDecodeEventFields = decodeEventFields
var XPendingQuestionEvent = pendingQuestionEvent
var FormatHostsTable = formatHostsTable
var ParseEventsOptions = parseEventsOptions
var PassesStates = passesStates
var PickedSpec = pickedSpec
var RenderEvent = renderEvent
var RenderSections = renderSections
var SettingsEditorMode = settingsEditorMode
var WriteEventsNotices = writeEventsNotices

type PaneAnswer = paneAnswer

var PrintPromptEntries = printPromptEntries
var RenderPaneAnswer = renderPaneAnswer

// NewTabAction builds the tab action one pane verb names.
func NewTabAction(kind, target, label string) tabAction {
	return tabAction{kind: kind, target: target, label: label}
}

// Request is the tab action orchd is asked to do.
func (action tabAction) Request() (orchd.TabAction, error) { return action.request() }

// NewSkillRoots builds the skill store and the linked roots.
func NewSkillRoots(store string, link []string) skillRoots {
	return skillRoots{store: store, link: link}
}
