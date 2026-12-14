package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

type WallDecision struct {
	Allowed bool    `json:"allowed"`
	Reason  *string `json:"reason,omitempty"`
}
type SpaceResolver any
type AgentScopeInput struct {
	SpaceWide       bool    `json:"spaceWide"`
	MineAddress     *string `json:"mineAddress"`
	LeaseOwner      *string `json:"leaseOwner"`
	RecordSpawnedBy *string `json:"recordSpawnedBy,omitempty"`
}
type CallerScopeChoice string

const (
	CallerScopeChoiceAuto CallerScopeChoice = "auto"
	CallerScopeChoiceMine CallerScopeChoice = "mine"
	CallerScopeChoiceAny  CallerScopeChoice = "any"
)

type ResolvedCallerScope struct {
	Mine    bool    `json:"mine"`
	Address *string `json:"address"`
}

// ThinkingLevel is how hard a model thinks, declared once in orchd.
type ThinkingLevel = orchd.ThinkingLevel

// Values of ThinkingLevel.
const (
	ThinkingLevelOff     = orchd.ThinkingLevelOff
	ThinkingLevelMinimal = orchd.ThinkingLevelMinimal
	ThinkingLevelLow     = orchd.ThinkingLevelLow
	ThinkingLevelMedium  = orchd.ThinkingLevelMedium
	ThinkingLevelHigh    = orchd.ThinkingLevelHigh
	ThinkingLevelXhigh   = orchd.ThinkingLevelXhigh
	ThinkingLevelMax     = orchd.ThinkingLevelMax
)

// THINKING_LEVELS lists the thinking levels from least to most effort.
var THINKING_LEVELS = [...]ThinkingLevel{ThinkingLevelOff, ThinkingLevelMinimal, ThinkingLevelLow, ThinkingLevelMedium, ThinkingLevelHigh, ThinkingLevelXhigh, ThinkingLevelMax}

type ThinkingResolutionInput struct {
	Flag        any          `json:"flag,omitempty"`
	ModelSuffix any          `json:"modelSuffix,omitempty"`
	Harness     string       `json:"harness"`
	Settings    OrchSettings `json:"settings"`
}

// Role is the role an agent plays, declared once in orchd.
type Role = orchd.Role

// Values of Role.
const (
	RoleOrch  = orchd.RoleOrch
	RoleSlave = orchd.RoleSlave
)

type ContextSwitches struct {
	MCP    []string `json:"mcp"`
	Skills []string `json:"skills"`
	Lead   []string `json:"lead"`
}
type WorkerPolicy struct {
	InheritMcp      bool            `json:"inheritMcp"`
	InheritSkills   bool            `json:"inheritSkills"`
	BuiltinTools    bool            `json:"builtinTools"`
	AllowTools      []string        `json:"allowTools"`
	CompactAtTokens CompactionTable `json:"compactAtTokens"`
	ReadOnly        *ReadOnly       `json:"readOnly"`
}
type ProvenanceNode struct {
	SpawnedBy *string `json:"spawnedBy"`
}
type ProvenanceLookup func(id string) *ProvenanceNode
type CallerKind string

const (
	CallerKindOperator CallerKind = "operator"
	CallerKindSession  CallerKind = "session"
	CallerKindAgent    CallerKind = "agent"
)

type CloseAuthority struct {
	Kind    string `json:"kind"`
	AgentID string `json:"agentId,omitempty"`
}
type LaunchPolicy struct {
	Workers         WorkerPolicy      `json:"workers"`
	Tools           *string           `json:"tools"`
	Env             map[string]string `json:"env"`
	PreferredModels []string          `json:"preferredModels"`
	Extension       string            `json:"extension"`
	Worker          bool              `json:"worker"`
}
type LaunchRequest struct {
	Adapter  any     `json:"adapter"`
	Project  string  `json:"project"`
	Model    *string `json:"model"`
	Name     string  `json:"name"`
	ReadOnly any     `json:"readOnly"`
	Worker   bool    `json:"worker"`
}
