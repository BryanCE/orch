package server

import (
	"context"
	"encoding/json"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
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

// The seams below build the values, and read the state, that the external tests reach through these names.

func NewAcpProbeHooks(environ func() []string, getwd func() (string, error), manifest func() (util.PackageManifest, error)) AcpProbeHooks {
	return acpProbeHooks{environ: environ, getwd: getwd, manifest: manifest}
}

func NewAcpDriverWithHooks(role types.AcpRole, hooks AcpProbeHooks) AcpDriver {
	return acpDriver{role: role, hooks: hooks}
}

func (d acpDriver) Hooks() AcpProbeHooks { return d.hooks }

func (h acpProbeHooks) Complete() bool {
	return h.environ != nil && h.getwd != nil && h.manifest != nil
}

func (h acpProbeHooks) WorkingDir() (string, error) { return h.getwd() }

func NewHeldCapacityCache(orchDir types.OrchDir, settings *types.OrchSettings, capacity policy.HeldCapacity) *CapacityCache {
	return &capacityCache{orchDir: orchDir, held: &capacityEntry{settings: settings, capacity: capacity}}
}

func (c *capacityCache) Held() bool { return c.held != nil }

func NewSubjectHomeRecord(subject types.HomeSubject, plexerID types.BackendId, handle string, grant *types.GrantAction, at time.Time) SubjectHomeRecord {
	return subjectHomeRecord{subject: subject, plexerID: plexerID, handle: handle, grant: grant, at: at}
}

func (o daemonOwner) ReexecSelf(orchDir types.OrchDir) error { return o.reexecSelf(orchDir) }

func (w *socketWriter) WriteThen(data string, written func()) bool { return w.writeThen(data, written) }

func (w *socketWriter) Destroy() { w.destroy() }

func (s *rpcServer) Invoke(ctx context.Context, handlers types.RpcHandlers, request wire.Request, emit types.RpcEventEmitter, requestContext types.RpcRequestContext) (json.RawMessage, error) {
	return s.invoke(ctx, handlers, request, emit, requestContext)
}

func (r *afterReplyRecord) Run() { r.run() }

func NewSessionEntry(shared bool, end func(ctx context.Context) error) *SessionEntry {
	return &sessionEntry{shared: shared, end: end}
}

func (h *heldSessions) Set(key string, entry *SessionEntry) { h.set(key, entry) }

func (h *heldSessions) Holds(key string) bool { return h.holds(key) }

func (c claimedEnvironment) Label() string { return c.label }

func (c claimedEnvironment) SessionToken() orchd.Optional[string] { return c.sessionToken }

func (c claimedEnvironment) Space() orchd.Optional[string] { return c.space }

func (c claimedEnvironment) Handle() orchd.Optional[string] { return c.handle }

func (c claimedEnvironment) PlexerVersion() orchd.Optional[string] { return c.plexerVersion }

func NewForegroundSource(backend types.Backend[types.PlacedHandle]) ForegroundSource {
	return foregroundSource{backend: backend}
}

func (w *Waiters) HeldBy(key string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.waiting[key])
}

func (w *Waiters) KeyCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.waiting)
}

func SetEntrypoint(b *Boot, entrypoint string) { b.entrypoint = entrypoint }

func EntrypointOf(b Boot) string { return b.entrypoint }
