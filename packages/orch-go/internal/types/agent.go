// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file.
package types

import (
	"context"
	"encoding/json"
)

// HarnessResolvedModel is a model as the harness's own registry hands it back.
type HarnessResolvedModel struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
}

// HarnessSessionManager is the session file, id, and message branch orch reconciles presence against.
type HarnessSessionManager interface {
	GetSessionFile() *string
	GetSessionID() *string
	GetBranch() []json.RawMessage
}

// HarnessContextUsage is how much of the model's context window the current session occupies.
type HarnessContextUsage struct {
	Tokens  *float64 `json:"tokens,omitempty"`
	Percent *float64 `json:"percent,omitempty"`
}

// HarnessModelRegistry is the harness's own model registry.
type HarnessModelRegistry interface {
	Find(provider, id string) *HarnessResolvedModel
}

// HarnessUi is the per-invocation UI surface.
type HarnessUi interface {
	Notify(message string, level HarnessNoticeLevel)
	SetStatus(key string, text *string)
	SetWidget(key string, content []string)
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

// HarnessEventBus is the shared event bus the plexer HUD may subscribe to.
type HarnessEventBus interface {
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
	SessionManager() HarnessSessionManager
	ModelRegistry() HarnessModelRegistry
	Ui() HarnessUi
	IsIdle() bool
	GetContextUsage() *HarnessContextUsage
	Compact(options HarnessCompactOptions)
}

// HarnessEventHandler is a handler bound to one harness event.
type HarnessEventHandler func(event json.RawMessage, ctx HarnessContext) json.RawMessage

// HarnessCommandHandler is a slash-command handler.
type HarnessCommandHandler func(args *string, ctx HarnessContext) error

// HarnessTool is a tool the control plane registers into the agent's own toolset.
type HarnessTool interface {
	Name() string
	Label() *string
	Description() string
	PromptSnippet() *string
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
	Events() HarnessEventBus
}

// HarnessCommandOptions configures a slash command.
type HarnessCommandOptions struct {
	Description *string               `json:"description,omitempty"`
	Handler     HarnessCommandHandler `json:"-"`
}

// HarnessSendOptions configures delivery of a user message.
type HarnessSendOptions struct {
	DeliverAs *HarnessDeliveryMode `json:"deliverAs,omitempty"`
}

// HarnessDeliveryMode is the harness message delivery mode.
type HarnessDeliveryMode string

const (
	HarnessDeliveryModeSteer    HarnessDeliveryMode = "steer"
	HarnessDeliveryModeFollowUp HarnessDeliveryMode = "followUp"
)

// Valid reports whether the delivery mode is declared.
func (v HarnessDeliveryMode) Valid() bool {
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
	Key            string     `json:"key"`
	Name           *string    `json:"name,omitempty"`
	Harness        *string    `json:"harness,omitempty"`
	Space          *string    `json:"space"`
	State          string     `json:"state"`
	Drive          DriveState `json:"drive"`
	IsSpawner      *bool      `json:"isSpawner,omitempty"`
	SpawnedBy      *string    `json:"spawnedBy,omitempty"`
	SpawnedByLabel *string    `json:"spawnedByLabel,omitempty"`
	Worktree       *string    `json:"worktree,omitempty"`
	Branch         *string    `json:"branch,omitempty"`
	Model          *string    `json:"model,omitempty"`
	Task           *string    `json:"task,omitempty"`
	LastText       string     `json:"lastText"`
	Cost           *float64   `json:"cost,omitempty"`
	UpdatedAt      *string    `json:"updatedAt,omitempty"`
}

// Peer is one sibling agent as orchd's peer view reports it.
type Peer struct {
	Key           string      `json:"key"`
	Name          string      `json:"name"`
	Harness       string      `json:"harness"`
	SpawnedBy     *string     `json:"spawnedBy"`
	SpawnedByName *string     `json:"spawnedByName"`
	Worktree      *string     `json:"worktree"`
	Branch        *string     `json:"branch"`
	Status        *JsonRecord `json:"status"`
	Result        *string     `json:"result"`
}

// PeerResolutionError carries an error resolving a peer.
type PeerResolutionError struct {
	Error string `json:"error"`
}

// PeerResolutionPeer carries a resolved peer.
type PeerResolutionPeer struct {
	Peer Peer `json:"peer"`
}

// PeerResolution is a peer resolution result.
type PeerResolution interface{ PeerResolutionKind() PeerResolutionKind }

// PeerResolutionKind identifies a peer resolution shape.
type PeerResolutionKind string

const (
	PeerResolutionKindError PeerResolutionKind = "error"
	PeerResolutionKindPeer  PeerResolutionKind = "peer"
)

func (PeerResolutionError) PeerResolutionKind() PeerResolutionKind { return PeerResolutionKindError }
func (PeerResolutionPeer) PeerResolutionKind() PeerResolutionKind  { return PeerResolutionKindPeer }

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
	Role         string          `json:"role"`
	Content      json.RawMessage `json:"content"`
	Usage        *SessionUsage   `json:"usage,omitempty"`
	StopReason   *string         `json:"stopReason,omitempty"`
	ErrorMessage *string         `json:"errorMessage,omitempty"`
}

// BridgeNotifier sends bridge notifications.
type BridgeNotifier func(event BridgeNotification)

// AgentPresenceOptions configures live agent presence.
type AgentPresenceOptions struct {
	Harness       HarnessApi      `json:"-"`
	Identity      HarnessIdentity `json:"identity"`
	ExtensionHash string          `json:"extensionHash"`
	Daemon        DaemonLink      `json:"-"`
}

// AgentPresence is the live presence binding returned by createAgentPresence.
type AgentPresence interface {
	OwnPresenceKey(ctx context.Context, harness HarnessContext) (string, error)
	WaitAnswer(ctx context.Context, questionID string) (string, string, error)
}

// DriveStateOptions configures the drive state query.
type DriveStateOptions struct {
	Directory     *OrchDir `json:"directory,omitempty"`
	CurrentOrchID *string  `json:"currentOrchId,omitempty"`
}

// AgentToolsOptions configures the tools made available to an agent.
type AgentToolsOptions struct {
	Presence      AgentPresence   `json:"-"`
	Daemon        DaemonLink      `json:"-"`
	Identity      HarnessIdentity `json:"identity"`
	Notify        BridgeNotifier  `json:"-"`
	RefreshLabels func() error    `json:"-"`
	ReadOnly      *ReadOnlyGate   `json:"readOnly"`
	Worker        bool            `json:"worker"`
}

// ControlOutcome is what an agent did with one control command.
type ControlOutcome struct {
	ID        string           `json:"id"`
	Command   string           `json:"command"`
	Requested ControlRequested `json:"requested"`
	Applied   *ControlApplied  `json:"applied,omitempty"`
	Error     *string          `json:"error,omitempty"`
}

// ControlRequested is the requested control change.
type ControlRequested struct {
	Model string `json:"model"`
}

// ControlApplied is the applied control change.
type ControlApplied struct {
	Model    string         `json:"model"`
	Thinking *ThinkingLevel `json:"thinking,omitempty"`
}

// ControlOutcomeReport carries the key of the agent that produced the outcome.
type ControlOutcomeReport struct {
	ControlOutcome
	Key string `json:"key"`
}

// DaemonLink is the agent's live link to orchd.
type DaemonLink interface {
	IsAcked(id string) bool
	MarkAcked(id string)
	Identify(ctx context.Context, harness string, sessionToken *string) (*string, error)
	Ask(ctx context.Context, method RpcMethod, params json.RawMessage) (json.RawMessage, error)
	Attach(key string, onDelivery func(BridgeDelivery), onUnknownKey func())
	Detach()
	Attached() bool
	PostAck(ctx context.Context, id string) (bool, error)
	PostQuestion(ctx context.Context, notice AgentNotice) error
	PostControlOutcome(ctx context.Context, report ControlOutcomeReport) (bool, error)
	ReportStatus(ctx context.Context, key string, patch StatusPatch) (bool, error)
	ReportResult(ctx context.Context, key string, result ResultReport) (bool, error)
}

// ResolvedModel is a resolved harness model.
type ResolvedModel = HarnessResolvedModel

// FindRegistryModel looks up a registry model by bare provider and id.
type FindRegistryModel func(provider, id string) *ResolvedModel

// ModelControlDeps are dependencies for model control.
type ModelControlDeps struct {
	Harness         HarnessApi                         `json:"-"`
	Context         func() *HarnessContext             `json:"-"`
	ReportOutcome   func(ControlOutcome) (bool, error) `json:"-"`
	RefreshPresence func()                             `json:"-"`
}
