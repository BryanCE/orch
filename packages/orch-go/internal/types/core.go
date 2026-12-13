// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file.
package types

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// OrchDir is the directory holding settings.json, orch.db, agents/ and the orchd runtime files.
type OrchDir string

// LogLevels are ordered lowest severity last; an index into this array is the verbosity.
var LogLevels = [...]LogLevel{LogLevelError, LogLevelWarn, LogLevelInfo, LogLevelDebug, LogLevelTrace}

// LogLevel is an ordered logging severity.
type LogLevel string

const (
	LogLevelError LogLevel = "error"
	LogLevelWarn  LogLevel = "warn"
	LogLevelInfo  LogLevel = "info"
	LogLevelDebug LogLevel = "debug"
	LogLevelTrace LogLevel = "trace"
)

// Valid reports whether the log level is declared.
func (v LogLevel) Valid() bool {
	return v == LogLevelError || v == LogLevelWarn || v == LogLevelInfo || v == LogLevelDebug || v == LogLevelTrace
}

// LogProc identifies which process emitted a log record.
type LogProc string

const (
	LogProcOrchd LogProc = "orchd"
	LogProcCli   LogProc = "cli"
)

// Valid reports whether the process is declared.
func (v LogProc) Valid() bool { return v == LogProcOrchd || v == LogProcCli }

// LogValue is what a log field may hold.
type LogValue json.RawMessage

// LogContext is per-record context that is not a field.
type LogContext struct {
	CorrelationID *string `json:"correlationId,omitempty"`
	AgentID       *string `json:"agentId,omitempty"`
}

// Logger writes structured log records.
type Logger interface {
	SetLevel(level LogLevel)
	Error(event string, fields map[string]LogValue, context *LogContext)
	Warn(event string, fields map[string]LogValue, context *LogContext)
	Info(event string, fields map[string]LogValue, context *LogContext)
	Debug(event string, fields map[string]LogValue, context *LogContext)
	Trace(event string, fields map[string]LogValue, context *LogContext)
	ForCorrelation(correlationID string) Logger
	ForAgent(agentID string) Logger
}

// LoggerOptions configures a logger.
type LoggerOptions struct {
	File  string         `json:"file"`
	Level LogLevel       `json:"level"`
	Proc  LogProc        `json:"proc"`
	Now   func() float64 `json:"-"`
}

// JsonRecord is a parsed JSON object.
type JsonRecord map[string]json.RawMessage

// RetryPolicy is one retry policy for every flaky IO path in orch.
type RetryPolicy struct {
	Attempts  int64            `json:"attempts"`
	DelayMs   int64            `json:"delayMs"`
	Backoff   float64          `json:"backoff"`
	Retryable func(error) bool `json:"-"`
}

// ToolCallContentBlock is a tool-call content block.
type ToolCallContentBlock struct {
	Type      string                     `json:"type"`
	Name      *string                    `json:"name,omitempty"`
	Arguments map[string]json.RawMessage `json:"arguments,omitempty"`
}

// TextContentBlock is a text content block.
type TextContentBlock struct {
	Type string  `json:"type"`
	Text *string `json:"text,omitempty"`
}

// OtherContentBlock is another content block.
type OtherContentBlock map[string]json.RawMessage

// ContentBlock is a session content block.
type ContentBlock json.RawMessage

// SessionContent is session text or content blocks.
type SessionContent json.RawMessage

// SessionUsage is token usage and cost.
type SessionUsage struct {
	orchd.TokenTotals
	Cost json.RawMessage `json:"cost,omitempty"`
}

// SessionMessage is one session message.
type SessionMessage struct {
	Role      string          `json:"role"`
	Timestamp *string         `json:"timestamp,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
	Model     *string         `json:"model,omitempty"`
	Provider  *string         `json:"provider,omitempty"`
	Usage     *SessionUsage   `json:"usage,omitempty"`
	ToolName  *string         `json:"toolName,omitempty"`
	IsError   *bool           `json:"isError,omitempty"`
}

// SessionEntry is one session entry.
type SessionEntry struct {
	Type          string          `json:"type"`
	Timestamp     *string         `json:"timestamp,omitempty"`
	ModelID       *string         `json:"modelId,omitempty"`
	Provider      *string         `json:"provider,omitempty"`
	ThinkingLevel *string         `json:"thinkingLevel,omitempty"`
	Message       *SessionMessage `json:"message,omitempty"`
}

// Recipient identifies who a control message reached and what routed it.
type Recipient struct {
	Name        string  `json:"name"`
	Harness     *string `json:"harness"`
	Multiplexer *string `json:"multiplexer"`
	TransportID string  `json:"transportId"`
}

// ShimScope is the filesystem scope a shim invocation is allowed.
type ShimScope struct {
	OrchDir  OrchDir  `json:"orchDir"`
	ReadOnly []string `json:"readOnly,omitempty"`
}

// WorkerRules is the half of a worker header that comes from settings.
type WorkerRules struct {
	GatedCommands   []string      `json:"gatedCommands,omitempty"`
	VerifyCommands  []string      `json:"verifyCommands,omitempty"`
	WorkerPeerTools *bool         `json:"workerPeerTools,omitempty"`
	AppendedEntries []PromptEntry `json:"appendedEntries,omitempty"`
}

// WorkerHeaderContext is everything a worker header says.
type WorkerHeaderContext struct {
	orchd.WorkerCallerContext
	WorkerRules
	ReadOnly *ReadOnly `json:"readOnly,omitempty"`
}

// ContextReference is one --with reference.
type ContextReference struct {
	Path string               `json:"path"`
	Kind ContextReferenceKind `json:"kind"`
}

// ContextReferenceKind identifies a context reference source.
type ContextReferenceKind string

const (
	ContextReferenceFile      ContextReferenceKind = "file"
	ContextReferenceDirectory ContextReferenceKind = "directory"
)

// Valid reports whether the context reference kind is declared.
func (v ContextReferenceKind) Valid() bool {
	return v == ContextReferenceFile || v == ContextReferenceDirectory
}

// ExtensionName is the name of an extension.
type ExtensionName string

// SelfIdentity is the orch identity for one session.
type SelfIdentity struct {
	ID string `json:"id"`
}

// AmbiguousCandidate is one candidate an ambiguous target matched.
type AmbiguousCandidate struct {
	Key    string  `json:"key"`
	Name   *string `json:"name"`
	Detail *string `json:"detail"`
}
