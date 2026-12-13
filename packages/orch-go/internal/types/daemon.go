package types

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// Compile-time utilities expanded here: ResultOf, ParamsOf, Exclude, Readonly, Omit and Pick.
// RpcEventEmitter emits a notification event.
type RpcEventEmitter func(event NotifyEvent)

// RpcRequestContext describes one RPC request.
type RpcRequestContext struct {
	Transport string                `json:"transport"`
	Identity  *SessionAgentIdentity `json:"identity,omitempty"`
	Peer      *HostId               `json:"peer,omitempty"`
	Once      *string               `json:"once,omitempty"`
	Screens   ScreenConnection      `json:"screens"`
}

// UnleasedAgent is an agent without a lease.
type UnleasedAgent struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

// RegisterSessionResponse is the register-session RPC result.
type RegisterSessionResponse = orchd.RegisteredSession

// ClaimIdentityResponse is the identity claim result.
type ClaimIdentityResponse = orchd.ClaimIdentityResult

// RpcMethod names an RPC method.
type RpcMethod string

// RpcHandler answers one method of the line protocol from the request's raw params, after the
// method's schema checked them. Package wire's generated Handlers builds one from a function that
// takes the method's own params type and returns its own result type.
type RpcHandler func(ctx context.Context, params json.RawMessage, emit RpcEventEmitter, request RpcRequestContext) (any, error)

// RpcHandlers is one handler per method, by the method's name. The identity handshake, watch and
// await-pushes have none: the server answers those itself.
type RpcHandlers map[string]RpcHandler

// EndpointPaths contains the endpoint paths of the daemon.
type EndpointPaths struct {
	Socket string `json:"socket"`
	Port   string `json:"port"`
	Token  string `json:"token"`
}

// MonitorSettings configures the daemon's monitoring behavior.
type MonitorSettings struct {
	On           bool  `json:"on"`
	SummaryChars int64 `json:"summary_chars"`
}

// RpcServerOptions configures an RPC server.
type RpcServerOptions struct {
	SubscriberQueueBytes func() int64           `json:"-"`
	Monitor              func() MonitorSettings `json:"-"`
	HoldsDaemonLock      bool                   `json:"holdsDaemonLock,omitempty"`
	TcpPort              *int64                 `json:"tcpPort,omitempty"`
	OnTcpError           func(error, int64)     `json:"-"`
	Logger               Logger                 `json:"-"`
	OnBridgeAttached     func(string)           `json:"-"`
	Greeting             func() HostGreeting    `json:"-"`
}

// BufferedEvent is a sequenced notification event.
type BufferedEvent struct {
	Seq   int64       `json:"seq"`
	Event NotifyEvent `json:"event"`
}

// RpcServer is a server that accepts RPC connections.
type RpcServer interface {
	Close() error
	Emit(event NotifyEvent)
	SubscriberCount() int64
	StreamPids() []int64
	Watching(agentId string) bool
	AttachedBridgeCount() int64
	Transport() string
	SocketPath() string
	PortFile() string
	TcpEndpoint() *string
}

// EventSubscription is an event subscription.
type EventSubscription interface {
	Close()
	LastSeq() int64
}

// DaemonLock contains the fields retained from a lock record.
type DaemonLock struct {
	Pid        int64  `json:"pid"`
	CodeHash   string `json:"codeHash"`
	StartToken string `json:"startToken"`
}

// DaemonRegistration is the machine-wide daemon registration.
type DaemonRegistration = orchd.DaemonRegistration

// DaemonRegistrationResult is the result of acquiring a registration.
type DaemonRegistrationResult struct {
	Acquired     bool                `json:"acquired"`
	Registration *DaemonRegistration `json:"registration,omitempty"`
}

// DaemonCodeSkew describes a difference between daemon and disk code.
type DaemonCodeSkew struct {
	DaemonHash string `json:"daemonHash"`
	DiskHash   string `json:"diskHash"`
}

// SocketProbe checks a socket answer synchronously.
type SocketProbe func(socketPath string) bool

// OsExecutor starts, checks and stops a process on one OS side.
type OsExecutor interface {
	OsSide() HostOs
	Start(entrypoint string, args []string, orchDir *OrchDir) (int64, error)
	IsAlive(pid int64, startToken *string) bool
	Kill(pid int64, graceMs int64) error
}

// OsSideExecution is an execution on one OS side, or an answer that nothing can run there.
type OsSideExecution[T any] interface {
	Kind() OsSideExecutionKind
	Value() (T, error)
	Answer() *OsSideAnswer
}

// OsSideExecutionKind identifies an execution result shape.
type OsSideExecutionKind string

const (
	OsSideExecutionRan    OsSideExecutionKind = "ran"
	OsSideExecutionAnswer OsSideExecutionKind = "answer"
)

// OsSideAnswer describes an unavailable execution side.
type OsSideAnswer struct {
	Reason   string `json:"reason"`
	ExitCode int64  `json:"exitCode"`
	Text     string `json:"text"`
}

// FleetNames maps every display name the rows point at by id.
type FleetNames struct {
	Agents map[string]string `json:"agents"`
	Spaces map[string]string `json:"spaces"`
}

// OutboxDelivery describes the result of one outbox delivery.
type OutboxDelivery string

const (
	OutboxDeliveryAcked  OutboxDelivery = "acked"
	OutboxDeliveryQueued OutboxDelivery = "queued"
	OutboxDeliveryFailed OutboxDelivery = "failed"
	OutboxDeliveryGone   OutboxDelivery = "gone"
)

// Valid reports whether the outbox delivery is valid.
func (v OutboxDelivery) Valid() bool {
	return v == OutboxDeliveryAcked || v == OutboxDeliveryQueued || v == OutboxDeliveryFailed || v == OutboxDeliveryGone
}

// OutboxDeps configures outbox delivery.
type OutboxDeps struct {
	Logger      *Logger                                                                         `json:"-"`
	Deliver     func(target string, payload json.RawMessage, id string) (OutboxDelivery, error) `json:"-"`
	Now         func() int64                                                                    `json:"-"`
	MaxAttempts int64                                                                           `json:"maxAttempts"`
}

// DaemonDiscoveryFiles lists daemon discovery files.
type DaemonDiscoveryFiles struct {
	Registration string `json:"registration"`
}

// DaemonRuntimeFiles lists files owned by a running orchd instance.
type DaemonRuntimeFiles struct {
	Lock   string `json:"lock"`
	Socket string `json:"socket"`
	Port   string `json:"port"`
	Token  string `json:"token"`
}

// SweepCounts counts records swept by the daemon.
type SweepCounts struct {
	Queue           int64 `json:"queue"`
	Outbox          int64 `json:"outbox"`
	ControlOutcomes int64 `json:"control_outcomes"`
	Events          int64 `json:"events"`
	Runs            int64 `json:"runs"`
	EndedAgents     int64 `json:"ended_agents"`
	Logs            int64 `json:"logs"`
}

// WorkOptions configures one daemon work loop.
type WorkOptions struct {
	OrchDir     OrchDir                                          `json:"orchDir"`
	Wake        WakeSignal                                       `json:"-"`
	TickMs      int64                                            `json:"tickMs"`
	Signal      context.Context                                  `json:"-"`
	Once        *bool                                            `json:"once,omitempty"`
	Continuous  *bool                                            `json:"continuous,omitempty"`
	JSON        *bool                                            `json:"json,omitempty"`
	Settings    InstallSettingsManager                           `json:"-"`
	SettingsFor func(directory *string) (ProjectSettings, error) `json:"-"`
	Dispatch    func(PresenceEntry, TaskRec) error               `json:"-"`
	Deliver     func(key, text, id string) (DeliveryAck, error)  `json:"-"`
	OnEvent     func(NotifyEvent)                                `json:"-"`
	Logger      Logger                                           `json:"-"`
}
