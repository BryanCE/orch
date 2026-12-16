// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/settings.ts, and it holds the shapes the settings ports read.
package types

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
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
	Path       string                 `json:"path"`
	Value      *schema.Value          `json:"value"`
	Problem    string                 `json:"problem"`
	Suggestion orchd.Optional[string] `json:"suggestion,omitzero"`
	Expected   json.RawMessage        `json:"expected,omitempty"`
}

// settingsRepairKind is the `kind` of one edit the repair screen makes to settings.json.
type settingsRepairKind string

const (
	SettingsRepairRename settingsRepairKind = "rename"
	SettingsRepairSet    settingsRepairKind = "set"
	SettingsRepairDrop   settingsRepairKind = "drop"
)

// SettingsRepair is one edit the repair screen makes to settings.json. A rename carries From and To,
// a set carries Path and Value, and a drop carries Path.
type SettingsRepair struct {
	Kind  settingsRepairKind     `json:"kind"`
	From  orchd.Optional[string] `json:"from,omitzero"`
	To    orchd.Optional[string] `json:"to,omitzero"`
	Path  orchd.Optional[string] `json:"path,omitzero"`
	Value json.RawMessage        `json:"value,omitempty"`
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

// repairActionType is the `type` of one repair-screen action.
type repairActionType string

const (
	RepairActionMove   repairActionType = "move"
	RepairActionChoose repairActionType = "choose"
)

// MoveDirection is the direction of a move action.
type MoveDirection string

const (
	MoveDirectionUp   MoveDirection = "up"
	MoveDirectionDown MoveDirection = "down"
)

// RepairAction is one repair-screen action: a move carries Direction, a choose carries Choice.
type RepairAction struct {
	Type      repairActionType `json:"type"`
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
	notificationPositionTopLeft     = orchd.TopLeft
	notificationPositionTopRight    = orchd.TopRight
	notificationPositionBottomLeft  = orchd.BottomLeft
	notificationPositionBottomRight = orchd.BottomRight
)

// CompactionTable is the context size in tokens at which a worker compacts, by harness, then by model spec.
type CompactionTable map[string]map[string]float64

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
	Kind      string       `json:"kind"`
	Overrides SettingValue `json:"overrides,omitempty"`
}

// SettingKind is the declared type of a setting, including its kind-specific fields.
type SettingKind struct {
	Kind          SettingKindName         `json:"kind"`
	Whole         orchd.Optional[bool]    `json:"whole,omitzero"`
	Min           orchd.Optional[float64] `json:"min,omitzero"`
	Max           orchd.Optional[float64] `json:"max,omitzero"`
	None          orchd.Optional[bool]    `json:"none,omitzero"`
	Choices       []string                `json:"choices,omitempty"`
	Fields        map[string]SettingField `json:"fields,omitempty"`
	States        []string                `json:"states,omitempty"`
	DefaultStates []string                `json:"defaultStates,omitempty"`
}
type SettingField struct {
	Name       string                 `json:"name"`
	Suggestion orchd.Optional[string] `json:"suggestion,omitzero"`
}
type EditorSetting struct {
	Spec          SettingSpec  `json:"spec"`
	Value         SettingValue `json:"value"`
	Source        RowSource    `json:"source"`
	AgentWritable bool         `json:"agentWritable"`
}
type PendingWrite struct {
	Key   string       `json:"key"`
	Value SettingValue `json:"value"`
}
type BrowsingState struct {
	Mode          string                 `json:"mode"`
	Settings      []EditorSetting        `json:"settings"`
	FocusedIndex  int64                  `json:"focusedIndex"`
	PendingWrites []PendingWrite         `json:"pendingWrites"`
	Reason        orchd.Optional[string] `json:"reason,omitzero"`
}
type EditingState struct {
	Mode          string                 `json:"mode"`
	Settings      []EditorSetting        `json:"settings"`
	FocusedIndex  int64                  `json:"focusedIndex"`
	Focused       EditorSetting          `json:"focused"`
	Draft         SettingValue           `json:"draft"`
	PendingWrites []PendingWrite         `json:"pendingWrites"`
	Reason        orchd.Optional[string] `json:"reason,omitzero"`
}
type EditorState struct {
	Mode          string                 `json:"mode"`
	Settings      []EditorSetting        `json:"settings"`
	FocusedIndex  int64                  `json:"focusedIndex"`
	Focused       *EditorSetting         `json:"focused,omitempty"`
	Draft         SettingValue           `json:"draft,omitempty"`
	PendingWrites []PendingWrite         `json:"pendingWrites"`
	Reason        orchd.Optional[string] `json:"reason,omitzero"`
}
type EditorAction struct {
	Type      string          `json:"type"`
	Direction string          `json:"direction,omitempty"`
	Value     json.RawMessage `json:"value,omitempty"`
}

// SettingScope says where a setting may live: only in the global file, or in a project file too. The values
// are the ones the TypeScript settings registry gives.
type SettingScope string

const (
	SettingScopeGlobal  SettingScope = "global"
	SettingScopeProject SettingScope = "project"
)

// SettingSpec is one setting declared in the settings catalogue.
type SettingSpec struct {
	Key   string                                    `json:"key"`
	Group string                                    `json:"group"`
	Help  string                                    `json:"help"`
	Type  SettingKind                               `json:"type"`
	Scope SettingScope                              `json:"scope"`
	Read  func(OrchSettings) (SettingValue, error)  `json:"-"`
	Write func(SettingsManager, SettingValue) error `json:"-"`
	Clear func(SettingsManager) error               `json:"-"`
}
