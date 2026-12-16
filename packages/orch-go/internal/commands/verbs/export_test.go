package verbs

import "encoding/json"

func WriteEmptyOrJson[T any](items []T, jsonOut bool, emptyText string, jsonValue ...json.RawMessage) bool {
	return writeEmptyOrJson(items, jsonOut, emptyText, jsonValue...)
}

func LastItems[T any](items []T, count int64) []T { return lastItems(items, count) }

var AuthorizeInstructions = authorizeInstructions
var CommitCell = commitCell
var EmptyScopeNotice = emptyScopeNotice
type EventsLiveStreamPorts = eventsLiveStreamPorts
var EventsScopeNotice = eventsScopeNotice
var FormatViewModel = formatViewModel
var FormatViewTokens = formatViewTokens
var HostFromFlags = hostFromFlags
var HostName = hostName
var LastSeenCell = lastSeenCell
var LinkCell = linkCell
var MissingResult = missingResult
var NamedTarget = namedTarget
var NumberText = numberText
var OwnedAgentCount = ownedAgentCount
var PinnedOrigin = pinnedOrigin
var PlaceOn = placeOn
var PrintResults = printResults
var ReadSinceSeq = readSinceSeq
var ReadSplit = readSplit
var ReadZoomMode = readZoomMode
var ReasonCell = reasonCell
var RequiredWord = requiredWord
type ResultEntry = resultEntry
var SkewWarning = skewWarning
type TabAction = tabAction
var TailEntries = tailEntries
var TailLastText = tailLastText
var UnusableOrch = unusableOrch
