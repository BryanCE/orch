package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

type AgentInput struct {
	ID        string             `json:"id"`
	SpawnedBy *string            `json:"spawnedBy,omitempty"`
	HarnessID string             `json:"harnessId"`
	Host      orchd.HostIdentity `json:"host"`
	Cwd       string             `json:"cwd"`
	Name      string             `json:"name"`
	Label     *string            `json:"label,omitempty"`
	CreatedAt float64            `json:"createdAt"`
}
type AgentEnding struct {
	EndedAt  float64 `json:"endedAt"`
	ClosedBy *string `json:"closedBy"`
}
type SessionAgentIdentity struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
}
type SessionAgentInput struct {
	Pid           int64              `json:"pid"`
	StartToken    string             `json:"startToken"`
	SessionToken  *string            `json:"sessionToken,omitempty"`
	HarnessID     string             `json:"harnessId"`
	Cwd           string             `json:"cwd"`
	Label         string             `json:"label"`
	Host          orchd.HostIdentity `json:"host"`
	PlexerID      *string            `json:"plexerId,omitempty"`
	PlexerVersion *string            `json:"plexerVersion,omitempty"`
	Handle        *string            `json:"handle,omitempty"`
	Space         *string            `json:"space,omitempty"`
	SpawnedBy     *string            `json:"spawnedBy,omitempty"`
	Now           float64            `json:"now"`
}
type AgentRow struct {
	ID           string       `json:"id"`
	SpawnedBy    *string      `json:"spawnedBy"`
	RootAgentID  string       `json:"rootAgentId"`
	HarnessID    string       `json:"harnessId"`
	Name         string       `json:"name"`
	Label        *string      `json:"label"`
	Kind         CallerKind   `json:"kind"`
	ClaimedAt    *float64     `json:"claimedAt"`
	SessionToken *string      `json:"sessionToken"`
	CreatedAt    float64      `json:"createdAt"`
	Ending       *AgentEnding `json:"ending,omitempty"`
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
type hostPlexerRow struct {
	HostID   orchd.HostId `json:"hostId"`
	PlexerID string       `json:"plexerId"`
	Since    float64      `json:"since"`
	Until    *float64     `json:"until"`
	Version  string       `json:"version"`
}
type EnvironmentAxisKey string
type AgentLocationAxes struct {
	Host orchd.HostIdentity `json:"host"`
	Cwd  string             `json:"cwd"`
}
type StoredCatalogue struct {
	Binary *string `json:"binary"`
	At     float64 `json:"at"`
	Stdout string  `json:"stdout"`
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

type orchGrants struct {
	Kind string `json:"kind"`
}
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
	Model    string  `json:"model"`
	Thinking *string `json:"thinking,omitempty"`
}
type OutboxMessageInput struct {
	ID        string        `json:"id"`
	Target    string        `json:"target"`
	Payload   OutboxPayload `json:"payload"`
	CreatedAt *float64      `json:"createdAt,omitempty"`
}
type OutboxState string

const (
	OutboxStatePending       OutboxState = "pending"
	OutboxStateAwaiting      OutboxState = "awaiting"
	OutboxStateDelivered     OutboxState = "delivered"
	OutboxStateUndeliverable OutboxState = "undeliverable"
)

type OutboxMessage struct {
	ID            string        `json:"id"`
	Target        string        `json:"target"`
	Payload       OutboxPayload `json:"payload"`
	State         OutboxState   `json:"state"`
	Attempts      int64         `json:"attempts"`
	CreatedAt     float64       `json:"createdAt"`
	NextAttemptAt float64       `json:"nextAttemptAt"`
}
type ControlOutcomeRecord struct {
	ID        string  `json:"id"`
	AgentID   string  `json:"agentId"`
	Command   string  `json:"command"`
	Requested any     `json:"requested"`
	SettledAt float64 `json:"settledAt"`
	Error     *string `json:"error,omitempty"`
}

// HostedSpawnRegistration is the reference a spawning orchd keeps for an agent a linked host runs: the agent row, its
// spawner's lease, the tuning it was launched with, and the host it runs on. It carries exactly the fields the
// TypeScript Pick names, plus Host, so it cannot hold a field TypeScript excludes.
type HostedSpawnRegistration struct {
	Form      FormId             `json:"form"`
	Key       string             `json:"key"`
	HarnessID string             `json:"harnessId"`
	Cwd       string             `json:"cwd"`
	Project   *string            `json:"project"`
	Name      string             `json:"name"`
	Model     string             `json:"model"`
	Thinking  *ThinkingLevel     `json:"thinking,omitempty"`
	Spawner   *string            `json:"spawner"`
	Now       *float64           `json:"now,omitempty"`
	Host      orchd.HostIdentity `json:"host"`
}
type LeaseReleaseReason string

const (
	LeaseReleaseReasonReleased LeaseReleaseReason = "released"
	LeaseReleaseReasonHandoff  LeaseReleaseReason = "handoff"
	LeaseReleaseReasonAdopted  LeaseReleaseReason = "adopted"
	LeaseReleaseReasonExpired  LeaseReleaseReason = "expired"
)

type Lease struct {
	ID            int64               `json:"id"`
	AgentID       string              `json:"agentId"`
	OrchID        string              `json:"orchId"`
	Since         float64             `json:"since"`
	Until         *float64            `json:"until"`
	ReleaseReason *LeaseReleaseReason `json:"releaseReason"`
}
