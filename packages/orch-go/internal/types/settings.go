// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/settings.ts, and it holds the shapes the settings ports read.
package types

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// SettingKindName is the `kind` of a setting's declared type: one constant per kind of SettingKind.
type SettingKindName string

const (
	SettingKindBoolean    SettingKindName = "boolean"
	SettingKindNumber     SettingKindName = "number"
	SettingKindChoice     SettingKindName = "choice"
	SettingKindMulti      SettingKindName = "multi"
	SettingKindSinks      SettingKindName = "sinks"
	SettingKindModels     SettingKindName = "models"
	SettingKindCompaction SettingKindName = "compaction"
	SettingKindLineup     SettingKindName = "lineup"
	SettingKindPrompt     SettingKindName = "prompt"
	SettingKindSigner     SettingKindName = "signer"
	SettingKindText       SettingKindName = "text"
	SettingKindList       SettingKindName = "list"
)

// SettingsDefect is one thing in settings.json the schema will not accept. Suggestion is nil when
// there is no key to rename to, and Expected is nil when the schema accepts no one value; a value
// present as null is still present, so Expected holds the raw bytes null.
type SettingsDefect struct {
	Path       string          `json:"path"`
	Value      any             `json:"value"`
	Problem    string          `json:"problem"`
	Suggestion *string         `json:"suggestion,omitempty"`
	Expected   json.RawMessage `json:"expected,omitempty"`
}

// SettingsRepairKind is the `kind` of one edit the repair screen makes to settings.json.
type SettingsRepairKind string

const (
	SettingsRepairRename SettingsRepairKind = "rename"
	SettingsRepairSet    SettingsRepairKind = "set"
	SettingsRepairDrop   SettingsRepairKind = "drop"
)

// SettingsRepair is one edit the repair screen makes to settings.json. A rename carries From and To,
// a set carries Path and Value, and a drop carries Path.
type SettingsRepair struct {
	Kind  SettingsRepairKind `json:"kind"`
	From  *string            `json:"from,omitempty"`
	To    *string            `json:"to,omitempty"`
	Path  *string            `json:"path,omitempty"`
	Value json.RawMessage    `json:"value,omitempty"`
}

// RepairChoice is what the person chose for one defect.
type RepairChoice string

const (
	RepairChoiceLeave  RepairChoice = "leave"
	RepairChoiceRename RepairChoice = "rename"
	RepairChoiceSet    RepairChoice = "set"
	RepairChoiceDrop   RepairChoice = "drop"
)

// RepairState is the repair screen: one choice per defect, index-aligned with Defects, and the reason the last action was refused.
type RepairState struct {
	Defects      []SettingsDefect `json:"defects"`
	Choices      []RepairChoice   `json:"choices"`
	FocusedIndex int              `json:"focusedIndex"`
	Reason       string           `json:"reason,omitempty"`
}

// RepairActionType is the `type` of one repair-screen action.
type RepairActionType string

const (
	RepairActionMove   RepairActionType = "move"
	RepairActionChoose RepairActionType = "choose"
)

// MoveDirection is the direction of a move action.
type MoveDirection string

const (
	MoveDirectionUp   MoveDirection = "up"
	MoveDirectionDown MoveDirection = "down"
)

// RepairAction is one repair-screen action: a move carries Direction, a choose carries Choice.
type RepairAction struct {
	Type      RepairActionType `json:"type"`
	Direction MoveDirection    `json:"direction,omitempty"`
	Choice    RepairChoice     `json:"choice,omitempty"`
}

// SettingSource is where a resolved setting's winning value came from, declared once in orchd.
type SettingSource = orchd.SettingSource

// Values of SettingSource.
const (
	SettingSourceFlag    = orchd.SettingSourceFlag
	SettingSourceProject = orchd.SettingSourceProject
	SettingSourceGlobal  = orchd.SettingSourceGlobal
	SettingSourceDefault = orchd.SettingSourceDefault
)

// MailDelivery is how mail reaches an agent, declared once in orchd.
type MailDelivery = orchd.MailDelivery

// Values of MailDelivery.
const (
	MailDeliveryPrompt              = orchd.MailDeliveryPrompt
	MailDeliveryPromptUnlessFocused = orchd.MailDeliveryPromptUnlessFocused
	MailDeliveryEvents              = orchd.MailDeliveryEvents
)

// UpdateChannel is the release channel orch updates from, declared once in orchd.
type UpdateChannel = orchd.UpdateChannel

// Values of UpdateChannel.
const (
	UpdateChannelStable = orchd.Stable
	UpdateChannelBeta   = orchd.Beta
)

// NotificationPosition is the screen corner a notification opens in, declared once in orchd.
type NotificationPosition = orchd.NotificationPosition

// Values of NotificationPosition.
const (
	NotificationPositionTopLeft     = orchd.TopLeft
	NotificationPositionTopRight    = orchd.TopRight
	NotificationPositionBottomLeft  = orchd.BottomLeft
	NotificationPositionBottomRight = orchd.BottomRight
)

type NotificationSettings struct {
	Position   NotificationPosition `json:"position"`
	TitleChars int64                `json:"title_chars"`
}
type CompactionTable map[string]map[string]float64
type GrantSettings struct {
	KeyName        string `json:"key_name"`
	ChallengeTTLMS int64  `json:"challenge_ttl_ms"`
	CallTimeoutMS  int64  `json:"call_timeout_ms"`
	ApprovalTTLMS  int64  `json:"approval_ttl_ms"`
}
type UpdateSettings struct {
	Check            bool          `json:"check"`
	Channel          UpdateChannel `json:"channel"`
	RegistryURL      string        `json:"registry_url"`
	FetchTimeoutMS   int64         `json:"fetch_timeout_ms"`
	InstallCommand   []string      `json:"install_command"`
	InstallTimeoutMS int64         `json:"install_timeout_ms"`
}
type OrchSettings struct {
	Runtime        orchd.OrchRuntime         `json:"runtime"`
	Enabled        OrchSettingsEnabled       `json:"enabled"`
	Defaults       OrchSettingsDefaults      `json:"defaults"`
	Fleet          OrchSettingsFleet         `json:"fleet"`
	Mail           OrchSettingsMail          `json:"mail"`
	Models         OrchSettingsModels        `json:"models"`
	Workers        OrchSettingsWorkers       `json:"workers"`
	Orchs          OrchSettingsOrchs         `json:"orchs"`
	Agents         OrchSettingsAgents        `json:"agents"`
	Queue          OrchSettingsQueue         `json:"queue"`
	Retention      OrchSettingsRetention     `json:"retention"`
	Lock           OrchSettingsLock          `json:"lock"`
	Questions      OrchSettingsQuestions     `json:"questions"`
	Monitor        OrchSettingsMonitor       `json:"monitor"`
	MonitorTool    OrchSettingsMonitorTool   `json:"monitor_tool"`
	Logging        OrchSettingsLogging       `json:"logging"`
	Timeouts       OrchSettingsTimeouts      `json:"timeouts"`
	Servers        OrchSettingsServers       `json:"servers"`
	Notify         []NotifyEntry             `json:"notify"`
	Notification   NotificationSettings      `json:"notification"`
	LockedCommands OrchSettingsCommandPolicy `json:"locked_commands"`
	GatedCommands  []string                  `json:"gated_commands"`
	DeniedCommands OrchSettingsCommandPolicy `json:"denied_commands"`
	SettingsFile   OrchSettingsSettingsFile  `json:"settings_file"`
	Project        OrchSettingsProject       `json:"project"`
	Hosts          map[string]HostSettings   `json:"hosts"`
	Links          OrchSettingsLinks         `json:"links"`
	Spaces         map[string]string         `json:"spaces"`
	Daemon         OrchSettingsDaemon        `json:"daemon"`
	Pty            OrchSettingsPty           `json:"pty"`
	Attach         OrchSettingsAttach        `json:"attach"`
	Doctor         OrchSettingsDoctor        `json:"doctor"`
	Grants         GrantSettings             `json:"grants"`
	Update         UpdateSettings            `json:"update"`
	Tiling         OrchSettingsTiling        `json:"tiling"`
	Worktrees      WorktreeConfig            `json:"worktrees"`
	Counts         OrchSettingsCounts        `json:"counts"`
	Council        OrchSettingsCouncil       `json:"council"`
	Skills         OrchSettingsSkills        `json:"skills"`
}

type OrchSettingsEnabled struct {
	Adapters []AdapterId `json:"adapters"`
	Backends []BackendId `json:"backends"`
}
type OrchSettingsDefaults struct {
	Forms             map[AdapterId]FormId        `json:"forms"`
	Extensions        map[AdapterId]string        `json:"extensions"`
	Adapter           *AdapterId                  `json:"adapter,omitempty"`
	Backend           *BackendId                  `json:"backend,omitempty"`
	Models            map[AdapterId]string        `json:"models"`
	Thinking          ThinkingLevel               `json:"thinking"`
	ThinkingByHarness map[AdapterId]ThinkingLevel `json:"thinking_by_harness"`
	Worktree          bool                        `json:"worktree"`
}
type OrchSettingsFleet struct {
	MaxAgentsPerPack  int64            `json:"max_agents_per_pack"`
	MaxAgentsPerTab   int64            `json:"max_agents_per_tab"`
	MaxDepth          int64            `json:"max_depth"`
	MaxAgentsTotal    *int64           `json:"max_agents_total,omitempty"`
	MaxAgentsPerSpace map[string]int64 `json:"max_agents_per_space"`
	MinFreeMemoryMB   int64            `json:"min_free_memory_mb"`
	WorkerPeerTools   bool             `json:"worker_peer_tools"`
	CrossSpace        bool             `json:"cross_space"`
}
type OrchSettingsMail struct {
	ToSpawner MailDelivery `json:"to_spawner"`
	ToWorker  MailDelivery `json:"to_worker"`
	ToOrch    MailDelivery `json:"to_orch"`
}
type OrchSettingsModels struct {
	Allowed   map[AdapterId][]string `json:"allowed"`
	Preferred map[AdapterId][]string `json:"preferred"`
}
type OrchSettingsWorkers struct {
	InheritMCP      bool            `json:"inherit_mcp"`
	InheritSkills   bool            `json:"inherit_skills"`
	BuiltinTools    bool            `json:"builtin_tools"`
	AllowTools      []string        `json:"allow_tools"`
	VerifyCommands  []string        `json:"verify_commands"`
	CompactAtTokens CompactionTable `json:"compact_at_tokens"`
}
type OrchSettingsOrchs struct {
	AppendSystemPrompt string `json:"append_system_prompt"`
}
type OrchSettingsAgents struct {
	Env              map[string]string `json:"env"`
	WritableSettings []string          `json:"writable_settings"`
}
type OrchSettingsQueue struct {
	MaxRetries          int64 `json:"max_retries"`
	DispatchConcurrency int64 `json:"dispatch_concurrency"`
}
type OrchSettingsRetention struct {
	EndedAgentsDays     *float64 `json:"ended_agents_days"`
	EndedAgentRowsMS    int64    `json:"ended_agent_rows_ms"`
	QueueDays           int64    `json:"queue_days"`
	EventsDays          int64    `json:"events_days"`
	RunsDays            int64    `json:"runs_days"`
	OutboxDays          int64    `json:"outbox_days"`
	ControlOutcomesDays int64    `json:"control_outcomes_days"`
	LogsDays            int64    `json:"logs_days"`
	SweepIntervalMS     *int64   `json:"sweep_interval_ms,omitempty"`
}
type OrchSettingsLock struct {
	Retries    int64 `json:"retries"`
	IntervalMS int64 `json:"interval_ms"`
	StaleMS    int64 `json:"stale_ms"`
}
type OrchSettingsQuestions struct {
	RenagMS    int64 `json:"renag_ms"`
	RenagLimit int64 `json:"renag_limit"`
}
type OrchSettingsMonitor struct {
	On           []orchd.AgentState `json:"on"`
	SummaryChars int64              `json:"summary_chars"`
}
type OrchSettingsMonitorTool struct {
	BatchMS            int64 `json:"batch_ms"`
	MaxEventsPerMinute int64 `json:"max_events_per_minute"`
	TailLines          int64 `json:"tail_lines"`
}
type OrchSettingsLogging struct {
	Level       LogLevel `json:"level"`
	SlowToolMS  int64    `json:"slow_tool_ms"`
	StallMS     int64    `json:"stall_ms"`
	StallPollMS int64    `json:"stall_poll_ms"`
}
type OrchSettingsTimeouts struct {
	WaitMS            int64 `json:"wait_ms"`
	AdapterCommandMS  int64 `json:"adapter_command_ms"`
	NotifyMS          int64 `json:"notify_ms"`
	SpawnAttachMS     int64 `json:"spawn_attach_ms"`
	SetupSmokeMS      int64 `json:"setup_smoke_ms"`
	SpawnAttachPollMS int64 `json:"spawn_attach_poll_ms"`
	LockWaitMS        int64 `json:"lock_wait_ms"`
	ResetReadyMS      int64 `json:"reset_ready_ms"`
	ResetPollMS       int64 `json:"reset_poll_ms"`
	DaemonProbeMS     int64 `json:"daemon_probe_ms"`
	ACPProbeMS        int64 `json:"acp_probe_ms"`
	ServerReadyMS     int64 `json:"server_ready_ms"`
	SessionCloseMS    int64 `json:"session_close_ms"`
	ExitPollMS        int64 `json:"exit_poll_ms"`
	CloseExitMS       int64 `json:"close_exit_ms"`
	AbortGapMS        int64 `json:"abort_gap_ms"`
	MachineMS         int64 `json:"machine_ms"`

	DaemonConnectPollMS  int64 `json:"daemon_connect_poll_ms"`
	DaemonStartAttemptMS int64 `json:"daemon_start_attempt_ms"`
	DaemonProbeFloorMS   int64 `json:"daemon_probe_floor_ms"`
	DaemonBindGraceMS    int64 `json:"daemon_bind_grace_ms"`
	DaemonStartGraceMS   int64 `json:"daemon_start_grace_ms"`
	DaemonWedgedExitMS   int64 `json:"daemon_wedged_exit_ms"`
	DaemonStopExitMS     int64 `json:"daemon_stop_exit_ms"`
}
type OrchSettingsServers struct {
	IdleMS           int64 `json:"idle_ms"`
	SilenceMS        int64 `json:"silence_ms"`
	ReconnectMS      int64 `json:"reconnect_ms"`
	BackfillMessages int64 `json:"backfill_messages"`
}
type OrchSettingsCommandPolicy struct {
	Commands  []string `json:"commands"`
	AppliesTo []Role   `json:"applies_to"`
}
type OrchSettingsSettingsFile struct {
	TypoMaxEdits int64 `json:"typo_max_edits"`
}
type OrchSettingsProject struct {
	File string `json:"file"`
}
type OrchSettingsLinks struct {
	SSHCommand         string `json:"ssh_command"`
	SSHKeygenCommand   string `json:"ssh_keygen_command"`
	SSHKeyscanCommand  string `json:"ssh_keyscan_command"`
	ConnectTimeoutS    int64  `json:"connect_timeout_s"`
	KeepaliveIntervalS int64  `json:"keepalive_interval_s"`
	KeepaliveCount     int64  `json:"keepalive_count"`
	RequestTimeoutMS   int64  `json:"request_timeout_ms"`
	DeliverTimeoutMS   int64  `json:"deliver_timeout_ms"`
	ReceiptTTLMS       int64  `json:"receipt_ttl_ms"`
	PingIntervalMS     int64  `json:"ping_interval_ms"`
	SilenceTimeoutMS   int64  `json:"silence_timeout_ms"`
	RetryAfterLossMS   int64  `json:"retry_after_loss_ms"`
	RetryResetAfterMS  int64  `json:"retry_reset_after_ms"`
	RetryFloorMS       int64  `json:"retry_floor_ms"`
	RetryCapMS         int64  `json:"retry_cap_ms"`
	ResumeMaxAgeMS     int64  `json:"resume_max_age_ms"`
}
type OrchSettingsDaemon struct {
	TCPPort              int64 `json:"tcp_port"`
	WorkTickMS           int64 `json:"work_tick_ms"`
	LivenessPollMS       int64 `json:"liveness_poll_ms"`
	BridgeReconnectMS    int64 `json:"bridge_reconnect_ms"`
	OutboxMaxAttempts    int64 `json:"outbox_max_attempts"`
	ReportTimeoutMS      int64 `json:"report_timeout_ms"`
	RequestTimeoutMS     int64 `json:"request_timeout_ms"`
	ReconnectBaseMS      int64 `json:"reconnect_base_ms"`
	ReconnectCapMS       int64 `json:"reconnect_cap_ms"`
	SubscriberQueueBytes int64 `json:"subscriber_queue_bytes"`
	HarnessEventBatchMS  int64 `json:"harness_event_batch_ms"`
	HarnessEventChars    int64 `json:"harness_event_chars"`
	ReportTextChars      int64 `json:"report_text_chars"`
}
type OrchSettingsPty struct {
	ScrollbackLines int64  `json:"scrollback_lines"`
	Cols            int64  `json:"cols"`
	Rows            int64  `json:"rows"`
	Term            string `json:"term"`
}
type OrchSettingsAttach struct {
	QueueBytes int64  `json:"queue_bytes"`
	DetachKey  string `json:"detach_key"`
}
type OrchSettingsDoctor struct {
	UnclaimedAfterMS int64 `json:"unclaimed_after_ms"`
}
type OrchSettingsTiling struct {
	FirstSplit TileFirstSplit `json:"first_split"`
}
type OrchSettingsCounts struct {
	Tail int64 `json:"tail"`
	Peek int64 `json:"peek"`
}
type OrchSettingsCouncil struct {
	Directory   string                 `json:"directory"`
	Scale       int64                  `json:"scale"`
	Stop        CouncilStopMode        `json:"stop"`
	Rounds      int64                  `json:"rounds"`
	TargetScore float64                `json:"target_score"`
	Patience    int64                  `json:"patience"`
	Context     CouncilContext         `json:"context"`
	Models      map[AdapterId][]string `json:"models"`
}
type OrchSettingsSkills struct {
	Install bool     `json:"install"`
	Store   string   `json:"store"`
	Link    []string `json:"link"`
}

type GlobalSettings struct {
	Runtime        orchd.OrchRuntime         `json:"runtime"`
	Enabled        OrchSettingsEnabled       `json:"enabled"`
	Fleet          GlobalSettingsFleet       `json:"fleet"`
	Mail           OrchSettingsMail          `json:"mail"`
	Queue          OrchSettingsQueue         `json:"queue"`
	Retention      OrchSettingsRetention     `json:"retention"`
	Logging        OrchSettingsLogging       `json:"logging"`
	Timeouts       OrchSettingsTimeouts      `json:"timeouts"`
	Servers        OrchSettingsServers       `json:"servers"`
	Notify         []NotifyEntry             `json:"notify"`
	Notification   NotificationSettings      `json:"notification"`
	Agents         OrchSettingsAgents        `json:"agents"`
	DeniedCommands OrchSettingsCommandPolicy `json:"denied_commands"`
	SettingsFile   OrchSettingsSettingsFile  `json:"settings_file"`
	Project        OrchSettingsProject       `json:"project"`
	Hosts          map[string]HostSettings   `json:"hosts"`
	Links          OrchSettingsLinks         `json:"links"`
	Spaces         map[string]string         `json:"spaces"`
	Daemon         OrchSettingsDaemon        `json:"daemon"`
	Pty            OrchSettingsPty           `json:"pty"`
	Attach         OrchSettingsAttach        `json:"attach"`
	Doctor         OrchSettingsDoctor        `json:"doctor"`
	Grants         GrantSettings             `json:"grants"`
	Update         UpdateSettings            `json:"update"`
	Tiling         OrchSettingsTiling        `json:"tiling"`
	Counts         OrchSettingsCounts        `json:"counts"`
	Monitor        OrchSettingsMonitor       `json:"monitor"`
	MonitorTool    OrchSettingsMonitorTool   `json:"monitor_tool"`
	GatedCommands  []string                  `json:"gated_commands"`
	Questions      OrchSettingsQuestions     `json:"questions"`
	Skills         OrchSettingsSkills        `json:"skills"`
}
type GlobalSettingsFleet struct {
	MaxAgentsTotal    *int64           `json:"max_agents_total,omitempty"`
	MaxAgentsPerSpace map[string]int64 `json:"max_agents_per_space"`
	MinFreeMemoryMB   int64            `json:"min_free_memory_mb"`
	CrossSpace        bool             `json:"cross_space"`
}

// SettingsWatchOptions is what a settings watch loads and hands on.
type SettingsWatchOptions[T any] struct {
	OnChange func(T)
	OnWarn   func(string)
	// Load reads the current settings. orchd passes its manager's reload, so the watch and the
	// manager agree on one value.
	Load func() (T, error)
}
type SettingsWatch interface {
	Stop()
	Reload()
}

type RowSource struct {
	Kind      string `json:"kind"`
	Overrides any    `json:"overrides,omitempty"`
}

// SettingKind is the declared type of a setting, including its kind-specific fields.
type SettingKind struct {
	Kind          SettingKindName         `json:"kind"`
	Whole         *bool                   `json:"whole,omitempty"`
	Min           *float64                `json:"min,omitempty"`
	Max           *float64                `json:"max,omitempty"`
	None          *bool                   `json:"none,omitempty"`
	Choices       []string                `json:"choices,omitempty"`
	Fields        map[string]SettingField `json:"fields,omitempty"`
	States        []string                `json:"states,omitempty"`
	DefaultStates []string                `json:"defaultStates,omitempty"`
}
type SettingField struct {
	Name       string  `json:"name"`
	Suggestion *string `json:"suggestion,omitempty"`
}
type EditorSetting struct {
	Spec          SettingSpec `json:"spec"`
	Value         any         `json:"value"`
	Source        RowSource   `json:"source"`
	AgentWritable bool        `json:"agentWritable"`
}
type PendingWrite struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}
type BrowsingState struct {
	Mode          string          `json:"mode"`
	Settings      []EditorSetting `json:"settings"`
	FocusedIndex  int64           `json:"focusedIndex"`
	PendingWrites []PendingWrite  `json:"pendingWrites"`
	Reason        *string         `json:"reason,omitempty"`
}
type EditingState struct {
	Mode          string          `json:"mode"`
	Settings      []EditorSetting `json:"settings"`
	FocusedIndex  int64           `json:"focusedIndex"`
	Focused       EditorSetting   `json:"focused"`
	Draft         any             `json:"draft"`
	PendingWrites []PendingWrite  `json:"pendingWrites"`
	Reason        *string         `json:"reason,omitempty"`
}
type EditorState struct {
	Mode          string          `json:"mode"`
	Settings      []EditorSetting `json:"settings"`
	FocusedIndex  int64           `json:"focusedIndex"`
	Focused       *EditorSetting  `json:"focused,omitempty"`
	Draft         any             `json:"draft,omitempty"`
	PendingWrites []PendingWrite  `json:"pendingWrites"`
	Reason        *string         `json:"reason,omitempty"`
}
type EditorAction struct {
	Type      string `json:"type"`
	Direction string `json:"direction,omitempty"`
	Value     any    `json:"value,omitempty"`
}

// SettingSpec is one setting declared in the settings catalogue.
type SettingSpec struct {
	Key   string                     `json:"key"`
	Group string                     `json:"group"`
	Help  string                     `json:"help"`
	Type  SettingKind                `json:"type"`
	Scope string                     `json:"scope"`
	Read  func(OrchSettings) any     `json:"-"`
	Write func(SettingsManager, any) `json:"-"`
	Clear func(SettingsManager)      `json:"-"`
}
