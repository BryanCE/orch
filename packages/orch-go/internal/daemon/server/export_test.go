package server

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var EndsAgent = endsAgent
var ActivityPatch = activityPatch
var StateThere = stateThere
var EventFromRow = eventFromRow

type EnvelopeRouting = envelopeRouting

var EnvelopeRoutingOf = envelopeRoutingOf
var EnvelopeReader = envelopeChunkReader

type EnvelopeOptions = envelopeOptions
type HttpExchange = httpExchange

var MergeWorkerHeaderContext = mergeWorkerHeaderContext

var CommandInstaller = commandInstaller
var ScreenConnection = screenConnection
var StoredHeaderContext = storedHeaderContext
var CreateEventBus = createEventBus
var LeasePayloadFrom = leasePayloadFrom
var StampGovernance = stampGovernance
var GovernedParams = governedParams

var CreateWaiters = createWaiters
var TaskResultBody = taskResultBody

const Orch_log_max_bytes = orch_log_max_bytes

var LoggedFields = loggedFields
var ControlOutcomeRecord = controlOutcomeRecord
var ResultRecord = resultRecord
var HeadOf = headOf

const ReplayWindow = replayWindow

var DeliverEvent = deliverEvent
var ProcessLookup = processLookup
var JoinsLeadingOrchs = joinsLeadingOrchs
var RequirePaired = requirePaired

type QuestionReaskState = questionReaskState
type ReaskQuestionsOptions = reaskQuestionsOptions

var WaitForWork = waitForWork

var HeldPreviousState = heldPreviousState
var QueueMessage = queueMessage

type MessageBody = messageBody

var ChangedFields = changedFields
var RunFromRow = runFromRow
var LockWaitKept = lockWaitKept
var WaitingRun = waitingRun
var RunIsOpen = runIsOpen
var PromptStatus = promptStatus
var EchoedDelivery = echoedDelivery
var RequireOwnDispatch = requireOwnDispatch
var RunFromResult = runFromResult

var RetryDelay = retryDelay
var RetryAt = retryAt
var TokensOf = tokensOf

type CallResponse = callResponse

const MessageEdgeAcross = messageEdgeAcross
const MessageEdgeUp = messageEdgeUp

type InputPane = inputPane
type ReportAccepted = reportAccepted
type StatusStamp = statusStamp
type SweepSettings = sweepSettings

var CallAnswer = callAnswer
var ClaimIdentity = claimIdentity
var DeliverTaskResult = deliverTaskResult
var EventHost = eventHost
var FleetNames = fleetNames
var NewReplayBuffer = newReplayBuffer
var ReaskQuestions = reaskQuestions
var RegisterSession = registerSession
var RelayedEvent = relayedEvent
var ReopenReplacedStore = reopenReplacedStore
var StatusSpeaksForTask = statusSpeaksForTask
var SweepExpiredRows = sweepExpiredRows
var WakeOutbox = wakeOutbox

type Fleet = fleet

func (e *events) IsRepeatTransition(event types.NotifyEvent) bool { return e.isRepeatTransition(event) }

func (f *fleet) Build(ctx context.Context, caller orchd.Optional[string], lap func(phase string)) (orchd.FleetStatus, error) {
	return f.build(ctx, caller, lap)
}

func (v MessageEdge) Valid() bool { return v.valid() }

func (b *replayBuffer) Place(ctx context.Context) (orchd.EventLogPlace, error) { return b.place(ctx) }

func (b *replayBuffer) Resume(ctx context.Context, place orchd.EventLogPlace, origin orchd.Optional[orchd.HostId]) ([]types.BufferedEvent, bool, error) {
	return b.resume(ctx, place, origin)
}

func (p *phaseClock) Phases() map[string]float64 { return p.phases() }

func (h *ptyHold) OpenScreen(key string, size types.PtyScreenSize) (*heldWriter, error) {
	return h.openScreen(key, size)
}

type AcpDriver = acpDriver
type AcpProbeHooks = acpProbeHooks
var NewAcpDriver = newAcpDriver
var AcpOpenOf = acpOpenOf
var AcquireExclusiveFile = acquireExclusiveFile
type DaemonOwner = daemonOwner
var PollReady = pollReady
var ShellForeground = shellForeground
type ForegroundSource = foregroundSource
var ProbeBindingWithHooks = probeBinding
var EnvironMap = environMap
type CapacityCache = capacityCache
type CapacityEntry = capacityEntry
var RecordSubjectHome = recordSubjectHome
type SubjectHomeRecord = subjectHomeRecord
type RpcServer = rpcServer
var SubscriberBehind = subscriberBehind
type AfterReplyRecord = afterReplyRecord
var WithAfterReply = withAfterReply
var NewSocketWriter = newSocketWriter
type HeldSessions = heldSessions
var RequireSessionDriver = requireSessionDriver
type SessionEntry = sessionEntry
var ClaimedEnvironmentFor = claimedEnvironmentFor
