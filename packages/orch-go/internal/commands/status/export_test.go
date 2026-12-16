package status

var CallerScopeOf = callerScopeOf
var ClockTime = clockTime
var CmdStatus = cmdStatus
var CreateRefreshController = createRefreshController
var EmptyFleetNames = emptyFleetNames

type FleetNames = fleetNames
type FleetScope = fleetScope

var LiveHeader = liveHeader

type NoRowsInfo = noRowsInfo
type RefreshController = refreshController
type RefreshState = refreshState

var RenderLiveStatus = renderLiveStatus

type RootCount = kindRootCount
type RootTally = rootTally
type StatusHide = hideRules

var ShouldShowNoRows = shouldShowNoRows
var Snapshot = snapshot
var SpansHosts = spansHosts
var StatusHideOf = statusHide
var StatusJSONText = statusJSONText

type StatusOptions = statusOptions
type StatusRow = statusRow
type StatusTableOptions = statusTableOptions
type TableFlags = tableFlags

const RefreshStateIdle = refreshStateIdle
const RefreshStateRunning = refreshStateRunning
const RefreshStateRunningWithPending = refreshStateRunningWithPending

type CallerScope = callerScope
type FleetStatus = fleetStatus

var CallerNameLabel = callerNameLabel
var FilterRowKeys = filterRowKeys
var FormatNoRowsMessage = formatNoRowsMessage
var FormatSpace = formatSpace
var FormatStatusTable = formatStatusTable
var NormalizeStatusRow = normalizeStatusRow
var OwnerLabel = ownerLabel
var OwnsLiveWorker = ownsLiveWorker
var ParseStatusOptions = parseStatusOptions
var RenderStatusTable = renderStatusTable
var RowCounts = rowCounts
var ScopeFleetRows = scopeFleetRows

func (v refreshState) Valid() bool { return v.valid() }

func (c *refreshController) Trigger() { c.trigger() }
