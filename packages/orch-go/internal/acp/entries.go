package acp

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"

	acpgo "github.com/BryanCE/orch/packages/acp-go"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AcpEntryBuilder turns session updates into entries, joining consecutive chunks of one message.
type AcpEntryBuilder interface {
	// Push takes one update and returns the entries it completes.
	Push(update acpgo.SessionUpdate) []orchd.SessionViewEntry
	// Flush returns the message still being joined, if any.
	Flush() []orchd.SessionViewEntry
}

// entryToolCall is one tool call of a transcript entry.
type entryToolCall struct {
	// Name is the name of the tool that was called.
	Name string `json:"name"`
	// Arg is the argument the tool was called with, as text.
	Arg string `json:"arg"`
}

// entryWire is a transcript entry in the shape of the protocol's SessionViewEntry. The generated
// type owns its wire shape, so every entry is built through it.
type entryWire struct {
	// Role is who produced the turn.
	Role string `json:"role"`
	// Text is the text of the turn, when it carries any.
	Text *string `json:"text,omitempty"`
	// ToolCalls are the tool calls the turn made, in order.
	ToolCalls []entryToolCall `json:"toolCalls,omitempty"`
	// Tool is the name of the tool a tool turn ran.
	Tool *string `json:"tool,omitempty"`
	// IsError is whether the tool turn failed.
	IsError *bool `json:"isError,omitempty"`
}

// pendingMessage is a message whose chunks are still arriving.
type pendingMessage struct {
	role      string
	text      string
	messageID *string
}

// toolState is what the builder remembers of a tool call between its updates.
type toolState struct {
	name      string
	content   []acpgo.ToolCallContent
	rawOutput json.RawMessage
}

// entryBuilder is the AcpEntryBuilder. A mutex guards it because updates and flushes arrive from
// different goroutines.
type entryBuilder struct {
	mu      sync.Mutex
	pending *pendingMessage
	tools   map[string]*toolState
}

// NewAcpEntryBuilder builds normalized transcript entries without exposing protocol details.
// entryOf builds a protocol entry from its wire form; the generated type owns the wire shape.
func entryOf(wire entryWire) orchd.SessionViewEntry {
	entry := orchd.SessionViewEntry{Role: orchd.SessionViewEntryRole(wire.Role), Text: wire.Text, Tool: wire.Tool, IsError: wire.IsError}
	if len(wire.ToolCalls) > 0 {
		calls := make([]struct {
			Arg  string `json:"arg"`
			Name string `json:"name"`
		}, len(wire.ToolCalls))
		for i, call := range wire.ToolCalls {
			calls[i].Arg = call.Arg
			calls[i].Name = call.Name
		}
		entry.ToolCalls = &calls
	}
	return entry
}

func NewAcpEntryBuilder() AcpEntryBuilder {
	return &entryBuilder{tools: map[string]*toolState{}}
}

// messageIDOf turns the id of a chunk into the text the builder compares.
func messageIDOf(id *acpgo.MessageId) *string {
	if id == nil {
		return nil
	}
	text := string(*id)
	return &text
}

// rawText is a raw JSON value as text: a string as itself, anything else as compact JSON, and an
// absent value as the empty string.
func rawText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if raw[0] == '"' && json.Unmarshal(raw, &text) == nil {
		return text
	}
	var compact bytes.Buffer
	if json.Compact(&compact, raw) == nil {
		return compact.String()
	}
	return string(raw)
}

func (b *entryBuilder) flush() []orchd.SessionViewEntry {
	if b.pending == nil {
		return nil
	}
	pending := b.pending
	b.pending = nil
	text := pending.text
	return []orchd.SessionViewEntry{entryOf(entryWire{Role: pending.role, Text: &text})}
}

// Flush returns the message still being joined, if any.
func (b *entryBuilder) Flush() []orchd.SessionViewEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.flush()
}

// chunk joins one message chunk into the pending message. A chunk of another role or message
// first completes the pending one.
func (b *entryBuilder) chunk(role string, chunk acpgo.ContentChunk) []orchd.SessionViewEntry {
	messageID := messageIDOf(chunk.MessageID)
	var entries []orchd.SessionViewEntry
	if b.pending != nil && (b.pending.role != role || !js.SameOptional(b.pending.messageID, messageID)) {
		entries = b.flush()
	}
	if block, ok := chunk.Content.(acpgo.TextContent); ok {
		if b.pending == nil {
			b.pending = &pendingMessage{role: role, text: block.Text, messageID: messageID}
		} else {
			b.pending.text += block.Text
		}
	}
	return entries
}

// toolUpdate folds one tool call update into what is remembered of the call, and completes the
// call when the update says it finished.
func (b *entryBuilder) toolUpdate(entries []orchd.SessionViewEntry, update acpgo.ToolCallUpdate) []orchd.SessionViewEntry {
	key := string(update.ToolCallID)
	tool := b.tools[key]
	if tool == nil {
		name := key
		if update.Title.Set && !update.Title.Null {
			name = update.Title.Value
		}
		tool = &toolState{name: name}
	}
	if update.Name.Set && !update.Name.Null {
		tool.name = update.Name.Value
	}
	if update.Content.Set {
		tool.content = nil
		if !update.Content.Null {
			tool.content = update.Content.Value
		}
	}
	if update.RawOutput.Set {
		tool.rawOutput = json.RawMessage("null")
		if !update.RawOutput.Null {
			tool.rawOutput = update.RawOutput.Value
		}
	}
	b.tools[key] = tool
	if !update.Status.Set || update.Status.Null {
		return entries
	}
	status := update.Status.Value
	if status != acpgo.ToolCallStatusCompleted && status != acpgo.ToolCallStatusFailed {
		return entries
	}
	var texts []string
	for _, item := range tool.content {
		if content, ok := item.(acpgo.ContentToolCallContent); ok {
			if block, ok := content.Content.Content.(acpgo.TextContent); ok {
				texts = append(texts, block.Text)
			}
		}
	}
	text := rawText(tool.rawOutput)
	if len(texts) > 0 {
		text = strings.Join(texts, "\n")
	}
	name := tool.name
	failed := status == acpgo.ToolCallStatusFailed
	entries = append(entries, entryOf(entryWire{Role: "tool", Tool: &name, Text: &text, IsError: &failed}))
	delete(b.tools, key)
	return entries
}

// Push takes one update and returns the entries it completes.
func (b *entryBuilder) Push(update acpgo.SessionUpdate) []orchd.SessionViewEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch chunk := update.(type) {
	case acpgo.AgentMessageChunk:
		return b.chunk("assistant", chunk.ContentChunk)
	case acpgo.UserMessageChunk:
		return b.chunk("user", chunk.ContentChunk)
	}
	entries := b.flush()
	switch u := update.(type) {
	case acpgo.ToolCallStarted:
		name := u.Title
		if u.Name != nil {
			name = *u.Name
		}
		b.tools[string(u.ToolCallID)] = &toolState{name: name, content: u.Content, rawOutput: u.RawOutput}
		entries = append(entries, entryOf(entryWire{Role: "assistant", ToolCalls: []entryToolCall{{Name: name, Arg: rawText(u.RawInput)}}}))
	case acpgo.ToolCallUpdated:
		entries = b.toolUpdate(entries, u.ToolCallUpdate)
	case acpgo.PlanUpdate:
		lines := make([]string, len(u.Entries))
		for i, item := range u.Entries {
			lines[i] = string(item.Status) + " " + item.Content
		}
		text := strings.Join(lines, "\n")
		entries = append(entries, entryOf(entryWire{Role: "assistant", Text: &text}))
	}
	return entries
}

// OutcomeOf maps every protocol stop reason to a presence outcome.
func OutcomeOf(stop acpgo.StopReason) types.TurnOutcome {
	switch stop {
	case acpgo.StopReasonEndTurn:
		return types.TurnOutcome{State: orchd.AgentState("done")}
	case acpgo.StopReasonCancelled:
		return types.TurnOutcome{State: orchd.AgentState("aborted")}
	}
	reason := string(stop)
	return types.TurnOutcome{State: orchd.AgentState("error"), Error: &reason}
}
