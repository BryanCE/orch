// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file.
package types

import (
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// HarnessResolvedModel is a model as the harness's own registry hands it back.
type HarnessResolvedModel struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// harnessSessionManager is the session file, id, and message branch orch reconciles presence against.
type harnessSessionManager interface {
	GetSessionFile() *string
	GetSessionID() *string
	GetBranch() []json.RawMessage
}

// HarnessContextUsage is how much of the model's context window the current session occupies.
type HarnessContextUsage struct {
	Tokens  orchd.Optional[float64] `json:"tokens,omitzero"`
	Percent orchd.Optional[float64] `json:"percent,omitzero"`
}

// harnessModelRegistry is the harness's own model registry.
type harnessModelRegistry interface {
	Find(provider, id string) *HarnessResolvedModel
}

// HarnessNoticeLevel is the severity of a harness notification.
type HarnessNoticeLevel string

const (
	HarnessNoticeLevelInfo    HarnessNoticeLevel = "info"
	HarnessNoticeLevelWarning HarnessNoticeLevel = "warning"
	HarnessNoticeLevelError   HarnessNoticeLevel = "error"
)

// Valid reports whether the notification level is declared.
func (v HarnessNoticeLevel) Valid() bool {
	return v == HarnessNoticeLevelInfo || v == HarnessNoticeLevelWarning || v == HarnessNoticeLevelError
}

// harnessEventBus is the shared event bus the plexer HUD may subscribe to.
type harnessEventBus interface {
	On(channel string, handler func(json.RawMessage)) json.RawMessage
}

// HarnessCompactOptions are callbacks for a compaction the harness runs without the caller awaiting it.
type HarnessCompactOptions struct {
	OnComplete func()      `json:"-"`
	OnError    func(error) `json:"-"`
}

// HarnessContext is per-invocation state the harness passes to every handler.
type HarnessContext interface {
	HasUI() bool
	Model() *HarnessResolvedModel
	SessionManager() harnessSessionManager
	ModelRegistry() harnessModelRegistry
	Notify(message string, level HarnessNoticeLevel)
	IsIdle() bool
	GetContextUsage() *HarnessContextUsage
	Compact(options HarnessCompactOptions)
}

// HarnessEventHandler is a handler bound to one harness event.
type HarnessEventHandler func(event json.RawMessage, ctx HarnessContext) json.RawMessage

// harnessCommandHandler is a slash-command handler.
type harnessCommandHandler func(args *string, ctx HarnessContext) error

// HarnessTool is a tool the control plane registers into the agent's own toolset.
type HarnessTool interface {
	Name() string
	Label() orchd.Optional[string]
	Description() string
	PromptSnippet() orchd.Optional[string]
	PromptGuidelines() []string
	Parameters() json.RawMessage
	Execute(toolCallID string, params json.RawMessage, signal json.RawMessage, onUpdate json.RawMessage, ctx HarnessContext) json.RawMessage
}

// HarnessApi is the harness API surface the control plane binds to.
type HarnessApi interface {
	On(event string, handler HarnessEventHandler)
	RegisterTool(tool HarnessTool)
	RegisterCommand(name string, options HarnessCommandOptions)
	SendUserMessage(content string, options *HarnessSendOptions)
	SetModel(model HarnessResolvedModel) (bool, error)
	GetThinkingLevel() *ThinkingLevel
	SetThinkingLevel(level ThinkingLevel, persist *bool)
	Events() harnessEventBus
}

// HarnessCommandOptions configures a slash command.
type HarnessCommandOptions struct {
	Description orchd.Optional[string] `json:"description,omitzero"`
	Handler     harnessCommandHandler  `json:"-"`
}

// HarnessSendOptions configures delivery of a user message.
type HarnessSendOptions struct {
	DeliverAs orchd.Optional[harnessDeliveryMode] `json:"deliverAs,omitzero"`
}

// harnessDeliveryMode is the harness message delivery mode.
type harnessDeliveryMode string

const (
	HarnessDeliveryModeSteer    harnessDeliveryMode = "steer"
	HarnessDeliveryModeFollowUp harnessDeliveryMode = "followUp"
)

// Valid reports whether the delivery mode is declared.
func (v harnessDeliveryMode) Valid() bool {
	return v == HarnessDeliveryModeSteer || v == HarnessDeliveryModeFollowUp
}

// HarnessIdentity identifies one harness build and its settle signal.
type HarnessIdentity struct {
	AgentID     string         `json:"agentId"`
	SettleEvent string         `json:"settleEvent"`
	Tools       ToolVocabulary `json:"tools"`
}

// HarnessBridge is what a composition root gets back.
type HarnessBridge interface {
	OwnKey() *string
	Worker() bool
}

// PeerSummary is a compact peer listing.
type PeerSummary struct {
	Key            string                  `json:"key"`
	Name           orchd.Optional[string]  `json:"name,omitzero"`
	Harness        orchd.Optional[string]  `json:"harness,omitzero"`
	Space          orchd.Optional[string]  `json:"space"`
	State          string                  `json:"state"`
	Drive          driveState              `json:"drive"`
	IsSpawner      orchd.Optional[bool]    `json:"isSpawner,omitzero"`
	SpawnedBy      orchd.Optional[string]  `json:"spawnedBy,omitzero"`
	SpawnedByLabel orchd.Optional[string]  `json:"spawnedByLabel,omitzero"`
	Worktree       orchd.Optional[string]  `json:"worktree,omitzero"`
	Branch         orchd.Optional[string]  `json:"branch,omitzero"`
	Model          orchd.Optional[string]  `json:"model,omitzero"`
	Task           orchd.Optional[string]  `json:"task,omitzero"`
	LastText       string                  `json:"lastText"`
	Cost           orchd.Optional[float64] `json:"cost,omitzero"`
	UpdatedAt      orchd.Optional[string]  `json:"updatedAt,omitzero"`
}

// Peer is one sibling agent as orchd's peer view reports it.
type Peer = orchd.PeerViewPeer

// PeerResolutionError carries an error resolving a peer.
type PeerResolutionError struct {
	Error string `json:"error"`
}

// PeerResolutionPeer carries a resolved peer.
type PeerResolutionPeer struct {
	Peer Peer `json:"peer"`
}

// PeerResolution is a peer resolution result.
type PeerResolution interface{ peerResolutionKind() peerResolutionKind }

// peerResolutionKind identifies a peer resolution shape.
type peerResolutionKind string

const (
	PeerResolutionKindError peerResolutionKind = "error"
	PeerResolutionKindPeer  peerResolutionKind = "peer"
)

func (PeerResolutionError) peerResolutionKind() peerResolutionKind { return PeerResolutionKindError }
func (PeerResolutionPeer) peerResolutionKind() peerResolutionKind  { return PeerResolutionKindPeer }

// BridgeToolResult is the tool result returned by the bridge.
type BridgeToolResult struct {
	Content []BridgeTextContent `json:"content"`
	Details json.RawMessage     `json:"details"`
}

// BridgeTextContent is one text item in a bridge tool result.
type BridgeTextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// AssistantMessageLike is an assistant message accepted by bridge code.
type AssistantMessageLike struct {
	Role         string                 `json:"role"`
	Content      json.RawMessage        `json:"content"`
	Usage        *SessionUsage          `json:"usage,omitempty"`
	StopReason   orchd.Optional[string] `json:"stopReason,omitzero"`
	ErrorMessage orchd.Optional[string] `json:"errorMessage,omitzero"`
}

// BridgeNotifier sends bridge notifications.
type BridgeNotifier func(event orchd.NotifyRequest)

// DriveStateOptions configures the drive state query.
type DriveStateOptions struct {
	Directory     orchd.Optional[OrchDir] `json:"directory,omitzero"`
	CurrentOrchID orchd.Optional[string]  `json:"currentOrchId,omitzero"`
}

// AgentToolsOptions configures the tools made available to an agent.
type AgentToolsOptions struct {
	Daemon        AgentToolsDaemon `json:"-"`
	Identity      HarnessIdentity  `json:"identity"`
	Notify        BridgeNotifier   `json:"-"`
	RefreshLabels func() error     `json:"-"`
	ReadOnly      *ReadOnlyGate    `json:"readOnly"`
	Worker        bool             `json:"worker"`
}

// ControlOutcome is what an agent did with one control command.
type ControlOutcome struct {
	ID        string           `json:"id"`
	Command   string           `json:"command"`
	Requested ControlRequested `json:"requested"`
	Applied   *ControlApplied  `json:"applied,omitempty"`
	Error     string           `json:"error,omitempty"`
}

// ControlRequested is the requested control change.
type ControlRequested struct {
	Model string `json:"model"`
}

// ControlApplied is the applied control change.
type ControlApplied struct {
	Model    string                              `json:"model"`
	Thinking orchd.Optional[orchd.ThinkingLevel] `json:"thinking,omitzero"`
}

// ControlOutcomeReport carries the key of the agent that produced the outcome.
type ControlOutcomeReport struct {
	ControlOutcome
	Key string `json:"key"`
}

// DaemonAsker asks orchd one RPC over the agent's link.
type DaemonAsker interface {
	Ask(ctx context.Context, method RpcMethod, params json.RawMessage) (json.RawMessage, error)
}

// AgentToolsDaemon is what the agent's tools call on its link to orchd: an RPC, and a blocking question.
type AgentToolsDaemon interface {
	DaemonAsker
	PostQuestion(ctx context.Context, notice AgentNotice) error
}

// DaemonLink is what the agent's presence calls on its live link to orchd.
type DaemonLink interface {
	DaemonAsker
	IsAcked(id string) bool
	MarkAcked(id string)
	Identify(ctx context.Context, harness string, sessionToken orchd.Optional[string]) (orchd.Optional[string], error)
	Attach(key string, onDelivery func(BridgeDelivery), onUnknownKey func())
	Detach()
	PostAck(ctx context.Context, id string) (bool, error)
	PostControlOutcome(ctx context.Context, report ControlOutcomeReport) (bool, error)
	ReportStatus(ctx context.Context, key string, patch StatusPatch) (bool, error)
	ReportResult(ctx context.Context, key string, result ResultReport) (bool, error)
}
