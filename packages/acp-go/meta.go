package acp

import "encoding/json"

// Meta is the "_meta" object of a protocol message: arbitrary keys whose values
// are kept as raw JSON. Implementations must not assume anything about its keys.
type Meta map[string]json.RawMessage

// Extra holds the keys of a JSON object that the schema does not define. Every
// generated object type carries one, so a message decoded and encoded again
// loses nothing a newer peer added.
type Extra map[string]json.RawMessage

// SessionId identifies an ACP session.
type SessionId string

// SessionID is the conventional initialism spelling of SessionId.
type SessionID = SessionId

// ToolCallId identifies an ACP tool call.
type ToolCallId string

// ToolCallID is the conventional initialism spelling of ToolCallId.
type ToolCallID = ToolCallId

// TerminalId identifies an ACP terminal.
type TerminalId string

// TerminalID is the conventional initialism spelling of TerminalId.
type TerminalID = TerminalId

// SessionModeId identifies a session mode.
type SessionModeId string

// SessionModeID is the conventional initialism spelling of SessionModeId.
type SessionModeID = SessionModeId

// SessionConfigId identifies a session configuration option.
type SessionConfigId string

// SessionConfigID is the conventional initialism spelling of SessionConfigId.
type SessionConfigID = SessionConfigId

// SessionConfigValueId identifies a value of a session configuration option.
type SessionConfigValueId string

// SessionConfigValueID is the conventional initialism spelling of SessionConfigValueId.
type SessionConfigValueID = SessionConfigValueId

// SessionConfigGroupId identifies a group of configuration values.
type SessionConfigGroupId string

// PermissionOptionId identifies a permission option.
type PermissionOptionId string

// PermissionOptionID is the conventional initialism spelling of PermissionOptionId.
type PermissionOptionID = PermissionOptionId

// AuthMethodId identifies an authentication method.
type AuthMethodId string

// AuthMethodID is the conventional initialism spelling of AuthMethodId.
type AuthMethodID = AuthMethodId

// MessageId identifies an ACP message.
type MessageId string

// MessageID is the conventional initialism spelling of MessageId.
type MessageID = MessageId

// CompactionId identifies a context compaction.
type CompactionId string

// CompactionID is the conventional initialism spelling of CompactionId.
type CompactionID = CompactionId

// ElicitationId identifies an elicitation.
type ElicitationId string

// ElicitationID is the conventional initialism spelling of ElicitationId.
type ElicitationID = ElicitationId
