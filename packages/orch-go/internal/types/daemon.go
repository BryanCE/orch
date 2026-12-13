package types

import (
 "encoding/json"
 "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// Compile-time utilities expanded here: ResultOf, ParamsOf, Exclude, Readonly, Omit and Pick.
// RpcEventEmitter emits a notification event.
type RpcEventEmitter func(event NotifyEvent)
// RpcRequestContext describes one RPC request.
type RpcRequestContext struct { Transport string `json:"transport"`; Identity *SessionAgentIdentity `json:"identity,omitempty"`; Peer *HostId `json:"peer,omitempty"`; Once *string `json:"once,omitempty"`; Screens ScreenConnection `json:"screens"` }
// UnleasedAgent is an agent without a lease.
type UnleasedAgent struct { Id string `json:"id"`; Name string `json:"name"` }
// RegisterSessionResponse is the register-session RPC result.
type RegisterSessionResponse = orchd.RegisterSessionResponse
// ClaimIdentityResponse is the identity claim result.
type ClaimIdentityResponse = orchd.ClaimIdentityResponse
// RpcMethod names an RPC method.
type RpcMethod string
// RpcHandlers handles every RPC method except the identity handshake.
type RpcHandlers interface {
 DaemonStatus(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (orchd.DaemonStatusResult, error)
 SubscribeEvents(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (orchd.SubscribeEventsResult, error)
 EnvironmentLabels(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerView(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ReportStatus(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ReportResult(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ReportPrompt(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ReportHarnessEvent(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ToolGate(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CommandLock(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CommandUnlock(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SetModel(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SettingsReload(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SettingsRead(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SettingsWrite(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SkillsInstall(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PromptEntries(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HarnessCatalogues(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CatalogueRefresh(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AdmitModel(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HarnessFilesSync(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SetupPrerequisites(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SetupInstall(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SetupIntegrate(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 NotifierProbe(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PlexersAvailable(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 NotifyTest(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ClearSession(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SpawnHeadless(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CouncilConvene(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CouncilRound(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CouncilMessage(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CouncilClose(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CouncilScores(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AgentClosed(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AdoptAgent(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ReapCandidates(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SetHandle(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SpaceFocus(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SpaceCreate(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SpaceRename(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 SpaceDelete(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HostCheck(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HostForget(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HostScan(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HostTrust(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HostKey(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 HostAuthorize(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerAlive(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerDrive(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerRead(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerQuestions(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerGrants(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerGrant(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerStatus(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AgentRead(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AgentPane(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AgentWait(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AgentWorktree(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerWorktree(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 EndStreams(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AttachScreen(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerAttachScreen(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ScreenInput(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ScreenResize(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ScreenDetach(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 GrantChallenge(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 GrantSigned(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 GrantTest(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 GrantSigner(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 GrantSignerSet(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 QueueList(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 QueueCancel(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 QueueEdit(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 QueueTakeOn(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 QueueReap(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 QueueIntake(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AgentStatus(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ProcessLive(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ResolveTarget(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ResolveLifecycle(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 CloseTargets(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 OwnedAgents(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 OrchPair(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 OrchUnpair(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 MailText(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 DropQuestion(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AwaitAnswer(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 AwaitPushes(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ControlOutcome(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 UpdateCheck(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 RegisterSession(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 ClaimIdentity(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
 PeerHello(params json.RawMessage, emit RpcEventEmitter, context RpcRequestContext) (json.RawMessage, error)
}
// EndpointPaths contains the endpoint paths of the daemon.
type EndpointPaths struct { Socket string `json:"socket"`; Port string `json:"port"`; Token string `json:"token"` }
// RpcServerOptions configures an RPC server.
type RpcServerOptions struct { SubscriberQueueBytes func() int64 `json:"-"`; Monitor func() MonitorSettings `json:"-"`; HoldsDaemonLock bool `json:"holdsDaemonLock,omitempty"`; TcpPort *int64 `json:"tcpPort,omitempty"`; OnTcpError func(error, int64) `json:"-"`; Logger Logger `json:"-"`; OnBridgeAttached func(string) `json:"-"`; Greeting func() HostGreeting `json:"-"` }
// BufferedEvent is a sequenced notification event.
type BufferedEvent struct { Seq int64 `json:"seq"`; Event NotifyEvent `json:"event"` }
// RpcServer is a server that accepts RPC connections.
type RpcServer interface { Close() error; Emit(event NotifyEvent); SubscriberCount() int64; StreamPids() []int64; Watching(agentId string) bool; AttachedBridgeCount() int64; Transport() string; SocketPath() string; PortFile() string; TcpEndpoint() *string }
// EventSubscription is an event subscription.
type EventSubscription interface { Close(); LastSeq() int64 }
// DaemonLock contains the fields retained from a lock record.
type DaemonLock struct { Pid int64 `json:"pid"`; CodeHash string `json:"codeHash"`; StartToken string `json:"startToken"` }
// DaemonRegistration is the machine-wide daemon registration.
type DaemonRegistration = orchd.DaemonRegistration
// DaemonRegistrationResult is the result of acquiring a registration.
type DaemonRegistrationResult struct { Acquired bool `json:"acquired"`; Registration *DaemonRegistration `json:"registration,omitempty"` }
// DaemonCodeSkew describes a difference between daemon and disk code.
type DaemonCodeSkew struct { DaemonHash string `json:"daemonHash"`; DiskHash string `json:"diskHash"` }
// SocketProbe checks a socket answer synchronously.
type SocketProbe func(socketPath string) bool
// OsExecutor starts, checks and stops a process on one OS side.
type OsExecutor interface { OsSide() HostOs; Start(entrypoint string, args []string, orchDir *OrchDir) (int64, error); IsAlive(pid int64, startToken *string) bool; Kill(pid int64, graceMs int64) error }
// OsSideExecution is an execution on one OS side, or an answer that nothing can run there.
type OsSideExecution[T any] interface { Kind() OsSideExecutionKind; Value() (T, error); Answer() *OsSideAnswer }
// OsSideExecutionKind identifies an execution result shape.
type OsSideExecutionKind string
const ( OsSideExecutionRan OsSideExecutionKind = "ran"; OsSideExecutionAnswer OsSideExecutionKind = "answer" )
// OsSideAnswer describes an unavailable execution side.
type OsSideAnswer struct { Reason string `json:"reason"`; ExitCode int64 `json:"exitCode"`; Text string `json:"text"` }
// FleetNames maps every display name the rows point at by id.
type FleetNames struct { Agents map[string]string `json:"agents"`; Spaces map[string]string `json:"spaces"` }
// OutboxDelivery describes the result of one outbox delivery.
type OutboxDelivery string
const ( OutboxDeliveryAcked OutboxDelivery = "acked"; OutboxDeliveryQueued OutboxDelivery = "queued"; OutboxDeliveryFailed OutboxDelivery = "failed"; OutboxDeliveryGone OutboxDelivery = "gone" )
// Valid reports whether the outbox delivery is valid.
func (v OutboxDelivery) Valid() bool { return v == OutboxDeliveryAcked || v == OutboxDeliveryQueued || v == OutboxDeliveryFailed || v == OutboxDeliveryGone }
// OutboxDeps configures outbox delivery.
type OutboxDeps struct { Logger *Logger `json:"-"`; Deliver func(target string, payload json.RawMessage, id string) (OutboxDelivery, error) `json:"-"`; Now func() int64 `json:"-"`; MaxAttempts int64 `json:"maxAttempts"` }
// DaemonDiscoveryFiles lists daemon discovery files.
type DaemonDiscoveryFiles struct { Registration string `json:"registration"` }
// DaemonRuntimeFiles lists files owned by a running orchd instance.
type DaemonRuntimeFiles struct { Lock string `json:"lock"`; Socket string `json:"socket"`; Port string `json:"port"`; Token string `json:"token"` }
// SweepCounts counts records swept by the daemon.
type SweepCounts struct { Queue int64 `json:"queue"`; Outbox int64 `json:"outbox"`; ControlOutcomes int64 `json:"control_outcomes"`; Events int64 `json:"events"`; Runs int64 `json:"runs"`; EndedAgents int64 `json:"ended_agents"`; Logs int64 `json:"logs"` }
// WorkOptions configures one daemon work loop.
type WorkOptions struct { OrchDir OrchDir `json:"orchDir"`; Wake WakeSignal `json:"-"`; TickMs int64 `json:"tickMs"`; Signal *AbortSignal `json:"-"`; Once *bool `json:"once,omitempty"`; Continuous *bool `json:"continuous,omitempty"`; JSON *bool `json:"json,omitempty"`; Settings InstallSettingsManager `json:"-"`; SettingsFor func(string) (DaemonServices, error) `json:"-"`; Dispatch func(PresenceEntry, TaskRec) error `json:"-"`; Deliver func(key, text, id string) (DeliveryAck, error) `json:"-"`; OnEvent func(NotifyEvent) `json:"-"`; Logger Logger `json:"-"` }
