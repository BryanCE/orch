package types

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type AgentInput struct {
	ID        AgentId                `json:"id"`
	SpawnedBy orchd.Optional[string] `json:"spawnedBy,omitzero"`
	HarnessID AdapterId              `json:"harnessId"`
	Host      orchd.HostIdentity     `json:"host"`
	Cwd       string                 `json:"cwd"`
	Name      string                 `json:"name"`
	Label     orchd.Optional[string] `json:"label,omitzero"`
	CreatedAt float64                `json:"createdAt"`
}
type AgentEnding struct {
	EndedAt  float64                `json:"endedAt"`
	ClosedBy orchd.Optional[string] `json:"closedBy"`
}
type SessionAgentInput struct {
	Pid           int64                  `json:"pid"`
	StartToken    string                 `json:"startToken"`
	SessionToken  orchd.Optional[string] `json:"sessionToken,omitzero"`
	HarnessID     AdapterId              `json:"harnessId"`
	Cwd           string                 `json:"cwd"`
	Label         string                 `json:"label"`
	Host          orchd.HostIdentity     `json:"host"`
	PlexerID      orchd.Optional[string] `json:"plexerId,omitzero"`
	PlexerVersion orchd.Optional[string] `json:"plexerVersion,omitzero"`
	Handle        orchd.Optional[string] `json:"handle,omitzero"`
	Space         orchd.Optional[string] `json:"space,omitzero"`
	SpawnedBy     orchd.Optional[string] `json:"spawnedBy,omitzero"`
	Now           float64                `json:"now"`
}
type AgentRow struct {
	ID           AgentId                 `json:"id"`
	SpawnedBy    orchd.Optional[string]  `json:"spawnedBy"`
	RootAgentID  AgentId                 `json:"rootAgentId"`
	HarnessID    AdapterId               `json:"harnessId"`
	Name         string                  `json:"name"`
	Label        orchd.Optional[string]  `json:"label"`
	Kind         CallerKind              `json:"kind"`
	ClaimedAt    orchd.Optional[float64] `json:"claimedAt"`
	SessionToken orchd.Optional[string]  `json:"sessionToken"`
	CreatedAt    float64                 `json:"createdAt"`
	Ending       *AgentEnding            `json:"ending,omitempty"`
}
type claimResultKind string

const (
	ClaimResultStamped   claimResultKind = "stamped"
	ClaimResultUnchanged claimResultKind = "unchanged"
	ClaimResultRefused   claimResultKind = "refused"
)

type ClaimResult struct {
	Kind   claimResultKind `json:"kind"`
	Reason string          `json:"reason,omitempty"`
}
type EnvironmentAxisKey string
type AgentLocationAxes struct {
	Host orchd.HostIdentity `json:"host"`
	Cwd  string             `json:"cwd"`
}
type StoredCatalogue struct {
	Binary orchd.Optional[string] `json:"binary"`
	At     float64                `json:"at"`
	Stdout string                 `json:"stdout"`
}
type StoredEvent struct {
	Seq   int64       `json:"seq"`
	Ts    float64     `json:"ts"`
	Event NotifyEvent `json:"event"`
}

// GrantKind names one kind of grant.
type GrantKind = orchd.GrantKind

const (
	grantKindSpawnNewSpace = orchd.SpawnNewSpace
	GrantKindCommandRun    = orchd.CommandRun
	grantKindGarmSigning   = orchd.GarmSigning
	grantKindSignerTest    = orchd.SignerTest
)

// SignerKind names one kind of signer.
type SignerKind = orchd.SignerKind

const (
	SignerKindTPM   = orchd.SignerKindTpm
	SignerKindPIN   = orchd.SignerKindPin
	signerKindHello = orchd.SignerKindHello
)

// keyAlgorithm names one signing key algorithm.
type keyAlgorithm = orchd.KeyAlgorithm

const (
	keyAlgorithmRSAPKCS1SHA256  = orchd.RsaPkcs1Sha256
	keyAlgorithmECDSAP256SHA256 = orchd.EcdsaP256Sha256
)

type GrantSigner struct {
	Kind    SignerKind        `json:"kind"`
	KeyName string            `json:"keyName"`
	Key     orchd.EnrolledKey `json:"key"`
}
type GrantLayer string

const (
	GrantLayerOrch GrantLayer = "orch"
	GrantLayerGarm GrantLayer = "garm"
)

type GrantSigning struct {
	Kind    SignerKind         `json:"kind"`
	KeyName string             `json:"keyName,omitempty"`
	Key     *orchd.EnrolledKey `json:"key,omitempty"`
}
type SigningChoice string
type GrantAction struct {
	Kind   GrantKind         `json:"kind"`
	Params map[string]string `json:"params"`
}
type TuningValues struct {
	Model    string                 `json:"model"`
	Thinking orchd.Optional[string] `json:"thinking,omitzero"`
}
type OutboxMessageInput struct {
	ID        DeliveryId    `json:"id"`
	Target    string        `json:"target"`
	Payload   OutboxPayload `json:"payload"`
	CreatedAt float64       `json:"createdAt"`
}
type OutboxState string

const (
	OutboxStatePending       OutboxState = "pending"
	OutboxStateAwaiting      OutboxState = "awaiting"
	OutboxStateDelivered     OutboxState = "delivered"
	OutboxStateUndeliverable OutboxState = "undeliverable"
)

type OutboxMessage struct {
	ID            DeliveryId    `json:"id"`
	Target        string        `json:"target"`
	Payload       OutboxPayload `json:"payload"`
	State         OutboxState   `json:"state"`
	Attempts      int64         `json:"attempts"`
	CreatedAt     float64       `json:"createdAt"`
	NextAttemptAt float64       `json:"nextAttemptAt"`
}
type ControlOutcomeRecord struct {
	ID        DeliveryId      `json:"id"`
	AgentID   AgentId         `json:"agentId"`
	Command   string          `json:"command"`
	Requested json.RawMessage `json:"requested"`
	SettledAt float64         `json:"settledAt"`
	Error     string          `json:"error,omitempty"`
}

// HostedSpawnRegistration is the reference a spawning orchd keeps for an agent a linked host runs: the agent row, its
// spawner's lease, the tuning it was launched with, and the host it runs on. It carries exactly the fields the
// TypeScript Pick names, plus Host, so it cannot hold a field TypeScript excludes.
type HostedSpawnRegistration struct {
	Form      FormId                              `json:"form"`
	Key       string                              `json:"key"`
	HarnessID AdapterId                           `json:"harnessId"`
	Cwd       string                              `json:"cwd"`
	Project   string                              `json:"project"`
	Name      string                              `json:"name"`
	Model     string                              `json:"model"`
	Thinking  orchd.Optional[orchd.ThinkingLevel] `json:"thinking,omitzero"`
	Spawner   orchd.Optional[string]              `json:"spawner"`
	Now       orchd.Optional[float64]             `json:"now,omitzero"`
	Host      orchd.HostIdentity                  `json:"host"`
}
type LeaseReleaseReason string

const (
	LeaseReleaseReasonReleased LeaseReleaseReason = "released"
	LeaseReleaseReasonHandoff  LeaseReleaseReason = "handoff"
	LeaseReleaseReasonAdopted  LeaseReleaseReason = "adopted"
	LeaseReleaseReasonExpired  LeaseReleaseReason = "expired"
)

type Lease struct {
	ID            int64                              `json:"id"`
	AgentID       AgentId                            `json:"agentId"`
	OrchID        OrchId                             `json:"orchId"`
	Since         float64                            `json:"since"`
	Until         orchd.Optional[float64]            `json:"until"`
	ReleaseReason orchd.Optional[LeaseReleaseReason] `json:"releaseReason"`
}
