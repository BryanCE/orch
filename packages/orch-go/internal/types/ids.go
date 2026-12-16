package types

// SessionId identifies a harness-native conversation session.
type SessionId string

// QuestionId identifies a question an agent asked.
type QuestionId string

// DeliveryId identifies one control delivery: an outbox message and the command it carries.
type DeliveryId string

// DispatchId identifies one council dispatch that asked members for a review.
type DispatchId string

// CouncilId identifies a council.
type CouncilId string

// RequestId identifies a grant signing request.
type RequestId string

// ToolCallId identifies one tool call inside a harness session.
type ToolCallId string

// PackId identifies a pack.
type PackId string

// SpaceId identifies a space.
type SpaceId string

// OrchId identifies one orchd instance.
type OrchId string

// CorrelationId ties together the log lines of one request.
type CorrelationId string

// ModelId identifies a model in its provider's registry.
type ModelId string

// NotifySinkId identifies a kind of notification sink.
type NotifySinkId string

// HeldId identifies a process the PTY holder keeps.
type HeldId string

// GroupId identifies a plexer group: a tab or a workspace that holds panes.
type GroupId string

// CheckId identifies a doctor check, such as "stale-link".
type CheckId string
