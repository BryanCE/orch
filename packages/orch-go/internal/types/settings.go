// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/settings.ts, and it holds the shapes the settings ports read.
package types

import "encoding/json"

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

// SettingKind is a setting's declared type. The TypeScript union has one shape per kind; this holds
// the fields the settings parser reads from any of them.
type SettingKind struct {
	Kind    SettingKindName `json:"kind"`
	Whole   bool            `json:"whole,omitempty"`
	Min     *float64        `json:"min,omitempty"`
	Max     *float64        `json:"max,omitempty"`
	None    bool            `json:"none,omitempty"`
	Choices []string        `json:"choices,omitempty"`
}

// SettingSpec is one declared setting. Only its declared kind is here, since the parser reads nothing else from a spec.
type SettingSpec struct {
	Type SettingKind `json:"type"`
}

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

type MailDelivery string

const (
	MailDeliveryPrompt              MailDelivery = "prompt"
	MailDeliveryPromptUnlessFocused MailDelivery = "prompt-unless-focused"
	MailDeliveryEvents              MailDelivery = "events"
)

type UpdateChannel string

const (
	UpdateChannelStable UpdateChannel = "stable"
	UpdateChannelBeta   UpdateChannel = "beta"
)

type NotificationPosition string

const (
	NotificationPositionTopLeft     NotificationPosition = "top-left"
	NotificationPositionTopRight    NotificationPosition = "top-right"
	NotificationPositionBottomLeft  NotificationPosition = "bottom-left"
	NotificationPositionBottomRight NotificationPosition = "bottom-right"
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
type OrchSettings map[string]any
type InstallSettings map[string]any
type SettingsWatchOptions[T any] struct {
	OnChange   func(T)
	OnWarn     func(string)
	DebounceMs *int64
	PollMs     *int64
	Load       func() T
}
type SettingsWatch interface {
	Stop()
	Reload()
}
type SettingSource string

const (
	SettingSourceFlag    SettingSource = "flag"
	SettingSourceProject SettingSource = "project"
	SettingSourceInstall SettingSource = "install"
	SettingSourceDefault SettingSource = "default"
)

type RowSource struct {
	Kind      string `json:"kind"`
	Overrides any    `json:"overrides,omitempty"`
}
type SettingKindData struct {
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
type SettingSpecData struct {
	Key   string                     `json:"key"`
	Group string                     `json:"group"`
	Help  string                     `json:"help"`
	Type  SettingKindData            `json:"type"`
	Scope string                     `json:"scope"`
	Read  func(OrchSettings) any     `json:"-"`
	Write func(SettingsManager, any) `json:"-"`
	Clear func(SettingsManager)      `json:"-"`
}
type SettingsManager interface{}
type SettingsRepair struct {
	Kind  string  `json:"kind"`
	From  *string `json:"from,omitempty"`
	To    *string `json:"to,omitempty"`
	Path  *string `json:"path,omitempty"`
	Value any     `json:"value,omitempty"`
}
